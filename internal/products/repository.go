package products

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

// LIST + SEARCH + PAGINATION
func (r *Repository) List(search string, page, limit int) ([]Product, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	baseQuery := `
        SELECT id, name, price, category_id, created_at
        FROM products
    `
	var rows *sql.Rows
	var err error

	if search != "" {
		baseQuery += " WHERE name ILIKE $1 ORDER BY id LIMIT $2 OFFSET $3"
		rows, err = r.DB.Query(baseQuery, "%"+search+"%", limit, offset)
	} else {
		baseQuery += " ORDER BY id LIMIT $1 OFFSET $2"
		rows, err = r.DB.Query(baseQuery, limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product

	for rows.Next() {
		var p Product
		var categoryID sql.NullInt64

		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Price,
			&categoryID,
			&p.CreatedAt,
		); err != nil {
			return nil, err
		}

		if categoryID.Valid {
			v := categoryID.Int64
			p.CategoryID = &v
		}

		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

// CREATE
func (r *Repository) Create(name string, price float64, categoryID *int64) (*Product, error) {
	query := `
        INSERT INTO products (name, price, category_id)
        VALUES ($1, $2, $3)
        RETURNING id, created_at
    `

	var cat interface{}
	if categoryID != nil {
		cat = *categoryID
	} else {
		cat = nil
	}

	p := &Product{
		Name:  name,
		Price: price,
	}

	err := r.DB.QueryRow(query, name, price, cat).
		Scan(&p.ID, &p.CreatedAt)
	if err != nil {
		return nil, err
	}

	p.CategoryID = categoryID

	return p, nil
}

// GET
func (r *Repository) Get(id int64) (*Product, error) {
	query := `
        SELECT id, name, price, category_id, created_at
        FROM products
        WHERE id = $1
    `

	p := &Product{}
	var categoryID sql.NullInt64

	err := r.DB.QueryRow(query, id).Scan(
		&p.ID,
		&p.Name,
		&p.Price,
		&categoryID,
		&p.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	if categoryID.Valid {
		v := categoryID.Int64
		p.CategoryID = &v
	}

	return p, nil
}

// UPDATE
func (r *Repository) Update(id int64, name string, price float64, categoryID *int64) (*Product, error) {
	query := `
        UPDATE products
        SET name = $1, price = $2, category_id = $3
        WHERE id = $4
        RETURNING id, name, price, category_id, created_at
    `

	var cat interface{}
	if categoryID != nil {
		cat = *categoryID
	} else {
		cat = nil
	}

	p := &Product{}
	var catID sql.NullInt64

	err := r.DB.QueryRow(query, name, price, cat, id).Scan(
		&p.ID,
		&p.Name,
		&p.Price,
		&catID,
		&p.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	if catID.Valid {
		v := catID.Int64
		p.CategoryID = &v
	}

	return p, nil
}

// DELETE
func (r *Repository) Delete(id int64) (bool, error) {
	res, err := r.DB.Exec(`DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return false, err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}

	return n > 0, nil
}
