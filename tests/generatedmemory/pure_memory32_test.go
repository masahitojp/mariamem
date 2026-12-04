//go:build integration

package godefault

import (
	"context"
	"database/sql"
	"encoding/binary"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mariamem"
	generated "github.com/masahitojp/mariamem/internal/generatedgo/code"
	"github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"github.com/masahitojp/mariamem/internal/generatedgo/code/p1"
	"github.com/masahitojp/mariamem/internal/generatedgo/code/p3"
)

type genericClock struct{ *base.WasiStubs }

func (g genericClock) Clock_time_get(m *base.Module, clock int32, precision int64, out int32) int32 {
	binary.LittleEndian.PutUint64(m.Memory[uint32(out):], 1000000000)
	return 0
}
func TestPureMemory32GeneratedTraps(t *testing.T) {
	owner, e := base.NewMemoryMapping(generated.InitialMemoryBytes, 2<<30)
	if e != nil {
		t.Fatal(e)
	}
	defer owner.Close()
	m := generated.NewWithMemory(genericClock{base.NewWASI(base.WASIConfig{})}, nil, nil, owner.Bytes(), generated.InitialMemoryBytes)
	m.PrepareMemoryGrow = owner.Grow
	ptr := m.M
	trap := func(name string, f func()) {
		t.Helper()
		func() {
			defer func() {
				r := recover()
				if r == nil || !strings.Contains(fmt.Sprint(r), "wasm: memory access out of bounds") {
					t.Fatalf("%s: wrong trap %v", name, r)
				}
			}()
			f()
		}()
	}
	m.G1 = generated.InitialMemoryBytes - 4
	trap("initial OOB", func() { p1.F___pthread_self_internal(m) })
	m.G1 = generated.InitialMemoryBytes - 6
	trap("width crosses end", func() { p1.F___pthread_self_internal(m) })
	m.G0 = 8
	trap("non-wrapping static offset", func() { p3.F___clock_gettime(m, 0, 65536) })
	if base.MemoryGrow(m, 1) != 4096 || m.M != ptr {
		t.Fatal("grow/base")
	}
	m.G1 = generated.InitialMemoryBytes - 4
	if p1.F___pthread_self_internal(m) != 0 {
		t.Fatal("grown zero region")
	}

	m.G0 = 8 << 20
	generated.WasmInitTls(m, 65536)
	binary.LittleEndian.PutUint32(m.Memory[65540:], 123)
	word := base.AtomicPtr32At(m, base.AtomicEA(m, 196608, 0, 4))
	atomic.StoreUint32(word, 0)
	oldPages := base.MemorySize(m)
	done := make(chan bool, 1)
	base.ThreadLaunch(m, func(child *base.Module, tid int32) {
		generated.WasmInitTls(child, 131072)
		binary.LittleEndian.PutUint32(child.Memory[131076:], 456)
		child.G0 = 7 << 20
		grown := base.MemoryGrow(child, 1) == oldPages
		atomic.StoreUint32(base.AtomicPtr32At(child, base.AtomicEA(child, 196608, 0, 4)), 99)
		done <- grown && child.M == ptr && p1.F___pthread_self_internal(child) == 456
	})
	base.SpikeWait(m)
	if !<-done || atomic.LoadUint32(word) != 99 || m.G1 != 65536 || m.G0 != 8<<20 || p1.F___pthread_self_internal(m) != 123 || base.MemorySize(m) != oldPages+1 {
		t.Fatal("shared worker/grow/TLS contract")
	}
	// The same actual generated access must be recoverable across a worker
	// boundary too; an unhandled goroutine panic previously killed the host.
	m.G1 = int32(m.MemSize.Load()) - 4
	base.ThreadLaunch(m, func(child *base.Module, _ int32) { p1.F___pthread_self_internal(child) })
	trap("worker OOB relayed at join", func() { base.SpikeWait(m) })
	trap("worker failure retained on repeated join", func() { base.SpikeWait(m) })
	t.Log("root and worker generated traps survived; worker visibility, grow and private TLS/stack globals pass")
}
func TestPureMemory32CRUDSessionsAndFork(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	db, e := mariamem.Start(ctx, mariamem.Options{})
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	p, e := sql.Open("mysql", db.DSN())
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	p.SetMaxOpenConns(2)
	a, e := p.Conn(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	b, e := p.Conn(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	var x, y int64
	if e = a.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&x); e != nil {
		t.Fatal(e)
	}
	if e = b.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&y); e != nil || x == y {
		t.Fatal("sessions", x, y, e)
	}
	for _, q := range []string{"CREATE TABLE correctness_rows(id INT PRIMARY KEY,value INT) ENGINE=InnoDB", "INSERT INTO correctness_rows VALUES(1,10),(2,20)", "UPDATE correctness_rows SET value=11 WHERE id=1", "DELETE FROM correctness_rows WHERE id=2"} {
		if _, e = a.ExecContext(ctx, q); e != nil {
			t.Fatal(e)
		}
	}
	var value, count int
	if e = b.QueryRowContext(ctx, "SELECT value FROM correctness_rows WHERE id=1").Scan(&value); e != nil || value != 11 {
		t.Fatal("cross-session CRUD", value, e)
	}
	if e = b.QueryRowContext(ctx, "SELECT COUNT(*) FROM correctness_rows").Scan(&count); e != nil || count != 1 {
		t.Fatal(count, e)
	}
	a.Close()
	b.Close()
	p.Close()
	if e = db.WaitDisconnected(ctx); e != nil {
		t.Fatal(e)
	}
	s, e := db.Snapshot(ctx, mariamem.SnapshotOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for i := 0; i < 2; i++ {
		child, e := s.Fork(ctx)
		if e != nil {
			t.Fatal(e)
		}
		c, e := sql.Open("mysql", child.DSN())
		if e != nil {
			child.Close()
			t.Fatal(e)
		}
		e = c.QueryRowContext(ctx, "SELECT value FROM correctness_rows WHERE id=1").Scan(&value)
		if e == nil && value != 11 {
			e = fmt.Errorf("fork fixture %d", value)
		}
		if e == nil {
			_, e = c.ExecContext(ctx, "UPDATE correctness_rows SET value=99")
		}
		c.Close()
		closeErr := child.Close()
		if e != nil || closeErr != nil {
			t.Fatal(e, closeErr)
		}
	}
}

func TestPureMemory32PlaceholderCredentials(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := mariamem.Start(ctx, mariamem.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	info := db.ConnectionInfo()
	if info.User != "root" || info.Password != "" {
		t.Fatal("default test credentials changed")
	}
	good, err := sql.Open("mysql", db.DSN())
	if err != nil {
		t.Fatal(err)
	}
	defer good.Close()
	if err = good.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	cfg, err := mysql.ParseDSN(db.DSN())
	if err != nil {
		t.Fatal(err)
	}
	// #78 accepts placeholder credentials without selecting a guest account.
	// Malformed/capability handshakes remain covered by TestDefaultTestCredentials.
	for _, credentials := range [][2]string{{"root", "wrong-pass"}, {"unknown-user", ""}, {"test", "test"}, {"root", "root"}} {
		candidate := *cfg
		candidate.User = credentials[0]
		candidate.Passwd = credentials[1]
		client, err := sql.Open("mysql", candidate.FormatDSN())
		if err != nil {
			t.Fatal(err)
		}
		var one int
		err = client.QueryRowContext(ctx, "SELECT 1").Scan(&one)
		client.Close()
		if err != nil || one != 1 {
			t.Fatalf("placeholder credentials for %q did not run SQL: %d %v", credentials[0], one, err)
		}
	}
	var one int
	if err = good.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		t.Fatal(one, err)
	}
}

func TestPureMemory32RepeatedClose(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	for i := 0; i < 3; i++ {
		db, err := mariamem.Start(ctx, mariamem.Options{})
		if err != nil {
			t.Fatal(err)
		}
		pool, err := sql.Open("mysql", db.DSN())
		if err != nil {
			db.Close()
			t.Fatal(err)
		}
		var value int
		err = pool.QueryRowContext(ctx, "SELECT 1").Scan(&value)
		pool.Close()
		e := db.Close()
		again := db.Close()
		if err != nil || e != nil || again != nil || value != 1 {
			t.Fatal(value, err, e, again)
		}
	}
}
