package gameService

func (game *Game) index(x, y int) int {
	return y*game.Width + x
}

func (game *Game) placeMines() {
	total := game.Width * game.Height
	placement := game.Num_generator.Perm(total)
	for _, pos:= range placement[:game.Mines]{
		game.Cells[pos].Mine = true
	}
	for y :=0; y< game.Height; y++ {
		for x:= 0; x < game.Width; x++{
			if game.Cells[game.index(x,y)].Mine {
				continue
			}
			game.Cells[game.index(x,y)].MinesNear = game.countNeighborMines(x, y)
		}
	}
}

func (game *Game) countNeighborMines(x, y int) int {
	count := 0
	for dy := -1; dy <=1; dy++{
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0{
				continue
			}
			neighbor_x, neighbor_y := x + dx, y + dy
			if neighbor_x < 0 || neighbor_y < 0 || neighbor_x >= game.Width || neighbor_y >= game.Height {
				continue
			} 
			if game.Cells[game.index(neighbor_x, neighbor_y)].Mine {
				count++
			}
		}
	}
	return count
}
