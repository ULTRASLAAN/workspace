package main

import (
	"fmt"

	Clean "workspace/Clean"

	CleanMyWorkspace "github.com/Mentor-Paris/CleanMyWorkspace"
)

func printWorkspace(ws *[][]*string) {
	if ws == nil || *ws == nil {
		fmt.Println("<workspace nil>")
		return
	}
	for _, row := range *ws {
		for _, cell := range row {
			if cell == nil {
				fmt.Print("|nil")
			} else {
				fmt.Printf("|%s", *cell)
			}
		}
		fmt.Println("|")
	}
}

func main() {
	workspace := CleanMyWorkspace.GenererateWorkSpace()

	fmt.Println("Souk initial:")
	printWorkspace(workspace)

	Clean.CleanWorkSpace(workspace)

	fmt.Println("\nSouk nettoyé:")
	printWorkspace(workspace)
}
