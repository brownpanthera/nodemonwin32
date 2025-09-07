//go:build windows

package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type FILENOTIFYINFORMATION struct {
	NextEntryOffset uint32
	Action          uint32
	FileNameLength  uint32
}

// parseFileNotify parses Windows file notification buffer and extracts file change events
func parseFileNotify(buf []byte) {
	offset := 0
	for {
		if offset+12 > len(buf) {
			break
		}

		fileNotification := FILENOTIFYINFORMATION{
			NextEntryOffset: binary.LittleEndian.Uint32(buf[offset : offset+4]),
			Action:          binary.LittleEndian.Uint32(buf[offset+4 : offset+8]),
			FileNameLength:  binary.LittleEndian.Uint32(buf[offset+8 : offset+12]),
		}

		nameBytes := buf[offset+12 : offset+12+int(fileNotification.FileNameLength)]
		fileName := windows.UTF16PtrToString((*uint16)(unsafe.Pointer(&nameBytes[0])))

		// Use platform-agnostic file filtering and handling
		if watchOnly(fileName) {
			handleFileChange(fileName, FileAction(fileNotification.Action))
		}

		// Move to next notification entry in the buffer (0 is last entry)
		if fileNotification.NextEntryOffset == 0 {
			break
		}
		offset += int(fileNotification.NextEntryOffset)
	}
}

// ReadDirectoryChangesW
func readChanges() {
	for {
		dirHandle := openDir()
		defer windows.CloseHandle(dirHandle)
		lpbuffer := make([]byte, 16000)
		var bytesReturned uint32
		err := windows.ReadDirectoryChanges(
			dirHandle,
			&lpbuffer[0],
			uint32(len(lpbuffer)),
			true,
			windows.FILE_NOTIFY_CHANGE_FILE_NAME|windows.FILE_NOTIFY_CHANGE_DIR_NAME|windows.FILE_NOTIFY_CHANGE_LAST_WRITE,
			&bytesReturned,
			(*windows.Overlapped)(nil),
			0,
		)
		if err != nil {
			fmt.Printf("dawg you deleted the dir!? bye. Stopping gomon...")
			time.Sleep(2 * time.Second)
			windows.SleepEx(200, false)
			return
		}

		raw := lpbuffer[:bytesReturned]
		parseFileNotify(raw)

		fmt.Printf("Directory change detected: Total Bytes:  %d\n", bytesReturned)
	}
}

// a handle for ReadDirectoryChangesW
func openDir() windows.Handle {
	filename := os.Args[1]
	dirName, _ := windows.UTF16PtrFromString(filename)
	fileHandle, err := windows.CreateFile(dirName,
		windows.FILE_LIST_DIRECTORY,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		log.Fatalf("Error Creating File: %v", err)
		return 0
	}
	return fileHandle
}
