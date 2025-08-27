package handlers

import (
	"encoding/json"
	"net/http"
	"pokemon-game/internal/application/usecases"
)

type GameHandler struct {
	gameUseCase *usecases.GameUseCase
}

func NewGameHandler(gameUseCase *usecases.GameUseCase) *GameHandler {
	return &GameHandler{
		gameUseCase: gameUseCase,
	}
}

func (h *GameHandler) HandleMove(w http.ResponseWriter, r *http.Request) {
	direction := r.URL.Query().Get("dir")
	h.gameUseCase.MovePlayer(direction)
	w.WriteHeader(http.StatusOK)
}

func (h *GameHandler) HandleBattle(w http.ResponseWriter, r *http.Request) {
	action := r.URL.Query().Get("action")
	
	switch action {
	case "attack":
		moveIndex := r.URL.Query().Get("move")
		if moveIndex == "0" {
			h.gameUseCase.PlayerAttack(0)
		} else if moveIndex == "1" {
			h.gameUseCase.PlayerAttack(1)
		}
	case "capture":
		h.gameUseCase.CaptureWildPokemon("Pokeball")
	case "potion":
		h.gameUseCase.UsePotion()
	case "run":
		h.gameUseCase.RunFromBattle()
	default:
		h.gameUseCase.StartBattle()
	}
	
	w.WriteHeader(http.StatusOK)
}

func (h *GameHandler) HandleStatus(w http.ResponseWriter, r *http.Request) {
	gameState := h.gameUseCase.GetGameState()
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(gameState)
}

func (h *GameHandler) HandleTeam(w http.ResponseWriter, r *http.Request) {
	teamData := h.gameUseCase.GetTeamData()
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(teamData)
}

func (h *GameHandler) HandleTeamManagement(w http.ResponseWriter, r *http.Request) {
	action := r.URL.Query().Get("action")
	
	switch action {
	case "swap":
		teamIndex := r.URL.Query().Get("team")
		boxIndex := r.URL.Query().Get("box")
		if teamIndex != "" && boxIndex != "" {
			if ti, err := json.Number(teamIndex).Int64(); err == nil {
				if bi, err := json.Number(boxIndex).Int64(); err == nil {
					h.gameUseCase.SwapTeamWithBox(int(ti), int(bi))
				}
			}
		}
	case "tobox":
		teamIndex := r.URL.Query().Get("team")
		if teamIndex != "" {
			if ti, err := json.Number(teamIndex).Int64(); err == nil {
				h.gameUseCase.MoveToBox(int(ti))
			}
		}
	case "toteam":
		boxIndex := r.URL.Query().Get("box")
		if boxIndex != "" {
			if bi, err := json.Number(boxIndex).Int64(); err == nil {
				h.gameUseCase.MoveToTeam(int(bi))
			}
		}
	}
	
	w.WriteHeader(http.StatusOK)
}