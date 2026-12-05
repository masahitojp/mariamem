//go:build integration

package gointegration

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mariamem"
)

const (
	localInfileDisabled = 4166 // ER_LOAD_INFILE_CAPABILITY_DISABLED, MariaDB 12.3.4.
	localCSV            = "1,\"東京,中央\"\n2,Osaka\n"
	localLoadSQL        = `LOAD DATA LOCAL INFILE ? INTO TABLE local_items CHARACTER SET utf8mb4 FIELDS TERMINATED BY ',' OPTIONALLY ENCLOSED BY '"'`
)

type localRow struct {
	ID   int
	Name string
}

func localExec(t *testing.T, ctx context.Context, c *sql.Conn, query string, args ...any) {
	t.Helper()
	if _, err := c.ExecContext(ctx, query, args...); err != nil {
		t.Fatal(err)
	}
}

func localScalar(t *testing.T, ctx context.Context, c *sql.Conn, query string) int {
	t.Helper()
	var n int
	if err := c.QueryRowContext(ctx, query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func localRows(t *testing.T, ctx context.Context, c *sql.Conn, want ...localRow) {
	t.Helper()
	rows, err := c.QueryContext(ctx, "SELECT id, name FROM local_items ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []localRow
	for rows.Next() {
		var row localRow
		if err := rows.Scan(&row.ID, &row.Name); err != nil {
			t.Fatal(err)
		}
		got = append(got, row)
	}
	if err := rows.Err(); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("rows=%v want=%v err=%v", got, want, err)
	}
}

func localError(t *testing.T, err error, code uint16) {
	t.Helper()
	var mysqlErr *mysql.MySQLError
	if !errors.As(err, &mysqlErr) || mysqlErr.Number != code {
		t.Fatalf("error=%v, want MariaDB %d", err, code)
	}
}

func localDB(t *testing.T, ctx context.Context) (*mariamem.Database, *sql.Conn) {
	t.Helper()
	db, err := mariamem.Start(ctx, mariamem.Options{QueryTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close DB: %v", err)
		}
	})
	return db, localConnect(t, ctx, db)
}

func localConnect(t *testing.T, ctx context.Context, db *mariamem.Database) *sql.Conn {
	t.Helper()
	pool, err := sql.Open("mysql", db.DSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	conn, err := pool.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestLoadDataLocalTCP(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db, conn := localDB(t, ctx)
	localExec(t, ctx, conn, "CREATE TABLE local_items(id INT PRIMARY KEY, name VARCHAR(64)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4")
	allow, deny := filepath.Join(t.TempDir(), "allowed.csv"), filepath.Join(t.TempDir(), "not-registered.csv")
	if err := os.WriteFile(allow, []byte(localCSV), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(deny, []byte("9,not-allowed\n"), 0600); err != nil {
		t.Fatal(err)
	}
	mysql.RegisterLocalFile(allow)
	t.Cleanup(func() { mysql.DeregisterLocalFile(allow) })
	id := localScalar(t, ctx, conn, "SELECT CONNECTION_ID()")
	if got := localScalar(t, ctx, conn, "SELECT @@GLOBAL.local_infile"); got != 0 {
		t.Fatalf("default local_infile=%d, want OFF", got)
	}
	_, err := conn.ExecContext(ctx, localLoadSQL, allow)
	localError(t, err, localInfileDisabled)
	localRows(t, ctx, conn)
	localExec(t, ctx, conn, "SET GLOBAL local_infile=1")
	localExec(t, ctx, conn, localLoadSQL, allow)
	localRows(t, ctx, conn, localRow{1, "東京,中央"}, localRow{2, "Osaka"})
	localExec(t, ctx, conn, "TRUNCATE local_items")
	_, err = conn.ExecContext(ctx, localLoadSQL, deny)
	if err == nil || !strings.Contains(err.Error(), "is not registered") {
		t.Fatalf("unregistered CSV: %v", err)
	}
	localRows(t, ctx, conn)

	// The Go driver's file allowlist is not a handshake capability check.
	// This separate test client never advertises CLIENT_LOCAL_FILES.
	raw := rawOverflowSession(t, db.ConnectionInfo().Port)
	defer raw.Close()
	reply := localWireQuery(t, raw, strings.Replace(localLoadSQL, "?", "'unopened.csv'", 1))
	if len(reply) < 3 || reply[0] != 0xff || binary.LittleEndian.Uint16(reply[1:3]) != localInfileDisabled {
		t.Fatalf("wanted capability ERR without any file request, got %x", reply)
	}
	if reply := localWireQuery(t, raw, "DO 1"); len(reply) == 0 || reply[0] != 0x00 {
		t.Fatalf("connection not synchronized after capability ERR: %x", reply)
	}
	localRows(t, ctx, conn)

	localExec(t, ctx, conn, "SET SESSION sql_mode='STRICT_TRANS_TABLES,NO_ENGINE_SUBSTITUTION'")
	localExec(t, ctx, conn, "INSERT INTO local_items VALUES (1,'original')")
	localExec(t, ctx, conn, localLoadSQL, allow)
	var level, message string
	var code int
	if err := conn.QueryRowContext(ctx, "SHOW WARNINGS").Scan(&level, &code, &message); err != nil || code != 1062 || level != "Warning" {
		t.Fatalf("duplicate warning: level=%s code=%d message=%s err=%v", level, code, message, err)
	}
	localRows(t, ctx, conn, localRow{1, "original"}, localRow{2, "Osaka"})
	localExec(t, ctx, conn, "TRUNCATE local_items")
	localExec(t, ctx, conn, "SET GLOBAL local_infile=0")
	_, err = conn.ExecContext(ctx, localLoadSQL, allow)
	localError(t, err, localInfileDisabled)
	localRows(t, ctx, conn)
	if got := localScalar(t, ctx, conn, "SELECT CONNECTION_ID()"); got != id {
		t.Fatalf("physical connection changed from %d to %d", id, got)
	}
	guestLoad := strings.Replace(localLoadSQL, "DATA LOCAL INFILE", "DATA INFILE", 1)
	_, err = conn.ExecContext(ctx, guestLoad, allow)
	localError(t, err, 1290)
	localRows(t, ctx, conn)
	const guestPath = "/tmp/mariamem-local-test.csv"
	localExec(t, ctx, conn, "SELECT ? INTO DUMPFILE ?", localCSV, guestPath)
	localExec(t, ctx, conn, guestLoad, guestPath)
	localRows(t, ctx, conn, localRow{1, "東京,中央"}, localRow{2, "Osaka"})
}

func localWireQuery(t *testing.T, conn net.Conn, query string) []byte {
	t.Helper()
	size := len(query) + 1
	frame := append([]byte{byte(size), byte(size >> 8), byte(size >> 16), 0, 0x03}, query...)
	if n, err := conn.Write(frame); err != nil || n != len(frame) {
		t.Fatalf("send query: n=%d err=%v", n, err)
	}
	var header [4]byte
	if _, err := io.ReadFull(conn, header[:]); err != nil {
		t.Fatal(err)
	}
	length := int(header[0]) | int(header[1])<<8 | int(header[2])<<16
	if length > 4096 || header[3] != 1 {
		t.Fatalf("unexpected reply header: %x", header)
	}
	reply := make([]byte, length)
	if _, err := io.ReadFull(conn, reply); err != nil {
		t.Fatal(err)
	}
	return reply
}

// Interrupt an ordinary upload after the first data write. The probe sends
// only registered synthetic CSV bytes through the real driver.
func TestLoadDataLocalUploadDisconnect(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db, peer := localDB(t, ctx)
	localExec(t, ctx, peer, "CREATE TABLE local_items(id INT PRIMARY KEY, name VARCHAR(64)) ENGINE=InnoDB")
	localExec(t, ctx, peer, "SET GLOBAL local_infile=1")
	path := filepath.Join(t.TempDir(), "interrupted.csv")
	var data strings.Builder
	for i := 1; i <= 4096; i++ {
		fmt.Fprintf(&data, "%d,fixture\n", i)
	}
	if err := os.WriteFile(path, []byte(data.String()), 0600); err != nil {
		t.Fatal(err)
	}
	mysql.RegisterLocalFile(path)
	t.Cleanup(func() { mysql.DeregisterLocalFile(path) })
	cfg, err := mysql.ParseDSN(db.DSN())
	if err != nil {
		t.Fatal(err)
	}
	var armed, cut atomic.Bool
	cfg.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
		dialer := net.Dialer{Timeout: 5 * time.Second}
		conn, err := dialer.DialContext(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		return &localCutConn{Conn: conn, armed: &armed, cut: &cut}, nil
	}
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		t.Fatal(err)
	}
	pool := sql.OpenDB(connector)
	defer pool.Close()
	conn, err := pool.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	id := localScalar(t, ctx, conn, "SELECT CONNECTION_ID()")
	armed.Store(true)
	if _, err := conn.ExecContext(ctx, localLoadSQL, path); err == nil || !cut.Load() {
		t.Fatalf("expected client disconnect after starting the upload: cut=%t err=%v", cut.Load(), err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		var workers int
		if err := peer.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.PROCESSLIST WHERE ID=?", id).Scan(&workers); err != nil {
			t.Fatalf("peer unable to observe retirement: %v", err)
		}
		if workers == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("interrupted session did not retire")
		}
		time.Sleep(20 * time.Millisecond)
	}
	localRows(t, ctx, peer)
	localRows(t, ctx, localConnect(t, ctx, db))
}

type localCutConn struct {
	net.Conn
	armed, cut *atomic.Bool
}

func (c *localCutConn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	if err == nil && n >= 4096 && c.armed.Load() && c.cut.CompareAndSwap(false, true) {
		_ = c.Conn.Close()
	}
	return n, err
}

func TestLoadDataLocalForkDefaultsOff(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db, parent := localDB(t, ctx)
	localExec(t, ctx, parent, "SET GLOBAL local_infile=1")
	snap, err := db.Snapshot(ctx, mariamem.SnapshotOptions{KeepDatabase: true, MaxForks: 2})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = snap.Close() })
	fork := func() *sql.Conn {
		t.Helper()
		child, err := snap.Fork(ctx)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := child.Close(); err != nil {
				t.Errorf("close fork: %v", err)
			}
		})
		return localConnect(t, ctx, child)
	}
	first, second := fork(), fork()
	const setting = "SELECT @@GLOBAL.local_infile"
	if a, b, c := localScalar(t, ctx, parent, setting), localScalar(t, ctx, first, setting), localScalar(t, ctx, second, setting); a != 1 || b != 0 || c != 0 {
		t.Fatalf("after Keep/Fork: parent=%d children=%d,%d; want 1,0,0", a, b, c)
	}
	localExec(t, ctx, first, "SET GLOBAL local_infile=1")
	if localScalar(t, ctx, first, setting) != 1 || localScalar(t, ctx, second, setting) != 0 || localScalar(t, ctx, parent, setting) != 1 {
		t.Fatal("setting the child affected a sibling or parent")
	}
}
