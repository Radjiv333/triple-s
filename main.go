package main

import (
	"fmt"
	"net/http"
)

func hello(w http.ResponseWriter, req *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "hello\n")
}

func headers(w http.ResponseWriter, req *http.Request) {
	w.WriteHeader(http.StatusOK)
	for name, headers := range req.Header {
		for _, h := range headers {
			fmt.Fprintf(w, "%v: %v\n", name, h)
		}
	}
}


func main() {
	http.HandleFunc("/hello", hello)
	http.HandleFunc("/headers", headers)

	// Start the server and listen on port 8090
	fmt.Println("Server starting on :8090...")
	err := http.ListenAndServe(":8090", nil)
	if err != nil {
		// Handle error if server cannot start
		fmt.Println("Error starting server:", err)
	}
}

// help := flag.Bool("help", false, "Provides helper text to the user about triple-s project")

// flag.Parse()

// if *help {
// 	fmt.Println("Simple Storage Service.\n\n**Usage:**\n\ttriple-s [-port <N>] [-dir <S>]\n\ttriple-s --help\n\n**Options:**\n- --help     Show this screen.\n- --port N   Port number\n- --dir S    Path to the directory")
// }
