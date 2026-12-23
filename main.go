package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"bufio"
	"strconv"
)

// A wrapper to run the 'clear' command; clear the display.
func clearScreen() {
	cmd := exec.Command("clear")
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func help() {
	fmt.Println("usage:")
	fmt.Println("\tinput the command\n\tnumber to run the\n\tcommand listed\n\tnext to it")
	fmt.Println("\ncommands:")
	fmt.Println("\thelp\thelp page")
}

func main() {
	title   := "\nbut backup util"
	options := []string{"list", "help", "exit", "new backup", "delete backup"}

	for {
		fmt.Printf("%s\n\n", title)
		for i, option := range options {
			fmt.Printf("[%d] %s\n", i+1, option)
		}

		fmt.Print("\n> ")

		var choice int
		if _, err := fmt.Scanln(&choice); err != nil ||
		choice < 1 || choice > len(options) {
			clearScreen()
			fmt.Println("input error")
			continue
		}

		switch choice {
		case 1:
			DisplayBackups()
		case 2:
			help()
		case 3:
			return
		case 4:
			fmt.Println("Directory to backup:")

			reader  := bufio.NewReader(os.Stdin)
			path, _ := reader.ReadString('\n')
			path     = strings.TrimSpace(path)

			NewBackup(path)
		case 5:
			backups := GetBackups()
			if len(backups) == 0 {
				fmt.Println("no backups found; you have no backups.")
				continue
			}

			// Format: id, backup-name
			// This will be used for the input lookup later; the user inputs a number that corresponds to a path.
			var backupsTable = make(map[int]string)

			// Print each backup and, while we're at it, populate the backupsTable.
			fmt.Println("Backups:")
			var index int
			for _, backup := range backups {
				index += 1
				fmt.Printf("\t[%d] - %s\n", index, backup)
				backupsTable[index] = backup
			}

			fmt.Println("Backup to delete:")

			reader  := bufio.NewReader(os.Stdin)
			id, _   := reader.ReadString('\n')
			id       = strings.TrimSpace(id)

			var intId, err = strconv.Atoi(id)

			if err != nil {
				fmt.Println("Something went wrong")
			}

			var path, ok = backupsTable[intId]

			if !ok {
				fmt.Println("That is not a valid id — no backup corresponds to it.")
				continue
			}

			DeleteBackup(path)
		}
	}
}
