package products

import (
	"encoding/json"
	"net/http"
	"strconv"

	"pos-mini/internal/app"

	"github.com/gorilla/mux"
)

type Handlers struct {
	App  *app.App
	Repo *Repository
}

func NewHandlers(app *app.App) *Handlers {
	return &Handlers{
		App:  app,
		Repo: NewRepository(app.DB.SQL),
	}
}

// GET /api/v1/products?search=tea&page=1&limit=20
func (h *Handlers) List(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	products, err := h.Repo.List(search, page, limit)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(products)
}

// POST /api/v1/products
func (h *Handlers) Create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name       string  `json:"name"`
		Price      float64 `json:"price"`
		CategoryID *int64  `json:"category_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if input.Name == "" || input.Price <= 0 {
		http.Error(w, "name and positive price required", http.StatusBadRequest)
		return
	}

	p, err := h.Repo.Create(input.Name, input.Price, input.CategoryID)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(p)
}

// GET /api/v1/products/{id}
func (h *Handlers) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := getID(w, r)
	if !ok {
		return
	}

	p, err := h.Repo.Get(id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(p)
}

// PUT /api/v1/products/{id}
func (h *Handlers) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := getID(w, r)
	if !ok {
		return
	}

	var input struct {
		Name       string  `json:"name"`
		Price      float64 `json:"price"`
		CategoryID *int64  `json:"category_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if input.Name == "" || input.Price <= 0 {
		http.Error(w, "name and positive price required", http.StatusBadRequest)
		return
	}

	p, err := h.Repo.Update(id, input.Name, input.Price, input.CategoryID)
	if err != nil {
		http.Error(w, "update error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(p)
}

// DELETE /api/v1/products/{id}
func (h *Handlers) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := getID(w, r)
	if !ok {
		return
	}

	okDel, err := h.Repo.Delete(id)
	if err != nil {
		http.Error(w, "delete error", http.StatusInternalServerError)
		return
	}

	if !okDel {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": "product deleted",
	})
}

func getID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}
