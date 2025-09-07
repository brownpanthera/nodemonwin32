package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func commandLineArgs() {
	cmd := exec.Command("ls", "-a")
	output, err := cmd.Output()
	if err != nil {
		return
	}
	cleanOutput := strings.ReplaceAll(string(output), "\n", " ")
	cleanOutput = strings.TrimSpace(cleanOutput)
	fmt.Println(cleanOutput)
}
