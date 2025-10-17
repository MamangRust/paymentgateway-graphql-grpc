package graphql

import (
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/model"
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/pb"
)

type transferResponseMapper struct {
}

func NewTransferResponseMapper() *transferResponseMapper {
	return &transferResponseMapper{}
}

func (t *transferResponseMapper) ToGraphqlTransferAll(res *pb.ApiResponseTransferAll) *model.APIResponseTransferAll {
	return &model.APIResponseTransferAll{
		Status:  res.Status,
		Message: res.Message,
	}
}

func (t *transferResponseMapper) ToGraphqlTransferDelete(res *pb.ApiResponseTransferDelete) *model.APIResponseTransferDelete {
	return &model.APIResponseTransferDelete{
		Status:  res.Status,
		Message: res.Message,
	}
}

func (t *transferResponseMapper) ToGraphqlResponseTransfer(res *pb.ApiResponseTransfer) *model.APIResponseTransfer {
	return &model.APIResponseTransfer{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponseTransfer(res.Data),
	}
}

func (t *transferResponseMapper) ToGraphqlResponseTransfers(res *pb.ApiResponseTransfers) *model.APIResponseTransfers {
	return &model.APIResponseTransfers{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTransfer(res.Data),
	}
}

func (t *transferResponseMapper) ToGraphqlResponseTransferDeleteAt(res *pb.ApiResponseTransferDeleteAt) *model.APIResponseTransferDeleteAt {
	return &model.APIResponseTransferDeleteAt{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponseTransferDeleteAt(res.Data),
	}
}

func (t *transferResponseMapper) ToGraphqlResponsePaginationTransfer(res *pb.ApiResponsePaginationTransfer) *model.APIResponsePaginationTransfer {
	return &model.APIResponsePaginationTransfer{
		Status:     res.Status,
		Message:    res.Message,
		Data:       t.mapResponsesTransfer(res.Data),
		Pagination: mapPaginationMeta(res.Pagination),
	}
}

func (t *transferResponseMapper) ToGraphqlResponsePaginationTransferDeleteAt(res *pb.ApiResponsePaginationTransferDeleteAt) *model.APIResponsePaginationTransferDeleteAt {
	return &model.APIResponsePaginationTransferDeleteAt{
		Status:     res.Status,
		Message:    res.Message,
		Data:       t.mapResponsesTransferDeleteAt(res.Data),
		Pagination: mapPaginationMeta(res.Pagination),
	}
}

func (t *transferResponseMapper) ToGraphqlResponseTransferMonthAmount(res *pb.ApiResponseTransferMonthAmount) *model.APIResponseTransferMonthAmount {
	return &model.APIResponseTransferMonthAmount{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTransferMonthAmount(res.Data),
	}
}

func (t *transferResponseMapper) ToGraphqlResponseTransferYearAmount(res *pb.ApiResponseTransferYearAmount) *model.APIResponseTransferYearAmount {
	return &model.APIResponseTransferYearAmount{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTransferYearAmount(res.Data),
	}
}

func (t *transferResponseMapper) ToGraphqlResponseTransferMonthStatusSuccess(res *pb.ApiResponseTransferMonthStatusSuccess) *model.APIResponseTransferMonthStatusSuccess {
	return &model.APIResponseTransferMonthStatusSuccess{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesMonthStatusSuccess(res.Data),
	}
}

func (t *transferResponseMapper) ToGraphqlResponseTransferYearStatusSuccess(res *pb.ApiResponseTransferYearStatusSuccess) *model.APIResponseTransferYearStatusSuccess {
	return &model.APIResponseTransferYearStatusSuccess{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesYearStatusSuccess(res.Data),
	}
}

func (t *transferResponseMapper) ToGraphqlResponseTransferMonthStatusFailed(res *pb.ApiResponseTransferMonthStatusFailed) *model.APIResponseTransferMonthStatusFailed {
	return &model.APIResponseTransferMonthStatusFailed{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesMonthStatusFailed(res.Data),
	}
}

func (t *transferResponseMapper) ToGraphqlResponseTransferYearStatusFailed(res *pb.ApiResponseTransferYearStatusFailed) *model.APIResponseTransferYearStatusFailed {
	return &model.APIResponseTransferYearStatusFailed{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesYearStatusFailed(res.Data),
	}
}

func (t *transferResponseMapper) mapResponseTransfer(transfer *pb.TransferResponse) *model.TransferResponse {
	return &model.TransferResponse{
		ID:             int32(transfer.Id),
		TransferNo:     transfer.TransferNo,
		TransferFrom:   transfer.TransferFrom,
		TransferTo:     transfer.TransferTo,
		TransferAmount: int32(transfer.TransferAmount),
		TransferTime:   transfer.TransferTime,
		CreatedAt:      transfer.CreatedAt,
		UpdatedAt:      transfer.UpdatedAt,
	}
}

func (t *transferResponseMapper) mapResponsesTransfer(transfers []*pb.TransferResponse) []*model.TransferResponse {
	var responses []*model.TransferResponse

	for _, transfer := range transfers {
		responses = append(responses, t.mapResponseTransfer(transfer))
	}

	return responses
}

