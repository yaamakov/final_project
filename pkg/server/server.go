package server

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/yapracticum/final_project/pkg/api"
	"github.com/yapracticum/final_project/pkg/db"
)

const DefaultPort = 7540

// Run запускает web сервер, а также инициализирует базу данных.
func Run() error {
	dbFile := "scheduler.db"

	if envDBFile := os.Getenv("TODO_DBFILE"); envDBFile != "" {
		dbFile = envDBFile
	}

	if err := db.Init(dbFile); err != nil {
		return fmt.Errorf("не удалось инициализировать базу данных: %w", err)
	}
	defer db.Close()

	port := DefaultPort

	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		if p, err := strconv.Atoi(envPort); err == nil {
			port = p
		}
	}

	webDir := "./web"
	fileServer := http.FileServer(http.Dir(webDir))
	http.Handle("/", fileServer)

	api.Init()

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("Starting server at http://localhost%s\n", addr)
	return http.ListenAndServe(addr, nil)
}
