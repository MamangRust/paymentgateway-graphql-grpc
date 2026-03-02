package transaction_cache

import (
	"context"

	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/model"
)

type TransactionQueryCache interface {
	GetCachedTransactionsCache(ctx context.Context, req *model.FindAllTransactionRequest) (*model.APIResponsePaginationTransaction, bool)
	SetCachedTransactionsCache(ctx context.Context, req *model.FindAllTransactionRequest, data *model.APIResponsePaginationTransaction)

	GetCachedTransactionByCardNumberCache(ctx context.Context, req *model.FindAllTransactionCardNumberRequest) (*model.APIResponsePaginationTransaction, bool)
	SetCachedTransactionByCardNumberCache(ctx context.Context, req *model.FindAllTransactionCardNumberRequest, data *model.APIResponsePaginationTransaction)

	GetCachedTransactionActiveCache(ctx context.Context, req *model.FindAllTransactionRequest) (*model.APIResponsePaginationTransactionDeleteAt, bool)
	SetCachedTransactionActiveCache(ctx context.Context, req *model.FindAllTransactionRequest, data *model.APIResponsePaginationTransactionDeleteAt)

	GetCachedTransactionTrashedCache(ctx context.Context, req *model.FindAllTransactionRequest) (*model.APIResponsePaginationTransactionDeleteAt, bool)
	SetCachedTransactionTrashedCache(ctx context.Context, req *model.FindAllTransactionRequest, data *model.APIResponsePaginationTransactionDeleteAt)

	GetCachedTransactionByMerchantIdCache(ctx context.Context, merchant_id int) (*model.APIResponseTransactions, bool)
	SetCachedTransactionByMerchantIdCache(ctx context.Context, merchant_id int, data *model.APIResponseTransactions)

	GetCachedTransactionCache(ctx context.Context, id int) (*model.APIResponseTransaction, bool)
	SetCachedTransactionCache(ctx context.Context, data *model.APIResponseTransaction)
}

type TransactionCommandCache interface {
	DeleteTransactionCache(ctx context.Context, id int)
}
