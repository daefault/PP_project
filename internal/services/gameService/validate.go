package gameService

import "errors"

const (
    MinSize = 5
    MaxSize = 30
)

var (
    InvalidParams = errors.New("Некорректные параметры игры")
    CellOutOfBounds = errors.New("Клетка вне диапазона")
    GameOver = errors.New("Игра закончена")
)

func validate(width, height, mines int) error {
    if width < MinSize || width > MaxSize || height < MinSize || height > MaxSize {
        return InvalidParams
    }
    total := width * height
    if mines < 1 || mines >= total {
        return InvalidParams
    }
    return nil
}