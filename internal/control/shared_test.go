package control

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/masahitojp/mariamem/internal/diagnostic"
	"github.com/masahitojp/mariamem/internal/disposal"
	"github.com/masahitojp/mariamem/internal/forklimit"
	"github.com/masahitojp/mariamem/internal/host"
	"github.com/masahitojp/mariamem/internal/snapshot"
)

func TestRequestCancellationDoesNotSerializeOtherOperations(t *testing.T) {
	in, writer := io.Pipe()
	reader, out := io.Pipe()
	entered := make(chan struct{})
	done := make(chan error, 1)
	operation := func(ctx context.Context, r Request) (map[string]any, error) {
		if r.Op == "held" {
			close(entered)
			<-ctx.Done()
			return nil, ctx.Err()
		}
		return map[string]any{"value": r.Op}, nil
	}
	go func() { done <- runWith(context.Background(), in, out, newManager(), operation); out.Close() }()
	enc := json.NewEncoder(writer)
	dec := json.NewDecoder(reader)
	var hello map[string]any
	if e := dec.Decode(&hello); e != nil {
		t.Fatal(e)
	}
	enc.Encode(Request{ID: 1, Op: "held"})
	<-entered
	enc.Encode(Request{ID: 2, Op: "fast"})
	var value map[string]any
	if e := dec.Decode(&value); e != nil {
		t.Fatal(e)
	}
	if value["id"] != float64(2) || value["value"] != "fast" {
		t.Fatal(value)
	}
	enc.Encode(Request{Op: "cancel", Target: 1})
	if e := dec.Decode(&value); e != nil {
		t.Fatal(e)
	}
	if value["id"] != float64(1) || value["ok"] != false || value["error"].(map[string]any)["code"] != "timeout" {
		t.Fatal(value)
	}
	enc.Encode(Request{ID: 3, Op: "shutdown"})
	if e := dec.Decode(&value); e != nil {
		t.Fatal(e)
	}
	if value["ok"] != true {
		t.Fatal(value)
	}
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("host not stopped")
	}
	writer.Close()
	reader.Close()
}
func TestErrorWithCreatedHandleCleansBeforePublishingReply(t *testing.T) {
	in, writer := io.Pipe()
	reader, out := io.Pipe()
	defer writer.Close()
	defer reader.Close()
	m := newManager()
	// A disposed controlled owner lets this framing test observe registry
	// reclamation without claiming an actual-engine cleanup fault.
	m.dbs[7] = &db{gate: make(chan struct{}, 1), closed: true}
	want := errors.New("failure after handle registration")
	operation := func(context.Context, Request) (map[string]any, error) {
		return map[string]any{"database": map[string]any{"handle": uint64(7)}}, want
	}
	done := make(chan error, 1)
	go func() { done <- runWith(context.Background(), in, out, m, operation); out.Close() }()
	enc, dec := json.NewEncoder(writer), json.NewDecoder(reader)
	var reply map[string]any
	if err := dec.Decode(&reply); err != nil {
		t.Fatal(err)
	}
	if err := enc.Encode(Request{ID: 1, Op: "start"}); err != nil {
		t.Fatal(err)
	}
	reply = nil
	if err := dec.Decode(&reply); err != nil {
		t.Fatal(err)
	}
	if reply["ok"] != false || reply["database"] != nil || reply["error"].(map[string]any)["message"] != want.Error() {
		t.Fatal(reply)
	}
	m.mu.Lock()
	remaining := len(m.dbs)
	m.mu.Unlock()
	if remaining != 0 {
		t.Fatal("failed unpublished handle retained")
	}
	if err := enc.Encode(Request{ID: 2, Op: "shutdown"}); err != nil {
		t.Fatal(err)
	}
	if err := dec.Decode(&reply); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("host did not finish")
	}
}

func TestOwnerEOFCancelsPendingAndCleansUp(t *testing.T) {
	in, writer := io.Pipe()
	reader, out := io.Pipe()
	entered := make(chan struct{})
	cancelled := make(chan struct{})
	done := make(chan error, 1)
	var once sync.Once
	operation := func(ctx context.Context, r Request) (map[string]any, error) {
		once.Do(func() { close(entered) })
		<-ctx.Done()
		close(cancelled)
		return nil, ctx.Err()
	}
	go func() { done <- runWith(context.Background(), in, out, newManager(), operation); out.Close() }()
	dec := json.NewDecoder(reader)
	var value map[string]any
	dec.Decode(&value)
	json.NewEncoder(writer).Encode(Request{ID: 1, Op: "held"})
	<-entered
	writer.Close()
	dec.Decode(&value)
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("pending not cancelled")
	}
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cleanup not completed")
	}
	reader.Close()
}

