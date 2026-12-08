package serveropt

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

const (
	// KeyInnoDBSnapshotIsolation controls MariaDB's innodb_snapshot_isolation variable.
	KeyInnoDBSnapshotIsolation = "innodb_snapshot_isolation"
)

type spec struct {
	cnfKey    string
	normalize func(string) (string, error)
}

var allowlist = map[string]spec{
	KeyInnoDBSnapshotIsolation: {
		cnfKey:    "innodb-snapshot-isolation",
		normalize: normalizeOnOff,
	},
}

func normalizeOnOff(raw string) (string, error) {
	if hasControlOrOuterSpace(raw) {
		return "", fmt.Errorf("value must be ON or OFF")
	}
	switch strings.ToUpper(raw) {
	case "ON":
		return "ON", nil
	case "OFF":
		return "OFF", nil
	default:
		return "", fmt.Errorf("value %q must be ON or OFF", raw)
	}
}

func hasControlOrOuterSpace(s string) bool {
	if s == "" || strings.TrimSpace(s) != s {
		return true
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

// NormalizeKey canonicalizes a server option key (ASCII lowercase, '-' to '_').
// It rejects empty keys, outer whitespace, and control characters.
func NormalizeKey(raw string) (string, error) {
	if hasControlOrOuterSpace(raw) {
		return "", fmt.Errorf("invalid server option key %q", raw)
	}
	return strings.ToLower(strings.ReplaceAll(raw, "-", "_")), nil
}

// Normalize validates, canonicalizes, and defensively clones a server options map.
// It returns nil for an empty map. Duplicate keys after canonicalization are rejected.
func Normalize(in map[string]string) (map[string]string, error) {
	if len(in) == 0 {
		return nil, nil
	}
	// Iterate in deterministic key order so error reporting is stable.
	rawKeys := make([]string, 0, len(in))
	for k := range in {
		rawKeys = append(rawKeys, k)
	}
	slices.Sort(rawKeys)

	out := make(map[string]string, len(in))
	for _, rawKey := range rawKeys {
		key, err := NormalizeKey(rawKey)
		if err != nil {
			return nil, err
		}
		sp, ok := allowlist[key]
		if !ok {
			return nil, fmt.Errorf("unsupported server option %q", rawKey)
		}
		if _, exists := out[key]; exists {
			return nil, fmt.Errorf("duplicate server option %q", key)
		}
		val, err := sp.normalize(in[rawKey])
		if err != nil {
			return nil, fmt.Errorf("invalid value for server option %q: %w", key, err)
		}
		out[key] = val
	}
	return out, nil
}

// Clone returns a defensive copy of a normalized server options map (or nil if empty).
func Clone(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	return maps.Clone(in)
}

// RenderMyCnf renders the per-instance etc/my.cnf content.
// When normalized is empty, the output is byte-identical to the historical default.
func RenderMyCnf(normalized map[string]string) []byte {
	var extra strings.Builder
	if len(normalized) > 0 {
		keys := make([]string, 0, len(normalized))
		for k := range normalized {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			sp, ok := allowlist[k]
			if !ok {
				continue
			}
			val, err := sp.normalize(normalized[k])
			if err != nil {
				continue
			}
			extra.WriteString(sp.cnfKey)
			extra.WriteByte('=')
			extra.WriteString(val)
			extra.WriteByte('\n')
		}
	}
	extraLines := extra.String()
	var b strings.Builder
	b.WriteString("[server]\ninnodb-buffer-pool-load-at-startup=OFF\n")
	b.WriteString(extraLines)
	b.WriteString("[embedded]\ninnodb-buffer-pool-load-at-startup=OFF\n")
	b.WriteString(extraLines)
	return []byte(b.String())
}
