package statsStorage

import (
    "context"
    "github.com/Masterminds/squirrel"
    "github.com/pkg/errors"
    "github.com/daefault/PP_Project/internal/models"
)

func (s *StatsStorage) SaveGameResult(ctx context.Context, event *models.GameFinish) error {
    query := squirrel.Insert(tableName).
        Columns(gameIDColumnName, playerColumnName, resultColumnName,
            movesColumnName, durationColumnName,
            widthColumnName, heightColumnName, minesColumnName).
        Values(event.Game_id, event.Player, event.Result,
            event.Moves, event.Duration,
            event.Width, event.Height, event.Mines).
        PlaceholderFormat(squirrel.Dollar)

    queryText, args, err := query.ToSql()
    if err != nil {
        return errors.Wrap(err, "generate query error")
    }
    _, err = s.db.Exec(ctx, queryText, args...)
    if err != nil {
        return errors.Wrap(err, "exec query")
    }
    return nil
}