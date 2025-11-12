package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

type Storage struct {
	db *sql.DB
}

// Константа хранит SQL запрос для создания базы данных sheduler и индекса по колонке с датами date
const schema = `
CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT '',
    title VARCHAR(255) NOT NULL DEFAULT '',
    comment TEXT,
    repeat VARCHAR(128) DEFAULT ''
);

CREATE INDEX task_date ON scheduler (date);`

func GetDBPath() string {

	if pathEnv := os.Getenv("TODO_DBFILE"); pathEnv != "" {
		return pathEnv
	}

	return "scheduler.db"

}

func Init(dbFile string) (*Storage, error) {
	var install bool

	_, err := os.Stat(dbFile)
	if err != nil {
		install = true
	}

	connectedDB, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return nil, err
	}

	if install {
		_, err := connectedDB.Exec(schema)
		if err != nil {
			return nil, err
		}
	}

	return &Storage{db: connectedDB}, nil
}

func Close(d *Storage) {
	if d.db != nil {
		d.db.Close()
	}
}
