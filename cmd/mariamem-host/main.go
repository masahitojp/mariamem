package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/masahitojp/mariamem/internal/generatedgo/binding"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/masahitojp/mariamem/internal/control"
	"github.com/masahitojp/mariamem/internal/diagnostic"
	"github.com/masahitojp/mariamem/internal/disposal"
	"github.com/masahitojp/mariamem/internal/generatedgo"
	"github.com/masahitojp/mariamem/internal/host"
	"github.com/masahitojp/mariamem/internal/serveropt"
	"github.com/masahitojp/mariamem/internal/snapshot"
)

type serverOptionFlag map[string]string

func (f *serverOptionFlag) String() string { return "" }
func (f *serverOptionFlag) Set(raw string) error {
	k, v, ok := strings.Cut(raw, "=")
	if !ok {
		return fmt.Errorf("expected key=value, got %q", raw)
	}
	normKey, err := serveropt.NormalizeKey(k)
	if err != nil {
		return err
	}
	if *f == nil {
		*f = map[string]string{}
	}
	if _, exists := (*f)[normKey]; exists {
		return fmt.Errorf("duplicate server option %q", normKey)
	}
	(*f)[normKey] = v
	return nil
}

type request struct {
	ID          json.RawMessage `json:"id"`
	Op          string          `json:"op"`
	Destination string          `json:"destination"`
	Rollback    bool            `json:"rollback"`
	Timeout     string          `json:"timeout"`
}
type incoming struct {
	req      request
	err      error
	terminal bool
}

var startStandaloneHost = binding.StartGeneratedWithOptions

func run() error {
	return runArgs(os.Args[1:], os.Stdout)
}

