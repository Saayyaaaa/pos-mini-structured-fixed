package sales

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

// POST /api/v1/sales
// тело: { "employee_id": 1, "items": [ { "product_id": 1, "quantity": 2, "price": 150 } ] }
func (h *Handlers) CreateSale(w http.ResponseWriter, r *http.Request) {
	var input struct {
		EmployeeID *int64 `json:"employee_id"`
		Items      []struct {
			ProductID int64   `json:"product_id"`
			Quantity  int     `json:"quantity"`
			Price     float64 `json:"price"`
		} `json:"items"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if len(input.Items) == 0 {
		http.Error(w, "items are required", http.StatusBadRequest)
		return
	}

	var items []NewSaleItem
	for _, it := range input.Items {
		if it.ProductID <= 0 || it.Quantity <= 0 || it.Price <= 0 {
			http.Error(w, "invalid item data", http.StatusBadRequest)
			return
		}
		items = append(items, NewSaleItem{
			ProductID: it.ProductID,
			Quantity:  it.Quantity,
			Price:     it.Price,
		})
	}

	sale, err := h.Repo.CreateSale(input.EmployeeID, items)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(sale) // это наш "чек"
}

// GET /api/v1/sales
func (h *Handlers) ListSales(w http.ResponseWriter, r *http.Request) {
	salesList, err := h.Repo.ListSales()
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(salesList)
}

// GET /api/v1/sales/{id}/receipt
func (h *Handlers) GetReceipt(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	sale, err := h.Repo.GetSaleWithItems(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "sale not found", http.StatusNotFound)
			return
		}
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(sale)
}
