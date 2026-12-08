// Package mariamem starts disposable, isolated instances of real MariaDB for tests.
// The Go host and generated-Go MariaDB run in the caller's process.
// Clients use the ordinary MySQL wire protocol through a local
// endpoint, including database/sql with go-sql-driver/mysql.
//
// Zero options require no native bundle, runtime download or pre-populated cache.
// Legacy runtime/bundle overrides are no longer supported.
// Supported platforms are macOS 15+ arm64 and Ubuntu 24.04 x86_64.
//
// A Database owns its runtime and should be closed after use. Multiple SQL
// clients can connect up to the guest-advertised session capacity.
// Close the SQL pool and call Database.WaitDisconnected before taking a snapshot.
// Database.Snapshot creates a cold snapshot and closes its source database on
// success. Snapshot.Fork starts independent databases from the saved state.
// Snapshots are process-local baselines; persistence and loading are not supported.
//
// A host query timeout or client cancellation during a query invalidates that
// database instance. Database.Err reports the reason and ErrUnusable; close it
// and start or fork another instance. Direct-linked execution does not guarantee
// forced reclamation of a non-cooperative guest. DSN enables client parameter interpolation
// for the text protocol, not server-side prepared statements.
package mariamem

import (
	"context"
	"errors"
	"fmt"
	"github.com/masahitojp/mariamem/internal/generatedgo/binding"
	"net"
	"os"
	"sync"
	"time"

	"github.com/masahitojp/mariamem/internal/artifacts"
	"github.com/masahitojp/mariamem/internal/diagnostic"
	"github.com/masahitojp/mariamem/internal/disposal"
	"github.com/masahitojp/mariamem/internal/forklimit"
	"github.com/masahitojp/mariamem/internal/host"
	"github.com/masahitojp/mariamem/internal/nativewire"
	"github.com/masahitojp/mariamem/internal/serveropt"
	stored "github.com/masahitojp/mariamem/internal/snapshot"
	"github.com/masahitojp/mariamem/internal/timing"
)

// Options configures a database instance. Zero timeouts use documented defaults.
type Options struct {
	NativeDir       string            // Deprecated: legacy-only; a nonempty value is rejected.
	StartupTimeout  time.Duration     // Zero defaults to 120 seconds.
	ShutdownTimeout time.Duration     // Zero defaults to 30 seconds.
	QueryTimeout    time.Duration     // Zero defaults to 30 seconds; expiry invalidates this instance.
	SQLMode         *string           // Nil preserves MariaDB's default; "" clears all modes.
	ServerOptions   map[string]string // Allowlisted per-instance MariaDB options (for example, "innodb_snapshot_isolation": "OFF").
}

// SQLMode returns a fresh string pointer for Options.SQLMode.
func SQLMode(mode string) *string { return &mode }

func (o Options) defaults() (Options, error) {
	for _, field := range []struct {
		p        *time.Duration
		fallback time.Duration
	}{{&o.StartupTimeout, 120 * time.Second}, {&o.ShutdownTimeout, 30 * time.Second}, {&o.QueryTimeout, 30 * time.Second}} {
		if *field.p < 0 {
			return o, fmt.Errorf("timeouts must not be negative")
		}
		if *field.p == 0 {
			*field.p = field.fallback
		}
	}
	if o.SQLMode != nil {
		v := *o.SQLMode
		o.SQLMode = &v
	}
	norm, err := serveropt.Normalize(o.ServerOptions)
	if err != nil {
		return o, &HostError{Code: "invalid_options", Stage: "startup_options", Closed: false, Err: err}
	}
	o.ServerOptions = norm
	return o, nil
}

type backend interface {
	DialContext(context.Context) (net.Conn, error)
	Close(context.Context) error
	SnapshotHeap(context.Context, bool) (*stored.Owned, bool, error)
	Active() int
	Capacity() int
	Failure() error
}

// Database owns one isolated guest instance.
// Do not copy a Database; construct it with Start.
type Database struct {
	mu          sync.Mutex
	server      backend
	opts        Options
	info        ConnectionInfo
	build       string
	closed      bool
	closeErr    error
	failure     error
	logs        logTail
	lease       *forklimit.Lease
	captureDebt error
	closing     *closeOperation
	snapDone    chan struct{}
}

// Start creates one database. Its context governs startup, not the lifetime of a
// successfully started database; call Close to dispose of it.
func Start(ctx context.Context, opts Options) (*Database, error) { return start(ctx, opts, nil) }
func start(ctx context.Context, opts Options, restore *stored.Owned) (*Database, error) {
	return startLeased(ctx, opts, restore, nil)
}

