package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"project-crud/internal/auth"
	"project-crud/internal/models"
	"project-crud/internal/tasks"
	"project-crud/internal/workers"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskFinisherBond struct {
	pool *pgxpool.Pool
}

type UserLaunchBond struct {
	pool *pgxpool.Pool
}

type TaskManipulationBond struct {
	pool *pgxpool.Pool
}

// Инициализируем структуру, которая будет содрежать в себе pool и реализовывать интерфейс TaskFinisher из workers
func NewTaskFinisher(pool *pgxpool.Pool) *TaskFinisherBond {
	return &TaskFinisherBond{pool: pool}
}

// auth + db
func NewUserLaunch(pool *pgxpool.Pool) *UserLaunchBond {
	return &UserLaunchBond{pool: pool}
}

// task + db
func NewTaskManipulator(pool *pgxpool.Pool) *TaskManipulationBond {
	return &TaskManipulationBond{pool: pool}
}

// type TaskFilter struct {
// 	UserId int
// 	Id     *int
// 	Limit  int
// 	Status string
// 	Offset int
// }

// type TaskDetails struct {
// 	Id       *int
// 	Status   string
// 	TypeName string
// 	Result   sql.NullString
// 	Attempts int
// }

func InitConn(ctx context.Context, dsn string) *pgxpool.Pool {
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic(err)
	}
	return db
}

func (u *UserLaunchBond) CheckExist(ctx context.Context, email string) (int, bool, error) {
	var userId int
	found := false

	err := u.pool.QueryRow(
		ctx,
		`SELECT id FROM users WHERE email = $1`,
		email,
	).Scan(&userId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, found, nil
		}
		log.Println(err.Error())
		return 0, found, models.ErrInternal
	}
	found = true

	return userId, found, nil
}

func (u *UserLaunchBond) RegisterUser(ctx context.Context, user *auth.UserCred) (int, error) {
	tx, err := u.pool.Begin(ctx)
	if err != nil {
		log.Println(err.Error())
		return 0, models.ErrInternal
	}
	defer tx.Rollback(ctx)

	var userId int
	err = tx.QueryRow(ctx,
		`INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id`,
		user.Email, user.Pass).Scan(&userId)
	if err != nil {
		log.Println(err.Error())
		return 0, models.ErrInternal
	}

	if err := tx.Commit(ctx); err != nil {
		log.Println(err.Error())
		return 0, models.ErrInternal
	}
	return userId, nil
}

func (u *UserLaunchBond) BackLogginPassHash(ctx context.Context, email string) (string, error) {
	var passHash string
	err := u.pool.QueryRow(ctx,
		`SELECT password_hash FROM users WHERE email = $1`, email).Scan(&passHash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		log.Println(err.Error())
		return "", models.ErrInternal
	}

	return passHash, nil
}

func (t *TaskManipulationBond) MakeTask(ctx context.Context, userTask *tasks.TaskUP, data []byte) error {
	tx, err := t.pool.Begin(ctx)
	if err != nil {
		log.Println(err.Error())
		return models.ErrInternal
	}
	defer tx.Rollback(ctx)

	var taskId int
	errr := tx.QueryRow(ctx,
		`INSERT INTO tasks (user_id, payload, status_id, type_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id`,
		userTask.UserId, data, models.Pending, userTask.TypeId).Scan(&taskId)
	if errr != nil && !errors.Is(errr, sql.ErrNoRows) {
		log.Println(errr.Error())
		return models.ErrInternal
	}
	userTask.StatusId = models.Pending
	userTask.TaskId = taskId

	if err = tx.Commit(ctx); err != nil {
		log.Println(err.Error())
		return models.ErrInternal
	}
	return nil
}

// На данном этапе мы взяли userId, теперь осталось сохранить в таблицу task.
// А еще на вход функции надо отправить сырой json таска.

func (t *TaskManipulationBond) UpdateStatus(ctx context.Context, taskId, statusId int) error {
	tx, err := t.pool.Begin(ctx)
	if err != nil {
		log.Println(err.Error())
		return models.ErrInternal
	}
	defer tx.Rollback(ctx)

	_, errr := tx.Exec(ctx,
		`UPDATE tasks
		SET
			status_id = $1,
			updated_at = NOW()
		WHERE id = $2`, statusId, taskId)
	if errr != nil {
		if errors.Is(errr, sql.ErrNoRows) {
			return errors.New("No data for this task")
		}
		log.Println(errr.Error())
		return errr
	}

	if err = tx.Commit(ctx); err != nil {
		log.Println(err.Error())
		return models.ErrInternal
	}

	return nil
}

