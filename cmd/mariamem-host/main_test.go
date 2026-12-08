package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/masahitojp/mariamem/internal/diagnostic"
	"github.com/masahitojp/mariamem/internal/disposal"
	"github.com/masahitojp/mariamem/internal/host"
	"github.com/masahitojp/mariamem/internal/runtimekind"
	"github.com/masahitojp/mariamem/internal/snapshot"
)

func TestSQLModeFlagDisallowedWithSharedAndSnapshotInfo(t *testing.T) {
	for _, flagArg := range []string{"--shared", "--snapshot-info"} {
		t.Run(flagArg, func(t *testing.T) {
			var out bytes.Buffer
			err := runArgs([]string{flagArg, "--sql-mode="}, &out)
			if err == nil {
				t.Fatalf("expected error combining %s with --sql-mode", flagArg)
			}
			if !strings.Contains(err.Error(), "--sql-mode cannot be combined") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestServerOptionFlagDisallowedWithSharedAndSnapshotInfo(t *testing.T) {
	for _, flagArg := range []string{"--shared", "--snapshot-info"} {
		t.Run(flagArg, func(t *testing.T) {
			var out bytes.Buffer
			err := runArgs([]string{flagArg, "--server-option=innodb_snapshot_isolation=OFF"}, &out)
			if err == nil {
				t.Fatalf("expected error combining %s with --server-option", flagArg)
			}
			if !strings.Contains(err.Error(), "--server-option cannot be combined") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestServerOptionFlagValidationAndForwarding(t *testing.T) {
	t.Run("rejects_malformed_duplicate_and_invalid", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
			sub  string
		}{
			{"missing_equals", []string{"--server-option=innodb_snapshot_isolation"}, "expected key=value"},
			{"duplicate_normalized", []string{"--server-option=innodb_snapshot_isolation=ON", "--server-option=innodb-snapshot-isolation=OFF"}, "duplicate"},
			{"unsupported_key", []string{"--server-option=max_connections=32"}, "unsupported"},
			{"bad_value", []string{"--server-option=innodb_snapshot_isolation=0"}, "ON or OFF"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var out bytes.Buffer
				err := runArgs(tc.args, &out)
				if err == nil || !strings.Contains(err.Error(), tc.sub) {
					t.Fatalf("runArgs(%v) err=%v, want substring %q", tc.args, err, tc.sub)
				}
			})
		}
	})

	t.Run("forwards_normalized_options_to_standalone_host", func(t *testing.T) {
		orig := startStandaloneHost
		defer func() { startStandaloneHost = orig }()

		var got map[string]string
		sentinel := errors.New("stop after capture")
		startStandaloneHost = func(_ context.Context, _ *snapshot.Owned, _ time.Duration, _ io.Writer, opts host.StartOptions) (host.Service, error) {
			got = opts.ServerOptions
			return nil, sentinel
		}

		var out bytes.Buffer
		err := runArgs([]string{"--server-option=InnoDB-Snapshot-Isolation=off"}, &out)
		if !errors.Is(err, sentinel) {
			t.Fatalf("err=%v, want sentinel", err)
		}
		if len(got) != 1 || got["innodb_snapshot_isolation"] != "OFF" {
			t.Fatalf("forwarded ServerOptions=%v, want {innodb_snapshot_isolation: OFF}", got)
		}
	})
}

func TestStandaloneSnapshotSQLModeFailureDoesNotBlockOnBackingClose(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	if err := os.Mkdir(dataDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "seed"), []byte("seed"), 0600); err != nil {
		t.Fatal(err)
	}
	entries, err := snapshot.Inventory(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	manifest := snapshot.Manifest{
		Format:  "mariamem-cold-snapshot",
		Version: 1,
		WASM:    runtimekind.GuestSHA256,
		Storage: "memory",
		Entries: entries,
	}
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "manifest.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}

	orig := startStandaloneHost
	defer func() { startStandaloneHost = orig }()

	guestDone := make(chan struct{})
	releaseGuest := sync.OnceFunc(func() { close(guestDone) })
	defer releaseGuest()
	var retainedOwner *disposal.Owner

	startStandaloneHost = func(_ context.Context, backing *snapshot.Owned, _ time.Duration, _ io.Writer, opts host.StartOptions) (host.Service, error) {
		if backing == nil || opts.SQLMode == nil || *opts.SQLMode != "NOT_A_REAL_SQL_MODE" {
			return nil, errors.New("unexpected standalone startup arguments")
		}
		_, release, err := backing.Acquire(runtimekind.GuestSHA256)
		if err != nil {
			return nil, err
		}
		owner := disposal.New(func(ctx context.Context) error {
			return disposal.Wait(ctx, guestDone)
		})
		retainedOwner = owner
		cause := diagnostic.Wrap("invalid_options", "sql_mode", errors.New("errno 1231"))
		return nil, disposal.After(disposal.Retain(cause, disposal.ErrPending, owner), func() error {
			release()
			return nil
		})
	}

	var stdout bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- runArgs([]string{"--snapshot=" + root, "--sql-mode=NOT_A_REAL_SQL_MODE", "--startup-timeout=2s"}, &stdout)
	}()

	select {
	case err = <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("CLI blocked on backing.Close() while guest disposal was still pending")
	}
	if err == nil {
		t.Fatal("expected startup error")
	}
	var ev struct {
		Event string            `json:"event"`
		Error map[string]string `json:"error"`
	}
	if decErr := json.Unmarshal(stdout.Bytes(), &ev); decErr != nil {
		t.Fatalf("expected JSON error event on stdout, got %q (%v)", stdout.String(), decErr)
	}
	if ev.Event != "error" || ev.Error["code"] != "invalid_options" || ev.Error["stage"] != "sql_mode" {
		t.Fatalf("unexpected JSON error event: %+v", ev)
	}

	releaseGuest()
	if retainedOwner != nil {
		select {
		case <-retainedOwner.Done():
		case <-time.After(2 * time.Second):
			t.Fatal("retained disposal owner did not complete after guest release")
		}
	}
}
