//go:build windows

package evidence

import (
	"context"
	"testing"
	"time"
)

// A scanner that times out takes the children it started down with it. The
// child here is ping, holding the shared stdout pipe open: if only cmd.exe
// were killed, Wait would block on that pipe until waitDelay ran out.
func TestTimeoutEndsTheScannersChildren(t *testing.T) {
	s := &session{temp: t.TempDir()}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	start := time.Now()
	result := s.execute(ctx, t.TempDir(), nil, nil, "cmd.exe", "/c", "ping -n 30 127.0.0.1")
	elapsed := time.Since(start)

	if !result.timedOut {
		t.Fatalf("expected a timeout, got exit %d (err %v)", result.exitCode, result.err)
	}
	if elapsed >= waitDelay {
		t.Fatalf("run took %v: a child survived the timeout and held stdout until waitDelay (%v)", elapsed, waitDelay)
	}
}
