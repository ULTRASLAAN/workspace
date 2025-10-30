package main

import (
	"fmt"

	Clean "workspace/Clean"

	CleanMyWorkspace "github.com/Mentor-Paris/CleanMyWorkspace"
)

// printWorkspace affiche la grille sous forme de lignes
// Chaque valeur est encadrée par des pipes: |val|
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
	// Partie 1: Génération du souk (workspace)
	workspace := CleanMyWorkspace.GenererateWorkSpace()

	fmt.Println("Souk initial:")
	printWorkspace(workspace)

	// Partie 2 & 3: Nettoyage et ré-affichage
	Clean.CleanWorkSpace(workspace)

	fmt.Println("\nSouk nettoyé:")
	printWorkspace(workspace)
}
