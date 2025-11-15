package employees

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

func (r *Repository) Create(name, email, hash string) (*Employee, error) {
    query := `
        INSERT INTO employees (name, email, password_hash)
        VALUES ($1, $2, $3)
        RETURNING id, created_at
    `

    emp := &Employee{
        Name:  name,
        Email: email,
    }

    err := r.DB.QueryRow(query, name, email, hash).Scan(&emp.ID, &emp.CreatedAt)
    if err != nil {
        return nil, err
    }

    return emp, nil
}

func (r *Repository) GetByEmail(email string) (*Employee, string, error) {
    var emp Employee
    var hash string

    query := `
        SELECT id, name, email, password_hash, created_at
        FROM employees
        WHERE email = $1
    `
    err := r.DB.QueryRow(query, email).Scan(
        &emp.ID, &emp.Name, &emp.Email, &hash, &emp.CreatedAt,
    )
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, "", sql.ErrNoRows
        }
        return nil, "", err
    }

    return &emp, hash, nil
}
