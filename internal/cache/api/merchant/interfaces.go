package merchant_cache

import (
	"context"

	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/model"
)

type MerchantQueryCache interface {
	GetCachedMerchants(ctx context.Context, req *model.FindAllMerchantInput) (*model.APIResponseMerchantPagination, bool)
	SetCachedMerchants(ctx context.Context, req *model.FindAllMerchantInput, data *model.APIResponseMerchantPagination)

	GetCachedMerchantActive(ctx context.Context, req *model.FindAllMerchantInput) (*model.APIResponseMerchantDeleteAtPagination, bool)
	SetCachedMerchantActive(ctx context.Context, req *model.FindAllMerchantInput, data *model.APIResponseMerchantDeleteAtPagination)

	GetCachedMerchantTrashed(ctx context.Context, req *model.FindAllMerchantInput) (*model.APIResponseMerchantDeleteAtPagination, bool)
	SetCachedMerchantTrashed(ctx context.Context, req *model.FindAllMerchantInput, data *model.APIResponseMerchantDeleteAtPagination)

	GetCachedMerchant(ctx context.Context, id int) (*model.APIResponseMerchant, bool)
	SetCachedMerchant(ctx context.Context, data *model.APIResponseMerchant)

	GetCachedMerchantsByUserId(ctx context.Context, userId int) (*model.APIResponsesMerchant, bool)
	SetCachedMerchantsByUserId(ctx context.Context, userId int, data *model.APIResponsesMerchant)

	GetCachedMerchantByApiKey(ctx context.Context, apiKey string) (*model.APIResponseMerchant, bool)
	SetCachedMerchantByApiKey(ctx context.Context, apiKey string, data *model.APIResponseMerchant)
}

type MerchantTransactionCache interface {
	GetCacheAllMerchantTransactions(ctx context.Context, req *model.FindAllMerchantInput) (*model.APIResponseMerchantTransactionPagination, bool)
	SetCacheAllMerchantTransactions(ctx context.Context, req *model.FindAllMerchantInput, data *model.APIResponseMerchantTransactionPagination)

	GetCacheMerchantTransactions(ctx context.Context, req *model.FindAllMerchantTransactionInput) (*model.APIResponseMerchantTransactionPagination, bool)
	SetCacheMerchantTransactions(ctx context.Context, req *model.FindAllMerchantTransactionInput, data *model.APIResponseMerchantTransactionPagination)

	GetCacheMerchantTransactionApikey(ctx context.Context, req *model.FindAllMerchantApikeyInput) (*model.APIResponseMerchantTransactionPagination, bool)
	SetCacheMerchantTransactionApikey(ctx context.Context, req *model.FindAllMerchantApikeyInput, data *model.APIResponseMerchantTransactionPagination)
}

type MerchantCommandCache interface {
	DeleteCachedMerchant(ctx context.Context, id int)
}
