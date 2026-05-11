package ent

import (
	"context"
	"database/sql"
	"fmt"
)

type Client struct {
	db      *sql.DB
	User    *UserClient
	Product *ProductClient
}

func Open(driver, dsn string) (*Client, error) {
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return NewClient(db)
}

func NewClient(db *sql.DB) (*Client, error) {
	client := &Client{db: db}
	client.User = NewUserClient(client)
	client.Product = NewProductClient(client)
	return client, nil
}

func (c *Client) Close() error {
	return c.db.Close()
}

func (c *Client) DB() *sql.DB {
	return c.db
}

func (c *Client) Ping(ctx context.Context) error {
	return c.db.PingContext(ctx)
}

func (c *Client) AutoMigrate(ctx context.Context) error {
	userTable := `CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		email TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		age INTEGER,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`

	productTable := `CREATE TABLE IF NOT EXISTS products (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		description TEXT,
		price REAL NOT NULL,
		stock INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`

	userIndex := `CREATE INDEX IF NOT EXISTS idx_users_id ON users(id)`
	userEmailIndex := `CREATE INDEX IF NOT EXISTS idx_users_email ON users(email)`
	productIndex := `CREATE INDEX IF NOT EXISTS idx_products_id ON products(id)`
	productNameIndex := `CREATE INDEX IF NOT EXISTS idx_products_name ON products(name)`

	if _, err := c.db.ExecContext(ctx, userTable); err != nil {
		return fmt.Errorf("failed to create users table: %w", err)
	}

	if _, err := c.db.ExecContext(ctx, productTable); err != nil {
		return fmt.Errorf("failed to create products table: %w", err)
	}

	if _, err := c.db.ExecContext(ctx, userIndex); err != nil {
		return fmt.Errorf("failed to create users id index: %w", err)
	}

	if _, err := c.db.ExecContext(ctx, userEmailIndex); err != nil {
		return fmt.Errorf("failed to create users email index: %w", err)
	}

	if _, err := c.db.ExecContext(ctx, productIndex); err != nil {
		return fmt.Errorf("failed to create products id index: %w", err)
	}

	if _, err := c.db.ExecContext(ctx, productNameIndex); err != nil {
		return fmt.Errorf("failed to create products name index: %w", err)
	}

	return nil
}
