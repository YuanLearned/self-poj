package dal

import (
	"context"
	"fmt"
	"time"

	"ai-chat/ent"
	"ai-chat/ent/product"
)

type ProductDAL struct {
	client *ent.Client
}

func NewProductDAL(client *ent.Client) *ProductDAL {
	return &ProductDAL{client: client}
}

func (d *ProductDAL) CreateProduct(ctx context.Context, name, description string, price float64, stock int) (*ent.Product, error) {
	builder := d.client.Product.Create().
		SetName(name).
		SetPrice(price).
		SetStock(stock)

	if description != "" {
		builder.SetDescription(description)
	}

	product, err := builder.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}
	return product, nil
}

func (d *ProductDAL) GetProductByID(ctx context.Context, id string) (*ent.Product, error) {
	product, err := d.client.Product.Query().
		Where(product.IDEQ(id), product.DeletedAtIsNil()).
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}
	return product, nil
}

func (d *ProductDAL) GetProductByName(ctx context.Context, name string) (*ent.Product, error) {
	product, err := d.client.Product.Query().
		Where(product.Name(name), product.DeletedAtIsNil()).
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get product by name: %w", err)
	}
	return product, nil
}

func (d *ProductDAL) ListProducts(ctx context.Context) ([]*ent.Product, error) {
	products, err := d.client.Product.Query().
		Where(product.DeletedAtIsNil()).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}
	return products, nil
}

func (d *ProductDAL) UpdateProduct(ctx context.Context, id string, name string, price float64, stock int) (*ent.Product, error) {
	builder := d.client.Product.UpdateOneID(id)

	if name != "" {
		builder.SetName(name)
	}
	if price > 0 {
		builder.SetPrice(price)
	}
	if stock >= 0 {
		builder.SetStock(stock)
	}

	product, err := builder.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}
	return product, nil
}

func (d *ProductDAL) DeleteProduct(ctx context.Context, id string) error {
	return d.client.Product.UpdateOneID(id).
		SetDeletedAt(time.Now()).
		Exec(ctx)
}

func (d *ProductDAL) CountProducts(ctx context.Context) (int, error) {
	count, err := d.client.Product.Query().
		Where(product.DeletedAtIsNil()).
		Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count products: %w", err)
	}
	return count, nil
}

func (d *ProductDAL) SearchProducts(ctx context.Context, name string) ([]*ent.Product, error) {
	products, err := d.client.Product.Query().
		Where(product.NameContains(name), product.DeletedAtIsNil()).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to search products: %w", err)
	}
	return products, nil
}
