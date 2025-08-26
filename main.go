package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	game := NewGame()
	scanner := bufio.NewScanner(os.Stdin)
	
	fmt.Println("=== POKEMON GAME ===")
	fmt.Println("Commands: move [up/down/left/right], battle, status, quit")
	
	for {
		fmt.Printf("\n> ")
		if !scanner.Scan() {
			break
		}
		
		input := strings.TrimSpace(scanner.Text())
		if input == "quit" {
			break
		}
		
		game.ProcessCommand(input)
	}
}