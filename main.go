package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: gomon <file/dir>")
		return
	}
	fmt.Println("starting monitoring...")
	commandLineArgs()
	readChanges()
}
