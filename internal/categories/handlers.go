package categories

import (
    "database/sql"
    "encoding/json"
    "errors"
    "net/http"
    "strconv"

    "github.com/gorilla/mux"
    "pos-mini/internal/app"
)

type Handlers struct {
    App  *app.App
    Repo *Repository
}

func NewHandlers(a *app.App) *Handlers {
    return &Handlers{
        App:  a,
        Repo: NewRepository(a.DB.SQL),
    }
}

func (h *Handlers) List(w http.ResponseWriter, r *http.Request) {
    cats, err := h.Repo.List()
    if err != nil {
        http.Error(w, "server error", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(cats)
}

func (h *Handlers) Create(w http.ResponseWriter, r *http.Request) {
    var input struct {
        Name        string `json:"name"`
        Description string `json:"description"`
    }

    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "invalid JSON", http.StatusBadRequest)
        return
    }

    if input.Name == "" {
        http.Error(w, "name is required", http.StatusBadRequest)
        return
    }

    cat, err := h.Repo.Create(input.Name, input.Description)
    if err != nil {
        http.Error(w, "server error", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    _ = json.NewEncoder(w).Encode(cat)
}

func (h *Handlers) Get(w http.ResponseWriter, r *http.Request) {
    id, ok := parseID(w, r)
    if !ok {
        return
    }

    cat, err := h.Repo.Get(id)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            http.Error(w, "category not found", http.StatusNotFound)
            return
        }
        http.Error(w, "server error", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(cat)
}

func (h *Handlers) Update(w http.ResponseWriter, r *http.Request) {
    id, ok := parseID(w, r)
    if !ok {
        return
    }

    var input struct {
        Name        string `json:"name"`
        Description string `json:"description"`
    }

    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "invalid JSON", http.StatusBadRequest)
        return
    }

    if input.Name == "" {
        http.Error(w, "name is required", http.StatusBadRequest)
        return
    }

    cat, err := h.Repo.Update(id, input.Name, input.Description)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            http.Error(w, "category not found", http.StatusNotFound)
            return
        }
        http.Error(w, "server error", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(cat)
}

func (h *Handlers) Delete(w http.ResponseWriter, r *http.Request) {
    id, ok := parseID(w, r)
    if !ok {
        return
    }

    okDel, err := h.Repo.Delete(id)
    if err != nil {
        http.Error(w, "server error", http.StatusInternalServerError)
        return
    }

    if !okDel {
        http.Error(w, "category not found", http.StatusNotFound)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(map[string]string{
        "message": "category deleted",
    })
}

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
    vars := mux.Vars(r)
    idStr := vars["id"]

    id, err := strconv.ParseInt(idStr, 10, 64)
    if err != nil || id <= 0 {
        http.Error(w, "invalid id", http.StatusBadRequest)
        return 0, false
    }

    return id, true
}
