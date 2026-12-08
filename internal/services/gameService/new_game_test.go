package gameService

import (
	"errors"
	"math/rand"
	"testing"
)

func newTestGame(t *testing.T, width, height, mines int) *Game {
	t.Helper()
	game, err := NewGame(width, height, mines, rand.New(rand.NewSource(42)))
	if err != nil {
		t.Fatalf("ошибка = %v", err)
	}
	return game
}

func countMines(game *Game) int {
	count := 0
	for _, cell := range game.Cells {
		if cell.Mine {
			count++
		}
	}
	return count
}

func TestNewGame(t *testing.T) {
	game := newTestGame(t, 9, 9, 10)
	if game.Status != StatusInProgress {
		t.Errorf("ожидался статус StatusInProgress, а не %v", game.Status)
	}
	if len(game.Cells) != 81 {
		t.Errorf("ожидалось 81 клетка, а не %d", len(game.Cells))
	}
	if game.MinesPlaced {
		t.Error("мины не должны расставляться до первого хода")
	}
	if countMines(game) != 0 {
		t.Error("до первого хода мин на поле быть не должно")
	}
	if game.Id == "" {
		t.Error("id игры не заполнен")
	}
}

func TestInvalidParameters(t *testing.T) {
	cases := []struct {
		name   string
		width  int
		height int
		mines  int
	}{
		{"нулевая ширина", 0, 10, 5},
		{"нулевая высота", 10, 0, 5},
		{"ширина меньше минимума", 4, 9, 5},
		{"высота больше максимума", 9, 31, 5},
		{"0 мин", 10, 10, 0},
		{"мин больше чем клеток", 5, 5, 25},
	}
	for _, test_case := range cases {
		t.Run(test_case.name, func(t *testing.T) {
			_, err := NewGame(test_case.width, test_case.height, test_case.mines, rand.New(rand.NewSource(42)))
			if !errors.Is(err, InvalidParams) {
				t.Errorf("ожидалась ошибка InvalidParams, была получена %v", err)
			}
		})
	}
}

func TestFirstOpenPlacesMines(t *testing.T) {
	game := newTestGame(t, 9, 9, 10)
	if err := game.Open(4, 4); err != nil {
		t.Fatalf("ошибка = %v", err)
	}
	if !game.MinesPlaced {
		t.Error("после первого хода мины должны быть расставлены")
	}
	if game.Cells[game.index(4, 4)].Mine {
		t.Error("первая открытая клетка не должна быть миной")
	}
	if countMines(game) != 10 {
		t.Errorf("ожидалось 10 мин, создано %d", countMines(game))
	}
	for y := 0; y < game.Height; y++ {
		for x := 0; x < game.Width; x++ {
			cell := game.Cells[game.index(x, y)]
			if cell.Mine {
				continue
			}
			expected := bruteMinesNear(game, x, y)
			if cell.MinesNear != expected {
				t.Errorf("клетка (%d,%d): ожидалось %d мин рядом, а не %d", x, y, expected, cell.MinesNear)
			}
		}
	}
}

func bruteMinesNear(game *Game, x, y int) int {
	count := 0
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx, ny := x+dx, y+dy
			if nx < 0 || ny < 0 || nx >= game.Width || ny >= game.Height {
				continue
			}
			if game.Cells[game.index(nx, ny)].Mine {
				count++
			}
		}
	}
	return count
}

func TestPlaceMinesWithoutGenerator(t *testing.T) {
	game := &Game{
		Width:  5,
		Height: 5,
		Mines:  3,
		Cells:  make([]Cell, 25),
		Status: StatusInProgress,
	}
	game.placeMines(0)
	if game.Num_generator == nil {
		t.Error("генератор случайных чисел должен быть создан")
	}
	if game.Cells[0].Mine {
		t.Error("исключённая клетка не должна быть миной")
	}
	if countMines(game) != 3 {
		t.Errorf("ожидалось 3 мины, создано %d", countMines(game))
	}
}
