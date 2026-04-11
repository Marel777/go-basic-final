package server

// Работа с http  сервером
// Использован chi/v5
// Функции:
// Run(): Запуск сервера
// NewServer(port string): создание и настройка сервера
// registerHandlers(mux *chi.Mux): регистрация Handlers
// indexHandler(w http.ResponseWriter, r *http.Request): Handler для index.html
// loginHandler(w http.ResponseWriter, r *http.Request): Handler для login.html
// faviconHandler(w http.ResponseWriter, r *http.Request): Handler для favicon.ico
// getPort(): Определение нестандартного порта

import (
	"errors"
	"fmt"
	"github.com/Marel777/go-basic-final/pkg/api"
	"github.com/go-chi/chi/v5"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const webDir = "./web" // Директория с сайтом

// Настройки сервера
const (
	defaultPort        = 7540             // Порт сервера
	serverReadTimeout  = 5 * time.Second  // Таймаут для чтения
	serverWriteTimeout = 10 * time.Second // Таймаут для записи
	serverIdleTimeout  = 15 * time.Second // Таймаут ожидания следующего запроса
	todoPort           = "TODO_PORT"      // Переменная ОС, для порта
)

// Запуск сервера
// Если не определён нестандартный порт
// Сервер запустится на порту 7540
func Run() {
	port, err := getPort()
	if err != nil {
		log.Printf("%v using standart port %d\n", err, defaultPort)
		port = defaultPort
	}
	srv := NewServer(":" + strconv.Itoa(port))
	fmt.Printf("Start server %s at port %d\n", time.Now().UTC().String(), port)
	log.Printf("Start server %s at port %d\n", time.Now().UTC().String(), port)
	err = srv.ListenAndServe()
	if err != nil {
		fmt.Println("HTTP Server start error", err)
		log.Fatal("HTTP Server start error ", err)
	}
}

// Создание и нстройка нового сервера
func NewServer(port string) *http.Server {
	mux := chi.NewRouter()
	registerHandlers(mux)
	server := &http.Server{
		Addr:         port,
		Handler:      mux,
		ReadTimeout:  serverReadTimeout,
		WriteTimeout: serverWriteTimeout,
		IdleTimeout:  serverIdleTimeout,
	}
	return server
}

// Регистрация Handler
func registerHandlers(mux *chi.Mux) {
	api.Init(mux)
	mux.Get("/", indexHandler)
	mux.Get("/index.html", indexHandler)
	mux.Get("/login.html", loginHandler)
	mux.Get("/favicon.ico", faviconHandler)

	cssDir := http.Dir(filepath.Join(webDir, "css"))
	mux.Handle("/css/*", http.StripPrefix("/css/", http.FileServer(cssDir)))
	jsDir := http.Dir(filepath.Join(webDir, "js"))
	mux.Handle("/js/*", http.StripPrefix("/js/", http.FileServer(jsDir)))
}

// Handler для index.html
func indexHandler(w http.ResponseWriter, r *http.Request) {
	indexFile := filepath.Join(webDir, "index.html")
	http.ServeFile(w, r, indexFile)
}

// Handler для login.html
func loginHandler(w http.ResponseWriter, r *http.Request) {
	loginFile := filepath.Join(webDir, "login.html")
	http.ServeFile(w, r, loginFile)
}

// Handler для favicon
func faviconHandler(w http.ResponseWriter, r *http.Request) {
	favIcon := filepath.Join(webDir, "favicon.ico")
	http.ServeFile(w, r, favIcon)
}

// Определение нестандартного порта
func getPort() (int, error) {
	portStr := os.Getenv(todoPort)
	if portStr == "" {
		return 0, errors.New("environment variable TODO_PORT empty")
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return 0, fmt.Errorf("environment variable TODO_PORT incorrect")
	}
	return port, nil
}
