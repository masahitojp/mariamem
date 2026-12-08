package nativewire

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"net"
	"strings"
	"testing"
)

func TestPrivateParseErrBoundaries(t *testing.T) {
	// keep.go:396 — len < 3 or p[0] != 0xff returns nil; len == 3 returns error.
	if err := privateParseErr([]byte{0xff, 0x01}); err != nil {
		t.Fatalf("expected nil for len=2, got %v", err)
	}
	if err := privateParseErr([]byte{0x00, 0x01, 0x02}); err != nil {
		t.Fatalf("expected nil for non-0xff, got %v", err)
	}
	err3 := privateParseErr([]byte{0xff, 0x39, 0x05}) // errno 1337, empty msg
	var myErr *privateMySQLError
	if !errors.As(err3, &myErr) || myErr.errno != 1337 || myErr.msg != "" {
		t.Fatalf("len=3 parse mismatch: got %#v", err3)
	}

	// keep.go:401 — len == 9 with '#' strips SQLSTATE; len == 8 with '#' does not; len >= 9 without '#' does not.
	pkt9Hash := append([]byte{0xff, 0x01, 0x00, '#', '4', '2', '0', '0', '0'}, []byte("boom")...)
	if err := privateParseErr(pkt9Hash); !errors.As(err, &myErr) || myErr.msg != "boom" {
		t.Fatalf("len>=9 with '#' mismatch: got %#v", err)
	}
	pkt9Exact := []byte{0xff, 0x01, 0x00, '#', '4', '2', '0', '0', '0'}
	if err := privateParseErr(pkt9Exact); !errors.As(err, &myErr) || myErr.msg != "" {
		t.Fatalf("len==9 with '#' mismatch: got %#v", err)
	}
	pkt8Hash := []byte{0xff, 0x01, 0x00, '#', '4', '2', '0', '0'}
	if err := privateParseErr(pkt8Hash); !errors.As(err, &myErr) || myErr.msg != "#4200" {
		t.Fatalf("len==8 with '#' should keep raw msg, got %#v", err)
	}
	pktNoHash := []byte{0xff, 0x01, 0x00, 'X', '4', '2', '0', '0', '0', 'z'}
	if err := privateParseErr(pktNoHash); !errors.As(err, &myErr) || myErr.msg != "X42000z" {
		t.Fatalf("len>=9 without '#' should keep raw msg, got %#v", err)
	}
}

func TestPrivateHandshakeDBNameAndErrors(t *testing.T) {
	// keep.go:412, :421 — dbName != "" sets CLIENT_CONNECT_WITH_DB (flag 8) and includes dbName.
	for _, tc := range []struct {
		name      string
		dbName    string
		wantFlag8 bool
	}{
		{"without_db", "", false},
		{"with_db", "appdb", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, server := net.Pipe()
			defer client.Close()
			defer server.Close()

			var authPkt []byte
			srvDone := make(chan error, 1)
			go func() {
				if _, err := server.Write(mysqlGreeting()); err != nil {
					srvDone <- err
					return
				}
				p, err := privateReadPkt(server)
				if err != nil {
					srvDone <- err
					return
				}
				authPkt = p
				_, err = server.Write(mysqlOK(2))
				srvDone <- err
			}()

			if err := privateHandshake(context.Background(), client, tc.dbName); err != nil {
				t.Fatalf("privateHandshake(%q): %v", tc.dbName, err)
			}
			if err := <-srvDone; err != nil {
				t.Fatal(err)
			}
			flags := binary.LittleEndian.Uint32(authPkt[:4])
			hasFlag8 := (flags & 8) != 0
			if hasFlag8 != tc.wantFlag8 {
				t.Fatalf("CLIENT_CONNECT_WITH_DB=%v, want %v", hasFlag8, tc.wantFlag8)
			}
			hasDB := bytes.Contains(authPkt, []byte("appdb\x00"))
			if hasDB != tc.wantFlag8 {
				t.Fatalf("auth packet contains appdb=%v, want %v", hasDB, tc.wantFlag8)
			}
		})
	}

	// keep.go:430 — read error on auth reply.
	t.Run("auth_read_eof", func(t *testing.T) {
		client, server := net.Pipe()
		defer client.Close()
		go func() {
			_, _ = server.Write(mysqlGreeting())
			_, _ = privateReadPkt(server)
			_ = server.Close()
		}()
		if err := privateHandshake(context.Background(), client, ""); err == nil {
			t.Fatal("expected error when server closes before auth reply")
		}
	})

	// keep.go:436 — 0xff ERR packet on auth reply.
	t.Run("auth_err_packet", func(t *testing.T) {
		client, server := net.Pipe()
		defer client.Close()
		defer server.Close()
		go func() {
			_, _ = server.Write(mysqlGreeting())
			_, _ = privateReadPkt(server)
			errPayload := append([]byte{0xff, 0x15, 0x04, '#', '2', '8', '0', '0', '0'}, []byte("access denied")...)
			_, _ = server.Write(mysqlPacket(2, errPayload))
		}()
		err := privateHandshake(context.Background(), client, "")
		var myErr *privateMySQLError
		if !errors.As(err, &myErr) || myErr.errno != 1045 || !strings.Contains(myErr.msg, "access denied") {
			t.Fatalf("expected privateMySQLError(1045), got %v", err)
		}
	})
}

