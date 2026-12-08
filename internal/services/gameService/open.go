package gameService

func (game *Game) Open(x, y int) error {
    if game.Status != StatusInProgress {
        return GameOver
    }
    if x < 0 || y < 0 || x >= game.Width || y >= game.Height {
        return CellOutOfBounds
    }
    if !game.MinesPlaced {
        game.placeMines(game.index(x, y))
    }
    cell := &game.Cells[game.index(x, y)]
    if cell.State == Open || cell.State == Flagged {
        return nil
    }
    game.Moves++
    if cell.Mine {
        cell.State = Open
        game.Status = StatusLost
        return nil
    }
    game.openCell(x, y)
    game.checkWin()
    return nil
}

func (game *Game) openCell(x, y int) {
    if x < 0 || y < 0 || x >= game.Width || y >= game.Height {
        return
    }
    cell := &game.Cells[game.index(x, y)]
    if cell.State == Open || cell.State == Flagged || cell.Mine {
        return
    }
    cell.State = Open
    if cell.MinesNear == 0 {
        for dy := -1; dy <= 1; dy++ {
            for dx := -1; dx <= 1; dx++ {
                if dx == 0 && dy == 0 {
                    continue
                }
                game.openCell(x+dx, y+dy)
            }
        }
    }
}

func (game *Game) checkWin() {
    for i := range game.Cells {
        if game.Cells[i].State != Open && !game.Cells[i].Mine {
            return
        }
    }
    game.Status = StatusWon
}