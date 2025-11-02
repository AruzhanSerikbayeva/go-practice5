package main

import (
    "database/sql"
    _ "github.com/lib/pq"
    "log"
)

var DB *sql.DB

func InitDB() {
    connStr := "host=localhost port=5432 user=postgres password=aru585 dbname=jobsdb sslmode=disable"
    var err error
    DB, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal(err)
    }

    if err = DB.Ping(); err != nil {
        log.Fatal(err)
    }

    //  таблица jobs
    _, err = DB.Exec(`
        CREATE TABLE IF NOT EXISTS jobs (
            id SERIAL PRIMARY KEY,
            title TEXT NOT NULL,
            company TEXT NOT NULL,
            salary INT NOT NULL,
            created_at TIMESTAMP NOT NULL DEFAULT now()
        )
    `)
    if err != nil {
        log.Fatal(err)
    }

    // тестовые данные
    _, err = DB.Exec(`
        INSERT INTO jobs (title, company, salary)
        SELECT 'Go Developer', 'Kolesa', 600000
        WHERE NOT EXISTS (SELECT 1 FROM jobs)
    `)
    if err != nil {
        log.Fatal(err)
    }

    log.Println("Database initialized")
}
