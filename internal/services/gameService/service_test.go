package gameService_test

import (
    "context"
    "errors"
    "testing"
    "time"
    "github.com/daefault/PP_Project/internal/services/gameService"
    "github.com/daefault/PP_Project/internal/services/gameService/mocks"
    "github.com/stretchr/testify/mock"
    "github.com/stretchr/testify/suite"
)

type GameServiceSuite struct {
    suite.Suite
    ctx context.Context
    storage *mocks.GameStorage
    producer *mocks.GameEventProducer
}

func (s *GameServiceSuite) SetupTest() {
    s.ctx = context.Background()
    s.storage = mocks.NewGameStorage(s.T())
    s.producer = mocks.NewGameEventProducer(s.T())
}

func newServiceGame(width, height, mines int) *gameService.Game {
    return &gameService.Game{
        Id: "game-1",
        Width: width,
        Height: height,
        Mines: mines,
        Cells: make([]gameService.Cell, width*height),
        Status: gameService.StatusInProgress,
        Player: "artem",
        MinesPlaced: true,
        Start: time.Now(),
    }
}

func (s *GameServiceSuite) TestCreateGame() {
    s.storage.EXPECT().Save(s.ctx, mock.Anything).Return(nil)
    service := gameService.NewGameService(s.storage, s.producer)
    view, err := service.CreateGame(s.ctx, 9, 9, 10, "artem")
    s.NoError(err)
    s.Equal("artem", view.Player)
    s.Len(view.Cells, 81)
    s.Equal(gameService.StatusInProgress, view.Status)
    s.NotEmpty(view.Id)
}

func (s *GameServiceSuite) TestCreateGameInvalidParams() {
    service := gameService.NewGameService(s.storage, s.producer)
    _, err := service.CreateGame(s.ctx, 3, 3, 9, "artem")
    s.ErrorIs(err, gameService.InvalidParams)
}

func (s *GameServiceSuite) TestCreateGameSaveError() {
    wantErr := errors.New("redis недоступен")
    s.storage.EXPECT().Save(s.ctx, mock.Anything).Return(wantErr)
    service := gameService.NewGameService(s.storage, s.producer)
    _, err := service.CreateGame(s.ctx, 9, 9, 10, "artem")
    s.ErrorIs(err, wantErr)
}

func (s *GameServiceSuite) TestGetGame() {
    game := newServiceGame(5, 5, 1)
    s.storage.EXPECT().Get(s.ctx, "game-1").Return(game, nil)
    service := gameService.NewGameService(s.storage, s.producer)
    view, err := service.GetGame(s.ctx, "game-1")
    s.NoError(err)
    s.Equal("game-1", view.Id)
}

func (s *GameServiceSuite) TestGetGameNotFound() {
    wantErr := errors.New("игра не найдена")
    s.storage.EXPECT().Get(s.ctx, "nope").Return(nil, wantErr)
    service := gameService.NewGameService(s.storage, s.producer)
    _, err := service.GetGame(s.ctx, "nope")
    s.ErrorIs(err, wantErr)
}

func (s *GameServiceSuite) TestOpenCellWin() {
    game := newServiceGame(5, 5, 1)
    game.Cells[24].Mine = true
    s.storage.EXPECT().Get(s.ctx, "game-1").Return(game, nil)
    s.storage.EXPECT().Save(s.ctx, mock.Anything).Return(nil)
    s.producer.EXPECT().Publish(s.ctx, mock.Anything).Return(nil)
    service := gameService.NewGameService(s.storage, s.producer)
    view, err := service.OpenCell(s.ctx, "game-1", 0, 0)
    s.NoError(err)
    s.Equal(gameService.StatusWon, view.Status)
}

func (s *GameServiceSuite) TestOpenCellLose() {
    game := newServiceGame(3, 3, 1)
    game.Cells[0].Mine = true
    s.storage.EXPECT().Get(s.ctx, "game-1").Return(game, nil)
    s.storage.EXPECT().Save(s.ctx, mock.Anything).Return(nil)
    s.producer.EXPECT().Publish(s.ctx, mock.Anything).Return(nil)
    service := gameService.NewGameService(s.storage, s.producer)
    view, err := service.OpenCell(s.ctx, "game-1", 0, 0)
    s.NoError(err)
    s.Equal(gameService.StatusLost, view.Status)
}

