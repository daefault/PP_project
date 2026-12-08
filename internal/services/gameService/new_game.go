package gameService

import (
    "math/rand"
    "time"
)

func (game *Game) index(x, y int) int {
    return y*game.Width + x
}

func (game *Game) placeMines(exclude int) {
    if game.Num_generator == nil {
        game.Num_generator = rand.New(rand.NewSource(time.Now().UnixNano()))
    }
    positions := make([]int, 0, game.Width*game.Height-1)
    for i := 0; i < game.Width*game.Height; i++ {
        if i != exclude {
            positions = append(positions, i)
        }
    }
    placement := game.Num_generator.Perm(len(positions))
    for _, pos := range placement[:game.Mines] {
        game.Cells[positions[pos]].Mine = true
    }
    for y := 0; y < game.Height; y++ {
        for x := 0; x < game.Width; x++ {
            if game.Cells[game.index(x, y)].Mine {
                continue
            }
            game.Cells[game.index(x, y)].MinesNear = game.countNeighborMines(x, y)
        }
    }
    game.MinesPlaced = true
}

func (game *Game) countNeighborMines(x, y int) int {
    count := 0
    for dy := -1; dy <= 1; dy++ {
        for dx := -1; dx <= 1; dx++ {
            if dx == 0 && dy == 0 {
                continue
            }
            neighbor_x, neighbor_y := x+dx, y+dy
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