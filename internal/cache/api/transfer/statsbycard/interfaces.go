package transfer_stats_bycard_cache

import (
	"context"

	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/model"
)

type TransferStatsByCardAmountCache interface {
	GetMonthlyTransferAmountsBySenderCard(ctx context.Context, req *model.FindByCardNumberTransferRequest) (*model.APIResponseTransferMonthAmount, bool)
	SetMonthlyTransferAmountsBySenderCard(ctx context.Context, req *model.FindByCardNumberTransferRequest, data *model.APIResponseTransferMonthAmount)

	GetMonthlyTransferAmountsByReceiverCard(ctx context.Context, req *model.FindByCardNumberTransferRequest) (*model.APIResponseTransferMonthAmount, bool)
	SetMonthlyTransferAmountsByReceiverCard(ctx context.Context, req *model.FindByCardNumberTransferRequest, data *model.APIResponseTransferMonthAmount)

	GetYearlyTransferAmountsBySenderCard(ctx context.Context, req *model.FindByCardNumberTransferRequest) (*model.APIResponseTransferYearAmount, bool)
	SetYearlyTransferAmountsBySenderCard(ctx context.Context, req *model.FindByCardNumberTransferRequest, data *model.APIResponseTransferYearAmount)

	GetYearlyTransferAmountsByReceiverCard(ctx context.Context, req *model.FindByCardNumberTransferRequest) (*model.APIResponseTransferYearAmount, bool)
	SetYearlyTransferAmountsByReceiverCard(ctx context.Context, req *model.FindByCardNumberTransferRequest, data *model.APIResponseTransferYearAmount)
}

type TransferStatsByCardStatusCache interface {
	GetMonthTransferStatusSuccessByCard(ctx context.Context, req *model.FindMonthlyTransferStatusCardNumber) (*model.APIResponseTransferMonthStatusSuccess, bool)
	SetMonthTransferStatusSuccessByCard(ctx context.Context, req *model.FindMonthlyTransferStatusCardNumber, data *model.APIResponseTransferMonthStatusSuccess)

	GetYearlyTransferStatusSuccessByCard(ctx context.Context, req *model.FindYearTransferStatusCardNumber) (*model.APIResponseTransferYearStatusSuccess, bool)
	SetYearlyTransferStatusSuccessByCard(ctx context.Context, req *model.FindYearTransferStatusCardNumber, data *model.APIResponseTransferYearStatusSuccess)

	GetMonthTransferStatusFailedByCard(ctx context.Context, req *model.FindMonthlyTransferStatusCardNumber) (*model.APIResponseTransferMonthStatusFailed, bool)
	SetMonthTransferStatusFailedByCard(ctx context.Context, req *model.FindMonthlyTransferStatusCardNumber, data *model.APIResponseTransferMonthStatusFailed)

	GetYearlyTransferStatusFailedByCard(ctx context.Context, req *model.FindYearTransferStatusCardNumber) (*model.APIResponseTransferYearStatusFailed, bool)
	SetYearlyTransferStatusFailedByCard(ctx context.Context, req *model.FindYearTransferStatusCardNumber, data *model.APIResponseTransferYearStatusFailed)
}
