package gameService

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestViewHidesMines(t *testing.T) {
	game := &Game{
		Id: "game-1",
		Width: 5,
		Height: 5,
		Mines: 1,
		Cells: make([]Cell, 25),
		Status: StatusInProgress,
		Player: "artem",
		MinesPlaced: true,
	}
	game.Cells[12].Mine = true
	game.Cells[12].MinesNear = 1
	game.Cells[0].State = Open
	game.Cells[0].MinesNear = 1

	view := game.View()
	if view.Cells[12].Mine {
		t.Error("пока игра идёт, мины не должны раскрываться")
	}
	if view.Cells[12].MinesNear != 0 {
		t.Error("пока игра идёт, число мин рядом у закрытой клетки скрыто")
	}
	if view.Cells[0].MinesNear != 1 {
		t.Error("у открытой клетки число мин рядом должно оставаться")
	}
	if view.Player != "artem" || view.Id != "game-1" {
		t.Error("данные игры перенесены неверно")
	}
}

func TestViewRevealsMinesAfterGameOver(t *testing.T) {
	game := &Game{
		Width: 5,
		Height: 5,
		Mines: 1,
		Cells: make([]Cell, 25),
		Status: StatusLost,
		MinesPlaced: true,
	}
	game.Cells[12].Mine = true
	view := game.View()
	if !view.Cells[12].Mine {
		t.Error("после проигрыша мины должны быть видны")
	}
}

func TestGameJSONRoundTrip(t *testing.T) {
	game := newTestGame(t, 5, 5, 2)
	data, err := json.Marshal(game)
	if err != nil {
		t.Fatalf("ошибка маршалинга = %v", err)
	}
	if strings.Contains(string(data), "Num_generator") {
		t.Error("генератор случайных чисел не должен попадать в JSON")
	}
	var restored Game
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("ошибка анмаршалинга = %v", err)
	}
	if restored.Num_generator != nil {
		t.Error("после загрузки генератор должен быть nil")
	}
	if err := restored.Open(2, 2); err != nil {
		t.Fatalf("ошибка после загрузки = %v", err)
	}
	if countMines(&restored) != 2 {
		t.Errorf("ожидалось 2 мины, создано %d", countMines(&restored))
	}
}
