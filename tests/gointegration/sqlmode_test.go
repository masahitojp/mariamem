//go:build integration

package gointegration_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mariamem"
)

const mysql80DefaultSQLMode = "ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION"

func querySessionSQLMode(t *testing.T, ctx context.Context, db *sql.DB) string {
	t.Helper()
	var mode string
	if err := db.QueryRowContext(ctx, "SELECT @@SESSION.sql_mode").Scan(&mode); err != nil {
		t.Fatalf("SELECT @@SESSION.sql_mode: %v", err)
	}
	return mode
}

func TestStartupSQLModeStrictRelaxedLongAndCapacity(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	// 1. Default (nil) preserves MariaDB default.
	defDB, err := mariamem.Start(ctx, mariamem.Options{})
	if err != nil {
		t.Fatalf("Start default: %v", err)
	}
	defPool, err := sql.Open("mysql", defDB.DSN())
	if err != nil {
		t.Fatal(err)
	}
	defMode := querySessionSQLMode(t, ctx, defPool)
	_ = defPool.Close()
	_ = defDB.Close()
	if !strings.Contains(defMode, "STRICT_TRANS_TABLES") || strings.Contains(defMode, "ONLY_FULL_GROUP_BY") {
		t.Fatalf("unexpected default sql_mode: %q", defMode)
	}

	// 2. Strict MySQL 8.0 default across TCP, DialContext (net.Pipe), prepared, and all 16 slots.
	strictDB, err := mariamem.Start(ctx, mariamem.Options{SQLMode: mariamem.SQLMode(mysql80DefaultSQLMode)})
	if err != nil {
		t.Fatalf("Start strict: %v", err)
	}
	defer strictDB.Close()

	cfg, err := mysql.ParseDSN(strictDB.DSN())
	if err != nil {
		t.Fatal(err)
	}
	cfg.DialFunc = strictDB.DialContext
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		t.Fatal(err)
	}
	pipePool := sql.OpenDB(connector)
	defer pipePool.Close()
	if got := querySessionSQLMode(t, ctx, pipePool); got != mysql80DefaultSQLMode {
		t.Fatalf("pipe sql_mode = %q, want %q", got, mysql80DefaultSQLMode)
	}
	if _, err := pipePool.ExecContext(ctx, "CREATE TABLE t_sqlmode (id INT PRIMARY KEY AUTO_INCREMENT, d DATE NOT NULL, grp INT, val INT, txt VARCHAR(64))"); err != nil {
		t.Fatal(err)
	}
	if _, err := pipePool.ExecContext(ctx, "INSERT INTO t_sqlmode (d, grp, val, txt) VALUES ('0000-00-00', 1, 10, 'z')"); err == nil {
		t.Fatal("expected zero date error under MySQL 8.0 sql_mode")
	}
	if _, err := pipePool.ExecContext(ctx, "INSERT INTO t_sqlmode (d, grp, val, txt) VALUES ('2026-01-02', 1, 10, ?), ('2026-01-03', 1, 20, ?)", `a'b\c`, `ok`); err != nil {
		t.Fatalf("valid insert with escaped text failed: %v", err)
	}
	var gotTxt string
	if err := pipePool.QueryRowContext(ctx, "SELECT txt FROM t_sqlmode WHERE id=1").Scan(&gotTxt); err != nil || gotTxt != `a'b\c` {
		t.Fatalf("escaped text roundtrip = (%q, %v)", gotTxt, err)
	}
	var dummy int
	if err := pipePool.QueryRowContext(ctx, "SELECT val FROM t_sqlmode GROUP BY grp").Scan(&dummy); err == nil {
		t.Fatal("expected ONLY_FULL_GROUP_BY error")
	}
	if _, err := pipePool.ExecContext(ctx, "INSERT INTO t_sqlmode (d, grp, val, txt) VALUES ('2026-01-04', 2, 1/0, 'z')"); err == nil {
		t.Fatal("expected division by zero error")
	}
	_ = pipePool.Close()

	// Server-side prepared statements (interpolateParams=false).
	prepDSN := strings.Replace(strictDB.DSN(), "interpolateParams=true", "interpolateParams=false", 1)
	prepPool, err := sql.Open("mysql", prepDSN)
	if err != nil {
		t.Fatal(err)
	}
	var prepMode string
	if err := prepPool.QueryRowContext(ctx, "SELECT @@SESSION.sql_mode WHERE 1=?", 1).Scan(&prepMode); err != nil || prepMode != mysql80DefaultSQLMode {
		t.Fatalf("prepared sql_mode = (%q, %v)", prepMode, err)
	}
	_ = prepPool.Close()
	if err := strictDB.WaitDisconnected(ctx); err != nil {
		t.Fatal(err)
	}

	// Verify all 16 session slots are available (internal init session fully retired).
	capPool, err := sql.Open("mysql", strictDB.DSN())
	if err != nil {
		t.Fatal(err)
	}
	capPool.SetMaxOpenConns(16)
	capPool.SetMaxIdleConns(16)
	conns := make([]*sql.Conn, 0, 16)
	for i := range 16 {
		c, err := capPool.Conn(ctx)
		if err != nil {
			t.Fatalf("failed opening slot %d/16: %v", i+1, err)
		}
		conns = append(conns, c)
	}
	for _, c := range conns {
		_ = c.Close()
	}
	_ = capPool.Close()

	// 3. Relaxed empty sql_mode ("").
	relaxedDB, err := mariamem.Start(ctx, mariamem.Options{SQLMode: mariamem.SQLMode("")})
	if err != nil {
		t.Fatalf("Start relaxed: %v", err)
	}
	defer relaxedDB.Close()
	relaxedPool, err := sql.Open("mysql", relaxedDB.DSN())
	if err != nil {
		t.Fatal(err)
	}
	defer relaxedPool.Close()
	if got := querySessionSQLMode(t, ctx, relaxedPool); got != "" {
		t.Fatalf("relaxed sql_mode = %q, want empty", got)
	}
	if _, err := relaxedPool.ExecContext(ctx, "CREATE TABLE t_relaxed (d DATE NOT NULL, grp INT, val INT)"); err != nil {
		t.Fatal(err)
	}
	if _, err := relaxedPool.ExecContext(ctx, "INSERT INTO t_relaxed VALUES ('0000-00-00', 1, 1/0)"); err != nil {
		t.Fatalf("relaxed insert should succeed: %v", err)
	}
	var grpVal sql.NullInt64
	if err := relaxedPool.QueryRowContext(ctx, "SELECT val FROM t_relaxed GROUP BY grp LIMIT 1").Scan(&grpVal); err != nil {
		t.Fatalf("relaxed GROUP BY should succeed: %v", err)
	}

	// 4. Long valid sql_mode (> 250 bytes) exercises 2-byte lenenc-str (0xfc) decoding.
	longFlags := strings.Join([]string{
		"ONLY_FULL_GROUP_BY",
		"STRICT_TRANS_TABLES",
		"STRICT_ALL_TABLES",
		"NO_ZERO_IN_DATE",
		"NO_ZERO_DATE",
		"ERROR_FOR_DIVISION_BY_ZERO",
		"TRADITIONAL",
		"NO_AUTO_CREATE_USER",
		"NO_ENGINE_SUBSTITUTION",
		"NO_AUTO_VALUE_ON_ZERO",
		"PAD_CHAR_TO_FULL_LENGTH",
		"TIME_ROUND_FRACTIONAL",
		"HIGH_NOT_PRECEDENCE",
		"NO_UNSIGNED_SUBTRACTION",
		"REAL_AS_FLOAT",
		"IGNORE_SPACE",
	}, ",")
	if len(longFlags) <= 250 {
		t.Fatalf("test setup expected > 250 bytes, got %d", len(longFlags))
	}
	longDB, err := mariamem.Start(ctx, mariamem.Options{SQLMode: mariamem.SQLMode(longFlags)})
	if err != nil {
		t.Fatalf("Start long sql_mode (%d bytes): %v", len(longFlags), err)
	}
	defer longDB.Close()
	longPool, err := sql.Open("mysql", longDB.DSN())
	if err != nil {
		t.Fatal(err)
	}
	defer longPool.Close()
	gotLong := querySessionSQLMode(t, ctx, longPool)
	if len(gotLong) <= 250 || !strings.Contains(gotLong, "ONLY_FULL_GROUP_BY") || !strings.Contains(gotLong, "TIME_ROUND_FRACTIONAL") {
		t.Fatalf("unexpected long effective sql_mode (%d bytes): %q", len(gotLong), gotLong)
	}
}

