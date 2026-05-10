package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// TakeCommandInput prompts the user, waits for input until Enter is pressed,
// and then breaks and prints the entered command.
func TakeCommandInput(promptText string) string {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println(promptText)
	fmt.Print("> ")
	scanner.Scan()

	input := strings.TrimSpace(scanner.Text())
	fmt.Printf("User entered: %s\n", input)
	return input
}
