package main

import (
	"context"
	"log"
	"net/http"
	"project-crud/internal/auth"
	"project-crud/internal/config"
	"project-crud/internal/db"
	"project-crud/internal/handlers"
	"project-crud/internal/http_server"
	"project-crud/internal/models"
	"project-crud/internal/tasks"
	"project-crud/internal/workers"
	"sync"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Не удалось загрузить .env", err)
	}

	// Подгрузка глобальных переменных, как, например, Max_Attempts и Max_Workers
	models.LoadModels()
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	r := mux.NewRouter()
	wg := sync.WaitGroup{}
	// Канал, по которому будут передаваться заявки на выполнение задачи
	goals := make(chan workers.WorkerI, models.MaxWorkers)
	// Подгружаю переменные окружения для server
	sENV := config.LoadServerENV()
	// Подгружаю либо переменные .env отдельно, либо сразу dsn
	dbENV, dbURL := config.LoadPostgresENV()
	// Собираю url или возвращаю готовый из env
	dbURL = db.ConstructDB(dbURL, dbENV.User, dbENV.Password, dbENV.Name, dbENV.Port)
	if err := db.UpDB(dbURL); err != nil {
		log.Fatal(err)
	}

	// Создаю пул подключений к БД постгресс
	pool := db.InitConn(ctx, dbURL)
	defer pool.Close()

	// Создаем структуры, связанные с pool для реализации методов на БД слое
	finisher := db.NewTaskFinisher(pool)
	userRepo := db.NewUserLaunch(pool)
	tasksRepo := db.NewTaskManipulator(pool)

	// Делаем матрешку. authService содержит в себе интерфейс UserLaunch (поле repo). Кладем туда структуру userRepo, которая реализует интерфейс для связи с БД, UserLaunch.
	// Таким образом, эта authSrc структура начинает автоматически реализовывать интерфейс от userRepo.
	// Но из-за того, что поле repo неэкспортинуемое, то методы для связи с БД будут доступны только в пакете auth.
	authService := auth.NewService(userRepo)
	tasksService := tasks.NewService(tasksRepo)

	circle := handlers.Circle{
		DB:     pool,
		Auth:   authService,
		Tasks:  tasksService,
		WorkCh: goals,
	}

	// Настройка таймингов ответа и чтения для сервера
	server, err := http_server.NewServer("localhost", r,
		http_server.WithPort(&sENV.Port),
		http_server.WithReadTimeOut(&sENV.ReadTimeout),
		http_server.WithWriteTimeOut(&sENV.WriteTimeout),
		http_server.WithIdleTimeOut(&sENV.IdleTimeout))
	if err != nil {
		log.Printf("Server settings default: %v\n", err)
	}

	wg.Add(1)
	// Запускаем слушащего воркера, который внутри себя запускает исполняющих задачи воркеров по семафору.
	go workers.Worker(ctx, &wg, finisher, goals)

	r.HandleFunc("/auth/register", circle.RegisterUserHandler).Methods("POST")
	r.HandleFunc("/auth/loggin", circle.LogginUserHandler).Methods("POST")
	r.HandleFunc("/quest", circle.HubMain).Methods("POST")
	r.HandleFunc("/tasks/{id}", circle.GetTasksHandler).Methods("GET")
	r.HandleFunc("/tasks", circle.GetTasksHandler).Methods("GET")

	log.Println("Server is starting")
	err = server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}

	wg.Wait()
}
