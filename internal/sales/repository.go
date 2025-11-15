package sales

import (
	"database/sql"
	"errors"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

// создание продажи + позиций
func (r *Repository) CreateSale(employeeID *int64, items []NewSaleItem) (*Sale, error) {
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var total float64
	for _, it := range items {
		total += it.Price * float64(it.Quantity)
	}

	var empID interface{}
	if employeeID != nil {
		empID = *employeeID
	} else {
		empID = nil
	}

	sale := &Sale{Total: total}

	err = tx.QueryRow(
		`INSERT INTO sales (employee_id, total)
         VALUES ($1, $2)
         RETURNING id, created_at`,
		empID, total,
	).Scan(&sale.ID, &sale.CreatedAt)
	if err != nil {
		return nil, err
	}

	for _, it := range items {
		var item SaleItem
		err = tx.QueryRow(
			`INSERT INTO sale_items (sale_id, product_id, quantity, price)
             VALUES ($1, $2, $3, $4)
             RETURNING id, created_at`,
			sale.ID, it.ProductID, it.Quantity, it.Price,
		).Scan(&item.ID, &item.CreatedAt)
		if err != nil {
			return nil, err
		}
		item.SaleID = sale.ID
		item.ProductID = it.ProductID
		item.Quantity = it.Quantity
		item.Price = it.Price
		sale.Items = append(sale.Items, item)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return sale, nil
}

// список продаж (без позиций, для краткого просмотра)
func (r *Repository) ListSales() ([]Sale, error) {
	rows, err := r.DB.Query(`
        SELECT id, employee_id, total, created_at
        FROM sales
        ORDER BY id DESC
        LIMIT 100
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var salesList []Sale

	for rows.Next() {
		var s Sale
		if err := rows.Scan(&s.ID, &s.EmployeeID, &s.Total, &s.CreatedAt); err != nil {
			return nil, err
		}
		salesList = append(salesList, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return salesList, nil
}

// одна продажа + позиции (чек)
func (r *Repository) GetSaleWithItems(id int64) (*Sale, error) {
	sale := &Sale{}

	err := r.DB.QueryRow(
		`SELECT id, employee_id, total, created_at
         FROM sales WHERE id = $1`,
		id,
	).Scan(&sale.ID, &sale.EmployeeID, &sale.Total, &sale.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	rows, err := r.DB.Query(
		`SELECT id, product_id, quantity, price, created_at
         FROM sale_items
         WHERE sale_id = $1
         ORDER BY id`,
		sale.ID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var it SaleItem
		if err := rows.Scan(&it.ID, &it.ProductID, &it.Quantity, &it.Price, &it.CreatedAt); err != nil {
			return nil, err
		}
		it.SaleID = sale.ID
		sale.Items = append(sale.Items, it)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sale, nil
}
