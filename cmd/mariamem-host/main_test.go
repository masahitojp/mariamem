package main

import (
	"strings"
	"testing"
)

func TestSQLModeFlagDisallowedWithSharedAndSnapshotInfo(t *testing.T) {
	for _, flagArg := range []string{"--shared", "--snapshot-info"} {
		t.Run(flagArg, func(t *testing.T) {
			err := runArgs([]string{flagArg, "--sql-mode="})
			if err == nil {
				t.Fatalf("expected error combining %s with --sql-mode", flagArg)
			}
			if !strings.Contains(err.Error(), "--sql-mode cannot be combined") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
