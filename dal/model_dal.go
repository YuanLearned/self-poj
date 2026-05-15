package dal

import (
	"context"
	"fmt"
	"time"

	"ai-chat/ent"
	"ai-chat/ent/model"
)

type ModelDAL struct {
	client *ent.Client
}

func NewModelDAL(client *ent.Client) *ModelDAL {
	return &ModelDAL{client: client}
}

func (d *ModelDAL) CreateModel(ctx context.Context, name, displayName, provider, modelType string, priceInput, priceOutput float64, apiKeyID string) (*ent.Model, error) {
	builder := d.client.Model.Create().
		SetName(name).
		SetDisplayName(displayName).
		SetProvider(provider).
		SetModelType(modelType).
		SetPriceInput(priceInput).
		SetPriceOutput(priceOutput)

	if apiKeyID != "" {
		builder.SetAPIKeyID(apiKeyID)
	}

	mdl, err := builder.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create model: %w", err)
	}
	return mdl, nil
}

func (d *ModelDAL) GetModelByID(ctx context.Context, id string) (*ent.Model, error) {
	mdl, err := d.client.Model.Query().
		WithAPIKey().
		Where(model.IDEQ(id), model.DeletedAtIsNil()).
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get model: %w", err)
	}
	return mdl, nil
}

func (d *ModelDAL) ListModels(ctx context.Context) ([]*ent.Model, error) {
	models, err := d.client.Model.Query().
		WithAPIKey().
		Where(model.DeletedAtIsNil()).
		Order(ent.Desc(model.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list models: %w", err)
	}
	return models, nil
}

func (d *ModelDAL) CountModels(ctx context.Context) (int, error) {
	return d.client.Model.Query().
		Where(model.DeletedAtIsNil()).
		Count(ctx)
}

func (d *ModelDAL) ListModelsByProvider(ctx context.Context, provider string) ([]*ent.Model, error) {
	models, err := d.client.Model.Query().
		WithAPIKey().
		Where(model.Provider(provider), model.DeletedAtIsNil()).
		Order(ent.Desc(model.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list models by provider: %w", err)
	}
	return models, nil
}

func (d *ModelDAL) UpdateModel(ctx context.Context, id, displayName, modelType string, priceInput, priceOutput float64, apiKeyID string) (*ent.Model, error) {
	builder := d.client.Model.UpdateOneID(id)

	if displayName != "" {
		builder.SetDisplayName(displayName)
	}
	if modelType != "" {
		builder.SetModelType(modelType)
	}
	if priceInput >= 0 {
		builder.SetPriceInput(priceInput)
	}
	if priceOutput >= 0 {
		builder.SetPriceOutput(priceOutput)
	}
	if apiKeyID != "" {
		builder.SetAPIKeyID(apiKeyID)
	}

	mdl, err := builder.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to update model: %w", err)
	}
	return mdl, nil
}

func (d *ModelDAL) DeleteModel(ctx context.Context, id string) error {
	return d.client.Model.UpdateOneID(id).
		SetDeletedAt(time.Now()).
		Exec(ctx)
}
