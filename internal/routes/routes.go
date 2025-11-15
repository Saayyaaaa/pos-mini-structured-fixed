package routes

import (
	"net/http"

	"github.com/gorilla/mux"
	"pos-mini/internal/app"
	"pos-mini/internal/categories"
	"pos-mini/internal/employees"
	"pos-mini/internal/products"
	"pos-mini/internal/sales"
)

func NewRouter(a *app.App) *mux.Router {
	r := mux.NewRouter()

	// ======================
	// HEALTHCHECK
	// ======================
	r.HandleFunc("/api/v1/healthcheck", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"available"}`))
	}).Methods(http.MethodGet)

	// ======================
	// EMPLOYEES
	// ======================
	emp := employees.NewHandlers(a)
	r.HandleFunc("/api/v1/employees/register", emp.Register).Methods("POST")
	r.HandleFunc("/api/v1/employees/login", emp.Login).Methods("POST")

	// ======================
	// CATEGORIES
	// ======================
	cat := categories.NewHandlers(a)
	r.HandleFunc("/api/v1/categories", cat.Create).Methods("POST")
	r.HandleFunc("/api/v1/categories", cat.List).Methods("GET")
	r.HandleFunc("/api/v1/categories/{id}", cat.Get).Methods("GET")
	r.HandleFunc("/api/v1/categories/{id}", cat.Update).Methods("PUT")
	r.HandleFunc("/api/v1/categories/{id}", cat.Delete).Methods("DELETE")

	// ======================
	// PRODUCTS
	// ======================
	prod := products.NewHandlers(a)
	r.HandleFunc("/api/v1/products", prod.Create).Methods("POST")
	r.HandleFunc("/api/v1/products", prod.List).Methods("GET")
	r.HandleFunc("/api/v1/products/{id}", prod.Get).Methods("GET")
	r.HandleFunc("/api/v1/products/{id}", prod.Update).Methods("PUT")
	r.HandleFunc("/api/v1/products/{id}", prod.Delete).Methods("DELETE")

	// ======================
	// SALES
	// ======================
	s := sales.NewHandlers(a)
	r.HandleFunc("/api/v1/sales", s.CreateSale).Methods("POST")
	r.HandleFunc("/api/v1/sales", s.ListSales).Methods("GET")
	r.HandleFunc("/api/v1/sales/{id}/receipt", s.GetReceipt).Methods("GET")

	return r
}