func (t *transferResponseMapper) mapResponseTransferDeleteAt(transfer *pb.TransferResponseDeleteAt) *model.TransferResponseDeleteAt {
	var deletedAt string

	if transfer.DeletedAt != nil {
		deletedAt = transfer.DeletedAt.Value
	}

	return &model.TransferResponseDeleteAt{
		ID:             int32(transfer.Id),
		TransferNo:     transfer.TransferNo,
		TransferFrom:   transfer.TransferFrom,
		TransferTo:     transfer.TransferTo,
		TransferAmount: int32(transfer.TransferAmount),
		TransferTime:   transfer.TransferTime,
		CreatedAt:      transfer.CreatedAt,
		UpdatedAt:      transfer.UpdatedAt,
		DeletedAt:      &deletedAt,
	}
}

func (t *transferResponseMapper) mapResponsesTransferDeleteAt(transfers []*pb.TransferResponseDeleteAt) []*model.TransferResponseDeleteAt {
	var responses []*model.TransferResponseDeleteAt

	for _, transfer := range transfers {
		responses = append(responses, t.mapResponseTransferDeleteAt(transfer))
	}

	return responses
}

func (t *transferResponseMapper) mapResponseMonthStatusSuccess(data *pb.TransferMonthStatusSuccessResponse) *model.TransferMonthStatusSuccessResponse {
	return &model.TransferMonthStatusSuccessResponse{
		Year:         data.Year,
		Month:        data.Month,
		TotalSuccess: int32(data.TotalSuccess),
		TotalAmount:  int32(data.TotalAmount),
	}
}

func (t *transferResponseMapper) mapResponsesMonthStatusSuccess(transfers []*pb.TransferMonthStatusSuccessResponse) []*model.TransferMonthStatusSuccessResponse {
	var responses []*model.TransferMonthStatusSuccessResponse

	for _, transfer := range transfers {
		responses = append(responses, t.mapResponseMonthStatusSuccess(transfer))
	}

	return responses
}

func (t *transferResponseMapper) mapResponseYearStatusSuccess(data *pb.TransferYearStatusSuccessResponse) *model.TransferYearStatusSuccessResponse {
	return &model.TransferYearStatusSuccessResponse{
		Year:         data.Year,
		TotalSuccess: int32(data.TotalSuccess),
		TotalAmount:  int32(data.TotalAmount),
	}
}

func (t *transferResponseMapper) mapResponsesYearStatusSuccess(transfers []*pb.TransferYearStatusSuccessResponse) []*model.TransferYearStatusSuccessResponse {
	var responses []*model.TransferYearStatusSuccessResponse

	for _, transfer := range transfers {
		responses = append(responses, t.mapResponseYearStatusSuccess(transfer))
	}

	return responses
}

func (t *transferResponseMapper) mapResponseMonthStatusFailed(data *pb.TransferMonthStatusFailedResponse) *model.TransferMonthStatusFailedResponse {
	return &model.TransferMonthStatusFailedResponse{
		Year:        data.Year,
		Month:       data.Month,
		TotalFailed: int32(data.TotalFailed),
		TotalAmount: int32(data.TotalAmount),
	}
}

func (t *transferResponseMapper) mapResponsesMonthStatusFailed(transfers []*pb.TransferMonthStatusFailedResponse) []*model.TransferMonthStatusFailedResponse {
	var responses []*model.TransferMonthStatusFailedResponse

	for _, transfer := range transfers {
		responses = append(responses, t.mapResponseMonthStatusFailed(transfer))
	}

	return responses
}

func (t *transferResponseMapper) mapResponseYearStatusFailed(data *pb.TransferYearStatusFailedResponse) *model.TransferYearStatusFailedResponse {
	return &model.TransferYearStatusFailedResponse{
		Year:        data.Year,
		TotalFailed: int32(data.TotalFailed),
		TotalAmount: int32(data.TotalAmount),
	}
}

func (t *transferResponseMapper) mapResponsesYearStatusFailed(transfers []*pb.TransferYearStatusFailedResponse) []*model.TransferYearStatusFailedResponse {
	var responses []*model.TransferYearStatusFailedResponse

	for _, transfer := range transfers {
		responses = append(responses, t.mapResponseYearStatusFailed(transfer))
	}

	return responses
}

func (t *transferResponseMapper) mapResponseTransferMonthAmount(transfer *pb.TransferMonthAmountResponse) *model.TransferMonthAmountResponse {
	return &model.TransferMonthAmountResponse{
		Month:       transfer.Month,
		TotalAmount: int32(transfer.TotalAmount),
	}
}

func (t *transferResponseMapper) mapResponsesTransferMonthAmount(transfers []*pb.TransferMonthAmountResponse) []*model.TransferMonthAmountResponse {
	var responses []*model.TransferMonthAmountResponse

	for _, transfer := range transfers {
		responses = append(responses, t.mapResponseTransferMonthAmount(transfer))
	}

	return responses
}

func (t *transferResponseMapper) mapResponseTransferYearAmount(transfer *pb.TransferYearAmountResponse) *model.TransferYearAmountResponse {
	return &model.TransferYearAmountResponse{
		Year:        transfer.Year,
		TotalAmount: int32(transfer.TotalAmount),
	}
}

func (t *transferResponseMapper) mapResponsesTransferYearAmount(transfers []*pb.TransferYearAmountResponse) []*model.TransferYearAmountResponse {
	var responses []*model.TransferYearAmountResponse

	for _, transfer := range transfers {
		responses = append(responses, t.mapResponseTransferYearAmount(transfer))
	}

	return responses
}
