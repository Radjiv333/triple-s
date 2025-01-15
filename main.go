package main

import (
	"flag"
	"fmt"
)

func main() {
	help := flag.Bool("help", false, "Provides helper text to the user about triple-s project")

	flag.Parse()

	if *help {
		fmt.Println("Simple Storage Service.\n\n**Usage:**\n\ttriple-s [-port <N>] [-dir <S>]\n\ttriple-s --help\n\n**Options:**\n- --help     Show this screen.\n- --port N   Port number\n- --dir S    Path to the directory")
	}
}
