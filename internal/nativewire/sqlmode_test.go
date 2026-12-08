package nativewire

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/masahitojp/mariamem/internal/diagnostic"
	"github.com/masahitojp/mariamem/internal/disposal"
	"github.com/masahitojp/mariamem/internal/prepared"
)

func TestValidateSQLMode(t *testing.T) {
	valid := []struct {
		in, want string
	}{
		{"", ""},
		{"NO_ENGINE_SUBSTITUTION", "NO_ENGINE_SUBSTITUTION"},
		{"strict_trans_tables, \tno_zero_date ", "STRICT_TRANS_TABLES,NO_ZERO_DATE"},
		{"ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION",
			"ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION"},
		{"TRADITIONAL", "TRADITIONAL"},
		{"MYSQL323,MYSQL40", "MYSQL323,MYSQL40"},
		// sqlmode.go:44 — exact maxSQLModeBytes boundary accepted.
		{strings.Repeat("A", maxSQLModeBytes), strings.Repeat("A", maxSQLModeBytes)},
		// sqlmode.go:74, :79 — exact ASCII boundary characters A/Z/a/z/0/9/_.
		{"A,Z,a,z,A09_Zz", "A,Z,A,Z,A09_ZZ"},
	}
	for _, tc := range valid {
		got, err := ValidateSQLMode(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("ValidateSQLMode(%q) = (%q, %v), want (%q, nil)", tc.in, got, err, tc.want)
		}
	}

	invalid := []string{
		" ",
		"\t",
		",",
		",NO_ENGINE_SUBSTITUTION",
		"NO_ENGINE_SUBSTITUTION,",
		"STRICT_TRANS_TABLES,,NO_ZERO_DATE",
		"STRICT_TRANS_TABLES\n",
		"STRICT_TRANS_TABLES,\rNO_ZERO_DATE",
		"4",
		"0",
		"123_MODE",
		"_LEADING_UNDERSCORE",
		"STRICT_TRANS_TABLES'; DROP TABLE t; --",
		"STRICT_TRANS_TABLES\x00",
		"ANSI_QUOTES",
		"ansi_quotes",
		"NO_BACKSLASH_ESCAPES",
		"ORACLE",
		"EMPTY_STRING_IS_NULL",
		"ANSI",
		"POSTGRESQL",
		"MSSQL",
		"DB2",
		"MAXDB",
		"STRICT_TRANS_TABLES,ANSI",
		strings.Repeat("A", maxSQLModeBytes+1),
		// sqlmode.go:74, :79 — characters immediately outside ASCII identifier ranges.
		"@",
		"[",
		"`",
		"{",
		"A/",
		"A:",
	}
	for _, raw := range invalid {
		if got, err := ValidateSQLMode(raw); err == nil {
			t.Errorf("ValidateSQLMode(%q) unexpectedly succeeded with %q", raw, got)
		}
	}
}

func TestDecodeLenEncString(t *testing.T) {
	if s, err := decodeLenEncString([]byte{0x00}); err != nil || s != "" {
		t.Fatalf("empty: got (%q, %v)", s, err)
	}
	short := append([]byte{5}, []byte("hello")...)
	if s, err := decodeLenEncString(short); err != nil || s != "hello" {
		t.Fatalf("short: got (%q, %v)", s, err)
	}
	longVal := strings.Repeat("STRICT_TRANS_TABLES,", 15) + "NO_ENGINE_SUBSTITUTION" // > 251 bytes
	if len(longVal) <= 250 {
		t.Fatalf("expected > 250 bytes, got %d", len(longVal))
	}
	buf := make([]byte, 3+len(longVal))
	buf[0] = 0xfc
	binary.LittleEndian.PutUint16(buf[1:3], uint16(len(longVal)))
	copy(buf[3:], longVal)
	if s, err := decodeLenEncString(buf); err != nil || s != longVal {
		t.Fatalf("2-byte lenenc: got len=%d err=%v", len(s), err)
	}
	if _, err := decodeLenEncString([]byte{0xfb}); err == nil {
		t.Fatal("expected NULL error")
	}
	// sqlmode.go:108, :115, :119 — truncation boundaries for 1-byte and 2-byte lenenc.
	if _, err := decodeLenEncString([]byte{5, 'a', 'b', 'c', 'd'}); err == nil {
		t.Fatal("expected truncated 1-byte lenenc error")
	}
	if _, err := decodeLenEncString([]byte{0xfc, 0x01}); err == nil {
		t.Fatal("expected truncated 2-byte lenenc header error (len==2)")
	}
	if _, err := decodeLenEncString([]byte{0xfc, 0x02, 0x00, 'a'}); err == nil {
		t.Fatal("expected truncated 2-byte lenenc body error")
	}
}

