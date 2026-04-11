package api

// api
// Функции:
// Init(mx *chi.Mux): Инициализация Handler-ов для api
// jsonError(w http.ResponseWriter, err string, code int): Вывод ошибки в json
// writeJson(w http.ResponseWriter, data any): Запись ответа в json
// sendEmptyJson(w http.ResponseWriter): Пустой ответ в json
// checkDate(task *db.Task): Проверка даты
// trimResponce(t *db.Task): Обрезаем пробелы в пришедшем запросе

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/Marel777/go-basic-final/pkg/db"
	"github.com/go-chi/chi/v5"
)

// Инициализация Handler-ов для api
func Init(mx *chi.Mux) {
	mx.Get("/api/nextdate", nextDateHandler)   // Возврат nextdate
	mx.Post("/api/task", addTaskHandler)       // Добавление задачи
	mx.Get("/api/task", getTaskHandler)        // Вывод одной задачи
	mx.Put("/api/task", updTaskHandler)        // Редактирование задачи
	mx.Get("/api/tasks", tasksHandler)         // Вывод списка задач
	mx.Post("/api/task/done", doneTaskHandler) // Отметка задачи как выполненной
	mx.Delete("/api/task", delTaskHandler)     // Удаление задачи
}

// Вывод ошибки в json
func jsonError(w http.ResponseWriter, errMessage string, code int) {
	type errMsg struct {
		Message string `json:"error"`
	}
	er := errMsg{errMessage}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	jsonData, err := json.Marshal(er)
	if err != nil {
		log.Printf("error on error serialization %s\n", err)
		return
	}
	w.Write(jsonData)
	log.Printf("http error: %s\n", errMessage)
	// json.NewEncoder(w).Encode(errMsg)
}

// Запись ответа в json
func writeJson(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	jsonData, err := json.Marshal(data)
	if err != nil {
		jsonError(w, "serialization error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write(jsonData)
}

// Пустой ответ в json
func sendEmptyJson(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("{}"))
}

// Проверка даты
func checkDate(task *db.Task) error {
	now := time.Now()
	if len(task.Date) == 0 {
		task.Date = now.Format(dateMask)
	}
	t, err := time.Parse(dateMask, task.Date)
	if err != nil {
		return err
	}
	next := now.Format(dateMask)
	if len(task.Repeat) != 0 {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}
	// если сегодня (now) больше task.Date (t)
	if afterNow(now, t) {
		if len(task.Repeat) == 0 {
			// если правила повторения нет, то берём сегодняшнее число
			task.Date = now.Format(dateMask)
		} else {
			// в противном случае, берём вычисленную ранее следующую дату
			task.Date = next
		}
	}
	return nil
}

// Обрезаем пробелы в пришедшем запросе
func trimResponce(t *db.Task) {
	t.Id = strings.Trim(t.Id, " ")
	t.Date = strings.Trim(t.Date, " ")
	t.Title = strings.Trim(t.Title, " ")
	t.Comment = strings.Trim(t.Comment, " ")
	t.Repeat = strings.Trim(t.Repeat, " ")
}
