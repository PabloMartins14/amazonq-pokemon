package main

import (
	"log"
	"pokemon-game/internal/application/usecases"
	"pokemon-game/internal/domain/services"
	"pokemon-game/internal/infrastructure/config"
	"pokemon-game/internal/infrastructure/logging"
	"pokemon-game/internal/infrastructure/persistence"
	"pokemon-game/internal/infrastructure/web"
	"pokemon-game/internal/interfaces/handlers"
)

func main() {
	// Load configuration
	cfg := config.Load()
	logger := logging.NewLogger()
	
	logger.Info("Starting Pokemon Game...")
	
	// Infrastructure layer
	pokemonRepo := persistence.NewPokemonRepository()
	gameRepo := persistence.NewMemoryGameRepository()
	
	// Domain layer
	battleService := services.NewBattleService()
	gameService := services.NewGameService(pokemonRepo, gameRepo, battleService)
	
	// Application layer
	gameUseCase := usecases.NewGameUseCase(gameService)
	
	// Interface layer
	gameHandler := handlers.NewGameHandler(gameUseCase)
	
	// Infrastructure layer
	server := web.NewServer(gameHandler)
	
	// Start server
	logger.Info("Server starting on port " + cfg.Port)
	if err := server.Start(cfg.Port); err != nil {
		logger.Error("Failed to start server: " + err.Error())
		log.Fatal(err)
	}
}