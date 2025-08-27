package usecases

import (
	"pokemon-game/internal/application/dto"
	"pokemon-game/internal/domain/entities"
	"pokemon-game/internal/domain/services"
)

type GameUseCase struct {
	gameService *services.GameService
}

func NewGameUseCase(gameService *services.GameService) *GameUseCase {
	return &GameUseCase{
		gameService: gameService,
	}
}

func (uc *GameUseCase) SaveGame() error {
	return uc.gameService.SaveGame()
}

func (uc *GameUseCase) LoadGame() error {
	return uc.gameService.LoadGame()
}

func (uc *GameUseCase) SwapTeamWithBox(teamIndex, boxIndex int) error {
	return uc.gameService.SwapTeamWithBox(teamIndex, boxIndex)
}

func (uc *GameUseCase) MoveToBox(teamIndex int) error {
	return uc.gameService.MoveToBox(teamIndex)
}

func (uc *GameUseCase) MoveToTeam(boxIndex int) error {
	return uc.gameService.MoveToTeam(boxIndex)
}

func (uc *GameUseCase) GetTeamData() *dto.TeamDTO {
	player := uc.gameService.GetPlayer()
	
	team := make([]dto.PokemonDTO, len(player.Team))
	for i, p := range player.Team {
		team[i] = dto.PokemonDTO{
			ID:    p.ID,
			Name:  p.Name,
			Level: p.Level,
			HP:    p.HP,
			MaxHP: p.MaxHP,
			Type:  uc.getTypeString(p.Type),
		}
	}
	
	box := make([]dto.PokemonDTO, len(player.Box.StoredPokemon))
	for i, p := range player.Box.StoredPokemon {
		box[i] = dto.PokemonDTO{
			ID:    p.ID,
			Name:  p.Name,
			Level: p.Level,
			HP:    p.HP,
			MaxHP: p.MaxHP,
			Type:  uc.getTypeString(p.Type),
		}
	}
	
	return &dto.TeamDTO{
		Team: team,
		Box:  box,
	}
}

func (uc *GameUseCase) getTypeString(pokemonType entities.PokemonType) string {
	types := []string{"Fire", "Water", "Grass", "Electric", "Normal"}
	if int(pokemonType) >= 0 && int(pokemonType) < len(types) {
		return types[int(pokemonType)]
	}
	return "Unknown"
}

func (uc *GameUseCase) MovePlayer(direction string) {
	uc.gameService.MovePlayer(direction)
}

func (uc *GameUseCase) StartBattle() {
	uc.gameService.TryBattle()
}

func (uc *GameUseCase) PlayerAttack(moveIndex int) {
	uc.gameService.PlayerAttack(moveIndex)
}

func (uc *GameUseCase) CaptureWildPokemon(ballType string) (bool, string) {
	return uc.gameService.TryCapture(ballType)
}

func (uc *GameUseCase) UsePotion() bool {
	return uc.gameService.UsePotion()
}

func (uc *GameUseCase) RunFromBattle() {
	uc.gameService.RunFromBattle()
}

func (uc *GameUseCase) GetGameState() *dto.GameStateDTO {
	player := uc.gameService.GetPlayer()
	pokedex := uc.gameService.GetPokedex()
	battle := uc.gameService.GetBattle()
	
	team := make([]dto.PokemonDTO, len(player.Team))
	for i, p := range player.Team {
		team[i] = dto.PokemonDTO{
			ID:    p.ID,
			Name:  p.Name,
			Level: p.Level,
			HP:    p.HP,
			MaxHP: p.MaxHP,
			Type:  uc.getTypeString(p.Type),
		}
	}
	
	gameState := &dto.GameStateDTO{
		Player: dto.PlayerDTO{
			Name: player.Name,
			X:    player.X,
			Y:    player.Y,
		},
		Pokemon: dto.PokemonDTO{
			ID:    player.Team[0].ID,
			Name:  player.Team[0].Name,
			Level: player.Team[0].Level,
			HP:    player.Team[0].HP,
			MaxHP: player.Team[0].MaxHP,
			Type:  uc.getTypeString(player.Team[0].Type),
		},
		Seen:      pokedex.GetSeenCount(),
		Caught:    pokedex.GetCaughtCount(),
		Pokeballs: player.GetItemQuantity("Pokeball"),
		Potions:   player.GetItemQuantity("Potion"),
		Team:      team,
		Grass: uc.gameService.GetWorld().GetVisibleGrassAreas(player.X, player.Y),
	}
	
	if uc.gameService.GetState() == services.StateBattle && battle != nil {
		gameState.Battle = &dto.BattleDTO{
			Player: dto.PokemonDTO{
				Name:  battle.PlayerPokemon.Name,
				HP:    battle.PlayerPokemon.HP,
				MaxHP: battle.PlayerPokemon.MaxHP,
			},
			Wild: dto.PokemonDTO{
				Name:  battle.WildPokemon.Name,
				HP:    battle.WildPokemon.HP,
				MaxHP: battle.WildPokemon.MaxHP,
			},
			Moves: []string{
				battle.PlayerPokemon.Moves[0].Name,
				battle.PlayerPokemon.Moves[1].Name,
			},
		}
	}
	
	return gameState
}