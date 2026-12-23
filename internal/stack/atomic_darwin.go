package stack

import (
	"errors"
	"os"
	"syscall"
)

func syncFile(f *os.File) error {
	return syncDarwin(f.Sync(), func() error {
		conn, err := f.SyscallConn()
		if err != nil {
			return err
		}
		var syncErr error
		if err := conn.Control(func(fd uintptr) {
			syncErr = syscall.Fsync(int(fd))
		}); err != nil {
			return err
		}
		if syncErr != nil {
			return &os.PathError{Op: "sync", Path: f.Name(), Err: syncErr}
		}
		return nil
	})
}

// File.Sync requests F_FULLFSYNC on macOS. Go already falls back to fsync
// for ENOTSUP, but some virtio-fs mounts report ENOTTY instead.
func syncDarwin(err error, fsync func() error) error {
	if !errors.Is(err, syscall.ENOTTY) {
		return err
	}
	for {
		err = fsync()
		if !errors.Is(err, syscall.EINTR) {
			return err
		}
	}
}
