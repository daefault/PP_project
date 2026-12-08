package gameService

import (
	"math/rand"
	"github.com/google/uuid"
	"time"
)

type CellState int 
type GameStatus int 

const (
	Closed CellState = iota
	Open
	Flagged
)
const (
	StatusInProgress GameStatus = iota
	StatusWon
	StatusLost
)

type Cell struct {
	Mine bool
	MinesNear int
	State CellState
}

type Game struct {
	Id string
	Width int
	Height int
	Mines int 
	Cells []Cell
	Status GameStatus
	Player string
	Moves int
	MinesPlaced bool
	Num_generator *rand.Rand `json:"-"`
	Start time.Time
}

func NewGame(width, height, mines int, num_generator *rand.Rand) (*Game, error){
	if err:= validate(width, height, mines); err!= nil{
		return nil, err
	}
	game:= &Game{
		Id: uuid.NewString(),
		Width: width,
		Height: height,
		Mines: mines,
		Cells: make([]Cell, width*height),
		Status: StatusInProgress,
		Num_generator: num_generator,
		Start: time.Now(),
	}
	return game, nil
}

