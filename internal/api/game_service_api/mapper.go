package game_service_api

import (
    "github.com/daefault/PP_Project/internal/pb/models"
    service "github.com/daefault/PP_Project/internal/services/gameService"
)

func mapGameView(view *service.GameView) *models.GameModel {
    cells := make([]*models.CellModel, 0, len(view.Cells))
    for _, c := range view.Cells {
        cells = append(cells, &models.CellModel{
            State: int32(c.State),
            MinesNear: int32(c.MinesNear),
            Mine: c.Mine,
        })
    }

    return &models.GameModel{
        Id: view.Id,
        Width: int32(view.Width),
        Height: int32(view.Height),
        Mines: int32(view.Mines),
        Status: int32(view.Status),
        Player: view.Player,
        Moves: int32(view.Moves),
        Cells: cells,
    }
}