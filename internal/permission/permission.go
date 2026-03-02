package permission

import (
	"context"
	"errors"

	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/pb"
)

type Permission interface {
	HasRole(ctx context.Context, userID int, allowedRoles ...string) (bool, error)
	ValidateApiKey(ctx context.Context, apiKey string) (bool, error)
}

type permission struct {
	ctx             context.Context
	roleService     pb.RoleServiceClient
	merchantService pb.MerchantServiceClient
}

func NewPermission(roleService pb.RoleServiceClient, merchantService pb.MerchantServiceClient) *permission {
	return &permission{
		roleService:     roleService,
		merchantService: merchantService,
	}
}

func (s *permission) HasRole(ctx context.Context, userID int, allowedRoles ...string) (bool, error) {
	roleResponse, errResp := s.roleService.FindByUserId(ctx, &pb.FindByIdUserRoleRequest{
		UserId: int32(userID),
	})
	if errResp != nil {
		return false, errors.New("failed to fetch user role")
	}

	for _, role := range roleResponse.Data {
		for _, allowed := range allowedRoles {
			if role.Name == allowed {
				return true, nil
			}
		}
	}
	return false, nil
}

func (p *permission) ValidateApiKey(ctx context.Context, apiKey string) (bool, error) {
	if apiKey == "" {
		return false, errors.New("missing API key")
	}

	_, err := p.merchantService.FindByApiKey(ctx, &pb.FindByApiKeyRequest{
		ApiKey: apiKey,
	})
	if err != nil {
		return false, errors.New("invalid API key")
	}

	return true, nil
}
