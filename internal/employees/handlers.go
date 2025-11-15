package employees

import (
	"encoding/json"
	"net/http"

	"golang.org/x/crypto/bcrypt"
	"pos-mini/internal/app"
	"pos-mini/internal/auth"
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

// =========================
//        REGISTER
// =========================

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if input.Name == "" || input.Email == "" || len(input.Password) < 6 {
		http.Error(w, "name, email and password(>=6) are required", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	emp, err := h.Repo.Create(input.Name, input.Email, string(hash))
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(emp)
}

// =========================
//          LOGIN
// =========================

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	// Получаем сотрудника по email
	emp, hash, err := h.Repo.GetByEmail(input.Email)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	// Проверяем пароль
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(input.Password)); err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	// Генерируем JWT-токен
	token, err := auth.GenerateToken(emp.ID, emp.Email)
	if err != nil {
		http.Error(w, "could not generate token", http.StatusInternalServerError)
		return
	}

	// Возвращаем токен и данные сотрудника
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"message":  "login successful",
		"token":    token,
		"employee": emp,
	})
}
