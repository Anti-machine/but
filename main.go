package main

import "fmt"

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
		fmt.Println("invalid input:", err)
		return
	}

	if choice < 1 || choice > len(options) {
		fmt.Println("invalid option")
		return
	}

	switch choice {
	case 1:
		help()
	case 2:
		return
	}
}
