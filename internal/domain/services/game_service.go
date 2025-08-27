package services

import (
	"pokemon-game/internal/domain/entities"
	"pokemon-game/internal/domain/repositories"
)

type GameState int

const (
	StateExploration GameState = iota
	StateBattle
)

type GameService struct {
	state            GameState
	player           *entities.Player
	world            *entities.World
	battle           *entities.Battle
	pokedex          *entities.Pokedex
	pokemonRepo      repositories.PokemonRepository
	gameRepo         repositories.GameRepository
	battleService    BattleService
}

func NewGameService(pokemonRepo repositories.PokemonRepository, gameRepo repositories.GameRepository, battleService BattleService) *GameService {
	return &GameService{
		state:         StateExploration,
		player:        entities.NewPlayer("Ash", 10, 7),
		world:         entities.NewWorld(),
		pokedex:       entities.NewPokedex(),
		pokemonRepo:   pokemonRepo,
		gameRepo:      gameRepo,
		battleService: battleService,
	}
}

func (g *GameService) GetState() GameState {
	return g.state
}

func (g *GameService) GetPlayer() *entities.Player {
	return g.player
}

func (g *GameService) GetWorld() *entities.World {
	return g.world
}

func (g *GameService) GetBattle() *entities.Battle {
	return g.battle
}

func (g *GameService) GetPokedex() *entities.Pokedex {
	return g.pokedex
}

func (g *GameService) MovePlayer(direction string) {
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
	
	// Expand world if needed
	g.world.ExpandIfNeeded(g.player.X, g.player.Y)
}

func (g *GameService) TryBattle() {
	if g.world.IsGrassArea(g.player.X, g.player.Y) {
		wildPokemon := g.pokemonRepo.GetRandomWildPokemon()
		g.battle = g.battleService.CreateBattle(g.player.Team[0], wildPokemon)
		g.state = StateBattle
		g.pokedex.SeePokemon(wildPokemon.ID)
	}
}

func (g *GameService) PlayerAttack(moveIndex int) {
	if g.battle == nil || moveIndex >= len(g.battle.PlayerPokemon.Moves) {
		return
	}
	
	g.battle.ExecutePlayerAttack(moveIndex, g.battleService.CalculateDamage)
	
	if g.battle.WildPokemon.IsAlive() {
		g.battle.ExecuteEnemyAttack(g.battleService.CalculateDamage)
	} else {
		g.battle.PlayerPokemon.GainExp(g.battle.WildPokemon.Level * 20)
		g.battle = nil
		g.state = StateExploration
	}
}

func (g *GameService) TryCapture(ballType string) (bool, string) {
	if g.battle == nil {
		return false, "No battle active!"
	}
	
	if !g.battle.CanCapture || !g.player.UseItem(ballType) {
		return false, "No " + ballType + " available!"
	}
	
	if g.battle.WildPokemon.CanBeCaptured(ballType) {
		if err := g.player.AddPokemon(g.battle.WildPokemon); err != nil {
			return false, "Team is full!"
		}
		g.pokedex.CatchPokemon(g.battle.WildPokemon.ID)
		pokemonName := g.battle.WildPokemon.Name
		g.battle = nil
		g.state = StateExploration
		return true, pokemonName + " was caught!"
	}
	
	return false, g.battle.WildPokemon.Name + " broke free!"
}

func (g *GameService) UsePotion() bool {
	if g.player.UseItem("Potion") {
		g.player.Team[0].HP += 20
		if g.player.Team[0].HP > g.player.Team[0].MaxHP {
			g.player.Team[0].HP = g.player.Team[0].MaxHP
		}
		return true
	}
	return false
}

func (g *GameService) RunFromBattle() {
	g.battle = nil
	g.state = StateExploration
}

func (g *GameService) SaveGame() error {
	return g.gameRepo.SaveGame(g.player, g.pokedex)
}

func (g *GameService) LoadGame() error {
	player, pokedex, err := g.gameRepo.LoadGame()
	if err != nil {
		return err
	}
	if player != nil && pokedex != nil {
		g.player = player
		g.pokedex = pokedex
	}
	return nil
}

func (g *GameService) SwapTeamWithBox(teamIndex, boxIndex int) error {
	return g.player.SwapTeamWithBox(teamIndex, boxIndex)
}

func (g *GameService) MoveToBox(teamIndex int) error {
	return g.player.MoveToBox(teamIndex)
}

func (g *GameService) MoveToTeam(boxIndex int) error {
	return g.player.MoveToTeam(boxIndex)
}