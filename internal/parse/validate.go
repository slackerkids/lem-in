package internal

import "fmt"

func invalidData(msg string) error {
	if msg == "" {
		return fmt.Errorf("ERROR: Invalid data format")
	}
	return fmt.Errorf("ERROR: invalid data format, %s", msg)
}
