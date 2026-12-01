package statspgstorage

import (
    "context"
    "github.com/Masterminds/squirrel"
    "github.com/pkg/errors"
    "github.com/daefault/PP_Project/internal/models"
)

func (storage *PGstorage) AddFinishedGame(ctx context.Context, event *models.GameFinish) error {
    query := storage.insertQuery(event)
    queryText, args, err := query.ToSql()
    if err != nil {
        return errors.Wrap(err, "generate query error")
    }
    _, err = storage.db.Exec(ctx, queryText, args...)
    if err != nil {
        err = errors.Wrap(err, "exec query")
    }
    return err
}

func (storage *PGstorage) insertQuery(event *models.GameFinish) squirrel.Sqlizer {
    q := squirrel.Insert(tableName).Columns(playerColumnName, resultColumnName).
        Values(event.Player, event.Result).
        PlaceholderFormat(squirrel.Dollar)
    return q
}