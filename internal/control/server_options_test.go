package control

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/masahitojp/mariamem/internal/diagnostic"
)

func TestReadyAdvertisesServerOptionsCapability(t *testing.T) {
	in, writer := io.Pipe()
	reader, out := io.Pipe()
	done := make(chan error, 1)
	go func() { done <- runWith(context.Background(), in, out, newManager(), nil); out.Close() }()
	var hello map[string]any
	if err := json.NewDecoder(reader).Decode(&hello); err != nil {
		t.Fatal(err)
	}
	rawCaps, ok := hello["capabilities"].([]any)
	if !ok {
		t.Fatalf("missing capabilities: %v", hello)
	}
	caps := make([]string, 0, len(rawCaps))
	for _, c := range rawCaps {
		caps = append(caps, c.(string))
	}
	if !slices.Contains(caps, "server-options-v1") {
		t.Fatalf("capabilities=%v, want server-options-v1", caps)
	}
	_ = writer.Close()
	_ = reader.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestStartRejectsInvalidServerOptionsBeforeCreatingLog(t *testing.T) {
	m := newManager()
	logPath := filepath.Join(t.TempDir(), "should-not-exist.log")
	res, err := m.call(context.Background(), Request{
		Op:            "start",
		LogPath:       logPath,
		ServerOptions: map[string]string{"unsupported_var": "OFF"},
	})
	var detail *diagnostic.Error
	if !errors.As(err, &detail) || detail.Code != "invalid_options" || detail.Stage != "startup_options" {
		t.Fatalf("err=%v, want invalid_options/startup_options", err)
	}
	if closed, _ := res["closed"].(bool); closed {
		t.Fatalf("expected closed=false, got %v", res)
	}
	if _, statErr := os.Stat(logPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("log file should not be created on invalid server_options, statErr=%v", statErr)
	}
}

func TestTransferStartRejectsInvalidServerOptions(t *testing.T) {
	m := newManager()
	res, err := m.call(context.Background(), Request{
		Op:            "start",
		TransferPath:  filepath.Join(t.TempDir(), "nonexistent"),
		LogPath:       filepath.Join(t.TempDir(), "transfer.log"),
		ServerOptions: map[string]string{"innodb_snapshot_isolation": "INVALID"},
	})
	var detail *diagnostic.Error
	if !errors.As(err, &detail) || detail.Code != "invalid_options" || detail.Stage != "startup_options" {
		t.Fatalf("err=%v, want invalid_options/startup_options", err)
	}
	if closed, _ := res["closed"].(bool); closed {
		t.Fatalf("expected closed=false, got %v", res)
	}
}

func TestForkRejectsServerOptionsOverride(t *testing.T) {
	m := newManager()
	for name, opts := range map[string]map[string]string{
		"nonempty": {"innodb_snapshot_isolation": "OFF"},
		"empty":    {},
	} {
		t.Run(name, func(t *testing.T) {
			res, err := m.call(context.Background(), Request{
				Op:            "fork",
				Handle:        1,
				ServerOptions: opts,
			})
			var detail *diagnostic.Error
			if !errors.As(err, &detail) || detail.Code != "invalid_options" || detail.Stage != "fork_options" {
				t.Fatalf("err=%v, want invalid_options/fork_options", err)
			}
			if closed, _ := res["closed"].(bool); closed {
				t.Fatalf("expected closed=false, got %v", res)
			}
		})
	}
}
