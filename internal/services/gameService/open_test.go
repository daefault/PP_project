package gameService

import (
	"errors"
	"testing"
)

func findMine(t *testing.T, game *Game) (int, int) {
	t.Helper()
	for i, c := range game.Cells {
		if c.Mine{
			return i % game.Width, i / game.Width
		}
	}
	t.Fatal("мина не найдена")
	return 0, 0
}

func TestLose(t * testing.T){ 
	game := newTestGame(t, 9, 9, 10)
	x, y := findMine(t,game)
	if err := game.Open(x,y); err != nil{
		t.Fatalf("ошибка = %v", err)
	}
	if game.Status != StatusLost {
		t.Errorf("статус игры не StatusLost, а %v", game.Status)
	}
	if err := game.Open(0,0); !errors.Is(err, GameOver){
		t.Errorf("ожидалась ошибка GameOver, а не %v", err)
	}
}

func TestOpenWin(t *testing.T) {
    game := newTestGame(t, 2, 2, 1)
    for i, c := range game.Cells {
        if !c.Mine {
            game.Open(i%game.Width, i/game.Width)
        }
    }
    if game.Status != StatusWon {
        t.Errorf("статус игры не StatusWon, а %v", game.Status)
    }
}