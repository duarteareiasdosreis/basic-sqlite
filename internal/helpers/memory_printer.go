package helpers

import (
	"fmt"
)

// PrintMemoryDump takes a byte slice and returns a formatted string
// representing the memory dump in hexadecimal format.
func PrintMemoryDump(data []byte) string {
	var result string
	for i, b := range data {
		if i%16 == 0 {
			result += "\n"
		}
		result += fmt.Sprintf("%02X ", b)
	}
	return result
}
