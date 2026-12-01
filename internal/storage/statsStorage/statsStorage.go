package statsStorage

import (
    "context"
    "fmt"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/pkg/errors"
)

type StatsStorage struct {
    db *pgxpool.Pool
}

func NewStatsStorage(connString string) (*StatsStorage, error) {
    config, err := pgxpool.ParseConfig(connString)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка парсинга конфига")
    }

    db, err := pgxpool.NewWithConfig(context.Background(), config)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка подключения")
    }
    storage := &StatsStorage{
        db: db,
    }
    err = storage.initTables()
    if err != nil {
        return nil, err
    }

    return storage, nil
}

func (s *StatsStorage) initTables() error {
    sql := fmt.Sprintf(`
    CREATE TABLE IF NOT EXISTS %v (
        %v SERIAL PRIMARY KEY,
        %v VARCHAR(100) NOT NULL,
        %v VARCHAR(100) NOT NULL,
        %v VARCHAR(20) NOT NULL,
        %v INT NOT NULL,
        %v INT NOT NULL,
        %v INT NOT NULL,
        %v INT NOT NULL,
        %v INT NOT NULL
    )`, tableName, idColumnName, gameIDColumnName, playerColumnName, resultColumnName, movesColumnName, durationColumnName, widthColumnName, heightColumnName, minesColumnName)
    _, err := s.db.Exec(context.Background(), sql)
    if err != nil {
        return errors.Wrap(err, "init tables")
    }
    return nil
}