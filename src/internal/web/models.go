package web

import (
	"src/internal/domain"
)

type GameRequest struct {
	Board domain.Board `json:"board"`
}

type GameResponse struct {
	GameID string       `json:"id"`
	Board  domain.Board `json:"board"`
	Turn   int          `json:"turn"`
	IsOver bool         `json:"is_over"`
	Winner int          `json:"winner"`
}
