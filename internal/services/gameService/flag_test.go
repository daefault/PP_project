package gameService

import "testing"

func TestFlag(t *testing.T){
	game := newTestGame(t, 9, 9, 10)
	if err := game.Flag(0,0); err != nil {
		t.Fatalf("ошибка %v", err)
	}
	if game.Cells[0].State != Flagged {
		t.Errorf("ожидалось состояние Flagged, а не %v", game.Cells[0].State)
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