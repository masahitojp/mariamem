//go:build integration

package gointegration

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

// A client that received the LOCAL file request and then vanished without
// sending file data leaves only its own session behind. Upstream MariaDB
// discards that exchange and keeps the instance and other sessions usable.
func TestLocalInfilePeerVanishesAfterFileRequest(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db, peer := localDB(t, ctx)
	localExec(t, ctx, peer, "CREATE TABLE local_items(id INT PRIMARY KEY, name VARCHAR(64)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4")
	localExec(t, ctx, peer, "SET GLOBAL local_infile=1")

	// The client advertises CLIENT_LOCAL_FILES so the server sends the file
	// request, then disappears without answering it.
	raw := rawHandshakeSession(t, db.ConnectionInfo().Port, 1|8|128|512|32768|524288)
	reply := localWireQuery(t, raw, strings.Replace(localLoadSQL, "?", "'vanished.csv'", 1))
	if len(reply) == 0 || reply[0] != 0xfb {
		t.Fatalf("expected a LOCAL file request, got %x", reply)
	}
	if tcp, ok := raw.(*net.TCPConn); ok {
		_ = tcp.SetLinger(0)
	}
	_ = raw.Close()

	deadline := time.Now().Add(10 * time.Second)
	for {
		if err := db.Err(); err != nil {
			t.Fatalf("instance failed after a peer vanished: %v\nlogs:\n%s", err, db.Logs())
		}
		if localScalar(t, ctx, peer, "SELECT COUNT(*) FROM information_schema.PROCESSLIST") == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("vanished session did not retire\nlogs:\n%s", db.Logs())
		}
		time.Sleep(20 * time.Millisecond)
	}
	localRows(t, ctx, peer)
	localRows(t, ctx, localConnect(t, ctx, db))
	if err := db.Err(); err != nil {
		t.Fatalf("instance failed after retirement: %v", err)
	}
}
