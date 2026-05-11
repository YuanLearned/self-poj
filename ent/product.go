package ent

import (
	"context"
	"database/sql"
	"fmt"

	"gin-demo/internal/idgen"
)

type ProductClient struct {
	client *Client
}

func NewProductClient(c *Client) *ProductClient {
	return &ProductClient{client: c}
}

type Product struct {
	ID          string
	Name        string
	Description string
	Price       float64
	Stock       int
	CreatedAt   string
	UpdatedAt   string
}

type ProductCreate struct {
	ID          string
	Name        string
	Description string
	Price       float64
	Stock       int
}

func (c *ProductClient) Create(ctx context.Context, product *ProductCreate) (*Product, error) {
	if product.ID == "" {
		product.ID = idgen.NewUUID()
	}

	query := `INSERT INTO products (id, name, description, price, stock) VALUES (?, ?, ?, ?, ?)`
	_, err := c.client.db.ExecContext(ctx, query, product.ID, product.Name, product.Description, product.Price, product.Stock)
	if err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	return c.Get(ctx, product.ID)
}

func (c *ProductClient) Get(ctx context.Context, id string) (*Product, error) {
	query := `SELECT id, name, description, price, stock, created_at, updated_at FROM products WHERE id = ?`
	var product Product
	err := c.client.db.QueryRowContext(ctx, query, id).Scan(
		&product.ID, &product.Name, &product.Description, &product.Price, &product.Stock, &product.CreatedAt, &product.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("product not found")
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}
	return &product, nil
}

func (c *ProductClient) Query() *ProductQuery {
	return &ProductQuery{client: c.client}
}

func (c *ProductClient) Update(ctx context.Context, id string, updates map[string]interface{}) (*Product, error) {
	if len(updates) == 0 {
		return c.Get(ctx, id)
	}

	query := "UPDATE products SET "
	args := []interface{}{}
	sets := []string{}

	for key, value := range updates {
		sets = append(sets, fmt.Sprintf("%s = ?", key))
		args = append(args, value)
	}

	query += sets[0]
	for i := 1; i < len(sets); i++ {
		query += ", " + sets[i]
	}
	query += ", updated_at = CURRENT_TIMESTAMP WHERE id = ?"
	args = append(args, id)

	_, err := c.client.db.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	return c.Get(ctx, id)
}

func (c *ProductClient) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM products WHERE id = ?`
	result, err := c.client.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("product not found")
	}

	return nil
}

type ProductQuery struct {
	client *Client
}

func (q *ProductQuery) All(ctx context.Context) ([]*Product, error) {
	query := `SELECT id, name, description, price, stock, created_at, updated_at FROM products ORDER BY created_at DESC`
	rows, err := q.client.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query products: %w", err)
	}
	defer rows.Close()

	var products []*Product
	for rows.Next() {
		var product Product
		if err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Stock, &product.CreatedAt, &product.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, &product)
	}
	return products, nil
}

func (q *ProductQuery) Where(field, operator string, value interface{}) *ProductQuery {
	return q
}

func (c *ProductClient) GetByName(ctx context.Context, name string) (*Product, error) {
	query := `SELECT id, name, description, price, stock, created_at, updated_at FROM products WHERE name = ?`
	var product Product
	err := c.client.db.QueryRowContext(ctx, query, name).Scan(
		&product.ID, &product.Name, &product.Description, &product.Price, &product.Stock, &product.CreatedAt, &product.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("product not found")
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}
	return &product, nil
}

func (c *ProductClient) Count(ctx context.Context) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM products`
	err := c.client.db.QueryRowContext(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count products: %w", err)
	}
	return count, nil
}