func TestPrivateExecErrAndEOFBoundaries(t *testing.T) {
	// keep.go:472 — 0xff ERR during column definition phase.
	t.Run("err_in_columns", func(t *testing.T) {
		client, server := net.Pipe()
		defer client.Close()
		defer server.Close()
		go func() {
			_, _ = privateReadPkt(server)
			_, _ = server.Write(mysqlPacket(1, []byte{0x01})) // 1 column
			_, _ = server.Write(mysqlPacket(2, append([]byte{0xff, 0x07, 0x00}, []byte("col err")...)))
		}()
		_, err := privateExec(context.Background(), client, "SELECT 1")
		var myErr *privateMySQLError
		if !errors.As(err, &myErr) || myErr.errno != 7 {
			t.Fatalf("expected ERR in column phase, got %v", err)
		}
	})

	// keep.go:485 — 0xff ERR during row phase.
	t.Run("err_in_rows", func(t *testing.T) {
		client, server := net.Pipe()
		defer client.Close()
		defer server.Close()
		go func() {
			_, _ = privateReadPkt(server)
			_, _ = server.Write(mysqlPacket(1, []byte{0x01}))
			_, _ = server.Write(mysqlPacket(2, []byte{0xfe, 0x00, 0x00, 0x02, 0x00})) // column EOF
			_, _ = server.Write(mysqlPacket(3, append([]byte{0xff, 0x08, 0x00}, []byte("row err")...)))
		}()
		_, err := privateExec(context.Background(), client, "SELECT 1")
		var myErr *privateMySQLError
		if !errors.As(err, &myErr) || myErr.errno != 8 {
			t.Fatalf("expected ERR in row phase, got %v", err)
		}
	})

	// keep.go:475, :488 — 9-byte packet starting with 0xfe is NOT EOF; empty packet is not ERR/EOF.
	t.Run("nine_byte_0xfe_not_eof", func(t *testing.T) {
		client, server := net.Pipe()
		defer client.Close()
		defer server.Close()
		nineByteFE := []byte{0xfe, 1, 2, 3, 4, 5, 6, 7, 8} // len == 9 -> must NOT trigger len(p) < 9 EOF break
		eof5 := []byte{0xfe, 0x00, 0x00, 0x02, 0x00}
		go func() {
			_, _ = privateReadPkt(server)
			_, _ = server.Write(mysqlPacket(1, []byte{0x01}))
			_, _ = server.Write(mysqlPacket(2, nineByteFE)) // column def starting with 0xfe, len 9
			_, _ = server.Write(mysqlPacket(3, eof5))       // real column EOF
			_, _ = server.Write(mysqlPacket(4, nineByteFE)) // row 1 starting with 0xfe, len 9
			_, _ = server.Write(mysqlPacket(5, []byte{0x01, 'a'}))
			_, _ = server.Write(mysqlPacket(6, eof5)) // real row EOF
		}()
		rows, err := privateExec(context.Background(), client, "SELECT 1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if rows != 2 {
			t.Fatalf("expected 2 rows (including 9-byte 0xfe row), got %d", rows)
		}
	})
}
