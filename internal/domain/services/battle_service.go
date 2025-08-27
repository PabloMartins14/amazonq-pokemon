package services

import "pokemon-game/internal/domain/entities"

type BattleService interface {
	CreateBattle(playerPokemon, wildPokemon *entities.Pokemon) *entities.Battle
	CalculateDamage(attacker, defender *entities.Pokemon, move *entities.Move) int
	GetTypeEffectiveness(attackType, defenseType entities.PokemonType) float64
}

type battleService struct{}

func NewBattleService() BattleService {
	return &battleService{}
}

func (s *battleService) CreateBattle(playerPokemon, wildPokemon *entities.Pokemon) *entities.Battle {
	return entities.NewBattle(playerPokemon, wildPokemon)
}

func (s *battleService) CalculateDamage(attacker, defender *entities.Pokemon, move *entities.Move) int {
	baseDamage := (attacker.Attack * move.Power) / (defender.Defense + 10)
	typeEffectiveness := s.GetTypeEffectiveness(move.Type, defender.Type)
	damage := int(float64(baseDamage) * typeEffectiveness)
	if damage < 1 {
		damage = 1
	}
	return damage
}

func (s *battleService) GetTypeEffectiveness(attackType, defenseType entities.PokemonType) float64 {
	effectiveness := map[entities.PokemonType]map[entities.PokemonType]float64{
		entities.TypeFire: {
			entities.TypeGrass: 2.0,
			entities.TypeWater: 0.5,
			entities.TypeFire:  0.5,
		},
		entities.TypeWater: {
			entities.TypeFire:  2.0,
			entities.TypeGrass: 0.5,
			entities.TypeWater: 0.5,
		},
		entities.TypeGrass: {
			entities.TypeWater: 2.0,
			entities.TypeFire:  0.5,
			entities.TypeGrass: 0.5,
		},
		entities.TypeElectric: {
			entities.TypeWater: 2.0,
		},
	}
	
	if typeMap, exists := effectiveness[attackType]; exists {
		if multiplier, exists := typeMap[defenseType]; exists {
			return multiplier
		}
	}
	return 1.0
}