func (s *GameServiceSuite) TestOpenCellPublishError() {
    wantErr := errors.New("kafka недоступна")
    game := newServiceGame(3, 3, 0)
    s.storage.EXPECT().Get(s.ctx, "game-1").Return(game, nil)
    s.storage.EXPECT().Save(s.ctx, mock.Anything).Return(nil)
    s.producer.EXPECT().Publish(s.ctx, mock.Anything).Return(wantErr)
    service := gameService.NewGameService(s.storage, s.producer)
    _, err := service.OpenCell(s.ctx, "game-1", 0, 0)
    s.ErrorIs(err, wantErr)
}

func (s *GameServiceSuite) TestOpenCellStorageError() {
    wantErr := errors.New("redis недоступен")
    s.storage.EXPECT().Get(s.ctx, "game-1").Return(nil, wantErr)
    service := gameService.NewGameService(s.storage, s.producer)
    _, err := service.OpenCell(s.ctx, "game-1", 0, 0)
    s.ErrorIs(err, wantErr)
}

func (s *GameServiceSuite) TestOpenCellGameOver() {
    game := newServiceGame(3, 3, 1)
    game.Status = gameService.StatusLost
    s.storage.EXPECT().Get(s.ctx, "game-1").Return(game, nil)
    service := gameService.NewGameService(s.storage, s.producer)
    _, err := service.OpenCell(s.ctx, "game-1", 0, 0)
    s.ErrorIs(err, gameService.GameOver)
}

func (s *GameServiceSuite) TestOpenCellSaveError() {
    wantErr := errors.New("redis недоступен")
    game := newServiceGame(5, 5, 1)
    s.storage.EXPECT().Get(s.ctx, "game-1").Return(game, nil)
    s.storage.EXPECT().Save(s.ctx, mock.Anything).Return(wantErr)
    service := gameService.NewGameService(s.storage, s.producer)
    _, err := service.OpenCell(s.ctx, "game-1", 0, 0)
    s.ErrorIs(err, wantErr)
}

func (s *GameServiceSuite) TestFlagCell() {
    game := newServiceGame(5, 5, 1)
    s.storage.EXPECT().Get(s.ctx, "game-1").Return(game, nil)
    s.storage.EXPECT().Save(s.ctx, mock.Anything).Return(nil)
    service := gameService.NewGameService(s.storage, s.producer)
    view, err := service.FlagCell(s.ctx, "game-1", 1, 1)
    s.NoError(err)
    s.Equal(gameService.Flagged, view.Cells[6].State)
}

func (s *GameServiceSuite) TestFlagCellStorageError() {
    wantErr := errors.New("redis недоступен")
    s.storage.EXPECT().Get(s.ctx, "game-1").Return(nil, wantErr)
    service := gameService.NewGameService(s.storage, s.producer)
    _, err := service.FlagCell(s.ctx, "game-1", 0, 0)
    s.ErrorIs(err, wantErr)
}

func (s *GameServiceSuite) TestFlagCellGameOver() {
    game := newServiceGame(3, 3, 1)
    game.Status = gameService.StatusWon
    s.storage.EXPECT().Get(s.ctx, "game-1").Return(game, nil)
    service := gameService.NewGameService(s.storage, s.producer)
    _, err := service.FlagCell(s.ctx, "game-1", 0, 0)
    s.ErrorIs(err, gameService.GameOver)
}

func (s *GameServiceSuite) TestFlagCellSaveError() {
    wantErr := errors.New("redis недоступен")
    game := newServiceGame(5, 5, 1)
    s.storage.EXPECT().Get(s.ctx, "game-1").Return(game, nil)
    s.storage.EXPECT().Save(s.ctx, mock.Anything).Return(wantErr)
    service := gameService.NewGameService(s.storage, s.producer)
    _, err := service.FlagCell(s.ctx, "game-1", 0, 0)
    s.ErrorIs(err, wantErr)
}

func TestGameServiceSuite(t *testing.T) {
    suite.Run(t, new(GameServiceSuite))
}