func TestPrivateQueryScalarErrAndEOFBoundaries(t *testing.T) {
	// sqlmode.go:165 — 0xff ERR during column phase.
	t.Run("err_in_columns", func(t *testing.T) {
		client, server := net.Pipe()
		defer client.Close()
		defer server.Close()
		go func() {
			_, _ = privateReadPkt(server)
			_, _ = server.Write(mysqlPacket(1, []byte{0x01}))
			_, _ = server.Write(mysqlPacket(2, append([]byte{0xff, 0x09, 0x00}, []byte("scalar col err")...)))
		}()
		_, err := privateQueryScalar(context.Background(), client, "SELECT @@sql_mode")
		var myErr *privateMySQLError
		if !errors.As(err, &myErr) || myErr.errno != 9 {
			t.Fatalf("expected ERR in column phase, got %v", err)
		}
	})

	// sqlmode.go:180 — 0xff ERR during row phase.
	t.Run("err_in_rows", func(t *testing.T) {
		client, server := net.Pipe()
		defer client.Close()
		defer server.Close()
		go func() {
			_, _ = privateReadPkt(server)
			_, _ = server.Write(mysqlPacket(1, []byte{0x01}))
			_, _ = server.Write(mysqlPacket(2, []byte{0xfe, 0x00, 0x00, 0x02, 0x00}))
			_, _ = server.Write(mysqlPacket(3, append([]byte{0xff, 0x0a, 0x00}, []byte("scalar row err")...)))
		}()
		_, err := privateQueryScalar(context.Background(), client, "SELECT @@sql_mode")
		var myErr *privateMySQLError
		if !errors.As(err, &myErr) || myErr.errno != 10 {
			t.Fatalf("expected ERR in row phase, got %v", err)
		}
	})

	// sqlmode.go:168, :183 — 9-byte 0xfe packet in column phase is not EOF; row phase drains cleanly.
	t.Run("nine_byte_0xfe_not_eof", func(t *testing.T) {
		client, server := net.Pipe()
		defer client.Close()
		defer server.Close()
		nineByteFE := []byte{0xfe, 1, 2, 3, 4, 5, 6, 7, 8}
		eof5 := []byte{0xfe, 0x00, 0x00, 0x02, 0x00}
		go func() {
			_, _ = privateReadPkt(server)
			_, _ = server.Write(mysqlPacket(1, []byte{0x01}))
			_, _ = server.Write(mysqlPacket(2, nineByteFE))
			_, _ = server.Write(mysqlPacket(3, eof5))
			_, _ = server.Write(mysqlPacket(4, append([]byte{2}, []byte("OK")...)))
			_, _ = server.Write(mysqlPacket(5, nineByteFE)) // extra 9-byte 0xfe packet after first row
			_, _ = server.Write(mysqlPacket(6, eof5))
		}()
		got, err := privateQueryScalar(context.Background(), client, "SELECT @@sql_mode")
		if err != nil || got != "OK" {
			t.Fatalf("privateQueryScalar: got (%q, %v), want (\"OK\", nil)", got, err)
		}
	})
}