var startGeneratedHost = binding.StartGeneratedWithOptions

func isSQLModeInvalid(err error) bool {
	var detail *diagnostic.Error
	return errors.As(err, &detail) && detail.Code == "invalid_options" && detail.Stage == "sql_mode"
}

func startLeased(ctx context.Context, opts Options, restore *stored.Owned, lease *forklimit.Lease) (_ *Database, err error) {
	defer func() {
		if lease != nil && err != nil {
			// All allocating startup failures carry typed cleanup ownership.
			settleStartupLease(lease, err)
		}
	}()
	ctx, finishTiming := timing.Begin(ctx, "api_startup")
	defer finishTiming()
	opts, err = opts.defaults()
	if err != nil {
		return nil, err
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	timing.Mark(ctx, "options_ready")
	if opts.SQLMode != nil {
		if _, err = nativewire.ValidateSQLMode(*opts.SQLMode); err != nil {
			return nil, &HostError{Code: "invalid_options", Stage: "sql_mode", Closed: false, Err: err}
		}
	}
	if err = rejectLegacyRuntime(opts.NativeDir); err != nil {
		return nil, hostError(err, "artifacts", false)
	}
	if err = artifacts.ValidatePlatform(ctx); err != nil {
		return nil, hostError(err, "platform", false)
	}
	db := &Database{opts: opts, build: binding.GuestSHA256, lease: lease}
	startup, cancel := context.WithTimeout(ctx, opts.StartupTimeout)
	defer cancel()
	timing.Mark(ctx, "host_starting")
	s, err := startGeneratedHost(startup, restore, opts.QueryTimeout, &db.logs, host.StartOptions{SQLMode: opts.SQLMode, ServerOptions: opts.ServerOptions})
	if err != nil {
		closed := !(isSQLModeInvalid(err) && !cleanupPending(err))
		return nil, hostError(err, "start", closed)
	}
	timing.Mark(ctx, "host_returned")
	db.server = s
	db.info = ConnectionInfo{Host: "127.0.0.1", Port: s.Port(), User: "root", Database: "test"}
	go db.watch(s.Done())
	timing.Mark(ctx, "database_ready")
	return db, nil
}

// Obsolete overrides fail explicitly rather than silently selecting another runtime.
func rejectLegacyRuntime(dir string) error {
	if dir != "" || os.Getenv("MARIAMEM_NATIVE_DIR") != "" {
		return fmt.Errorf("legacy NativeDir/MARIAMEM_NATIVE_DIR is retired; remove the override and use generated-Go")
	}
	if kind := os.Getenv("MARIAMEM_RUNTIME"); kind != "" && kind != "generated-go" {
		return fmt.Errorf("unsupported runtime kind %q; generated-Go is the only supported runtime", kind)
	}
	return nil
}

func (db *Database) watch(done <-chan struct{}) {
	<-done
	db.mu.Lock()
	defer db.mu.Unlock()
	if !db.closed {
		_ = db.closeLocked()
	}
}

// Err reports why a running instance became unusable. It retains the underlying
// guest/host cause; a clean Close or successful Snapshot does not set Err.
func (db *Database) Err() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.invalidLocked()
}
func (db *Database) invalidLocked() error {
	if db.failure != nil {
		return db.failure
	}
	if db.closed {
		return nil
	}
	if db.server == nil {
		return nil
	}
	if cause := db.server.Failure(); cause != nil {
		return hostError(errors.Join(ErrUnusable, cause), "unusable", true)
	}
	return nil
}

// Closed reports whether the database has been disposed of or invalidated.
func (db *Database) Closed() bool {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.closed || db.server == nil || db.invalidLocked() != nil
}

// Close is idempotent; repeated calls return the stored cleanup result.
func (db *Database) Close() error { db.mu.Lock(); defer db.mu.Unlock(); return db.closeLocked() }

// closeLocked returns with the caller's lock held, but never waits with it held.
func (db *Database) closeLocked() error {
	op := db.beginCloseLocked()
	db.mu.Unlock()
	err := op.Wait(context.Background())
	db.mu.Lock()
	return err
}

