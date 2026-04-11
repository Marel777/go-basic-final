package db

// Работа с заданиями планировщика в базе данных
// Функции:
// AddTask: Добавить задачу в БД
// UpdateTask: Редактировать задачу в БД
// DeleteTask: Удалить задачу из БД
// UpdateDate: Редактирование даты задачи
// GetTask: Выбрать одну задачу, по заданному id
// Tasks: Получить список задач
// openQuery: Открывает запрос, в зависимости от поисковых параметров

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"
)

// Структура для хранения задания планировщика
type Task struct {
	Id      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// Добавление
func AddTask(task *Task) (int64, error) {
	var id int64
	res, err := DB.Exec(
		"INSERT INTO scheduler (date, title, comment, repeat) "+
			"VALUES (:date, :title, :comment, :repeat)",
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat))
	if err == nil {
		id, err = res.LastInsertId()
	}
	return id, err
}

// Редактирование
func UpdateTask(task *Task) error {
	var intId int64
	intId, err := strconv.ParseInt(task.Id, 10, 64)
	if err != nil {
		return errors.New("could not convert given id to int")
	}
	query := `UPDATE scheduler set date = :date, 
				title = :title, 
				comment = :comment, 
				repeat = :repeat 
				WHERE id = :id`
	res, err := DB.Exec(query,
		sql.Named("id", intId),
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
		return errors.New("incorrect id for updating task")
	}
	return nil
}

// Удаление
func DeleteTask(id string) error {
	var intId int64
	intId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return errors.New("could not convert given id to int")
	}
	query := "DELETE FROM scheduler WHERE id = :id"
	_, err = DB.Exec(query, sql.Named("id", intId))
	return err
}

// Редактирование даты
func UpdateDate(next string, id string) error {
	var intId int64
	intId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return errors.New("could not convert given id to int")
	}
	res, err := DB.Exec(
		"UPDATE scheduler set date = :date "+
			"WHERE id = :id",
		sql.Named("date", next),
		sql.Named("id", intId))
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("incorrect id for updating task")
	}
	return nil
}

// Выбрать задачу по id
func GetTask(id string) (*Task, error) {
	getId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, errors.New("could not convert given id to int")
	}
	row := DB.QueryRow("SELECT id, date, title, comment, repeat FROM scheduler WHERE id = :id",
		sql.Named("id", getId))
	t := Task{}
	err = row.Scan(&t.Id, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	// Проверка на NODATAFOUND
	if err == sql.ErrNoRows {
		return &t, errors.New("no data found")
	}
	// Остальные ошибки
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// Получить список задач
func Tasks(limit int, search string) ([]*Task, error) {
	res := []*Task{}
	// Открываем запрос
	rows, err := openQuery(limit, search)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		t := Task{}
		err := rows.Scan(&t.Id, &t.Date, &t.Title, &t.Comment, &t.Repeat)
		// Проверка на NODATAFOUND
		if err == sql.ErrNoRows {
			return make([]*Task, 0), errors.New("no data found")
		}
		// Остальные ошибки
		if err != nil {
			return nil, err
		}
		res = append(res, &t)
	}
	err = rows.Err()
	if err != nil {
		return res, err
	}
	return res, nil
}

// Открываем запрос по таскам в зависимости от параметров поиска
func openQuery(limit int, search string) (*sql.Rows, error) {
	// Запрос без поисковой строки
	if strings.Trim(search, " ") == "" {
		return DB.Query("SELECT id,date,title,comment,repeat "+
			"FROM scheduler "+
			"ORDER BY date, title "+
			"LIMIT :limit",
			sql.Named("limit", limit))
	}
	// Try date
	searchDate, err := time.Parse("02.01.2006", strings.Trim(search, " "))
	if err != nil {
		// Запрос для поиска по заголовку и коментарию
		search = "%" + search + "%"
		return DB.Query("SELECT id,date,title,comment,repeat "+
			"FROM scheduler "+
			"WHERE title like :search or comment like :search "+
			"ORDER BY date, title "+
			"LIMIT :limit",
			sql.Named("limit", limit),
			sql.Named("search", search))
	}
	// Запрос поиска по дате
	return DB.Query("SELECT id,date,title,comment,repeat "+
		"FROM scheduler "+
		"WHERE date = :search "+
		"ORDER BY date, title "+
		"LIMIT :limit",
		sql.Named("limit", limit),
		sql.Named("search", searchDate.Format("20060102")))
}