func mysqlPacket(seq byte, payload []byte) []byte {
	out := make([]byte, 4+len(payload))
	out[0], out[1], out[2], out[3] = byte(len(payload)), byte(len(payload)>>8), byte(len(payload)>>16), seq
	copy(out[4:], payload)
	return out
}

func mysqlGreeting() []byte {
	var p bytes.Buffer
	p.WriteByte(10)
	p.WriteString("12.3.4-MariaDB\x00")
	p.Write(make([]byte, 4+8+1+2+1+2+2+1+10+12+1))
	p.WriteString("mysql_native_password\x00")
	return mysqlPacket(0, p.Bytes())
}

func mysqlOK(seq byte) []byte {
	return mysqlPacket(seq, []byte{0x00, 0x00, 0x00, 0x02, 0x00, 0x00, 0x00})
}

func mysqlErr(seq byte, errno uint16, sqlState, msg string) []byte {
	p := make([]byte, 0, 9+len(msg))
	p = append(p, 0xff, byte(errno), byte(errno>>8), '#')
	p = append(p, sqlState...)
	p = append(p, msg...)
	return mysqlPacket(seq, p)
}

func mysqlScalarResult(val string) []byte {
	var out bytes.Buffer
	out.Write(mysqlPacket(1, []byte{1})) // 1 column
	out.Write(mysqlPacket(2, []byte{3, 'd', 'e', 'f', 0, 0, 0, 1, 'v', 0, 0x0c, 45, 0, 0, 0, 0, 0, 0xfd, 0, 0, 0, 0, 0}))
	out.Write(mysqlPacket(3, []byte{0xfe, 0, 0, 2, 0})) // intermediate EOF
	var row bytes.Buffer
	switch {
	case len(val) == 0:
		row.WriteByte(0x00)
	case len(val) <= 250:
		row.WriteByte(byte(len(val)))
		row.WriteString(val)
	default:
		row.WriteByte(0xfc)
		var b [2]byte
		binary.LittleEndian.PutUint16(b[:], uint16(len(val)))
		row.Write(b[:])
		row.WriteString(val)
	}
	out.Write(mysqlPacket(4, row.Bytes()))
	out.Write(mysqlPacket(5, []byte{0xfe, 0, 0, 2, 0})) // trailing EOF
	return out.Bytes()
}

type sqlModeFakeGuest struct {
	mu               sync.Mutex
	seenSQL          []string
	setErr           bool
	effectiveValue   string
	stallHandshake   bool
	stallQuery       bool
	holdRetired      bool
	failOnQuit       bool
	failOnStop       bool
	holdStop         chan struct{}
	gotQuit          bool
	retiredRequested bool
}

