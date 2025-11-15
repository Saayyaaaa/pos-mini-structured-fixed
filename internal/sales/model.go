package sales

import "time"

type Sale struct {
	ID         int64      `json:"id"`
	EmployeeID *int64     `json:"employee_id,omitempty"`
	Total      float64    `json:"total"`
	CreatedAt  time.Time  `json:"created_at"`
	Items      []SaleItem `json:"items,omitempty"`
}

type SaleItem struct {
	ID        int64     `json:"id"`
	SaleID    int64     `json:"sale_id"`
	ProductID int64     `json:"product_id"`
	Quantity  int       `json:"quantity"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"created_at"`
}

// вспомогательная структура для создания продажи
type NewSaleItem struct {
	ProductID int64
	Quantity  int
	Price     float64
}
