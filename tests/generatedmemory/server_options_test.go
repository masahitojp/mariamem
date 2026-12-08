//go:build integration

package godefault

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	mysql "github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mariamem"
)

func connectSQL(t *testing.T, d *mariamem.Database) *sql.DB {
	t.Helper()
	cfg, err := mysql.ParseDSN(d.DSN())
	if err != nil {
		t.Fatal(err)
	}
	cfg.DialFunc = d.DialContext
	c, err := mysql.NewConnector(cfg)
	if err != nil {
		t.Fatal(err)
	}
	q := sql.OpenDB(c)
	q.SetMaxOpenConns(4)
	return q
}

func connectDSN(t *testing.T, dsn string) *sql.DB {
	t.Helper()
	q, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	q.SetMaxOpenConns(4)
	return q
}

func checkSnapshotIsolationBehavior(t *testing.T, ctx context.Context, label string, q *sql.DB, wantVal int) {
	t.Helper()
	var g, s int
	if err := q.QueryRowContext(ctx, "SELECT @@GLOBAL.innodb_snapshot_isolation, @@SESSION.innodb_snapshot_isolation").Scan(&g, &s); err != nil {
		t.Fatalf("%s query vars: %v", label, err)
	}
	if g != wantVal || s != wantVal {
		t.Fatalf("%s: global=%d session=%d, want %d", label, g, s, wantVal)
	}
	if _, err := q.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS si_test (id INT PRIMARY KEY, v INT) ENGINE=InnoDB"); err != nil {
		t.Fatalf("%s create table: %v", label, err)
	}
	if _, err := q.ExecContext(ctx, "REPLACE INTO si_test VALUES (1, 10)"); err != nil {
		t.Fatalf("%s seed row: %v", label, err)
	}
	c1, err := q.Conn(ctx)
	if err != nil {
		t.Fatalf("%s conn1: %v", label, err)
	}
	defer c1.Close()
	c2, err := q.Conn(ctx)
	if err != nil {
		t.Fatalf("%s conn2: %v", label, err)
	}
	defer c2.Close()

	tx1, err := c1.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		t.Fatalf("%s tx1 begin: %v", label, err)
	}
	defer tx1.Rollback()
	var v1 int
	if err := tx1.QueryRowContext(ctx, "SELECT v FROM si_test WHERE id = 1").Scan(&v1); err != nil {
		t.Fatalf("%s tx1 select: %v", label, err)
	}

	tx2, err := c2.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		t.Fatalf("%s tx2 begin: %v", label, err)
	}
	if _, err := tx2.ExecContext(ctx, "UPDATE si_test SET v = 20 WHERE id = 1"); err != nil {
		t.Fatalf("%s tx2 update: %v", label, err)
	}
	if err := tx2.Commit(); err != nil {
		t.Fatalf("%s tx2 commit: %v", label, err)
	}

	_, updErr := tx1.ExecContext(ctx, "UPDATE si_test SET v = 30 WHERE id = 1")
	if wantVal == 1 {
		var me *mysql.MySQLError
		if !errors.As(updErr, &me) || me.Number != 1020 {
			t.Fatalf("%s expected MySQL error 1020 under ON, got %v", label, updErr)
		}
		return
	}
	if updErr != nil {
		t.Fatalf("%s expected concurrent UPDATE to succeed under OFF, got %v", label, updErr)
	}
	if err := tx1.Commit(); err != nil {
		t.Fatalf("%s tx1 commit: %v", label, err)
	}
	var finalV int
	if err := q.QueryRowContext(ctx, "SELECT v FROM si_test WHERE id = 1").Scan(&finalV); err != nil {
		t.Fatalf("%s final select: %v", label, err)
	}
	if finalV != 30 {
		t.Fatalf("%s final v=%d, want 30", label, finalV)
	}
}

