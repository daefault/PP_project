package statsStorage

import (
    "context"
    "github.com/Masterminds/squirrel"
    "github.com/pkg/errors"
    "github.com/daefault/PP_Project/internal/models"
)

func (s *StatsStorage) GetGameResultsByPlayer(ctx context.Context, player string) ([]*models.GameFinish, error) {
    query := squirrel.Select(gameIDColumnName, playerColumnName, resultColumnName,
        movesColumnName, durationColumnName,
        widthColumnName, heightColumnName, minesColumnName).
        From(tableName).
        Where(squirrel.Eq{playerColumnName: player}).
        PlaceholderFormat(squirrel.Dollar)

    queryText, args, err := query.ToSql()
    if err != nil {
        return nil, errors.Wrap(err, "generate query error")
    }
    rows, err := s.db.Query(ctx, queryText, args...)
    if err != nil {
        return nil, errors.Wrap(err, "query error")
    }

    var results []*models.GameFinish
    for rows.Next() {
        var e models.GameFinish
        if err := rows.Scan(&e.Game_id, &e.Player, &e.Result, &e.Moves,
            &e.Duration, &e.Width, &e.Height, &e.Mines); err != nil {
            return nil, errors.Wrap(err, "failed to scan row")
        }
        results = append(results, &e)
    }
    return results, nil
}