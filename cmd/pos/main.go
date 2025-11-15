package main

import (
    "log"
    "net/http"
    "os"

    "pos-mini/internal/app"
    "pos-mini/internal/routes"
)

func main() {
    logger := log.New(os.Stdout, "[pos-mini] ", log.LstdFlags|log.Lshortfile)

    application, err := app.NewApp(logger)
    if err != nil {
        logger.Fatalf("cannot init app: %v", err)
    }

    r := routes.NewRouter(application)

    logger.Println("server started on :8080")
    if err := application.StartServer(r); err != nil && err != http.ErrServerClosed {
        logger.Fatalf("server stopped: %v", err)
    }
}
