package dal

import (
	"context"
	"fmt"

	"gin-demo/ent"
)

type UserDAL struct {
	client *ent.Client
}

func NewUserDAL(client *ent.Client) *UserDAL {
	return &UserDAL{client: client}
}

func (d *UserDAL) CreateUser(ctx context.Context, name, email, password string, age int) (*ent.User, error) {
	user, err := d.client.User.Create(ctx, &ent.UserCreate{
		Name:     name,
		Email:    email,
		Password: password,
		Age:      age,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	return user, nil
}

func (d *UserDAL) GetUserByID(ctx context.Context, id string) (*ent.User, error) {
	user, err := d.client.User.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

func (d *UserDAL) GetUserByEmail(ctx context.Context, email string) (*ent.User, error) {
	user, err := d.client.User.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	return user, nil
}

func (d *UserDAL) ListUsers(ctx context.Context) ([]*ent.User, error) {
	users, err := d.client.User.Query().All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	return users, nil
}

func (d *UserDAL) UpdateUser(ctx context.Context, id string, name string, age int) (*ent.User, error) {
	updates := make(map[string]interface{})
	if name != "" {
		updates["name"] = name
	}
	if age > 0 {
		updates["age"] = age
	}

	user, err := d.client.User.Update(ctx, id, updates)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}
	return user, nil
}

func (d *UserDAL) DeleteUser(ctx context.Context, id string) error {
	if err := d.client.User.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

func (d *UserDAL) CountUsers(ctx context.Context) (int, error) {
	count, err := d.client.User.Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}
	return count, nil
}

func (d *UserDAL) SearchUsers(ctx context.Context, name string) ([]*ent.User, error) {
	users, err := d.client.User.Query().Where("name", "LIKE", "%"+name+"%").All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to search users: %w", err)
	}
	return users, nil
}