func (g *sqlModeFakeGuest) run(x Execution) <-chan error {
	done := make(chan error, 1)
	go func() {
		var exitErr error
		defer func() {
			if g.holdStop != nil {
				<-g.holdStop
			}
			done <- exitErr
		}()
		frames := make(chan frame)
		go func() {
			defer close(frames)
			for {
				v, err := readFrame(x.Input)
				if err != nil {
					return
				}
				frames <- v
			}
		}()
		send := func(v frame) {
			v.epoch = x.Epoch
			_ = writeFrame(x.Output, v)
		}
		source := prepared.NewRootSource(true)
		_ = x.Capture.BindRootSource(source, "fake-guest")
		send(frame{kind: kindReady, body: []byte(`{"lifecycle_profile":3}`)})

		var buf []byte
		var authed bool
		var slot uint32
		var gen uint64
		var credit uint64
		for v := range frames {
			switch v.kind {
			case kindOpen:
				slot, gen = v.slot, v.generation
				send(frame{kind: kindOpened, request: v.request, slot: slot, generation: gen})
				if !g.stallHandshake {
					send(frame{kind: kindRaw, slot: slot, generation: gen, body: mysqlGreeting()})
				}
			case kindData:
				credit += uint64(len(v.body))
				send(frame{kind: kindCredit, slot: slot, generation: gen, value: credit})
				buf = append(buf, v.body...)
				for len(buf) >= 4 {
					n := int(buf[0]) | int(buf[1])<<8 | int(buf[2])<<16
					if len(buf) < 4+n {
						break
					}
					pkt := append([]byte(nil), buf[4:4+n]...)
					buf = buf[4+n:]
					if !authed {
						authed = true
						send(frame{kind: kindRaw, slot: slot, generation: gen, body: mysqlOK(2)})
						continue
					}
					if len(pkt) == 0 {
						continue
					}
					switch pkt[0] {
					case 0x01: // COM_QUIT
						g.mu.Lock()
						g.gotQuit = true
						failQuit := g.failOnQuit
						g.mu.Unlock()
						if failQuit {
							exitErr = errors.New("guest failed immediately on COM_QUIT")
							x.Failure(exitErr)
							return
						}
					case 0x03: // COM_QUERY
						sql := string(pkt[1:])
						g.mu.Lock()
						g.seenSQL = append(g.seenSQL, sql)
						g.mu.Unlock()
						if g.stallQuery {
							continue
						}
						if strings.HasPrefix(sql, "SET GLOBAL sql_mode=") {
							if g.setErr {
								send(frame{kind: kindRaw, slot: slot, generation: gen, body: mysqlErr(1, 1231, "42000", "Variable 'sql_mode' can't be set to the value of 'UNKNOWN'")})
							} else {
								send(frame{kind: kindRaw, slot: slot, generation: gen, body: mysqlOK(1)})
							}
						} else if sql == "SELECT @@GLOBAL.sql_mode" {
							send(frame{kind: kindRaw, slot: slot, generation: gen, body: mysqlScalarResult(g.effectiveValue)})
						}
					}
				}
			case kindPeerEOF:
				g.mu.Lock()
				g.retiredRequested = true
				hold := g.holdRetired
				g.mu.Unlock()
				if !hold {
					send(frame{kind: kindRetired, slot: v.slot, generation: v.generation})
				}
			case kindStop:
				if g.failOnStop {
					exitErr = errors.New("immediate guest exit on stop")
					x.Failure(exitErr)
				}
				return
			}
		}
	}()
	return done
}

func TestConfigureSQLModeSuccessAndLongLenEnc(t *testing.T) {
	longMode := strings.Repeat("NO_ENGINE_SUBSTITUTION,", 12) + "STRICT_TRANS_TABLES" // > 251 bytes
	if len(longMode) <= 250 {
		t.Fatalf("expected > 250 bytes, got %d", len(longMode))
	}
	g := &sqlModeFakeGuest{effectiveValue: longMode}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	b, err := Start(ctx, Config{Runner: g.run, Build: "fake-guest", QueryTimeout: time.Second, SQLMode: &longMode})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer b.Close(context.Background())

	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.seenSQL) != 2 || g.seenSQL[0] != "SET GLOBAL sql_mode='"+longMode+"'" || g.seenSQL[1] != "SELECT @@GLOBAL.sql_mode" {
		t.Fatalf("unexpected SQL sequence: %v", g.seenSQL)
	}
	if !g.gotQuit {
		t.Fatal("expected COM_QUIT before retire")
	}
	if b.Active() != 0 {
		t.Fatalf("expected 0 active sessions after retire, got %d", b.Active())
	}
}

func TestConfigureSQLModeEffectiveForbiddenRejected(t *testing.T) {
	mode := "STRICT_TRANS_TABLES"
	g := &sqlModeFakeGuest{effectiveValue: "STRICT_TRANS_TABLES,ANSI_QUOTES"}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	b, err := Start(ctx, Config{Runner: g.run, Build: "fake-guest", QueryTimeout: time.Second, SQLMode: &mode})
	if b != nil {
		_ = b.Close(context.Background())
		t.Fatal("expected nil backend")
	}
	var detail *diagnostic.Error
	if !errors.As(err, &detail) || detail.Code != "invalid_options" || detail.Stage != "sql_mode" {
		t.Fatalf("expected invalid_options/sql_mode, got %v", err)
	}
	if len(disposal.Owners(err)) != 0 {
		t.Fatalf("expected completed disposal on cooperative stop, got %d owners", len(disposal.Owners(err)))
	}
}

