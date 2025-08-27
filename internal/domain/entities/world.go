package entities

import (
	"fmt"
	"math/rand"
	"time"
)

type Area struct {
	X, Y, Width, Height int
}

type World struct {
	GrassAreas     map[string]Area
	GeneratedChunks map[string]bool
	Seed           int64
	MinX, MaxX     int
	MinY, MaxY     int
}

func NewWorld() *World {
	return NewProceduralWorld(time.Now().UnixNano())
}

func NewProceduralWorld(seed int64) *World {
	world := &World{
		Seed:            seed,
		GrassAreas:      make(map[string]Area),
		GeneratedChunks: make(map[string]bool),
		MinX:            0,
		MaxX:            39,
		MinY:            0,
		MaxY:            29,
	}
	
	// Generate initial chunk
	world.generateChunk(0, 39, 0, 29)
	return world
}

func (w *World) generateChunk(minX, maxX, minY, maxY int) {
	chunkKey := fmt.Sprintf("%d,%d,%d,%d", minX, maxX, minY, maxY)
	if w.GeneratedChunks[chunkKey] {
		return // Already generated
	}
	
	r := rand.New(rand.NewSource(w.Seed + int64(minX*1000+minY)))
	
	// Generate 8-15 grass areas per larger chunk
	numAreas := 8 + r.Intn(8)
	for i := 0; i < numAreas; i++ {
		x := minX + r.Intn(maxX-minX-1)
		y := minY + r.Intn(maxY-minY-1)
		width := 2 + r.Intn(4)
		height := 2 + r.Intn(4)
		
		if x+width > maxX {
			width = maxX - x
		}
		if y+height > maxY {
			height = maxY - y
		}
		
		if width > 0 && height > 0 {
			areaKey := fmt.Sprintf("%d,%d", x, y)
			w.GrassAreas[areaKey] = Area{X: x, Y: y, Width: width, Height: height}
		}
	}
	
	w.GeneratedChunks[chunkKey] = true
}

func (w *World) ExpandIfNeeded(playerX, playerY int) {
	// Expand map if player is near boundaries (40x30 view)
	if playerX <= w.MinX+5 {
		newMinX := w.MinX - 40
		w.generateChunk(newMinX, w.MinX-1, w.MinY, w.MaxY)
		w.MinX = newMinX
	}
	if playerX >= w.MaxX-5 {
		newMaxX := w.MaxX + 40
		w.generateChunk(w.MaxX+1, newMaxX, w.MinY, w.MaxY)
		w.MaxX = newMaxX
	}
	if playerY <= w.MinY+5 {
		newMinY := w.MinY - 30
		w.generateChunk(w.MinX, w.MaxX, newMinY, w.MinY-1)
		w.MinY = newMinY
	}
	if playerY >= w.MaxY-5 {
		newMaxY := w.MaxY + 30
		w.generateChunk(w.MinX, w.MaxX, w.MaxY+1, newMaxY)
		w.MaxY = newMaxY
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

func (w *World) GetVisibleGrassAreas(centerX, centerY int) []map[string]int {
	var areas []map[string]int
	viewMinX := centerX - 20
	viewMaxX := centerX + 19
	viewMinY := centerY - 15
	viewMaxY := centerY + 14
	
	for _, area := range w.GrassAreas {
		// Check if area intersects with visible range
		if area.X+area.Width > viewMinX && area.X < viewMaxX+1 &&
			area.Y+area.Height > viewMinY && area.Y < viewMaxY+1 {
			
			// Convert to relative coordinates and clamp to grid
			relX := area.X - viewMinX
			relY := area.Y - viewMinY
			width := area.Width
			height := area.Height
			
			// Clamp to visible grid bounds
			if relX < 0 {
				width += relX
				relX = 0
			}
			if relY < 0 {
				height += relY
				relY = 0
			}
			if relX+width > 40 {
				width = 40 - relX
			}
			if relY+height > 30 {
				height = 30 - relY
			}
			
			if width > 0 && height > 0 {
				areas = append(areas, map[string]int{
					"x":      relX,
					"y":      relY,
					"width":  width,
					"height": height,
				})
			}
		}
	}
	return areas
}

