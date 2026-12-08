package models

type GameResult string

const (
	ResultWin GameResult = "Win"
	ResultLose GameResult = "Lose"
)

type GameFinish struct {
	Game_id string
	Player string
	Result GameResult
	Moves int
	Duration int
	Width int
	Height int
	Mines int
}

type PlayerStats struct {
    Player string
    Games int
    Won int
    Lost int
}