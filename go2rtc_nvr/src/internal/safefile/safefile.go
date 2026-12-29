// Package safefile replaces small files as a whole, so that a crash or a full
// disk leaves the old content and never a half of the new one.
package safefile

import (
	"os"
)

// Temp is what the name of a file that is not finished ends with.
const Temp = ".tmp"

// Write replaces the file. After a power loss it may be the old one.
func Write(name string, data []byte, perm os.FileMode) error {
	return WriteTo(name, perm, whole(data))
}

// WriteSync also waits until the data are on the disk.
func WriteSync(name string, data []byte, perm os.FileMode) error {
	return WriteTo(name, perm, func(f *os.File) error {
		if err := whole(data)(f); err != nil {
			return err
		}
		return f.Sync()
	})
}

func whole(data []byte) func(f *os.File) error {
	return func(f *os.File) error { _, err := f.Write(data); return err }
}

// WriteTo replaces the file by what fill writes.
func WriteTo(name string, perm os.FileMode, fill func(f *os.File) error) error {
	f, err := os.OpenFile(name+Temp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	err = fill(f)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(name+Temp, name)
	}
	if err != nil {
		_ = os.Remove(name + Temp)
	}
	return err
}
