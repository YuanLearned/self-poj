package dal

import (
	"context"
	"time"

	"ai-chat/ent"
	"ai-chat/ent/user"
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
		return nil, err
	}
	return user, nil
}

func (d *UserDAL) GetUserByID(ctx context.Context, id string) (*ent.User, error) {
	user, err := d.client.User.Query().
		Where(user.IDEQ(id), user.DeletedAtIsNil()).
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (d *UserDAL) GetUserByEmail(ctx context.Context, email string) (*ent.User, error) {
	user, err := d.client.User.Query().
		Where(user.Email(email), user.DeletedAtIsNil()).
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (d *UserDAL) ListUsers(ctx context.Context) ([]*ent.User, error) {
	users, err := d.client.User.Query().
		Where(user.DeletedAtIsNil()).
		All(ctx)
	if err != nil {
		return nil, err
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
		return nil, err
	}
	return user, nil
}

func (d *UserDAL) DeleteUser(ctx context.Context, id string) error {
	return d.client.User.UpdateOneID(id).
		SetDeletedAt(time.Now()).
		Exec(ctx)
}

func (d *UserDAL) CountUsers(ctx context.Context) (int, error) {
	count, err := d.client.User.Query().
		Where(user.DeletedAtIsNil()).
		Count(ctx)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (d *UserDAL) SearchUsers(ctx context.Context, name string) ([]*ent.User, error) {
	users, err := d.client.User.Query().
		Where(user.NameContains(name), user.DeletedAtIsNil()).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return users, nil
}
