package domains

import (
	"context"
	"fmt"
	"time"

	"github.com/go-shiori/shiori/internal/clients"
	"github.com/go-shiori/shiori/internal/model"
)

// AuthHTTPDomain implements AuthDomain through HTTP calls
type AuthHTTPDomain struct {
	deps   model.Dependencies
	client *clients.InternalClient
}

func NewAuthHTTPDomain(deps model.Dependencies, client *clients.InternalClient) *AuthHTTPDomain {
	return &AuthHTTPDomain{
		deps:   deps,
		client: client,
	}
}

func (d *AuthHTTPDomain) CheckToken(ctx context.Context, userJWT string) (*model.AccountDTO, error) {
	// Use HTTP call for token validation instead of direct auth domain access
	account, err := d.client.AuthValidateToken(ctx, userJWT)
	if err != nil {
		return nil, fmt.Errorf("failed to validate token via HTTP: %w", err)
	}
	return account, nil
}

func (d *AuthHTTPDomain) GetAccountFromCredentials(ctx context.Context, username, password string) (*model.AccountDTO, error) {
	// For this method we can either create a separate HTTP endpoint,
	// or keep direct database access for now
	return d.deps.Domains().Auth().GetAccountFromCredentials(ctx, username, password)
}

func (d *AuthHTTPDomain) CreateTokenForAccount(account *model.AccountDTO, expiration time.Time) (string, error) {
	// Can create HTTP endpoint for token creation,
	// but for now keep direct auth domain access
	return d.deps.Domains().Auth().CreateTokenForAccount(account, expiration)
}