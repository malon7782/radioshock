package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	world := NewWorld()
	scanner := bufio.NewScanner(os.Stdin)

	for !world.GameOver {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		HandleCommand(world, input)
	}
}