func TestConfigureSQLModeDeadlineHonoredOnHandshakeQueryAndHeldRetired(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*sqlModeFakeGuest)
	}{
		{"handshake-stall", func(g *sqlModeFakeGuest) { g.stallHandshake = true }},
		{"query-stall", func(g *sqlModeFakeGuest) { g.stallQuery = true }},
		{"post-sql-held-retired", func(g *sqlModeFakeGuest) { g.effectiveValue = "NO_ENGINE_SUBSTITUTION"; g.holdRetired = true }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := &sqlModeFakeGuest{}
			tc.setup(g)
			mode := "NO_ENGINE_SUBSTITUTION"
			ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
			defer cancel()
			start := time.Now()
			b, err := Start(ctx, Config{Runner: g.run, Build: "fake-guest", QueryTimeout: time.Second, SQLMode: &mode})
			elapsed := time.Since(start)
			if b != nil {
				_ = b.Close(context.Background())
				t.Fatal("expected nil backend")
			}
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("expected context.DeadlineExceeded, got %v", err)
			}
			if elapsed > 2*time.Second {
				t.Fatalf("startup did not honor deadline: elapsed=%v", elapsed)
			}
			if tc.name == "post-sql-held-retired" {
				g.mu.Lock()
				seen := len(g.seenSQL)
				gotQuit := g.gotQuit
				g.mu.Unlock()
				if seen != 2 || !gotQuit {
					t.Fatalf("expected both SQL queries and COM_QUIT before RETIRED hold, seen=%d quit=%v", seen, gotQuit)
				}
			}
		})
	}
}

func TestConfigureSQLModeErrno1231CompletedVsPendingCleanup(t *testing.T) {
	t.Run("completed-cleanup", func(t *testing.T) {
		g := &sqlModeFakeGuest{setErr: true}
		mode := "NOT_A_REAL_SQL_MODE"
		b, err := Start(context.Background(), Config{Runner: g.run, Build: "fake-guest", QueryTimeout: time.Second, SQLMode: &mode})
		if b != nil {
			_ = b.Close(context.Background())
			t.Fatal("expected nil backend")
		}
		var detail *diagnostic.Error
		if !errors.As(err, &detail) || detail.Code != "invalid_options" || detail.Stage != "sql_mode" {
			t.Fatalf("expected invalid_options/sql_mode, got %v", err)
		}
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			t.Fatalf("unexpected context cancellation in error: %v", err)
		}
		if len(disposal.Owners(err)) != 0 {
			t.Fatalf("expected no pending disposal owners, got %d", len(disposal.Owners(err)))
		}
	})

	t.Run("pending-cleanup-preserves-invalid-options", func(t *testing.T) {
		hold := make(chan struct{})
		defer close(hold)
		g := &sqlModeFakeGuest{setErr: true, holdStop: hold}
		mode := "NOT_A_REAL_SQL_MODE"
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		b, err := Start(ctx, Config{Runner: g.run, Build: "fake-guest", QueryTimeout: time.Second, SQLMode: &mode})
		if b != nil {
			_ = b.Close(context.Background())
			t.Fatal("expected nil backend")
		}
		var detail *diagnostic.Error
		if !errors.As(err, &detail) || detail.Code != "invalid_options" || detail.Stage != "sql_mode" {
			t.Fatalf("expected invalid_options/sql_mode preserved, got %v", err)
		}
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			t.Fatalf("cleanup grace deadline must not masquerade as caller timeout: %v", err)
		}
		if !errors.Is(err, disposal.ErrPending) || disposal.PendingOwner(err) == nil {
			t.Fatalf("expected pending disposal owner, got %v", err)
		}
	})
}

