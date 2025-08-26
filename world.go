package main

import "fmt"

type World struct {
	GrassAreas []Area
	Size       int
}

type Area struct {
	X, Y, Width, Height int
}

func NewWorld() *World {
	return &World{
		Size: 10,
		GrassAreas: []Area{
			{X: 2, Y: 2, Width: 3, Height: 2},
			{X: 6, Y: 5, Width: 2, Height: 3},
			{X: 1, Y: 7, Width: 4, Height: 2},
		},
	}
}

func (w *World) IsGrassArea(x, y int) bool {
	for _, area := range w.GrassAreas {
		if x >= area.X && x < area.X+area.Width &&
			y >= area.Y && y < area.Y+area.Height {
			return true
		}
	}
	return false
}

func (w *World) ShowMap(playerX, playerY int) {
	fmt.Println("\nMap (P=Player, G=Grass, .=Path):")
	for y := 0; y < w.Size; y++ {
		for x := 0; x < w.Size; x++ {
			if x == playerX && y == playerY {
				fmt.Print("P ")
			} else if w.IsGrassArea(x, y) {
				fmt.Print("G ")
			} else {
				fmt.Print(". ")
			}
		}
		fmt.Println()
	}
}

func (w *World) GetRandomWildPokemon() *Pokemon {
	return GetRandomWildPokemon()
}