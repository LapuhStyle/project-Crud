package models

import (
	"database/sql"
	"errors"
	"log"
	"os"
	"strconv"
	"strings"
)

var ErrInternal = errors.New("internal server error")

const (
	Uppercase   = 1
	ReverseText = 2
	Count_words = 3

	Pending    = 1
	Processing = 2
	Done       = 3
	Failed     = 4
)

var (
	MaxWorkers  int
	MaxAttempts int
)

type TaskFilter struct {
	UserId int
	Id     *int
	Limit  int
	Status string
	Offset int
}

type TaskDetails struct {
	Id       *int
	Status   string
	TypeName string
	Result   sql.NullString
	Attempts int
}

func LoadModels() error {
	w := os.Getenv("MAX_WORKERS")
	a := os.Getenv("MAX_ATTEMPTS")
	var err error
	MaxWorkers, err = strconv.Atoi(w)
	if err != nil {
		log.Println(err.Error())
		return errors.New("Bad values in env")
	}
	MaxAttempts, err = strconv.Atoi(a)
	if err != nil {
		log.Println(err.Error())
		return errors.New("Bad values in env")
	}

	return nil
}

func ConvertConstStatusToStr(id int) (string, error) {
	switch id {
	case 1:
		return "Pending", nil
	case 2:
		return "Processing", nil
	case 3:
		return "Done", nil
	case 4:
		return "Failed", nil
	default:
		return "", errors.New("Incorrect status code")
	}
}

func ConvertConstStatusToInt(name string) (int, error) {
	switch name {
	case "Pending":
		return 1, nil
	case "Processing":
		return 2, nil
	case "Done":
		return 3, nil
	case "Failed":
		return 4, nil
	default:
		return 0, errors.New("Incorrect status code")
	}
}

func TypeToId(t string) int {
	switch strings.TrimSpace(t) {
	case "uppercase":
		return Uppercase
	case "reverse":
		return ReverseText
	case "countwords":
		return Count_words
	default:
		return 0
	}
}
