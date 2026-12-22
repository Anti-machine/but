package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"bufio"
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
	options := []string{"list", "help", "exit", "new backup"}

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
		}
	}
}
