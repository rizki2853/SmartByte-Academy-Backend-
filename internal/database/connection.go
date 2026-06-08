package database

import (
	"database/sql"
	"fmt"
	"log"
	"smartbyteAcademy/internal/config"

	_ "github.com/lib/pq"
)

func Connect(conf config.Database) *sql.DB {
	con := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable timezone=%s", conf.Host, conf.Port, conf.User, conf.Password, conf.Name, conf.TimeZone)
	db, err := sql.Open("postgres", con)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	err = db.Ping()
	if err != nil {
		log.Fatal("Failed to ping database:", err)
	}
	return db;
}