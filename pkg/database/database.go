package database

import (
	"database/sql"
	"log"
	"time"
)

func NewDb (dbCfg databaseConfig) (*sql.DB, error) {

	dsn := dbCfg.User + ":" + dbCfg.Password + "@tcp(" + dbCfg.Host + ":" + dbCfg.Port + ")/" + dbCfg.DBName


	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	log.Print("Successfully connected to the database")
	return db, nil
}	