func TestServerOptionsRejectInvalidBeforeStartup(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for name, opts := range map[string]map[string]string{
		"unsupported": {"max_connections": "32"},
		"bad_value":   {"innodb_snapshot_isolation": "0"},
		"duplicate":   {"innodb_snapshot_isolation": "ON", "innodb-snapshot-isolation": "OFF"},
	} {
		t.Run(name, func(t *testing.T) {
			db, err := mariamem.Start(ctx, mariamem.Options{ServerOptions: opts})
			if db != nil {
				_ = db.Close()
			}
			var he *mariamem.HostError
			if !errors.As(err, &he) || he.Code != "invalid_options" || he.Stage != "startup_options" || he.Closed {
				t.Fatalf("Start(%v) err=%v, want HostError(invalid_options/startup_options/closed=false)", opts, err)
			}
		})
	}
}

func TestServerOptionsInnoDBSnapshotIsolationDefaultAndExplicitOn(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for name, opts := range map[string]map[string]string{
		"default_nil": nil,
		"explicit_on": {"innodb-snapshot-isolation": "on"},
	} {
		t.Run(name, func(t *testing.T) {
			db, err := mariamem.Start(ctx, mariamem.Options{ServerOptions: opts})
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			q := connectSQL(t, db)
			defer q.Close()
			checkSnapshotIsolationBehavior(t, ctx, name, q, 1)
		})
	}
}

func TestServerOptionsInnoDBSnapshotIsolationOffAcrossLifecycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	callerMap := map[string]string{"innodb_snapshot_isolation": "off"}
	root, err := mariamem.Start(ctx, mariamem.Options{ServerOptions: callerMap})
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	// Mutating caller map after Start must not affect root or derived snapshots/forks.
	callerMap["innodb_snapshot_isolation"] = "ON"

	retire := func(d *mariamem.Database, q *sql.DB) {
		t.Helper()
		if err := q.Close(); err != nil {
			t.Fatal(err)
		}
		if err := d.WaitDisconnected(ctx); err != nil {
			t.Fatal(err)
		}
	}

	q := connectSQL(t, root)
	checkSnapshotIsolationBehavior(t, ctx, "fresh", q, 0)
	retire(root, q)

	// KeepDatabase snapshot -> fork
	keepSnap, err := root.Snapshot(ctx, mariamem.SnapshotOptions{KeepDatabase: true, MaxForks: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer keepSnap.Close()
	keepFork, err := keepSnap.Fork(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer keepFork.Close()
	q = connectSQL(t, keepFork)
	checkSnapshotIsolationBehavior(t, ctx, "keep_fork", q, 0)
	retire(keepFork, q)
	if err := keepFork.Close(); err != nil {
		t.Fatal(err)
	}

	// Consuming snapshot -> fork -> nested snapshot -> grandchild + Live & Reset
	snap, err := root.Snapshot(ctx, mariamem.SnapshotOptions{MaxForks: 3})
	if err != nil {
		t.Fatal(err)
	}
	defer snap.Close()

	child, err := snap.Fork(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer child.Close()
	q = connectSQL(t, child)
	checkSnapshotIsolationBehavior(t, ctx, "fork", q, 0)
	retire(child, q)

	nested, err := child.Snapshot(ctx, mariamem.SnapshotOptions{MaxForks: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer nested.Close()
	grand, err := nested.Fork(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer grand.Close()
	q = connectSQL(t, grand)
	checkSnapshotIsolationBehavior(t, ctx, "nested_fork", q, 0)
	retire(grand, q)
	if err := grand.Close(); err != nil {
		t.Fatal(err)
	}

	live, err := snap.Live(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	lq := connectDSN(t, live.DSN())
	checkSnapshotIsolationBehavior(t, ctx, "live_gen1", lq, 0)
	if err := lq.Close(); err != nil {
		t.Fatal(err)
	}
	if err := live.Reset(ctx, mariamem.ResetOptions{}); err != nil {
		t.Fatal(err)
	}
	lq2 := connectDSN(t, live.DSN())
	defer lq2.Close()
	checkSnapshotIsolationBehavior(t, ctx, "live_gen2", lq2, 0)
}
