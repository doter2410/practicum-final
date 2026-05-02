package db

import "database/sql"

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

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

const DBName = "scheduler.db"

var DB *sql.DB
