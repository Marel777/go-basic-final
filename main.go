package main

// Запуск программы
// Определение лог файла (хранится в константе logFile)
// Инициализация и открытие базы данных
// Запуск сервера

import (
	"log"
	"os"

	"github.com/Marel777/go-basic-final/pkg/db"
	"github.com/Marel777/go-basic-final/pkg/server"
)

const logFile = "./logFile.log" // Лог файл
const dbfile = "./scheduler.db" // Стандартный путь к файлу БД

func main() {
	var err error
	// Define Log File
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	log.SetOutput(file)

	// DB Init
	db.Init(dbfile)
	defer db.DB.Close()

	// Start Server
	server.Run()
}
