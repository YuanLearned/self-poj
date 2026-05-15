package dal

import (
	"context"
	"fmt"

	"gin-demo/ent"
	"gin-demo/ent/apikey"
)

type APIKeyDAL struct {
	client *ent.Client
}

func NewAPIKeyDAL(client *ent.Client) *APIKeyDAL {
	return &APIKeyDAL{client: client}
}

func (d *APIKeyDAL) CreateAPIKey(ctx context.Context, name, provider, apiKey, baseURL string, enabled bool, config map[string]interface{}) (*ent.APIKey, error) {
	builder := d.client.APIKey.Create().
		SetName(name).
		SetProvider(provider).
		SetAPIKey(apiKey).
		SetBaseURL(baseURL).
		SetEnabled(enabled)

	if config != nil {
		builder.SetConfig(config)
	}

	key, err := builder.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create api key: %w", err)
	}
	return key, nil
}

func (d *APIKeyDAL) GetAPIKeyByID(ctx context.Context, id string) (*ent.APIKey, error) {
	key, err := d.client.APIKey.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get api key: %w", err)
	}
	return key, nil
}

func (d *APIKeyDAL) ListAPIKeys(ctx context.Context) ([]*ent.APIKey, error) {
	keys, err := d.client.APIKey.Query().Order(ent.Desc(apikey.FieldCreatedAt)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list api keys: %w", err)
	}
	return keys, nil
}

func (d *APIKeyDAL) UpdateAPIKey(ctx context.Context, id, name, apiKey, baseURL string, enabled bool, config map[string]interface{}) (*ent.APIKey, error) {
	builder := d.client.APIKey.UpdateOneID(id)

	if name != "" {
		builder.SetName(name)
	}
	if apiKey != "" {
		builder.SetAPIKey(apiKey)
	}
	if baseURL != "" {
		builder.SetBaseURL(baseURL)
	}
	if config != nil {
		builder.SetConfig(config)
	}

	key, err := builder.SetEnabled(enabled).Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to update api key: %w", err)
	}
	return key, nil
}

func (d *APIKeyDAL) CountAPIKeys(ctx context.Context) (int, error) {
	return d.client.APIKey.Query().Count(ctx)
}

func (d *APIKeyDAL) DeleteAPIKey(ctx context.Context, id string) error {
	if err := d.client.APIKey.DeleteOneID(id).Exec(ctx); err != nil {
		return fmt.Errorf("failed to delete api key: %w", err)
	}
	return nil
}

func (d *APIKeyDAL) GetEnabledAPIKeysByProvider(ctx context.Context, provider string) ([]*ent.APIKey, error) {
	keys, err := d.client.APIKey.Query().
		Where(apikey.Provider(provider), apikey.Enabled(true)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get enabled api keys: %w", err)
	}
	return keys, nil
}
