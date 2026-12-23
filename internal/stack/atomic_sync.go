//go:build !darwin

package stack

import "os"

func syncFile(f *os.File) error {
	return f.Sync()
}