func TestSharedSQLModeCapabilityValidationAndForkRejection(t *testing.T) {
	in, writer := io.Pipe()
	reader, out := io.Pipe()
	m := newManager()
	done := make(chan error, 1)
	go func() { done <- runWith(context.Background(), in, out, m, nil); out.Close() }()
	dec := json.NewDecoder(reader)
	enc := json.NewEncoder(writer)

	var ready map[string]any
	if err := dec.Decode(&ready); err != nil {
		t.Fatal(err)
	}
	caps, _ := ready["capabilities"].([]any)
	hasSQLMode := false
	for _, c := range caps {
		if c == "sql-mode-v1" {
			hasSQLMode = true
		}
	}
	if !hasSQLMode {
		t.Fatalf("expected sql-mode-v1 capability, got %v", caps)
	}

	for i, raw := range []json.RawMessage{json.RawMessage(`123`), json.RawMessage(`"ANSI_QUOTES"`), json.RawMessage(`"A,,B"`)} {
		if err := enc.Encode(Request{ID: uint64(i + 1), Op: "start", SQLMode: raw}); err != nil {
			t.Fatal(err)
		}
		var reply map[string]any
		if err := dec.Decode(&reply); err != nil {
			t.Fatal(err)
		}
		errMap, _ := reply["error"].(map[string]any)
		if reply["ok"] != false || reply["closed"] != false || errMap["code"] != "invalid_options" || errMap["stage"] != "sql_mode" {
			t.Fatalf("case %s: unexpected reply %v", string(raw), reply)
		}
	}

	pool, err := forklimit.New(1)
	if err != nil {
		t.Fatal(err)
	}
	lease, err := pool.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	m.snaps[1] = &baseline{limit: pool}
	resToken := "0123456789abcdef0123456789abcdef"
	m.reservations[resToken] = &reservation{base: m.snaps[1], handle: 1, lease: lease, stage: "reserved"}
	m.mu.Unlock()

	if err := enc.Encode(Request{ID: 10, Op: "fork", Handle: 1, Reservation: json.RawMessage(`"` + resToken + `"`), SQLMode: json.RawMessage(`""`)}); err != nil {
		t.Fatal(err)
	}
	var forkReply map[string]any
	if err := dec.Decode(&forkReply); err != nil {
		t.Fatal(err)
	}
	errMap, _ := forkReply["error"].(map[string]any)
	if forkReply["ok"] != false || forkReply["closed"] != false || errMap["code"] != "invalid_options" || errMap["stage"] != "fork_options" {
		t.Fatalf("unexpected fork reply: %v", forkReply)
	}
	m.mu.Lock()
	_, stillReserved := m.reservations[resToken]
	delete(m.reservations, resToken)
	delete(m.snaps, 1)
	m.mu.Unlock()
	lease.Cancel()
	if !stillReserved {
		t.Fatal("fork with sql_mode must not consume reservation")
	}

	_ = enc.Encode(Request{ID: 11, Op: "shutdown"})
	var shut map[string]any
	_ = dec.Decode(&shut)
	writer.Close()
	reader.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestControlCreateSQLModeErrno1231CompletedVsPendingCleanup(t *testing.T) {
	orig := startHost
	defer func() { startHost = orig }()

	t.Run("completed-cleanup", func(t *testing.T) {
		startHost = func(context.Context, *snapshot.Owned, time.Duration, io.Writer, host.StartOptions) (host.Service, error) {
			return nil, diagnostic.Wrap("invalid_options", "sql_mode", errors.New("errno 1231"))
		}
		m := newManager()
		logPath := filepath.Join(t.TempDir(), "db.log")
		res, err := m.create(context.Background(), Request{Op: "start", LogPath: logPath, OwnedLog: json.RawMessage(`true`), SQLMode: json.RawMessage(`"NOT_A_REAL_SQL_MODE"`)}, nil, nil)
		if err == nil {
			t.Fatal("expected error")
		}
		reply := map[string]any{"ok": false}
		for k, v := range res {
			reply[k] = v
		}
		replyError(reply, err)
		errMap := reply["error"].(map[string]string)
		if reply["closed"] != false || reply["disposed"] != true || errMap["code"] != "invalid_options" || errMap["stage"] != "sql_mode" {
			t.Fatalf("unexpected completed reply: %v", reply)
		}
	})

	t.Run("pending-cleanup", func(t *testing.T) {
		guestDone := make(chan struct{})
		releaseGuest := sync.OnceFunc(func() { close(guestDone) })
		defer releaseGuest()
		owner := disposal.New(func(ctx context.Context) error { return disposal.Wait(ctx, guestDone) })
		startHost = func(context.Context, *snapshot.Owned, time.Duration, io.Writer, host.StartOptions) (host.Service, error) {
			cause := diagnostic.Wrap("invalid_options", "sql_mode", errors.New("errno 1231"))
			return nil, disposal.Retain(cause, disposal.ErrPending, owner)
		}
		m := newManager()
		logPath := filepath.Join(t.TempDir(), "db.log")
		res, err := m.create(context.Background(), Request{Op: "start", LogPath: logPath, OwnedLog: json.RawMessage(`true`), SQLMode: json.RawMessage(`"NOT_A_REAL_SQL_MODE"`)}, nil, nil)
		if err == nil {
			t.Fatal("expected error")
		}
		reply := map[string]any{"ok": false}
		for k, v := range res {
			reply[k] = v
		}
		replyError(reply, err)
		errMap := reply["error"].(map[string]string)
		if reply["closed"] != true || reply["disposed"] != false || reply["cleanup"] == nil || errMap["code"] != "invalid_options" || errMap["stage"] != "sql_mode" {
			t.Fatalf("unexpected pending reply: %v", reply)
		}
		releaseGuest()
	})
}
