# Pokemon Game - Go Implementation

A minimal Pokemon-style game implemented in Go using Ebiten game engine.

## Features

- **Exploration**: Move around the world using arrow keys
- **Wild Battles**: Enter grass areas and press SPACE to encounter wild Pokemon
- **Turn-based Combat**: Use keys 1-2 to attack, ESC to run
- **Pokemon System**: 5 different Pokemon types with stats and moves
- **Pokedex**: Track seen and caught Pokemon

## Controls

- **Arrow Keys**: Move player
- **SPACE**: Trigger wild encounter in grass areas
- **1-2**: Use moves in battle
- **ESC**: Run from battle

## Running the Game

```bash
go mod tidy
go run .
```

## Game Structure

- `main.go`: Entry point
- `game.go`: Main game loop and state management
- `pokemon.go`: Pokemon data and mechanics
- `player.go`: Player character
- `battle.go`: Turn-based battle system
- `world.go`: World map and areas
- `pokedex.go`: Pokemon tracking system

## MVP Features Implemented

✅ Basic exploration (top-down 2D)
✅ Wild Pokemon encounters
✅ Turn-based battles
✅ Pokemon with stats and moves
✅ Basic Pokedex system
✅ Player movement and interaction

## Future Enhancements

- Save/Load system
- More Pokemon and moves
- Gym battles
- Items and inventory
- Pokemon evolution
- Better graphics and animations