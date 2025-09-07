package main

import (
	"fmt"
	"strings"
)

// FileAction for different file system actions
type FileAction uint32

const (
	FileActionAdded      FileAction = 1
	FileActionDeleted    FileAction = 2
	FileActionModified   FileAction = 3
	FileActionRenamedOld FileAction = 4
	FileActionRenamedNew FileAction = 5
)

// filtering files
func watchOnly(fileName string) bool {
	// Skip .git files
	if strings.Contains(fileName, ".git") {
		return false
	}

	// For now only watch .go files
	return strings.HasSuffix(fileName, ".go")
}

// file change events
func handleFileChange(fileName string, action FileAction) {
	switch action {
	case FileActionAdded:
		fmt.Printf("%s is added\n", fileName)
	case FileActionDeleted:
		fmt.Printf("%s is deleted\n", fileName)
	case FileActionModified:
		fmt.Printf("%s updated\n", fileName)
		// TODO: build/restart logic here
	case FileActionRenamedNew:
		fmt.Printf("%s is renamed (new name)\n", fileName)
	case FileActionRenamedOld:
		fmt.Printf("%s is renamed (old name)\n", fileName)
	default:
		fmt.Printf("%s - unknown action: %d\n", fileName, action)
	}
}
