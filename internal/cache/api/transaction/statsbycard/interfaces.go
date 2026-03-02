package transaction_stats_bycard_cache

import (
	"context"

	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/model"
)

type TransactionStatsByCardAmountCache interface {
	GetMonthlyAmountsByCardCache(ctx context.Context, req *model.FindByYearCardNumberTransactionRequest) (*model.APIResponseTransactionMonthAmount, bool)
	SetMonthlyAmountsByCardCache(ctx context.Context, req *model.FindByYearCardNumberTransactionRequest, data *model.APIResponseTransactionMonthAmount)

	GetYearlyAmountsByCardCache(ctx context.Context, req *model.FindByYearCardNumberTransactionRequest) (*model.APIResponseTransactionYearAmount, bool)
	SetYearlyAmountsByCardCache(ctx context.Context, req *model.FindByYearCardNumberTransactionRequest, data *model.APIResponseTransactionYearAmount)
}

type TransactionStatsByCardMethodCache interface {
	GetMonthlyPaymentMethodsByCardCache(ctx context.Context, req *model.FindByYearCardNumberTransactionRequest) (*model.APIResponseTransactionMonthMethod, bool)
	SetMonthlyPaymentMethodsByCardCache(ctx context.Context, req *model.FindByYearCardNumberTransactionRequest, data *model.APIResponseTransactionMonthMethod)

	GetYearlyPaymentMethodsByCardCache(ctx context.Context, req *model.FindByYearCardNumberTransactionRequest) (*model.APIResponseTransactionYearMethod, bool)
	SetYearlyPaymentMethodsByCardCache(ctx context.Context, req *model.FindByYearCardNumberTransactionRequest, data *model.APIResponseTransactionYearMethod)
}

type TransactionStatsByCardStatusCache interface {
	GetMonthTransactionStatusSuccessByCardCache(ctx context.Context, req *model.FindMonthlyTransactionStatusCardNumber) (*model.APIResponseTransactionMonthStatusSuccess, bool)
	SetMonthTransactionStatusSuccessByCardCache(ctx context.Context, req *model.FindMonthlyTransactionStatusCardNumber, data *model.APIResponseTransactionMonthStatusSuccess)

	GetYearTransactionStatusSuccessByCardCache(ctx context.Context, req *model.FindYearTransactionStatusCardNumber) (*model.APIResponseTransactionYearStatusSuccess, bool)
	SetYearTransactionStatusSuccessByCardCache(ctx context.Context, req *model.FindYearTransactionStatusCardNumber, data *model.APIResponseTransactionYearStatusSuccess)

	GetMonthTransactionStatusFailedByCardCache(ctx context.Context, req *model.FindMonthlyTransactionStatusCardNumber) (*model.APIResponseTransactionMonthStatusFailed, bool)
	SetMonthTransactionStatusFailedByCardCache(ctx context.Context, req *model.FindMonthlyTransactionStatusCardNumber, data *model.APIResponseTransactionMonthStatusFailed)

	GetYearTransactionStatusFailedByCardCache(ctx context.Context, req *model.FindYearTransactionStatusCardNumber) (*model.APIResponseTransactionYearStatusFailed, bool)
	SetYearTransactionStatusFailedByCardCache(ctx context.Context, req *model.FindYearTransactionStatusCardNumber, data *model.APIResponseTransactionYearStatusFailed)
}
