package gameService

import (
	"errors"
	"testing"
)

func TestOpenOutOfBounds(t *testing.T) {
	game := newTestGame(t, 5, 5, 3)
	if err := game.Open(-1, 0); !errors.Is(err, CellOutOfBounds) {
		t.Errorf("ожидалась ошибка CellOutOfBounds, а не %v", err)
	}
	if err := game.Open(0, 5); !errors.Is(err, CellOutOfBounds) {
		t.Errorf("ожидалась ошибка CellOutOfBounds, а не %v", err)
	}
}

func TestOpenMine(t *testing.T) {
	game := &Game{
		Width: 5,
		Height: 5,
		Mines: 1,
		Cells: make([]Cell, 25),
		Status: StatusInProgress,
	}
	game.Cells[12].Mine = true
	game.MinesPlaced = true
	if err := game.Open(2, 2); err != nil {
		t.Fatalf("ошибка = %v", err)
	}
	if game.Status != StatusLost {
		t.Errorf("статус игры не StatusLost, а %v", game.Status)
	}
	if game.Cells[12].State != Open {
		t.Error("мина должна быть открыта после проигрыша")
	}
	if err := game.Open(0, 0); !errors.Is(err, GameOver) {
		t.Errorf("ожидалась ошибка GameOver, а не %v", err)
	}
}

func TestOpenFlaggedCell(t *testing.T) {
	game := newTestGame(t, 5, 5, 3)
	game.Open(2, 2)
	if err := game.Flag(0, 0); err != nil {
		t.Fatalf("ошибка = %v", err)
	}
	moves := game.Moves
	if err := game.Open(0, 0); err != nil {
		t.Fatalf("ошибка = %v", err)
	}
	if game.Cells[0].State != Flagged {
		t.Error("открытие клетки с флагом не должно её менять")
	}
	if game.Moves != moves {
		t.Error("ход не должен засчитываться")
	}
}

func TestOpenAlreadyOpenCell(t *testing.T) {
	game := &Game{
		Width: 5,
		Height: 5,
		Mines: 1,
		Cells: make([]Cell, 25),
		Status: StatusInProgress,
	}
	game.Cells[24].Mine = true
	game.MinesPlaced = true
	game.Cells[0].State = Open
	if err := game.Open(0, 0); err != nil {
		t.Fatalf("ошибка = %v", err)
	}
	if game.Moves != 0 {
		t.Error("повторное открытие не должно считаться ходом")
	}
}

func TestOpenWin(t *testing.T) {
	game := &Game{
		Width: 5,
		Height: 5,
		Mines: 1,
		Cells: make([]Cell, 25),
		Status: StatusInProgress,
	}
	game.Cells[24].Mine = true
	game.MinesPlaced = true
	for i := 0; i < 24; i++ {
		if err := game.Open(i%game.Width, i/game.Width); err != nil {
			break
		}
	}
	if game.Status != StatusWon {
		t.Errorf("статус игры не StatusWon, а %v", game.Status)
	}
}

func TestFloodOpen(t *testing.T) {
	game := &Game{
		Width: 5,
		Height: 5,
		Cells: make([]Cell, 25),
		Status: StatusInProgress,
		MinesPlaced: true,
	}
	if err := game.Open(0, 0); err != nil {
		t.Fatalf("ошибка = %v", err)
	}
	for i, cell := range game.Cells {
		if cell.State != Open {
			t.Errorf("клетка %d должна быть открыта", i)
		}
	}
	if game.Status != StatusWon {
		t.Errorf("статус игры не StatusWon, а %v", game.Status)
	}
}
