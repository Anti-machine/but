package main

import (
	"errors"
	"fmt"
)

func main() {
	var choice int

	title := "but backup util"
	options := []string{
		"help",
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
		err := errors.New("invalid option")
		fmt.Println(err)
		return
	}

	fmt.Println("going to", options[choice-1]) // placeholder
}
