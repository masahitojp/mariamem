//go:build integration

package gointegration_test

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mariamem"
)

func TestEngineIndependentStatTablesAndForkInheritance(t *testing.T) {
	if os.Getenv("MARIAMEM_TEST_DEFAULT") != "1" {
		t.Skip("set MARIAMEM_TEST_DEFAULT=1 for generated-Go integration")
	}
	ctx := context.Background()
	db, err := mariamem.Start(ctx, mariamem.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	conn, err := sql.Open("mysql", db.DSN())
	if err != nil {
		t.Fatal(err)
	}
	var mode string
	if err := conn.QueryRowContext(ctx, "SELECT @@SESSION.use_stat_tables").Scan(&mode); err != nil {
		t.Fatal(err)
	}
	if mode != "PREFERABLY_FOR_QUERIES" {
		t.Fatalf("use_stat_tables = %q, want PREFERABLY_FOR_QUERIES", mode)
	}

	// Fresh startup has all three standard stat tables ready (no 1146).
	for _, tbl := range []string{"table_stats", "column_stats", "index_stats"} {
		var n int
		if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM mysql."+tbl).Scan(&n); err != nil {
			t.Fatalf("Fresh mysql.%s query failed: %v", tbl, err)
		}
		if n != 0 {
			t.Fatalf("Fresh mysql.%s count = %d, want 0", tbl, n)
		}
	}

	// ANALYZE TABLE ... PERSISTENT FOR ALL persists stats into all 3 tables.
	setup := []string{
		"CREATE TABLE products (id INT PRIMARY KEY, sku VARCHAR(32) NOT NULL, stock INT NOT NULL, KEY idx_sku (sku)) ENGINE=InnoDB",
		"INSERT INTO products VALUES (1, 'A1', 10), (2, 'A2', 20), (3, 'A3', 30)",
		"ANALYZE TABLE products PERSISTENT FOR ALL",
	}
	for _, q := range setup {
		if _, err := conn.ExecContext(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	countStat := func(c *sql.DB, tbl, target string) int {
		t.Helper()
		var n int
		if err := c.QueryRowContext(ctx, "SELECT COUNT(*) FROM mysql."+tbl+" WHERE db_name='test' AND table_name=?", target).Scan(&n); err != nil {
			t.Fatalf("mysql.%s (%s): %v", tbl, target, err)
		}
		return n
	}
	if n := countStat(conn, "table_stats", "products"); n != 1 {
		t.Fatalf("table_stats(products) = %d, want 1", n)
	}
	if n := countStat(conn, "column_stats", "products"); n != 3 {
		t.Fatalf("column_stats(products) = %d, want 3", n)
	}
	if n := countStat(conn, "index_stats", "products"); n == 0 {
		t.Fatalf("index_stats(products) = %d, want >0", n)
	}

	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.WaitDisconnected(ctx); err != nil {
		t.Fatal(err)
	}
	snap, err := db.Snapshot(ctx, mariamem.SnapshotOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer snap.Close()

	// Forked children inherit persisted stats and remain isolated from each other.
	child1, err := snap.Fork(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer child1.Close()
	child2, err := snap.Fork(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer child2.Close()

	c1, err := sql.Open("mysql", child1.DSN())
	if err != nil {
		t.Fatal(err)
	}
	defer c1.Close()
	c2, err := sql.Open("mysql", child2.DSN())
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Close()

	if n := countStat(c1, "table_stats", "products"); n != 1 {
		t.Fatalf("child1 inherited table_stats(products) = %d, want 1", n)
	}
	if _, err := c1.ExecContext(ctx, "SET SESSION use_stat_tables=NEVER"); err != nil {
		t.Fatal(err)
	}
	if _, err := c1.ExecContext(ctx, "UPDATE products SET stock = stock - 1 WHERE id = 1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c1.ExecContext(ctx, "SET SESSION use_stat_tables=PREFERABLY"); err != nil {
		t.Fatal(err)
	}
	if _, err := c1.ExecContext(ctx, "CREATE TABLE child_only (id INT PRIMARY KEY) ENGINE=InnoDB"); err != nil {
		t.Fatal(err)
	}
	if _, err := c1.ExecContext(ctx, "INSERT INTO child_only VALUES (1)"); err != nil {
		t.Fatal(err)
	}
	if _, err := c1.ExecContext(ctx, "ANALYZE TABLE child_only PERSISTENT FOR ALL"); err != nil {
		t.Fatal(err)
	}
	if n := countStat(c1, "table_stats", "child_only"); n != 1 {
		t.Fatalf("child1 table_stats(child_only) = %d, want 1", n)
	}
	if n := countStat(c2, "table_stats", "child_only"); n != 0 {
		t.Fatalf("child2 saw child1 stats: %d", n)
	}
	if n := countStat(c2, "table_stats", "products"); n != 1 {
		t.Fatalf("child2 inherited table_stats(products) = %d, want 1", n)
	}
}
