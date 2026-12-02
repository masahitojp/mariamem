package nativewire

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/masahitojp/mariamem/internal/diagnostic"
)

const (
	maxSQLModeBytes          = 4096
	sqlModeRejectRetireGrace = 100 * time.Millisecond
)

var (
	forbiddenEffectiveSQLModes = map[string]bool{
		"ANSI_QUOTES":          true,
		"NO_BACKSLASH_ESCAPES": true,
		"ORACLE":               true,
		"EMPTY_STRING_IS_NULL": true,
	}
	forbiddenInputSQLModes = map[string]bool{
		"ANSI_QUOTES":          true,
		"NO_BACKSLASH_ESCAPES": true,
		"ORACLE":               true,
		"EMPTY_STRING_IS_NULL": true,
		"ANSI":                 true,
		"POSTGRESQL":           true,
		"MSSQL":                true,
		"DB2":                  true,
		"MAXDB":                true,
	}
)

// ValidateSQLMode checks the raw startup sql_mode string before launching a guest.
// Empty string clears all modes. Non-empty values must be comma-separated ASCII
// flag identifiers (^[A-Za-z][A-Za-z0-9_]*$ after trimming ASCII space/tab only).
func ValidateSQLMode(raw string) (string, error) {
	if len(raw) > maxSQLModeBytes {
		return "", fmt.Errorf("sql_mode exceeds %d bytes", maxSQLModeBytes)
	}
	if raw == "" {
		return "", nil
	}
	parts := strings.Split(raw, ",")
	tokens := make([]string, 0, len(parts))
	for _, part := range parts {
		tok := strings.Trim(part, " \t")
		if tok == "" {
			return "", errors.New("sql_mode contains an empty flag")
		}
		if !isSQLModeIdentifier(tok) {
			return "", fmt.Errorf("invalid sql_mode flag %q", tok)
		}
		upper := strings.ToUpper(tok)
		if forbiddenInputSQLModes[upper] {
			return "", fmt.Errorf("unsupported sql_mode flag %q", upper)
		}
		tokens = append(tokens, upper)
	}
	return strings.Join(tokens, ","), nil
}

