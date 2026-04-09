package db

// Пакет для работы с БД.
// Описание функций:
// Init(dbfile string): инициализация и открытие БД
// checkDb(dbFile string): проверка наличия файла базы данных
// installDb(): создание базы данных
// getDbPath(): проверяет наличие пути, для создания файла БД в произвольном месте


import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const (
	todoDbfile = "TODO_DBFILE" // Переменная ОС, для файла БД
	// Схема БД
	schema = `
CREATE TABLE scheduler (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    date    CHAR(8) NOT NULL DEFAULT "",
    title   VARCHAR(256) NOT NULL DEFAULT "",
    comment TEXT,
    repeat  VARCHAR(128)

);
CREATE INDEX ind_date on scheduler(date);
`
)

var DB *sql.DB // База данных

// Инициализация и открытие БД
// Если путь, указанный в переменной окружения TODO_DBFILE существует,
// Файл БД будет создаваться по этому пути
// Если TODO_DBFILE отсутствует, или переменная не установлена,
// Файл БД будет создан по стандартному пути ./scheduler.db
// Файл БД открывается
func Init(dbfile string) {
	var err error
	defaultDbfile := dbfile // Сохраним стандартный путь
	dbfile, err = getDbPath()
	if err != nil {
		fmt.Println(err, "using standart dbfile path", defaultDbfile)
		log.Println(err, "using standart dbfile path", defaultDbfile)
		dbfile = defaultDbfile // Не вышло не стандартным путем, берём по умолчанию
	}
	DB, err = sql.Open("sqlite", dbfile)
	fmt.Printf("DB: Open database %s \n", dbfile)
	log.Printf("DB: Open database %s \n", dbfile)
	if err != nil {
		err = fmt.Errorf("error open database %w", err)
		log.Fatal("DB: error open database %w+", err)
	}

	if !checkDb(dbfile) {
		err = installDb()
	}
}

// Проверка наличия файла db. 
// True: файл базы данных уже есть на диске
func checkDb(dbFile string) bool {
	_, err := os.Stat(dbFile)
	if err != nil {
		return false
	}
	return true
}

// Создание файла БД. Возвращает ошибку при создании
func installDb() error {
	log.Println("Creating database...")
	if _, err := DB.Exec(schema); err != nil {
		log.Fatal("DB: error creating table", err)
		return err
	}
	log.Println("DB: Database created")
	return nil
}

// Проверка пути к БД указанной в переменной
// Возвращает полный путь включая файл БД и ошибку
// Проверяет переменную окружения TODO_DBFILE
// В случае отсутствия указанного в TODO_DBFILE пути на диске возврщает ошибку
// В случае если TODO_DBFILE не выставлен возвращает ошибку
func getDbPath() (string, error) {
	path := os.Getenv(todoDbfile)
	if path == "" {
		return "", errors.New("environment variable TODO_DBFILE empty")
	}
	// check db dir
	dir := filepath.Dir(path)
	_, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return "", errors.New("dbfile path not exists")
		} else {
			return "", fmt.Errorf("error in access for dbfile path %s", dir)
		}
	}
	return path, nil
}