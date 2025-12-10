package db

import (
	"database/sql"
	"errors"
	"fmt"
)

// DateFormat — формат даты, используемый во всем приложении (YYYYMMDD).
const DateFormat = "20060102"

// Task — структура, отражающая схему таблицы scheduler.
// Теги 'db' используются sqlx для маппинга, 'json' — для API.
type Task struct {
	ID      int64  `db:"id" json:"id"`
	Date    string `db:"date" json:"date"`
	Title   string `db:"title" json:"title"`
	Comment string `db:"comment" json:"comment"`
	Repeat  string `db:"repeat" json:"repeat"`
}

// -------------------------------------------------------------
// CREATE
// -------------------------------------------------------------

// AddTask добавляет новую задачу в базу данных.
func AddTask(task *Task) (int64, error) {
	// ... (без изменений)
	result, err := DB().Exec(`
		INSERT INTO scheduler (date, title, comment, "repeat") 
		VALUES (?, ?, ?, ?)`,
		task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, fmt.Errorf("ошибка при вставке задачи: %w", err)
	}
	return result.LastInsertId()
}

// GetTask извлекает одну задачу из базы данных по ID.
func GetTask(id int64) (*Task, error) {
	task := &Task{}

	err := DB().Get(task, `SELECT id, date, title, comment, "repeat" FROM scheduler WHERE id=?`, id)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {

			return nil, fmt.Errorf("задача с ID %d не найдена", id)
		}
		return nil, fmt.Errorf("ошибка получения задачи по ID %d: %w", id, err)
	}
	return task, nil
}

// Tasks возвращает список ближайших задач.
func Tasks(limit int) ([]*Task, error) {

	query := `
		SELECT * FROM scheduler
		ORDER BY date
	`

	tasks := make([]*Task, 0, limit)
	err := DB().Select(&tasks, query)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return tasks, nil
		}
		return nil, fmt.Errorf("ошибка запроса списка задач: %w", err)
	}

	if tasks == nil {
		return []*Task{}, nil
	}

	return tasks, nil
}

// UpdateTask обновляет существующую задачу в базе данных.
func UpdateTask(task *Task) error {
	res, err := DB().Exec(`
		UPDATE scheduler 
		SET date=?, title=?, comment=?, "repeat"=? 
		WHERE id=?`,
		task.Date, task.Title, task.Comment, task.Repeat, task.ID)

	if err != nil {
		return fmt.Errorf("ошибка обновления задачи по ID %d: %w", task.ID, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// UpdateDate обновляет только поле 'date' для задачи по ID (НОВАЯ ФУНКЦИЯ ШАГА 7).
func UpdateDate(nextDate string, id int64) error {
	res, err := DB().Exec(`
		UPDATE scheduler 
		SET date=?
		WHERE id=?
	`, nextDate, id)

	if err != nil {
		return fmt.Errorf("ошибка обновления даты для задачи ID %d: %w", id, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// DeleteTask удаляет задачу из базы данных по ID.
func DeleteTask(id int64) error {
	res, err := DB().Exec(`DELETE FROM scheduler WHERE id=?`, id)

	if err != nil {
		return fmt.Errorf("ошибка удаления задачи по ID %d: %w", id, err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}