func isSQLModeIdentifier(s string) bool {
	if len(s) == 0 {
		return false
	}
	c0 := s[0]
	if !((c0 >= 'A' && c0 <= 'Z') || (c0 >= 'a' && c0 <= 'z')) {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

func checkEffectiveSQLMode(effective string) error {
	if effective == "" {
		return nil
	}
	for _, part := range strings.Split(effective, ",") {
		upper := strings.ToUpper(strings.Trim(part, " \t"))
		if forbiddenEffectiveSQLModes[upper] {
			return fmt.Errorf("unsupported effective sql_mode flag %q", upper)
		}
	}
	return nil
}

func decodeLenEncString(p []byte) (string, error) {
	if len(p) == 0 {
		return "", errors.New("empty result row")
	}
	switch {
	case p[0] == 0x00:
		return "", nil
	case p[0] <= 0xfa:
		n := int(p[0])
		if len(p) < 1+n {
			return "", errors.New("truncated 1-byte length-encoded string")
		}
		return string(p[1 : 1+n]), nil
	case p[0] == 0xfb:
		return "", errors.New("unexpected NULL sql_mode")
	case p[0] == 0xfc:
		if len(p) < 3 {
			return "", errors.New("truncated 2-byte length-encoded string header")
		}
		n := int(binary.LittleEndian.Uint16(p[1:3]))
		if len(p) < 3+n {
			return "", errors.New("truncated 2-byte length-encoded string")
		}
		return string(p[3 : 3+n]), nil
	case p[0] == 0xfd:
		if len(p) < 4 {
			return "", errors.New("truncated 3-byte length-encoded string header")
		}
		n := int(p[1]) | int(p[2])<<8 | int(p[3])<<16
		if len(p) < 4+n {
			return "", errors.New("truncated 3-byte length-encoded string")
		}
		return string(p[4 : 4+n]), nil
	default:
		return "", fmt.Errorf("unsupported length-encoded string prefix 0x%02x", p[0])
	}
}

// privateQueryScalar executes a text COM_QUERY returning one single-column row,
// decodes its length-encoded string value, and drains the row-terminating EOF packet.
func privateQueryScalar(_ context.Context, c net.Conn, sql string) (string, error) {
	payload := make([]byte, 1+len(sql))
	payload[0] = 0x03
	copy(payload[1:], sql)
	if err := privateWritePkt(c, 0, payload); err != nil {
		return "", err
	}
	first, err := privateReadPkt(c)
	if err != nil {
		return "", err
	}
	if len(first) == 0 {
		return "", errors.New("empty query reply")
	}
	if first[0] == 0xff {
		return "", privateParseErr(first)
	}
	if first[0] == 0x00 {
		return "", errors.New("unexpected OK packet for scalar query")
	}
	// Drain column definitions until intermediate EOF.
	for {
		p, err := privateReadPkt(c)
		if err != nil {
			return "", err
		}
		if len(p) > 0 && p[0] == 0xff {
			return "", privateParseErr(p)
		}
		if len(p) < 9 && len(p) > 0 && p[0] == 0xfe {
			break
		}
	}
	// Read single data row and drain trailing EOF.
	var value string
	gotRow := false
	for {
		p, err := privateReadPkt(c)
		if err != nil {
			return "", err
		}
		if len(p) > 0 && p[0] == 0xff {
			return "", privateParseErr(p)
		}
		if len(p) < 9 && len(p) > 0 && p[0] == 0xfe {
			break
		}
		if !gotRow {
			value, err = decodeLenEncString(p)
			if err != nil {
				return "", err
			}
			gotRow = true
		}
	}
	if !gotRow {
		return "", errors.New("scalar query returned no rows")
	}
	return value, nil
}

// openPrivateSessionContext opens an internal session whose handshake, I/O, and
// retire wait are all bounded by ctx.
func (r *Backend) openPrivateSessionContext(ctx context.Context, dbName string) (net.Conn, key, func(context.Context) error, func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, key{}, nil, nil, err
	}
	r.mu.Lock()
	if r.stopping || r.consumed || r.failure != nil {
		r.mu.Unlock()
		return nil, key{}, nil, nil, ErrClosed
	}
	client, server := net.Pipe()
	s, err := r.reserveLocked(server)
	if err != nil {
		r.mu.Unlock()
		_ = client.Close()
		_ = server.Close()
		if errors.Is(err, ErrExhausted) {
			go r.fail(err)
		}
		return nil, key{}, nil, nil, err
	}
	k := s.id
	r.wg.Add(1)
	r.mu.Unlock()

	go func() { defer r.wg.Done(); r.attach(s) }()

	stopCancel := context.AfterFunc(ctx, func() { _ = client.Close() })

	waitRetiredCtx := func(waitCtx context.Context) error {
		for {
			r.mu.Lock()
			_, stillPresent := r.sessions[k]
			if !stillPresent {
				r.mu.Unlock()
				return nil
			}
			if r.failure != nil {
				err := r.failure
				r.mu.Unlock()
				return err
			}
			if r.disconnectChanged == nil {
				r.disconnectChanged = make(chan struct{})
			}
			ch := r.disconnectChanged
			r.mu.Unlock()
			select {
			case <-ch:
			case <-r.failed:
				return r.Failure()
			case <-r.done:
				if err := r.Failure(); err != nil {
					return err
				}
				return errors.New("runtime ended before session retired")
			case <-waitCtx.Done():
				return waitCtx.Err()
			}
		}
	}

	if err := privateHandshake(ctx, client, dbName); err != nil {
		stopCancel()
		_ = client.Close()
		if ctx.Err() != nil {
			return nil, key{}, nil, nil, ctx.Err()
		}
		return nil, key{}, nil, nil, err
	}
	return client, k, waitRetiredCtx, func() { stopCancel() }, nil
}

func (r *Backend) configureSQLMode(ctx context.Context, canonical string) error {
	conn, _, waitRetiredCtx, stopCancel, err := r.openPrivateSessionContext(ctx, "")
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("configure sql_mode open: %w", err)
	}
	defer stopCancel()

	closeGracefully := func() {
		retireCtx, cancel := context.WithTimeout(ctx, sqlModeRejectRetireGrace)
		defer cancel()
		stopRetire := context.AfterFunc(retireCtx, func() { _ = conn.Close() })
		defer stopRetire()
		_ = privateWritePkt(conn, 0, []byte{0x01})
		_ = conn.Close()
		_ = waitRetiredCtx(retireCtx)
	}

	if _, err := privateExec(ctx, conn, "SET GLOBAL sql_mode='"+canonical+"'"); err != nil {
		var mErr *privateMySQLError
		if errors.As(err, &mErr) {
			closeGracefully()
			return diagnostic.Wrap("invalid_options", "sql_mode", fmt.Errorf("invalid sql_mode: %w", err))
		}
		_ = conn.Close()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("configure sql_mode: %w", err)
	}

	effective, err := privateQueryScalar(ctx, conn, "SELECT @@GLOBAL.sql_mode")
	if err != nil {
		var mErr *privateMySQLError
		if errors.As(err, &mErr) {
			closeGracefully()
			return diagnostic.Wrap("invalid_options", "sql_mode", fmt.Errorf("read effective sql_mode: %w", err))
		}
		_ = conn.Close()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("read effective sql_mode: %w", err)
	}
	if err := checkEffectiveSQLMode(effective); err != nil {
		closeGracefully()
		return diagnostic.Wrap("invalid_options", "sql_mode", err)
	}

	qErr := privateWritePkt(conn, 0, []byte{0x01})
	cErr := conn.Close()
	if qErr != nil || cErr != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("configure sql_mode close: %w", errors.Join(qErr, cErr))
	}
	return waitRetiredCtx(ctx)
}
