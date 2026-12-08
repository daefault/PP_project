package gameService

import (
	"errors"
	"testing"
)

func TestFlag(t *testing.T) {
	game := newTestGame(t, 9, 9, 10)
	if err := game.Flag(0, 0); err != nil {
		t.Fatalf("ошибка %v", err)
	}
	if game.Cells[0].State != Flagged {
		t.Errorf("ожидалось состояние Flagged, а не %v", game.Cells[0].State)
	}
	if game.Moves != 1 {
		t.Errorf("должен быть 1 ход, а не %d", game.Moves)
	}
	if err := game.Flag(0, 0); err != nil {
		t.Fatalf("ошибка %v", err)
	}
	if game.Cells[0].State != Closed {
		t.Errorf("ожидалось состояние Closed, а не %v", game.Cells[0].State)
	}
	if game.Moves != 2 {
		t.Errorf("должно быть 2 хода, а не %d", game.Moves)
	}
}

func TestFlagOpenCell(t *testing.T) {
	game := &Game{
		Width:       5,
		Height:      5,
		Cells:       make([]Cell, 25),
		Status:      StatusInProgress,
		MinesPlaced: true,
	}
	game.Cells[0].State = Open
	if err := game.Flag(0, 0); err != nil {
		t.Fatalf("ошибка %v", err)
	}
	if game.Cells[0].State != Open {
		t.Error("открытую клетку нельзя закрыть флагом")
	}
	if game.Moves != 0 {
		t.Error("ход не должен засчитываться")
	}
}

func TestFlagOutOfBounds(t *testing.T) {
	game := newTestGame(t, 5, 5, 3)
	if err := game.Flag(-1, 0); !errors.Is(err, CellOutOfBounds) {
		t.Errorf("ожидалась ошибка CellOutOfBounds, а не %v", err)
	}
}

func TestFlagAfterGameOver(t *testing.T) {
	game := newTestGame(t, 5, 5, 3)
	game.Status = StatusLost
	if err := game.Flag(0, 0); !errors.Is(err, GameOver) {
		t.Errorf("ожидалась ошибка GameOver, а не %v", err)
	}
}
