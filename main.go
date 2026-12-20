package main

import (
	"fmt"
	"os"
	"os/exec"
)

func clsscrn() {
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
	var choice int
	var backups []backup

	title := "but backup util"
	options := []string{
		"list",
		"help",
		"exit",
	}

	fmt.Printf("%s\n\n", title)

	for i, option := range options {
		fmt.Printf("[%d] %s\n", i+1, option)
	}

	fmt.Print("\n> ")

	_, err := fmt.Scanln(&choice)
	if err != nil {
		clsscrn()
		fmt.Println("input error")
		main()
	}

	if choice < 1 || choice > len(options) {
		clsscrn()
		fmt.Println("input error")
		main()
	}

	switch choice {
	case 1:
		DisplayBackups(backups)
		main()
	case 2:
		help()
		main()
	case 3:
		return
	}
}
