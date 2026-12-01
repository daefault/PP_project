package gameService

func (game *Game) Flag (x,y int) error{
	if game.Status != StatusInProgress {
		return GameOver
	}
	if x < 0 || y < 0 || x >= game.Width || y >=game.Height {
		return CellOutOfBounds
	}
	cell := &game.Cells[game.index(x,y)]
	if cell.State == Open {
		return nil
	}
	if cell.State == Flagged {
		cell.State = Closed
	} else{
		cell.State = Flagged
	}
	game.Moves++
	return nil
}