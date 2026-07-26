package config

import (
	"log"
	"os"
	"strconv"
)

type ServerENV struct {
	Port         int
	ReadTimeout  int
	WriteTimeout int
	IdleTimeout  int
}

type PostgresENV struct {
	User     string
	Password string
	Name     string
	Port     int
}

func LoadServerENV() ServerENV {
	serverPort, err := strconv.Atoi(os.Getenv("SERVER_PORT"))
	if err != nil {
		log.Println(err.Error())
		serverPort = 8082
	}
	readTimeOut, err := strconv.Atoi(os.Getenv("SERVER_READ_TIMEOUT"))
	if err != nil {
		log.Println(err.Error())
		readTimeOut = 5
	}
	writeTimeOut, err := strconv.Atoi(os.Getenv("SERVER_WRITE_TIMEOUT"))
	if err != nil {
		log.Println(err.Error())
		writeTimeOut = 3
	}
	idleTimeOut, err := strconv.Atoi(os.Getenv("SERVER_IDLE_TIMEOUT"))
	if err != nil {
		log.Println(err.Error())
		idleTimeOut = 60
	}

	return ServerENV{Port: serverPort, ReadTimeout: readTimeOut, WriteTimeout: writeTimeOut, IdleTimeout: idleTimeOut}
}

func LoadPostgresENV() (PostgresENV, string) {
	dbDSN := os.Getenv("DATABASE_URL")
	if dbDSN != "" {
		return PostgresENV{}, dbDSN
	}

	user := os.Getenv("POSTGRES_USER")
	password := os.Getenv("POSTGRES_PASSWORD")
	name := os.Getenv("POSTGRES_DB")
	port, err := strconv.Atoi(os.Getenv("POSTGRES_PORT"))
	if err != nil {
		log.Println(err.Error())
		port = 5432
	}

	return PostgresENV{User: user, Password: password, Name: name, Port: port}, ""
}
