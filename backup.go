package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"os"
	"os/exec"
	"time"
)

var homeDir, _ = os.UserHomeDir()
var backupsPath = filepath.Join(homeDir, "but", "backups")

// Create the backups directory (~/but/backups) if it doesn't exist
func checkBackupsDir() error {
    info, err := os.Stat(backupsPath)
    if err == nil {
        if !info.IsDir() {
            return fmt.Errorf("%s exists but is not a directory", backupsPath)
        }
        return nil
    }
    if os.IsNotExist(err) {
        return os.MkdirAll(backupsPath, 0755)
    }
    return err
}

// Get the size of a directory in KB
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

// Return a list of all backups in the backups directory
func GetBackups() []string {
	err := checkBackupsDir()
	if err != nil {
		fmt.Println("error checking backups directory:", err)
		return nil
	}

	paths, err := filepath.Glob(filepath.Join(backupsPath, "*.zip"))
	if err != nil {
		fmt.Println("error getting backups:", err)
		return nil
	}

	var backups []string
	for _, path := range paths {
		backups = append(backups, filepath.Base(path))
	}

	return backups
}

func backupExists(name string) bool {
	var backups = GetBackups()
	for _, backup := range backups {
		if backup == name {
			return true
		}
	}

	return false
}

/// End utility functions

// Create a new backup
func NewBackup(path string) {
	err := checkBackupsDir()
	if err != nil {
		fmt.Println("error checking backups directory:", err)
		return
	}

	// TODO: check if the given path exists, is a directory, and isn't empty

	var name       = filepath.Base(path)
	var timestamp  = time.Now().Format("20060102")
	var backupName = fmt.Sprintf("%s_%s.zip", name, timestamp)

	cmd := exec.Command("zip", "-r", filepath.Join(backupsPath, backupName), path)
	err = cmd.Run()
	if err != nil {
		fmt.Println("error creating backup:", err)
		return
	}

	fmt.Println("Successfully created backup:", backupName)
}

func DeleteBackup(name string) {
	err := checkBackupsDir()
	if err != nil {
		fmt.Println("error checking backups directory:", err)
		return
	}

	// Check if the backup exists
	if !backupExists(name) {
		fmt.Println("backup does not exist:", name)
		return
	}

	err = os.Remove(filepath.Join(backupsPath, name))
	if err != nil {
		fmt.Println("error deleting backup:", err)
		return
	}

	fmt.Println("Successfully deleted backup:", name)
}

// Print each backup in the backups directory
func DisplayBackups() {
	var backups []string
	backups = GetBackups()

	if len(backups) == 0 {
		fmt.Println("no backups found; you have no backups.")
		return
	}

	lastPos := len(backups) - 1

	fmt.Println("backups:")

	for n := 0; n <= lastPos; n++ {
		var name      = backups[n]
		var size, err = getSize(filepath.Join(backupsPath, name))

		if err != nil {
			fmt.Println("error getting size of backup:", err)
			continue
		}

		fmt.Printf("\t[%v KB] %v\n", size, name)
	}
}
