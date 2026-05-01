package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

const schema = (`
CREATE TABLE scheduler (
id INTEGER PRIMARY KEY AUTOINCREMENT, 
date VARCHAR(8) NOT NULL DEFAULT "", 
title VARCHAR(256) NOT NULL DEFAULT "", 
comment TEXT NOT NULL DEFAULT "", 
repeat VARCHAR(128) NOT NULL DEFAULT "" 
); 
CREATE INDEX idx_scheduler_date ON scheduler (date);
`)

func Init(dbFile string) (*sql.DB, error) {
	_, err := os.Stat(dbFile)
	install := os.IsNotExist(err)

	db, err := sql.Open("sqlite", dbFile)
	if err != nil{
		return nil, err
	}

	if install{
		_, err = db.Exec(schema)
		if err != nil{
			return nil, err
		}
	}

	return db, nil
}
