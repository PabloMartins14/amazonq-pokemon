package persistence

import (
	"pokemon-game/internal/domain/entities"
	"pokemon-game/internal/domain/repositories"
)

type memoryGameRepository struct {
	savedPlayer  *entities.Player
	savedPokedex *entities.Pokedex
}

func NewMemoryGameRepository() repositories.GameRepository {
	return &memoryGameRepository{}
}

func (r *memoryGameRepository) SaveGame(player *entities.Player, pokedex *entities.Pokedex) error {
	r.savedPlayer = player
	r.savedPokedex = pokedex
	return nil
}

func (r *memoryGameRepository) LoadGame() (*entities.Player, *entities.Pokedex, error) {
	if r.savedPlayer == nil || r.savedPokedex == nil {
		return nil, nil, nil
	}
	return r.savedPlayer, r.savedPokedex, nil
}