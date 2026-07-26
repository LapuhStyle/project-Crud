package db

import (
	"errors"
	"log"
	"strconv"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func UpDB(dbURL string) error {
	m, err := migrate.New("file://migrations", dbURL)
	if err != nil {
		log.Println("asd")
		return err
	}

	err = m.Up()
	if errors.Is(err, migrate.ErrNoChange) {
		return nil
	}

	return err
}

func ConstructDB(dsn string, user, pass, nameDB string, port int) string {
	if dsn != "" {
		return dsn
	}

	if user == "" {
		user = "crud"
	}
	if pass == "" {
		pass = "secret"
	}
	if nameDB == "" {
		nameDB = "dbcrud"
	}
	if port == 0 {
		port = 5432
	}
	// dsn := "postgres://crud:secret@localhost:5432/dbcrud"
	dsn = "postgres://" + user + ":" + pass + "@" + "localhost:" + strconv.Itoa(port) + "/" + nameDB + "?sslmode=disable"
	return dsn
}
