package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/yuudaipark-byte/go-final-project/pkg/api"
	"github.com/yuudaipark-byte/go-final-project/pkg/db"
)

func main() {
	dbFile := strings.TrimSpace(os.Getenv("TODO_DBFILE"))
	if dbFile == "" {
		dbFile = "scheduler.db"
	}
	if err := db.Init(dbFile); err != nil {
		log.Fatalf("не удалось инициализировать базу данных: %v", err)
	}
	defer db.Close()

	api.Init()
	http.Handle("/", http.FileServer(http.Dir("web")))

	port := strings.TrimSpace(os.Getenv("TODO_PORT"))
	if port == "" {
		port = "7540"
	}
	port = strings.TrimPrefix(port, ":")

	addr := ":" + port
	log.Printf("планировщик запущен: http://localhost:%s", port)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
