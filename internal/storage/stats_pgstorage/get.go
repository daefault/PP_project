package statspgstorage

import (
    "context"
    "github.com/Masterminds/squirrel"
    "github.com/pkg/errors"
    "github.com/daefault/PP_Project/internal/models"
)

func (storage *PGstorage) GetPlayerStats(ctx context.Context, player string) (*models.PlayerStats, error) {
    query := storage.getQuery(player)
    queryText, args, err := query.ToSql()
    if err != nil {
        return nil, errors.Wrap(err, "generate query error")
    }
    rows, err := storage.db.Query(ctx, queryText, args...)
    if err != nil {
        return nil, errors.Wrap(err, "quering error")
    }

    var events []*models.GameFinish
    for rows.Next() {
        var event models.GameFinish
        if err := rows.Scan(&event.Player, &event.Status); err != nil {
            return nil, errors.Wrap(err, "failed to scan row")
        }
        events = append(events, &event)
    }

    stats := &models.PlayerStats{Player: player}
    for _, event := range events {
        stats.Games++
        if event.Status == 1 {
            stats.Won++
        }
        if event.Status == 2 {
            stats.Lost++
        }
    }
    return stats, nil
}

func (storage *PGstorage) getQuery(player string) squirrel.Sqlizer {
    q := squirrel.Select(playerColumnName, statusColumnName).From(tableName).
        Where(squirrel.Eq{playerColumnName: player}).PlaceholderFormat(squirrel.Dollar)
    return q
}