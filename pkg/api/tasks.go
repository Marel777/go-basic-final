package api

// Обработчики для работы с планировщиком
// Функции
// addTaskHandler(w http.ResponseWriter, r *http.Request): Добаление задачи
// tasksHandler(w http.ResponseWriter, r *http.Request): Вывод списка задач
// getTaskHandler(w http.ResponseWriter, r *http.Request): Вывод одной задачи
// updTaskHandler(w http.ResponseWriter, r *http.Request): Редактирование задачи
// doneTaskHandler(w http.ResponseWriter, r *http.Request): Отметка задачи как выполненной
// delTaskHandler(w http.ResponseWriter, r *http.Request): Удаление задачи

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Marel777/go-basic-final/pkg/db"
)

const limitCount int = 25 // Лимит на количество записей из БД

// Список задач
type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// POST /api/task
// Добаление задачи
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	var buf bytes.Buffer
	_, err := buf.ReadFrom(r.Body)
	if err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err = json.Unmarshal(buf.Bytes(), &task); err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if len(task.Title) == 0 {
		jsonError(w, "nil title given", http.StatusBadRequest)
		return
	}
	err = checkDate(&task)
	if err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	var id int64
	id, err = db.AddTask(&task)
	if err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	res := map[string]string{"id": strconv.FormatInt(id, 10)}
	writeJson(w, res)
}

// GET /api/tasks
// Вывод списка задач
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	tasks, err := db.Tasks(limitCount, search)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJson(w, TasksResp{Tasks: tasks})
}

// GET /api/task
// Вывод одной задачи
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if strings.Trim(id, " ") == "" {
		jsonError(w, "no id specified", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJson(w, task)
}

// PUT /api/task
// Редактирование задачи
func updTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	var buf bytes.Buffer
	_, err := buf.ReadFrom(r.Body)
	if err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err = json.Unmarshal(buf.Bytes(), &task); err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if len(strings.Trim(task.Title, " ")) == 0 {
		jsonError(w, "nil title given", http.StatusBadRequest)
		return
	}
	err = checkDate(&task)
	if err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	err = db.UpdateTask(&task)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sendEmptyJson(w)
}

// POST /api/task/done
// Отметка задачи как выполненной, перевод на следующую дату или удаление
func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if strings.Trim(id, " ") == "" {
		jsonError(w, "no id specified", http.StatusBadRequest)
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if task.Repeat == "" { // Нет шаблона повторения. Удаляем
		err = db.DeleteTask(id)
		if err != nil {
			jsonError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else { // Есть шаблон повтора. Обновляем дату
		nd, err := NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			jsonError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		err = db.UpdateDate(nd, task.Id)
		if err != nil {
			jsonError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	sendEmptyJson(w)
}

// DELETE /api/task
// Удаление задачи
func delTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if strings.Trim(id, " ") == "" {
		jsonError(w, "no id specified", http.StatusBadRequest)
		return
	}
	err := db.DeleteTask(id)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sendEmptyJson(w)
}
