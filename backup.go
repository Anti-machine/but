package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
)

type backup struct {
	name string
	path string // full path
	size int64  // kilobytes
}

func getSize(path string) (int64, error) {
	var size int64

	err := filepath.WalkDir(path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			info, err := d.Info()
			if err != nil {
				return err
			}

			size += info.Size()
		}

		return nil
	})

	return size / 1024, err
}

func newBackup(backups []backup, thisBackup backup) ([]backup, error) {
	size, err := getSize(thisBackup.path)
	if err != nil {
		return backups, err
	}

	thisBackup.size = size
	backups = append(backups, thisBackup)

	return backups, nil
}

func deleteBackup(backups []backup, pos int) []backup {
	if pos < 0 || pos >= len(backups) {
		return backups
	}

	result := make([]backup, 0, len(backups)-1)
	result = append(result, backups[:pos]...)
	result = append(result, backups[pos+1:]...)
	return result
}

func DisplayBackups(backups []backup) {
	lastPos := len(backups) - 1

	fmt.Println("backups:")

	for n := 0; n <= lastPos; n++ {
		fmt.Printf("\t[%v KB] %v\n", backups[n].size, backups[n].name)
	}
}
