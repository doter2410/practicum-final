package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func scanTasks(rows *sql.Rows) ([]*Task, error) {
	var res []*Task
	for rows.Next() {
		t := Task{}
		err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
		if err != nil {
			return nil, err
		}
		res = append(res, &t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if res == nil {
		res = []*Task{}
	}
	return res, nil
}

func AddTask(task *Task) (int, error) {
	res, err := DB.Exec(`INSERT INTO scheduler (date, title, comment, repeat)
	VALUES (:date, :title, :comment, :repeat)`,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat))
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func UpdateTask(task *Task) error {
	res, err := DB.Exec(`UPDATE scheduler SET date = :date, title = :title, comment = :comment, repeat = :repeat WHERE id = :id`,
		sql.Named("id", task.ID),
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat))

	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}
	return nil

}

func UpdateDate(next string, id string) error {
	res, err := DB.Exec(`UPDATE scheduler SET date = :date WHERE id = :id`, sql.Named("date", next), sql.Named("id", id))
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}
	return nil
}
func DeleteTask(id string) error {
	res, err := DB.Exec(`DELETE FROM scheduler WHERE id = :id`, sql.Named("id", id))
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("Случилась ошибка при удалении")
	}

	return nil
}

func GetTasks(limit int) ([]*Task, error) {

	rows, err := DB.Query(`SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT :limit`,
		sql.Named("limit", limit))
	if err != nil {
		return nil, err
	}

	return scanTasks(rows)
}

func GetTasksByDate(date string, limit int) ([]*Task, error) {

	rows, err := DB.Query(`SELECT * FROM scheduler WHERE date = :date LIMIT :limit`,
		sql.Named("date", date),
		sql.Named("limit", limit))
	if err != nil {
		return nil, err
	}
	return scanTasks(rows)
}

func GetTasksBySearch(search string, limit int) ([]*Task, error) {

	rows, err := DB.Query(`SELECT * FROM scheduler WHERE LOWER(title) LIKE LOWER(:search) OR LOWER(comment) LIKE LOWER(:search) ORDER BY date LIMIT :limit`,
		sql.Named("search", "%"+search+"%"),
		sql.Named("limit", limit))
	if err != nil {
		return nil, err
	}
	return scanTasks(rows)
}

func GetTask(id string) (*Task, error) {

	row := DB.QueryRow(`SELECT id, date, title, comment, repeat FROM scheduler WHERE id = :id`, sql.Named("id", id))
	t := Task{}
	err := row.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
