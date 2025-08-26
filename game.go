package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

type GameState int

const (
	StateExploration GameState = iota
	StateBattle
)

type Game struct {
	state   GameState
	player  *Player
	world   *World
	battle  *Battle
	pokedex *Pokedex
}

func NewGame() *Game {
	return &Game{
		state:   StateExploration,
		player:  NewPlayer("Ash", 5, 5),
		world:   NewWorld(),
		pokedex: NewPokedex(),
	}
}

func (g *Game) ProcessCommand(input string) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return
	}
	
	switch g.state {
	case StateExploration:
		g.handleExplorationCommand(parts)
	case StateBattle:
		g.handleBattleCommand(parts)
	}
}

func (g *Game) handleExplorationCommand(parts []string) {
	switch parts[0] {
	case "move":
		if len(parts) > 1 {
			g.movePlayer(parts[1])
		}
	case "battle":
		if g.world.IsGrassArea(g.player.X, g.player.Y) {
			g.startWildBattle()
		} else {
			fmt.Println("No wild Pokemon here! Find grass areas (G)")
		}
	case "status":
		g.showStatus()
	case "map":
		g.world.ShowMap(g.player.X, g.player.Y)
	default:
		fmt.Println("Commands: move [up/down/left/right], battle, status, map, quit")
	}
}

func (g *Game) handleBattleCommand(parts []string) {
	if len(parts) == 0 {
		return
	}
	
	switch parts[0] {
	case "1", "2":
		if moveIndex, err := strconv.Atoi(parts[0]); err == nil {
			g.battle.PlayerAttack(moveIndex - 1)
			if !g.battle.WildPokemon.IsAlive() {
				fmt.Printf("%s defeated! Gained %d EXP\n", g.battle.WildPokemon.Name, g.battle.WildPokemon.Level*20)
				g.pokedex.SeePokemon(g.battle.WildPokemon.ID)
				g.battle = nil
				g.state = StateExploration
			}
		}
	case "run":
		fmt.Println("Ran away!")
		g.battle = nil
		g.state = StateExploration
	default:
		fmt.Println("Battle commands: 1, 2, run")
	}
}

func (g *Game) movePlayer(direction string) {
	oldX, oldY := g.player.X, g.player.Y
	
	switch direction {
	case "up":
		g.player.Y--
	case "down":
		g.player.Y++
	case "left":
		g.player.X--
	case "right":
		g.player.X++
	}
	
	if g.player.X < 0 || g.player.X >= 10 || g.player.Y < 0 || g.player.Y >= 10 {
		g.player.X, g.player.Y = oldX, oldY
		fmt.Println("Can't go there!")
		return
	}
	
	fmt.Printf("Moved to (%d, %d)\n", g.player.X, g.player.Y)
	g.world.ShowMap(g.player.X, g.player.Y)
	
	if g.world.IsGrassArea(g.player.X, g.player.Y) && rand.Intn(3) == 0 {
		fmt.Println("Wild Pokemon appeared! Type 'battle' to fight!")
	}
}

func (g *Game) startWildBattle() {
	wildPokemon := g.world.GetRandomWildPokemon()
	g.battle = NewBattle(g.player.Team[0], wildPokemon)
	g.state = StateBattle
	g.showBattle()
}

func (g *Game) showBattle() {
	if g.battle == nil {
		return
	}
	
	fmt.Println("\n=== BATTLE ===")
	fmt.Printf("%s (HP: %d/%d) vs %s (HP: %d/%d)\n",
		g.battle.PlayerPokemon.Name, g.battle.PlayerPokemon.HP, g.battle.PlayerPokemon.MaxHP,
		g.battle.WildPokemon.Name, g.battle.WildPokemon.HP, g.battle.WildPokemon.MaxHP)
	fmt.Printf("1: %s\n2: %s\nrun: Escape\n",
		g.battle.PlayerPokemon.Moves[0].Name,
		g.battle.PlayerPokemon.Moves[1].Name)
}

func (g *Game) showStatus() {
	fmt.Printf("\nPlayer: %s at (%d, %d)\n", g.player.Name, g.player.X, g.player.Y)
	fmt.Printf("Pokemon: %s (Lv.%d, HP: %d/%d)\n",
		g.player.Team[0].Name, g.player.Team[0].Level,
		g.player.Team[0].HP, g.player.Team[0].MaxHP)
	fmt.Printf("Pokedex: Seen %d, Caught %d\n", g.pokedex.GetSeenCount(), g.pokedex.GetCaughtCount())
}