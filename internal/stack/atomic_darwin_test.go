package stack

import (
	"errors"
	"os"
	"syscall"
	"testing"
)

func TestSyncDarwin(t *testing.T) {
	unsupported := &os.PathError{Op: "sync", Path: "stack", Err: syscall.ENOTTY}
	for _, tc := range []struct {
		name     string
		full     error
		fallback []error
		want     error
	}{
		{"full sync succeeded", nil, nil, nil},
		{"preserve write failure", syscall.EIO, nil, syscall.EIO},
		{"preserve invalid argument", syscall.EINVAL, nil, syscall.EINVAL},
		{"unsupported full sync", unsupported, []error{nil}, nil},
		{"interrupted fallback", unsupported, []error{syscall.EINTR, nil}, nil},
		{"failed fallback", unsupported, []error{syscall.EINTR, syscall.EIO}, syscall.EIO},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			err := syncDarwin(tc.full, func() error {
				if calls >= len(tc.fallback) {
					t.Fatal("unexpected fsync")
				}
				calls++
				return tc.fallback[calls-1]
			})
			if !errors.Is(err, tc.want) || calls != len(tc.fallback) {
				t.Fatalf("got %v after %d fsync calls, want %v after %d", err, calls, tc.want, len(tc.fallback))
			}
		})
	}
}
