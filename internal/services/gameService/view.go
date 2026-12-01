package gameService

type CellView struct {
    State CellState
    MinesNear int
    Mine bool
}

type GameView struct {
    Id string
    Width int
    Height int
    Mines int
    Status GameStatus
    Player string
    Moves int
    Cells []CellView
}

func (game *Game) View() *GameView {
    cells := make([]CellView, len(game.Cells))
    for i, c := range game.Cells {
        cells[i] = CellView{
            State: c.State,
            MinesNear: c.MinesNear,
            Mine: c.Mine,
        }
    }
    if game.Status == StatusInProgress {
        for i := range cells {
            if cells[i].State != Open {
                cells[i].MinesNear = 0
                cells[i].Mine = false
            }
        }
    }
    return &GameView{
        Id: game.Id,
        Width: game.Width,
        Height: game.Height,
        Mines: game.Mines,
        Status: game.Status,
        Player: game.Player,
        Moves: game.Moves,
        Cells: cells,
    }
}