// Publish both rejection of new work and the unique operation before unlocking.
func (db *Database) beginCloseLocked() *closeOperation {
	if db.closing != nil {
		return db.closing
	}
	op := newCloseOperation()
	op.confirm = func() bool { db.mu.Lock(); defer db.mu.Unlock(); return db.captureDebt == nil && db.disposalComplete() }
	db.closing = op
	if db.closed { // e.g. a consumed Snapshot already stored its close result
		op.notifyStopped(db.closeErr)
		op.err = db.closeErr

		close(op.done)
		return op
	}
	waitSnap := db.snapDone
	if waitSnap == nil {
		if failure := db.invalidLocked(); failure != nil {
			db.failure = failure
		}
		db.closed = true
	}
	server, timeout := db.server, db.opts.ShutdownTimeout
	go func() {
		if waitSnap != nil {
			<-waitSnap
			db.mu.Lock()
			if db.closed {
				// Leading Snapshot consumed the DB while Close was waiting.
				result := db.closeErr
				op.notifyStopped(result)
				op.err = result
				close(op.done)
				db.mu.Unlock()
				return
			}
			if failure := db.invalidLocked(); failure != nil {
				db.failure = failure
			}
			db.closed = true
			db.mu.Unlock()
		}
		var err error
		if server != nil {
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			if early, ok := server.(interface {
				CloseWithStopped(context.Context, func(error)) error
			}); ok {
				err = early.CloseWithStopped(ctx, op.notifyStopped)
			} else {
				err = server.Close(ctx)
			}
			cancel()
		}
		// Fallback, and failure before a backend could publish its stopped result.
		op.notifyStopped(err)
		db.mu.Lock()
		defer db.mu.Unlock()
		result := hostError(errors.Join(err, db.captureDebt), "close", true)
		db.closeErr = result
		db.settleFork(result, db.disposalComplete())
		op.err = result

		close(op.done)
	}()
	return op
}

// Only this wait is governed by ctx; the shared shutdown/cleanup continues.
func (db *Database) stopForCleanup(ctx context.Context) (*closeOperation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	db.mu.Lock()
	op := db.beginCloseLocked()
	db.mu.Unlock()
	if err := disposal.Wait(ctx, op.stopped); err != nil {
		return op, err
	}
	return op, op.stopErr
}

func (db *Database) disposalComplete() bool {
	if db.captureDebt != nil {
		return false
	}
	if d, ok := db.server.(interface{ DisposalComplete() bool }); ok {
		return d.DisposalComplete()
	}
	return false
}

func (db *Database) settleFork(err error, confirmed bool) {
	if db.lease == nil {
		return
	}
	if db.captureDebt != nil {
		db.lease.Settle(err)
		return
	}
	if cleanupPending(err) {
		db.lease.TrackCleanup(err)
	} else if err == nil || confirmed {
		db.lease.Settle(nil)
	} else {
		db.lease.Settle(err)
	}
}

func cleanupPending(err error) bool {
	for _, owner := range disposal.Owners(err) {
		if !owner.Complete() {
			return true
		}
	}
	return false
}

func settleStartupLease(lease *forklimit.Lease, err error) {
	if cleanupPending(err) {
		lease.TrackCleanup(err)
	} else {
		lease.Settle(nil)
	}
}

// WaitDisconnected waits for driver disconnect and host session cleanup.
// Close the database/sql pool first. No implicit deadline is added.
func (db *Database) WaitDisconnected(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		db.mu.Lock()
		if err := db.invalidLocked(); err != nil {
			db.mu.Unlock()
			return err
		}
		if db.closed || db.server == nil {
			db.mu.Unlock()
			return hostError(ErrClosed, "closed", true)
		}
		var active int
		var changed, failed, done <-chan struct{}
		if observer, ok := db.server.(interface {
			DisconnectState() (int, <-chan struct{}, <-chan struct{}, <-chan struct{})
		}); ok {
			active, changed, failed, done = observer.DisconnectState()
		} else {
			active = db.server.Active()
		}
		db.mu.Unlock()
		if active == 0 {
			return nil
		}
		// Never hold db.mu while waiting: Close must be able to wake us.
		if changed != nil {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-changed:
			case <-failed:
			case <-done:
			}
			continue
		}
		// Preserve the contract for internal backends without notifications.
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
}

// Logs returns at most the last 16 KiB of guest diagnostics, including after Close.
func (db *Database) Logs() string {
	db.logs.mu.Lock()
	defer db.logs.mu.Unlock()
	return string(db.logs.data)
}

type logTail struct {
	mu   sync.Mutex
	data []byte
}

func (l *logTail) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	const limit = 16 * 1024
	n := len(p)
	if n >= limit {
		l.data = append(l.data[:0], p[n-limit:]...)
	} else {
		if len(l.data)+n > limit {
			l.data = l.data[len(l.data)+n-limit:]
		}
		l.data = append(l.data, p...)
	}
	return n, nil
}
