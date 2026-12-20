package main

import "fmt"

func help() {
	fmt.Println("usage:")
	fmt.Println("input the command\nnumber to run the\ncommand listed\nnext to it\n")
	fmt.Println("commands:")
	fmt.Println("help\thelp page")
	fmt.Println("----------------")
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
		fmt.Println("----------------")
		main()
	}

	if choice < 1 || choice > len(options) {
		fmt.Println("----------------")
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
