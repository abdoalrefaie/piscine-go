package main

import "github.com/01-edu/z01"

// Door represents a door with an open/close state.
type Door struct {
	state string
}

// PrintStr prints a string followed by a newline.
func PrintStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

// CloseDoor closes the door and prints a message.
func CloseDoor(ptrDoor *Door) bool {
	PrintStr("Door Closing...")
	ptrDoor.state = "CLOSE"
	return true
}

// OpenDoor opens the door and prints a message.
func OpenDoor(ptrDoor *Door) bool {
	PrintStr("Door Opening...")
	ptrDoor.state = "OPEN"
	return true
}

// IsDoorOpen checks if the door is open.
func IsDoorOpen(door *Door) bool {
	PrintStr("is the Door opened ?")
	return door.state == "OPEN"
}

// IsDoorClose checks if the door is closed.
func IsDoorClose(ptrDoor *Door) bool {
	PrintStr("is the Door closed ?")
	return ptrDoor.state == "CLOSE"
}

func main() {
	door := &Door{}

	OpenDoor(door)
	if IsDoorClose(door) {
		OpenDoor(door)
	}
	if IsDoorOpen(door) {
		CloseDoor(door)
	}
	if door.state == "OPEN" {
		CloseDoor(door)
	}
}
