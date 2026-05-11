package dal

import (
	"context"
	"fmt"

	"gin-demo/ent"
	"gin-demo/ent/user"
)

type UserDAL struct {
	client *ent.Client
}

func NewUserDAL(client *ent.Client) *UserDAL {
	return &UserDAL{client: client}
}

func (d *UserDAL) CreateUser(ctx context.Context, name, email, password string, age int) (*ent.User, error) {
	builder := d.client.User.Create().
		SetName(name).
		SetEmail(email).
		SetPassword(password)
	
	if age > 0 {
		builder.SetAge(age)
	}
	
	user, err := builder.Save(ctx)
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
	user, err := d.client.User.Query().Where(user.Email(email)).Only(ctx)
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
	builder := d.client.User.UpdateOneID(id)
	
	if name != "" {
		builder.SetName(name)
	}
	if age > 0 {
		builder.SetAge(age)
	}

	user, err := builder.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}
	return user, nil
}

func (d *UserDAL) DeleteUser(ctx context.Context, id string) error {
	if err := d.client.User.DeleteOneID(id).Exec(ctx); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

func (d *UserDAL) CountUsers(ctx context.Context) (int, error) {
	count, err := d.client.User.Query().Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}
	return count, nil
}

func (d *UserDAL) SearchUsers(ctx context.Context, name string) ([]*ent.User, error) {
	users, err := d.client.User.Query().Where(user.NameContains(name)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to search users: %w", err)
	}
	return users, nil
}