func runArgs(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("mariamem-host", flag.ContinueOnError)
	shared := fs.Bool("shared", false, "automatically managed multi-DB host")
	restore := fs.String("snapshot", "", "cold snapshot to import")
	preparedFD := fs.Int("prepared-fd", -1, "internal owned descriptor handoff")
	snapshotInfo := fs.Bool("snapshot-info", false, "compiled snapshot compatibility identity")
	queryTimeout := fs.Duration("query-timeout", 30*time.Second, "query/session timeout")
	startupTimeout := fs.Duration("startup-timeout", 120*time.Second, "startup timeout")
	shutdownTimeout := fs.Duration("shutdown-timeout", 30*time.Second, "shutdown timeout")
	sqlModeFlag := fs.String("sql-mode", "", "initial GLOBAL sql_mode")
	var rawServerOptions serverOptionFlag
	fs.Var(&rawServerOptions, "server-option", "allowlisted per-instance MariaDB server option as key=value (repeatable)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	sqlModeSet := false
	serverOptionSet := false
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "sql-mode":
			sqlModeSet = true
		case "server-option":
			serverOptionSet = true
		}
	})
	if *shared {
		if sqlModeSet {
			return errors.New("--sql-mode cannot be combined with --shared")
		}
		if serverOptionSet {
			return errors.New("--server-option cannot be combined with --shared")
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return control.Run(ctx, os.Stdin, stdout)
	}
	if *snapshotInfo {
		if sqlModeSet {
			return errors.New("--sql-mode cannot be combined with --snapshot-info")
		}
		if serverOptionSet {
			return errors.New("--server-option cannot be combined with --snapshot-info")
		}
		return json.NewEncoder(stdout).Encode(map[string]any{"wasm_sha256": binding.GuestSHA256, "snapshot_version": 1})
	}
	if *queryTimeout <= 0 || *startupTimeout <= 0 || *shutdownTimeout <= 0 {
		return errors.New("timeouts must be positive")
	}
	srvOpts, err := serveropt.Normalize(rawServerOptions)
	if err != nil {
		return diagnostic.Wrap("invalid_options", "startup_options", err)
	}
	signals, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	owner, cancelOwner := context.WithCancel(signals)
	defer cancelOwner()
	ctx, cancel := context.WithTimeout(owner, *startupTimeout)
	defer cancel()
	var backing *snapshot.Owned
	if *preparedFD >= 0 {
		if *restore != "" || *preparedFD < 3 {
			return errors.New("invalid owned handoff")
		}
		f := os.NewFile(uintptr(*preparedFD), "owned-handoff")
		if f == nil {
			return errors.New("invalid owned handoff descriptor")
		}
		var handoff snapshot.Handoff
		err = json.NewDecoder(io.LimitReader(f, 1<<20)).Decode(&handoff)
		err = errors.Join(err, f.Close())
		if err == nil {
			backing, err = snapshot.ReceiveInherited(handoff, binding.GuestSHA256)
		}
	} else if *restore != "" {
		backing, err = snapshot.Import(*restore, binding.GuestSHA256)
	}
	if err != nil {
		return err
	}
	var sqlMode *string
	if sqlModeSet {
		v := *sqlModeFlag
		sqlMode = &v
	}
	s, err := startStandaloneHost(ctx, backing, *queryTimeout, os.Stderr, host.StartOptions{SQLMode: sqlMode, ServerOptions: srvOpts})
	if err != nil {
		err = disposal.After(err, backing.Close)
	} else {
		err = backing.Close()
	}
	cancel()
	if err != nil {
		if s != nil {
			cleanup, stop := context.WithTimeout(context.Background(), *shutdownTimeout)
			err = errors.Join(err, s.Close(cleanup))
			stop()
		}
		code, stage := "host_start", "host_setup"
		var detail *diagnostic.Error
		if errors.As(err, &detail) {
			code, stage = detail.Code, detail.Stage
		}
		_ = json.NewEncoder(stdout).Encode(map[string]any{"event": "error", "error": map[string]string{"code": code, "stage": stage, "message": err.Error()}})
		return err
	}
	closed := false
	shutdown := func() error {
		if closed {
			return nil
		}
		closed = true
		ctx, cancel := context.WithTimeout(context.Background(), *shutdownTimeout)
		defer cancel()
		return s.Close(ctx)
	}
	defer shutdown()
	enc := json.NewEncoder(os.Stdout)
	token := make([]byte, 16)
	if _, err = rand.Read(token); err != nil {
		return err
	}
	caps := []string{"status", "close", "text-query", "reconnect"}
	if s.SnapshotCapable() {
		caps = append(caps, "snapshot", "fork")
	}
	if err = enc.Encode(map[string]any{"event": "ready", "protocol": 1, "id": hex.EncodeToString(token), "pid": os.Getpid(), "runtime_pid": s.RuntimePID(), "host": "127.0.0.1", "port": s.Port(), "user": "root", "password": "", "database": "test", "capabilities": caps, "max_connections": s.Capacity()}); err != nil {
		return err
	}
	messages := make(chan incoming, 1)
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Buffer(make([]byte, 4096), 65536)
		for scanner.Scan() {
			var req request
			err := json.Unmarshal(scanner.Bytes(), &req)
			messages <- incoming{req: req, err: err}
		}
		err := scanner.Err()
		if err == nil {
			err = io.EOF
		}
		messages <- incoming{err: err, terminal: true}
		cancelOwner()
	}()
	for {
		select {
		case <-owner.Done():
			return shutdown()
		case <-s.Done():
			_ = shutdown()
			return fmt.Errorf("database runtime exited: %w", s.Failure())
		case msg := <-messages:
			if msg.terminal {
				err := shutdown()
				if !errors.Is(msg.err, io.EOF) {
					return errors.Join(msg.err, err)
				}
				return err
			}
			id := msg.req.ID
			if len(id) == 0 {
				id = json.RawMessage("null")
			}
			reply := map[string]any{"id": id, "ok": false}
			if msg.err != nil {
				reply["error"] = map[string]string{"code": "protocol", "message": msg.err.Error()}
			} else {
				switch msg.req.Op {
				case "status":
					if failure := s.Failure(); failure != nil {
						reply["closed"] = true
						reply["error"] = map[string]string{"code": "unusable", "message": "database instance terminated: " + failure.Error()}
					} else {
						reply["ok"] = true
						reply["state"] = "ready"
						reply["active_connections"] = s.Active()
						reply["busy"] = s.Busy()
					}
				case "snapshot":
					timeout := 120 * time.Second
					if msg.req.Timeout != "" {
						var e error
						timeout, e = time.ParseDuration(msg.req.Timeout)
						if e != nil || timeout <= 0 {
							reply["error"] = map[string]string{"code": "protocol", "message": "invalid snapshot timeout"}
							break
						}
					}
					ctx, cancel := context.WithTimeout(owner, timeout)
					accepted, e := s.Snapshot(ctx, msg.req.Destination, msg.req.Rollback)
					cancel()
					closed = accepted
					reply["ok"] = e == nil
					reply["closed"] = accepted
					if e != nil {
						code := "snapshot_failed"
						var rejected *host.Rejected
						if errors.As(e, &rejected) {
							code = rejected.Code
						}
						reply["error"] = map[string]string{"code": code, "message": e.Error()}
					} else {
						reply["path"] = msg.req.Destination
					}
					if accepted {
						if err := enc.Encode(reply); err != nil {
							return err
						}
						return e
					}
				case "close":
					err := shutdown()
					reply["ok"] = err == nil
					if err != nil {
						reply["error"] = map[string]string{"code": "shutdown_failed", "message": err.Error()}
					}
					if e := enc.Encode(reply); e != nil {
						return e
					}
					return err
				default:
					reply["error"] = map[string]string{"code": "unsupported", "message": "operation is not implemented"}
				}
			}
			if err := enc.Encode(reply); err != nil {
				return err
			}
		}
	}
}
func main() {
	if len(os.Args) > 2 && os.Args[1] == "run" && os.Args[2] == binding.GuestSHA256 {
		generatedgo.Run(os.Args)
		return
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "mariamem:", err)
		os.Exit(1)
	}
}
