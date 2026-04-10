package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Infamous003/go-meter/internal/config"
)

func main() {
	l := log.New(os.Stdout, "[API] ", log.Default().Flags())

	cfg, err := config.GetConfig()
	if err != nil {
		l.Fatal(err)
	}

	srv := http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.HOST, cfg.PORT),
		Handler: getRoutes(l),
	}

	l.Printf("Starting server on http://%s:%d", cfg.HOST, cfg.PORT)
	err = srv.ListenAndServe()
	if err != nil {
		l.Fatal(err)
	}
}
