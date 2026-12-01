package gameService_test

import (
    "context"
    "testing"
    "github.com/daefault/PP_Project/internal/services/gameService"
    "github.com/daefault/PP_Project/internal/services/gameService/mocks"
    "github.com/daefault/PP_Project/internal/storage/gameStorage"
    "github.com/stretchr/testify/mock"
    "github.com/stretchr/testify/suite"
    "gotest.tools/v3/assert"
    "time"
    "github.com/daefault/PP_Project/internal/models"
)

type GameServiceSuite struct {
    suite.Suite
    ctx context.Context
    storage *mocks.GameStorage
    service *gameService.GameService
    producer *mocks.GameEventProducer
}

func (s *GameServiceSuite) SetupTest() {
    s.ctx = context.Background()
    s.storage = mocks.NewGameStorage(s.T())
    s.producer = mocks.NewGameEventProducer(s.T())
    s.service = gameService.NewGameService(s.storage, s.producer)
}

func (s *GameServiceSuite) TestCreateGame() {
    s.storage.EXPECT().Save(s.ctx, mock.Anything).Return(nil)
    view, err := s.service.CreateGame(s.ctx, 9, 9, 10, "Артём")
    assert.NilError(s.T(), err)
    assert.Equal(s.T(), "Артём", view.Player)
    assert.Check(s.T(), view.Id != "")
    assert.Equal(s.T(), 81, len(view.Cells))
    assert.Equal(s.T(), gameService.StatusInProgress, view.Status)
}

func (s *GameServiceSuite) TestCreateGameInvalidParams() {
    _, err := s.service.CreateGame(s.ctx, 3, 3, 9, "Артём")
    assert.ErrorIs(s.T(), err, gameService.InvalidParams)
}

func (s *GameServiceSuite) TestOpenCell() {
    stored := &gameService.Game{Id: "abc", Width: 3, Height: 3, Mines: 1, Status: gameService.StatusInProgress, Cells: make([]gameService.Cell, 9)}
    stored.Cells[8].Mine = true
    s.storage.EXPECT().Get(s.ctx, "abc").Return(stored, nil)
    s.storage.EXPECT().Save(s.ctx, mock.Anything).Return(nil)
    view, err := s.service.OpenCell(s.ctx, "abc", 0, 0)
    assert.NilError(s.T(), err)
    assert.Equal(s.T(), gameService.Open, view.Cells[0].State)
    assert.Equal(s.T(), gameService.StatusWon, view.Status)
}

func (s *GameServiceSuite) TestOpenCellOutOfBounds() {
    stored := &gameService.Game{Id: "abc", Width: 3, Height: 3, Status: gameService.StatusInProgress, Cells: make([]gameService.Cell, 9)}
    s.storage.EXPECT().Get(s.ctx, "abc").Return(stored, nil)
    _, err := s.service.OpenCell(s.ctx, "abc", 10, 10)
    assert.ErrorIs(s.T(), err, gameService.CellOutOfBounds)
}

func (s *GameServiceSuite) TestOpenCellGameNotFound() {
    s.storage.EXPECT().Get(s.ctx, "nope").Return(nil, gameStorage.GameNotFound)
    _, err := s.service.OpenCell(s.ctx, "nope", 0, 0)
    assert.ErrorIs(s.T(), err, gameStorage.GameNotFound)
}

func (s *GameServiceSuite) TestFlagCell() {
    stored := &gameService.Game{Id: "abc", Width: 3, Height: 3, Status: gameService.StatusInProgress, Cells: make([]gameService.Cell, 9)}
    s.storage.EXPECT().Get(s.ctx, "abc").Return(stored, nil)
    s.storage.EXPECT().Save(s.ctx, mock.Anything).Return(nil)
    view, err := s.service.FlagCell(s.ctx, "abc", 1, 1)
    assert.NilError(s.T(), err)
    assert.Equal(s.T(), gameService.Flagged, view.Cells[4].State)
}

func (s *GameServiceSuite) TestGetGame() {
    stored := &gameService.Game{Id: "abc", Width: 3, Height: 3, Mines: 1, Status: gameService.StatusInProgress, Cells: make([]gameService.Cell, 9)}
    s.storage.EXPECT().Get(s.ctx, "abc").Return(stored, nil)
    view, err := s.service.GetGame(s.ctx, "abc")
    assert.NilError(s.T(), err)
    assert.Equal(s.T(), "abc", view.Id)
    assert.Equal(s.T(), 9, len(view.Cells))
}

func TestGameServiceSuite(t *testing.T) {
    suite.Run(t, new(GameServiceSuite))
}
