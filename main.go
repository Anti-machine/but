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
	fmt.Println("input the command\nnumber to run the\ncommand listed\nnext to it\n")
	fmt.Println("commands:")
	fmt.Println("help\thelp page")
}

func main() {
	var choice int

	title := "but backup util"
	options := []string{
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
		help()
		main()
	case 2:
		return
	}
}
