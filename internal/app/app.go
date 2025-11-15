package app

import (
    "log"
    "net/http"
    "time"

    "pos-mini/internal/db"
)

type App struct {
    Logger *log.Logger
    DB     *db.DB
}

func NewApp(logger *log.Logger) (*App, error) {
    database, err := db.Open()
    if err != nil {
        return nil, err
    }

    return &App{
        Logger: logger,
        DB:     database,
    }, nil
}

func (a *App) StartServer(handler http.Handler) error {
    srv := &http.Server{
        Addr:         ":8080",
        Handler:      a.logRequests(handler),
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 10 * time.Second,
        IdleTimeout:  60 * time.Second,
    }
    return srv.ListenAndServe()
}

func (a *App) logRequests(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next.ServeHTTP(w, r)
        a.Logger.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
    })
}
