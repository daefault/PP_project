package statsService

import (
	"context"
	"errors"
	"testing"

	"github.com/daefault/PP_Project/internal/models"
)

type testStorage struct {
	results []*models.GameFinish
	getErr  error
	saveErr error
	saved   []*models.GameFinish
}

func (s *testStorage) SaveGameResult(ctx context.Context, event *models.GameFinish) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	s.saved = append(s.saved, event)
	return nil
}

func (s *testStorage) GetGameResultsByPlayer(ctx context.Context, player string) ([]*models.GameFinish, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.results, nil
}

func TestGetPlayerStats(t *testing.T) {
	storage := &testStorage{results: []*models.GameFinish{
		{Player: "artem", Result: models.ResultWin},
		{Player: "artem", Result: models.ResultLose},
		{Player: "artem", Result: models.ResultWin},
	}}
	service := NewStatsService(storage)

	stats, err := service.GetPlayerStats(context.Background(), "artem")
	if err != nil {
		t.Fatalf("ошибка = %v", err)
	}
	if stats.Player != "artem" {
		t.Errorf("ожидался игрок artem, а не %s", stats.Player)
	}
	if stats.Games != 3 {
		t.Errorf("ожидалось 3 игры, а не %d", stats.Games)
	}
	if stats.Won != 2 {
		t.Errorf("ожидалось 2 победы, а не %d", stats.Won)
	}
	if stats.Lost != 1 {
		t.Errorf("ожидалось 1 поражение, а не %d", stats.Lost)
	}
}

func TestGetPlayerStatsEmpty(t *testing.T) {
	service := NewStatsService(&testStorage{})

	stats, err := service.GetPlayerStats(context.Background(), "artem")
	if err != nil {
		t.Fatalf("ошибка = %v", err)
	}
	if stats.Games != 0 || stats.Won != 0 || stats.Lost != 0 {
		t.Error("у нового игрока статистика должна быть нулевой")
	}
}

func TestGetPlayerStatsError(t *testing.T) {
	getErr := errors.New("postgres недоступен")
	service := NewStatsService(&testStorage{getErr: getErr})

	_, err := service.GetPlayerStats(context.Background(), "artem")
	if !errors.Is(err, getErr) {
		t.Errorf("ожидалась ошибка чтения, а не %v", err)
	}
}

func TestHandle(t *testing.T) {
	storage := &testStorage{}
	service := NewStatsService(storage)
	event := &models.GameFinish{Game_id: "game-1", Player: "artem", Result: models.ResultWin}

	if err := service.Handle(context.Background(), event); err != nil {
		t.Fatalf("ошибка = %v", err)
	}
	if len(storage.saved) != 1 {
		t.Fatalf("ожидалось 1 сохранение, а не %d", len(storage.saved))
	}
	if storage.saved[0].Game_id != "game-1" {
		t.Error("сохранено неверное событие")
	}
}

func TestHandleError(t *testing.T) {
	saveErr := errors.New("postgres недоступен")
	service := NewStatsService(&testStorage{saveErr: saveErr})

	err := service.Handle(context.Background(), &models.GameFinish{})
	if !errors.Is(err, saveErr) {
		t.Errorf("ожидалась ошибка сохранения, а не %v", err)
	}
}