func UpdateResult(ctx context.Context, pool *pgxpool.Pool, taskId int, result string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		log.Println(err.Error())
		return models.ErrInternal
	}
	defer tx.Rollback(ctx)

	_, errr := tx.Exec(ctx,
		`UPDATE tasks
		SET
			status_id = $1,
			result = $2,
			updated_at = NOW()
		WHERE id = $3`, models.Done, result, taskId)
	if errr != nil {
		if errors.Is(errr, sql.ErrNoRows) {
			return errors.New("No data for this task")
		}
		log.Println(errr.Error())
		return errr
	}

	if err = tx.Commit(ctx); err != nil {
		log.Println(err.Error())
		return models.ErrInternal
	}

	return nil
}

func UpdateError(ctx context.Context, pool *pgxpool.Pool, taskId, statusId int, errTask string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		log.Println(err.Error())
		return models.ErrInternal
	}
	defer tx.Rollback(ctx)

	_, errr := tx.Exec(ctx,
		`UPDATE tasks
		SET
			status_id = $1,
			errorTask = $2,
			updated_at = NOW()
		WHERE id = $3`, statusId, errTask, taskId)
	if errr != nil {
		if errors.Is(errr, sql.ErrNoRows) {
			return errors.New("No data for this task")
		}
		log.Println(errr.Error())
		return errr
	}

	if err = tx.Commit(ctx); err != nil {
		log.Println(err.Error())
		return models.ErrInternal
	}

	return nil
}

func UpdateAttempts(ctx context.Context, pool *pgxpool.Pool, taskId, attempts int) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		log.Println(err.Error())
		return models.ErrInternal
	}
	defer tx.Rollback(ctx)

	_, errr := tx.Exec(ctx,
		`UPDATE tasks
		SET		
			attempts = $1,
			updated_at = NOW()
		WHERE id = $2`, attempts, taskId)
	if errr != nil {
		if errors.Is(errr, sql.ErrNoRows) {
			return errors.New("No data for this task")
		}
		log.Println(errr.Error())
		return errr
	}

	if err = tx.Commit(ctx); err != nil {
		log.Println(err.Error())
		return models.ErrInternal
	}

	return nil
}

func (r *TaskFinisherBond) FinishTask(ctx context.Context, result workers.TaskResult) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		log.Println(err.Error())
		return models.ErrInternal
	}
	defer tx.Rollback(ctx)

	_, errr := tx.Exec(ctx,
		`UPDATE tasks
		SET		
			status_id = $1,
			result = $2,
			errorTask = $3,
			attempts = $4,
			updated_at = NOW()
		WHERE id = $5`, result.StatusId, result.Result, result.Error, result.Attempts, result.TaskId)
	if errr != nil {
		if errors.Is(errr, sql.ErrNoRows) {
			return errors.New("No data for this task")
		}
		log.Println(errr.Error())
		return errr
	}

	if err = tx.Commit(ctx); err != nil {
		log.Println(err.Error())
		return models.ErrInternal
	}

	return nil
}

func (t *TaskManipulationBond) TakeTasks(ctx context.Context, filt *models.TaskFilter) ([]models.TaskDetails, error) {
	query := `
	SELECT
			tasks.id,
			task_type.name,
			status_type.name,
			tasks.result,
			tasks.attempts
	FROM tasks
	JOIN task_type ON tasks.type_id = task_type.task_type_id
	JOIN status_type ON tasks.status_id = status_type.status_type_id
	WHERE tasks.user_id = $1`

	filters := []any{filt.UserId}
	filtersCount := 2

	if filt.Id != nil {
		query += fmt.Sprintf(" AND tasks.id = $%d", filtersCount)
		filters = append(filters, *filt.Id)
		filtersCount++
	}
	if filt.Status != "" {
		query += fmt.Sprintf(" AND status_type.name = $%d", filtersCount)
		filters = append(filters, filt.Status)
		filtersCount++
	}
	query += " ORDER BY tasks.id ASC"

	if filt.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", filtersCount)
		filters = append(filters, filt.Limit)
		filtersCount++
	}

	if filt.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", filtersCount)
		filters = append(filters, filt.Offset)
		filtersCount++
	}

	rows, err := t.pool.Query(ctx, query, filters...)
	if err != nil {
		log.Println(err.Error())
		return nil, models.ErrInternal
	}
	defer rows.Close()

	var tasks []models.TaskDetails
	for rows.Next() {
		var td models.TaskDetails
		err := rows.Scan(&td.Id, &td.TypeName, &td.Status, &td.Result, &td.Attempts)
		if err != nil {
			log.Println(err.Error())
			return nil, models.ErrInternal
		}
		tasks = append(tasks, td)
	}
	if err = rows.Err(); err != nil {
		log.Println(err.Error())
		return nil, models.ErrInternal
	}
	return tasks, nil
}
