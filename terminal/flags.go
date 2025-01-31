package config

import (
	"flag"
	"fmt"
	"log"
	"os"
)

var (
	Port = flag.Int("port", 8080, "")
	Dir  = flag.String("dir", "data", "")
	Help = flag.Bool("help", false, "")
)

func FlagHelp() {
	fmt.Println(`Simple Storage Service.

	**Usage:**
		triple-s [-port <N>] [-dir <S>]  
		triple-s --help
	
	**Options:**
	- --help     Show this screen.
	- --port N   Port number
	- --dir S    Path to the directory`)
}

func ErrorHandling() {
	if *Port < 1024 || *Port > 49151 {
		log.Fatal("Port out of range")
		os.Exit(1)
	}
	if _, err := os.Stat(*Dir); os.IsNotExist(err) {
		if err := os.MkdirAll(*Dir, os.ModePerm); err != nil {
			log.Fatalf("Error creating directory: %v", err)
		}
	}
	if *Dir == "" {
		log.Fatal("Directory path cannot be empty")
	}
}

func InitFlags() {
	flag.Parse()
	flag.Usage = FlagHelp
	if *Help {
		flag.Usage()
		os.Exit(0)
	}
	ErrorHandling()
}
