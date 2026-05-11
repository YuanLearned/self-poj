package dal

import (
	"context"
	"fmt"

	"gin-demo/ent"
)

type ProductDAL struct {
	client *ent.Client
}

func NewProductDAL(client *ent.Client) *ProductDAL {
	return &ProductDAL{client: client}
}

func (d *ProductDAL) CreateProduct(ctx context.Context, name, description string, price float64, stock int) (*ent.Product, error) {
	product, err := d.client.Product.Create(ctx, &ent.ProductCreate{
		Name:        name,
		Description: description,
		Price:       price,
		Stock:       stock,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}
	return product, nil
}

func (d *ProductDAL) GetProductByID(ctx context.Context, id string) (*ent.Product, error) {
	product, err := d.client.Product.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}
	return product, nil
}

func (d *ProductDAL) GetProductByName(ctx context.Context, name string) (*ent.Product, error) {
	product, err := d.client.Product.GetByName(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("failed to get product by name: %w", err)
	}
	return product, nil
}

func (d *ProductDAL) ListProducts(ctx context.Context) ([]*ent.Product, error) {
	products, err := d.client.Product.Query().All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}
	return products, nil
}

func (d *ProductDAL) UpdateProduct(ctx context.Context, id string, name string, price float64, stock int) (*ent.Product, error) {
	updates := make(map[string]interface{})
	if name != "" {
		updates["name"] = name
	}
	if price > 0 {
		updates["price"] = price
	}
	if stock >= 0 {
		updates["stock"] = stock
	}

	product, err := d.client.Product.Update(ctx, id, updates)
	if err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}
	return product, nil
}

func (d *ProductDAL) DeleteProduct(ctx context.Context, id string) error {
	if err := d.client.Product.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}
	return nil
}

func (d *ProductDAL) CountProducts(ctx context.Context) (int, error) {
	count, err := d.client.Product.Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count products: %w", err)
	}
	return count, nil
}

func (d *ProductDAL) SearchProducts(ctx context.Context, name string) ([]*ent.Product, error) {
	products, err := d.client.Product.Query().Where("name", "LIKE", "%"+name+"%").All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to search products: %w", err)
	}
	return products, nil
}
