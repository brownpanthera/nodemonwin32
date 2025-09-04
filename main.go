package main

import (
	"encoding/binary"
	"fmt"
	"log"

	"golang.org/x/sys/windows"
)

type FILENOTIFYINFORMATION struct {
	NextEntryOffset uint32
	Action          uint32
	FileNameLength  uint32
}

// Parse Windows file notification buffer and extract file change events
func parseFileNotify(buf []byte) {
	offset := 0
	for {
		if offset+12 > len(buf) {
			break
		}
		Filenotification := FILENOTIFYINFORMATION{
			NextEntryOffset: binary.LittleEndian.Uint32(buf[offset : offset+4]),
			Action:          binary.LittleEndian.Uint32(buf[offset+4 : offset+8]),
			FileNameLength:  binary.LittleEndian.Uint32(buf[offset+8 : offset+12]),
		}
		nameBytes := buf[offset+12 : offset+12+int(Filenotification.FileNameLength)]
		// TODO: Convert UTF-16 bytes to proper string (currently using string() which may corrupt UTF-16)

		switch Filenotification.Action {
		case 1:
			fmt.Printf("%s is added\n", string(nameBytes))
		case 2:
			fmt.Printf("%s is deleted\n", string(nameBytes))
		case 3:
			fmt.Printf("%s updated\n", string(nameBytes))
		case 4:
			fmt.Printf("%s is renamed and this is new name\n", string(nameBytes))
		case 5:
			fmt.Printf("%s is renamed with old name\n", string(nameBytes))
		}

		// Move to next notification entry in the buffer (0 is last entry)
		if Filenotification.NextEntryOffset == 0 {
			break
		}
		offset += int(Filenotification.NextEntryOffset)
	}
}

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
			log.Fatalf("Error reading directory changes: %v\n", err)
			return
		}

		raw := lpbuffer[:bytesReturned]
		parseFileNotify(raw)
		// offset := 0
		// raw := lpbuffer[:bytesReturned]
		// took := &windows.FileNotifyInformation{NextEntryOffset: 0, Action: windows.FILE_ACTION_ADDED, FileNameLength: 12, FileName: 1}
		// took := lpbuffer[:bytesReturned]
		// offset := took[0:4]
		// fmt.Println("size of offset: ", len(offset))
		// action := took[4:8]
		// fileLen := took[8:12]
		// name := took[12:]
		// fmt.Println(offset)
		// fmt.Println(action)
		// fmt.Println(binary.LittleEndian.Uint32(fileLen))
		// fmt.Println(string(name))
		// fmt.Println(lpbuffer[:bytesReturned])
		// fmt.Println(lpbuffer)
		// fmt.Println(string(lpbuffer[:bytesReturned]))

		fmt.Printf("Directory change detected: Total Bytes:  %d\n", bytesReturned)
	}
}

func openDir() windows.Handle {
	dirName, _ := windows.UTF16PtrFromString(".")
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

func main() {
	fmt.Println("starting monitoring...")
	readChanges()
}
