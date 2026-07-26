package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"project-crud/internal/auth"
	"project-crud/internal/models"
	"project-crud/internal/tasks"
	"project-crud/internal/validate"
	"project-crud/internal/workers"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Circle struct {
	DB     *pgxpool.Pool
	Auth   *auth.Service
	Tasks  *tasks.Service
	WorkCh chan workers.WorkerI
}

// ????
type answer struct {
	Id     int    // task_Id
	Status string // status_id
}

// func (c *Circle) HubHandler(w http.ResponseWriter, r *http.Request) {
// 	userId, email, _, _, valid, err := auth.CheckAuthToken(r.Header.Get("Authorization"))
// 	if err != nil {
// 		log.Println(err.Error())
// 		http.Error(w, models.ErrInternal.Error(), http.StatusBadRequest)
// 		return
// 	}
// 	if !valid {
// 		http.Error(w, "invalid auth token, try register again", http.StatusNetworkAuthenticationRequired)
// 		return
// 	}
// 	var req models.UpperDTO
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		http.Error(w, "invalid json", http.StatusBadRequest)
// 		return
// 	}
// 	switch req.Type {
// 	case "uppercase":
// 		userTask := tasks.TaskUP{
// 			TypeId:  models.Uppercase,
// 			Email:   email,
// 			UserId:  userId,
// 			Payload: tasks.Payload{Text: req.Payload.Text},
// 		}
// 		taskId, statusID, err := c.Tasks.UpperCase(r.Context(), &userTask, c.WorkCh)
// 		if err != nil {
// 			http.Error(w, err.Error(), http.StatusBadRequest)
// 			return
// 		}
// 		status, _ := models.ConvertConstStatusToStr(statusID)
// 		sendJSON(w, answer{Id: taskId, Status: status})
// 	default:
// 		http.Error(w, "invalid task type", http.StatusBadRequest)
// 		return
// 	}
// }

func (c *Circle) HubMain(w http.ResponseWriter, r *http.Request) {
	userId, email, _, _, valid, err := auth.CheckAuthToken(r.Header.Get("Authorization"))
	if err != nil {
		log.Println(err.Error())
		http.Error(w, models.ErrInternal.Error(), http.StatusBadRequest)
		return
	}
	if !valid {
		http.Error(w, "invalid auth token, try register again", http.StatusNetworkAuthenticationRequired)
		return
	}
	ctx := r.Context()

	var req models.UpperDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	req.Type = strings.TrimSpace(req.Type)
	typeId := models.TypeToId(req.Type)

	taskUp := tasks.TaskUP{
		Email:   email,
		UserId:  userId,
		TypeId:  typeId,
		Payload: tasks.Payload{Text: req.Payload.Text},
	}

	taskId, statusId, err := c.Tasks.TasksHub(ctx, &taskUp, c.WorkCh)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	status, _ := models.ConvertConstStatusToStr(statusId)
	sendJSON(w, answer{Id: taskId, Status: status})
}

func (c *Circle) RegisterUserHandler(w http.ResponseWriter, r *http.Request) {
	var req models.UserDTO
	ctx := r.Context()

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := validate.Validate(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	user := auth.UserCred{
		Email: req.Email,
		Pass:  req.Pass,
	}

	tokenJWT, err := c.Auth.Register(ctx, &user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	sendJSON(w, tokenJWT)
}

func sendJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)
	if err := encoder.Encode(data); err != nil {
		http.Error(w, "Ошибка кодирования в JSON", http.StatusInternalServerError)
		return
	}
}

func (c *Circle) LogginUserHandler(w http.ResponseWriter, r *http.Request) {
	authToken := r.Header.Get("Authorization")

	// Если нет токена, но есть тело с email и pass, то возвращается токен
	if authToken == "" && r.Body != nil {
		var req models.UserDTO
		ctx := r.Context()

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		if err := validate.Validate(req); err != nil {
			log.Println(err.Error())
			http.Error(w, models.ErrInternal.Error(), http.StatusBadRequest)
			return
		}

		user := auth.UserCred{
			Email: req.Email,
			Pass:  req.Pass,
		}
		tokenJWT, err := c.Auth.LogginBackToken(ctx, &user)
		if err != nil {
			log.Println(err.Error())
			http.Error(w, models.ErrInternal.Error(), http.StatusBadRequest)
			return
		}

		sendJSON(w, tokenJWT)
		return
	}

	_, _, _, expireTime, valid, err := auth.CheckAuthToken(r.Header.Get("Authorization"))
	if err != nil {
		log.Println(err.Error())
		http.Error(w, models.ErrInternal.Error(), http.StatusBadRequest)
		return
	}
	if !valid {
		http.Error(w, "invalid auth token, try register again", http.StatusNetworkAuthenticationRequired)
		return
	}
	// В целом зачем, если токен валид
	// _, exist, err := db.CheckExist(r.Context(), c.DB, email)
	// if err != nil {
	// 	log.Println(err.Error())
	// 	http.Error(w, models.ErrInternal.Error(), http.StatusInternalServerError)
	// 	return
	// }
	// if !exist {
	// 	http.Error(w, "this user is not exist", http.StatusBadRequest)
	// 	return
	// }

	response := fmt.Sprintf("your token is valid. Expire at: %s", expireTime)

	sendJSON(w, response)
}

func (c *Circle) GetTasksHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userId, _, _, _, valid, err := auth.CheckAuthToken(r.Header.Get("Authorization"))
	if err != nil {
		log.Println(err.Error())
		http.Error(w, models.ErrInternal.Error(), http.StatusBadRequest)
		return
	}
	if !valid {
		http.Error(w, "invalid auth token, try register again", http.StatusNetworkAuthenticationRequired)
		return
	}
	var taskId *int
	var limit int
	var offset int

	vars := mux.Vars(r)

	strId, ok := vars["id"]
	if !ok {
		taskId = nil
	} else {
		intId, errr := strconv.Atoi(strId)
		if errr != nil {
			log.Println(errr.Error())
			http.Error(w, "incorrect task_id value", http.StatusBadRequest)
			return
		}
		taskId = &intId
	}

	status := r.URL.Query().Get("status")
	l := r.URL.Query().Get("limit")
	off := r.URL.Query().Get("offset")

	if status != "" {
		status = strings.TrimSpace(status)
	}

	if l != "" {
		limit, err = strconv.Atoi(l)
		if err != nil {
			log.Println(err.Error())
			http.Error(w, "incorrect limit value", http.StatusBadRequest)
			return
		}
	}
	if off != "" {
		offset, err = strconv.Atoi(off)
		if err != nil {
			log.Println(err.Error())
			http.Error(w, "incorrect offset value", http.StatusBadRequest)
			return
		}
	}

	filters := models.TaskFilter{
		UserId: userId,
		Id:     taskId,
		Limit:  limit,
		Status: status,
		Offset: offset,
	}
	tasks, err := c.Tasks.GetTasks(ctx, &filters)
	// tasks, err := task.TakeTasks(ctx, c.DB)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	sendJSON(w, tasks)
	// сделать статус int
}
