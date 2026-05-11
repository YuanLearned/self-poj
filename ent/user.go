package ent

import (
	"context"
	"database/sql"
	"fmt"

	"gin-demo/internal/idgen"
)

type UserClient struct {
	client *Client
}

func NewUserClient(c *Client) *UserClient {
	return &UserClient{client: c}
}

type User struct {
	ID        string
	Name      string
	Email     string
	Password  string
	Age       int
	CreatedAt string
	UpdatedAt string
}

type UserCreate struct {
	ID       string
	Name     string
	Email    string
	Password string
	Age      int
}

func (c *UserClient) Create(ctx context.Context, user *UserCreate) (*User, error) {
	if user.ID == "" {
		user.ID = idgen.NewUUID()
	}

	query := `INSERT INTO users (id, name, email, password, age) VALUES (?, ?, ?, ?, ?)`
	_, err := c.client.db.ExecContext(ctx, query, user.ID, user.Name, user.Email, user.Password, user.Age)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return c.Get(ctx, user.ID)
}

func (c *UserClient) Get(ctx context.Context, id string) (*User, error) {
	query := `SELECT id, name, email, password, age, created_at, updated_at FROM users WHERE id = ?`
	var user User
	err := c.client.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID, &user.Name, &user.Email, &user.Password, &user.Age, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

func (c *UserClient) Query() *UserQuery {
	return &UserQuery{client: c.client}
}

func (c *UserClient) Update(ctx context.Context, id string, updates map[string]interface{}) (*User, error) {
	if len(updates) == 0 {
		return c.Get(ctx, id)
	}

	query := "UPDATE users SET "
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
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return c.Get(ctx, id)
}

func (c *UserClient) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM users WHERE id = ?`
	result, err := c.client.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

type UserQuery struct {
	client *Client
}

func (q *UserQuery) All(ctx context.Context) ([]*User, error) {
	query := `SELECT id, name, email, password, age, created_at, updated_at FROM users ORDER BY created_at DESC`
	rows, err := q.client.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.Age, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, &user)
	}
	return users, nil
}

func (q *UserQuery) Where(field, operator string, value interface{}) *UserQuery {
	return q
}

func (c *UserClient) GetByEmail(ctx context.Context, email string) (*User, error) {
	query := `SELECT id, name, email, password, age, created_at, updated_at FROM users WHERE email = ?`
	var user User
	err := c.client.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID, &user.Name, &user.Email, &user.Password, &user.Age, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

func (c *UserClient) Count(ctx context.Context) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM users`
	err := c.client.db.QueryRowContext(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}
	return count, nil
}
