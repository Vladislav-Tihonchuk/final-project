package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const shema = `
	CREATE TABLE scheduler (id integer primary key autoincrement,
	date text not null default "",
	title varchar(255),
	comment text,
	repeat varchar(128));
	CREATE INDEX dateIndex on scheduler(date);
`

func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	var install bool
	if err != nil {
		install = true
	}
	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}
	if install {
		_, err = db.Exec(shema)
		if err != nil {
			return err
		}

	}
	return nil
}
func Close() error {
	if db != nil {
		return db.Close()
	}
	return nil
}
