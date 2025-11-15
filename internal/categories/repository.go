package categories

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

func (r *Repository) List() ([]Category, error) {
    rows, err := r.DB.Query(`
        SELECT id, name, COALESCE(description, ''), created_at
        FROM categories
        ORDER BY id
    `)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var categories []Category

    for rows.Next() {
        var c Category
        if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.CreatedAt); err != nil {
            return nil, err
        }
        categories = append(categories, c)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return categories, nil
}

func (r *Repository) Create(name, desc string) (*Category, error) {
    query := `
        INSERT INTO categories (name, description)
        VALUES ($1, $2)
        RETURNING id, created_at
    `
    cat := &Category{
        Name:        name,
        Description: desc,
    }

    err := r.DB.QueryRow(query, name, desc).Scan(&cat.ID, &cat.CreatedAt)
    if err != nil {
        return nil, err
    }

    return cat, nil
}

func (r *Repository) Get(id int64) (*Category, error) {
    query := `
        SELECT id, name, COALESCE(description, ''), created_at
        FROM categories
        WHERE id = $1
    `
    cat := &Category{}
    err := r.DB.QueryRow(query, id).Scan(&cat.ID, &cat.Name, &cat.Description, &cat.CreatedAt)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, sql.ErrNoRows
        }
        return nil, err
    }
    return cat, nil
}

func (r *Repository) Update(id int64, name, desc string) (*Category, error) {
    query := `
        UPDATE categories
        SET name = $1, description = $2
        WHERE id = $3
        RETURNING id, name, COALESCE(description, ''), created_at
    `
    cat := &Category{}
    err := r.DB.QueryRow(query, name, desc, id).Scan(&cat.ID, &cat.Name, &cat.Description, &cat.CreatedAt)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, sql.ErrNoRows
        }
        return nil, err
    }
    return cat, nil
}

func (r *Repository) Delete(id int64) (bool, error) {
    res, err := r.DB.Exec(`DELETE FROM categories WHERE id = $1`, id)
    if err != nil {
        return false, err
    }

    n, err := res.RowsAffected()
    if err != nil {
        return false, err
    }

    return n > 0, nil
}