func TestConfigureSQLModeErrno1231DoesNotWaitStartupDeadlineOnHeldRetired(t *testing.T) {
	g := &sqlModeFakeGuest{setErr: true, holdRetired: true}
	mode := "NOT_A_REAL_SQL_MODE"
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	start := time.Now()
	b, err := Start(ctx, Config{Runner: g.run, Build: "fake-guest", QueryTimeout: time.Second, SQLMode: &mode})
	elapsed := time.Since(start)
	if b != nil {
		_ = b.Close(context.Background())
		t.Fatal("expected nil backend")
	}
	var detail *diagnostic.Error
	if !errors.As(err, &detail) || detail.Code != "invalid_options" || detail.Stage != "sql_mode" {
		t.Fatalf("expected invalid_options/sql_mode, got %v", err)
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		t.Fatalf("unexpected deadline/cancel error: %v", err)
	}
	if len(disposal.Owners(err)) != 0 {
		t.Fatalf("expected cooperative guest shutdown to complete after short retire grace, got %d pending owners", len(disposal.Owners(err)))
	}
	if elapsed >= 1*time.Second {
		t.Fatalf("expected short retire grace instead of full startup deadline, elapsed=%v", elapsed)
	}
}

func TestConfigureSQLModeErrno1231PreservedOnImmediateGuestExitAfterStop(t *testing.T) {
	mode := "NOT_A_REAL_SQL_MODE"
	for range 10 {
		g := &sqlModeFakeGuest{setErr: true, failOnStop: true}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		b, err := Start(ctx, Config{Runner: g.run, Build: "fake-guest", QueryTimeout: time.Second, SQLMode: &mode})
		cancel()
		if b != nil {
			_ = b.Close(context.Background())
			t.Fatal("expected nil backend")
		}
		var detail *diagnostic.Error
		if !errors.As(err, &detail) || detail.Code != "invalid_options" || detail.Stage != "sql_mode" {
			t.Fatalf("expected invalid_options/sql_mode preserved on immediate exit, got %v", err)
		}
	}
}

func TestConfigureSQLModeErrno1231PreservedOnGuestFailureDuringCOMQuit(t *testing.T) {
	mode := "NOT_A_REAL_SQL_MODE"

	t.Run("completed-cleanup", func(t *testing.T) {
		g := &sqlModeFakeGuest{setErr: true, failOnQuit: true}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		b, err := Start(ctx, Config{Runner: g.run, Build: "fake-guest", QueryTimeout: time.Second, SQLMode: &mode})
		if b != nil {
			_ = b.Close(context.Background())
			t.Fatal("expected nil backend")
		}
		var detail *diagnostic.Error
		if !errors.As(err, &detail) || detail.Code != "invalid_options" || detail.Stage != "sql_mode" {
			t.Fatalf("expected invalid_options/sql_mode preserved on COM_QUIT failure, got %v", err)
		}
		if len(disposal.Owners(err)) != 0 {
			t.Fatalf("expected completed cleanup, got %d pending owners", len(disposal.Owners(err)))
		}
	})

	t.Run("pending-cleanup", func(t *testing.T) {
		hold := make(chan struct{})
		defer close(hold)
		g := &sqlModeFakeGuest{setErr: true, failOnQuit: true, holdStop: hold}
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		b, err := Start(ctx, Config{Runner: g.run, Build: "fake-guest", QueryTimeout: time.Second, SQLMode: &mode})
		if b != nil {
			_ = b.Close(context.Background())
			t.Fatal("expected nil backend")
		}
		var detail *diagnostic.Error
		if !errors.As(err, &detail) || detail.Code != "invalid_options" || detail.Stage != "sql_mode" {
			t.Fatalf("expected invalid_options/sql_mode preserved on COM_QUIT failure with pending cleanup, got %v", err)
		}
		if !errors.Is(err, disposal.ErrPending) || disposal.PendingOwner(err) == nil {
			t.Fatalf("expected pending disposal owner, got %v", err)
		}
	})
}