func TestStartupSQLModeSnapshotKeepMultiGenForkAndLiveInheritance(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	src, err := mariamem.Start(ctx, mariamem.Options{SQLMode: mariamem.SQLMode(mysql80DefaultSQLMode)})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer src.Close()

	// KeepDatabase snapshot -> Fork -> Live (+ Reset).
	keepSnap, err := src.Snapshot(ctx, mariamem.SnapshotOptions{KeepDatabase: true, MaxForks: 2})
	if err != nil {
		t.Fatalf("SnapshotKeep: %v", err)
	}
	defer keepSnap.Close()

	keepChild, err := keepSnap.Fork(ctx)
	if err != nil {
		t.Fatalf("keepSnap.Fork: %v", err)
	}
	kcPool, _ := sql.Open("mysql", keepChild.DSN())
	if got := querySessionSQLMode(t, ctx, kcPool); got != mysql80DefaultSQLMode {
		t.Fatalf("keep fork sql_mode = %q, want %q", got, mysql80DefaultSQLMode)
	}
	_ = kcPool.Close()
	_ = keepChild.Close()

	live, err := keepSnap.Live(ctx)
	if err != nil {
		t.Fatalf("keepSnap.Live: %v", err)
	}
	defer live.Close()
	livePool, _ := sql.Open("mysql", live.DSN())
	if got := querySessionSQLMode(t, ctx, livePool); got != mysql80DefaultSQLMode {
		t.Fatalf("live initial sql_mode = %q, want %q", got, mysql80DefaultSQLMode)
	}
	_ = livePool.Close()
	if err := live.Reset(ctx, mariamem.ResetOptions{}); err != nil {
		t.Fatalf("live.Reset: %v", err)
	}
	livePool2, _ := sql.Open("mysql", live.DSN())
	if got := querySessionSQLMode(t, ctx, livePool2); got != mysql80DefaultSQLMode {
		t.Fatalf("live after reset sql_mode = %q, want %q", got, mysql80DefaultSQLMode)
	}
	_ = livePool2.Close()
	_ = live.Close()

	// Consuming Snapshot -> Fork -> second-generation Snapshot -> Fork.
	snap1, err := src.Snapshot(ctx, mariamem.SnapshotOptions{MaxForks: 2})
	if err != nil {
		t.Fatalf("Snapshot consuming: %v", err)
	}
	defer snap1.Close()
	child1, err := snap1.Fork(ctx)
	if err != nil {
		t.Fatalf("snap1.Fork: %v", err)
	}
	snap2, err := child1.Snapshot(ctx, mariamem.SnapshotOptions{MaxForks: 2})
	if err != nil {
		t.Fatalf("child1.Snapshot: %v", err)
	}
	defer snap2.Close()
	grandchild, err := snap2.Fork(ctx)
	if err != nil {
		t.Fatalf("snap2.Fork: %v", err)
	}
	defer grandchild.Close()
	gcPool, _ := sql.Open("mysql", grandchild.DSN())
	defer gcPool.Close()
	if got := querySessionSQLMode(t, ctx, gcPool); got != mysql80DefaultSQLMode {
		t.Fatalf("grandchild sql_mode = %q, want %q", got, mysql80DefaultSQLMode)
	}
}

func TestStartupSQLModeRejectsUnknownAndForbiddenModes(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	rejected := []string{
		"NOT_A_REAL_SQL_MODE",
		"TIME_TRUNCATE_FRACTIONAL",
		"ANSI_QUOTES",
		"NO_BACKSLASH_ESCAPES",
		"ORACLE",
		"EMPTY_STRING_IS_NULL",
		"ANSI",
		"POSTGRESQL",
	}
	for _, mode := range rejected {
		t.Run(mode, func(t *testing.T) {
			db, err := mariamem.Start(ctx, mariamem.Options{SQLMode: mariamem.SQLMode(mode)})
			if db != nil {
				_ = db.Close()
				t.Fatalf("expected error for sql_mode=%q", mode)
			}
			var detail *mariamem.HostError
			if !errors.As(err, &detail) || detail.Code != "invalid_options" || detail.Stage != "sql_mode" || detail.Closed {
				t.Fatalf("mode %q: expected invalid_options/sql_mode closed=false, got %v", mode, err)
			}
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("mode %q: unexpected context error in %v", mode, err)
			}
		})
	}
}
