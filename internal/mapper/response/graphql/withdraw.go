package graphql

import (
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/model"
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/pb"
)

type withdrawResponseMapper struct {
}

func NewWithdrawResponseMapper() *withdrawResponseMapper {
	return &withdrawResponseMapper{}
}

func (t *withdrawResponseMapper) ToGraphqlWithdrawAll(res *pb.ApiResponseWithdrawAll) *model.APIResponseWithdrawAll {
	return &model.APIResponseWithdrawAll{
		Status:  res.Status,
		Message: res.Message,
	}
}

func (t *withdrawResponseMapper) ToGraphqlWithdrawDelete(res *pb.ApiResponseWithdrawDelete) *model.APIResponseWithdrawDelete {
	return &model.APIResponseWithdrawDelete{
		Status:  res.Status,
		Message: res.Message,
	}
}

func (t *withdrawResponseMapper) ToGraphqlResponseWithdraw(res *pb.ApiResponseWithdraw) *model.APIResponseWithdraw {
	return &model.APIResponseWithdraw{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponseWithdraw(res.Data),
	}
}

func (t *withdrawResponseMapper) ToGraphqlResponseWithdraws(res *pb.ApiResponsesWithdraw) *model.APIResponsesWithdraw {
	return &model.APIResponsesWithdraw{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesWithdraw(res.Data),
	}
}

func (t *withdrawResponseMapper) ToGraphqlResponseWithdrawDeleteAt(res *pb.ApiResponseWithdrawDeleteAt) *model.APIResponseWithdrawDeleteAt {
	return &model.APIResponseWithdrawDeleteAt{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponseWithdrawDeleteAt(res.Data),
	}
}

func (t *withdrawResponseMapper) ToGraphqlResponsePaginationWithdraw(res *pb.ApiResponsePaginationWithdraw) *model.APIResponsePaginationWithdraw {
	return &model.APIResponsePaginationWithdraw{
		Status:     res.Status,
		Message:    res.Message,
		Data:       t.mapResponsesWithdraw(res.Data),
		Pagination: mapPaginationMeta(res.Pagination),
	}
}

func (t *withdrawResponseMapper) ToGraphqlResponsePaginationWithdrawDeleteAt(res *pb.ApiResponsePaginationWithdrawDeleteAt) *model.APIResponsePaginationWithdrawDeleteAt {
	return &model.APIResponsePaginationWithdrawDeleteAt{
		Status:     res.Status,
		Message:    res.Message,
		Data:       t.mapResponsesWithdrawDeleteAt(res.Data),
		Pagination: mapPaginationMeta(res.Pagination),
	}
}

func (t *withdrawResponseMapper) ToGraphqlResponseWithdrawMonthAmount(res *pb.ApiResponseWithdrawMonthAmount) *model.APIResponseWithdrawMonthAmount {
	return &model.APIResponseWithdrawMonthAmount{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesWithdrawMonthAmount(res.Data),
	}
}

func (t *withdrawResponseMapper) ToGraphqlResponseWithdrawYearAmount(res *pb.ApiResponseWithdrawYearAmount) *model.APIResponseWithdrawYearAmount {
	return &model.APIResponseWithdrawYearAmount{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesWithdrawYearAmount(res.Data),
	}
}

func (t *withdrawResponseMapper) ToGraphqlResponseWithdrawMonthStatusSuccess(res *pb.ApiResponseWithdrawMonthStatusSuccess) *model.APIResponseWithdrawMonthStatusSuccess {
	return &model.APIResponseWithdrawMonthStatusSuccess{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesMonthStatusSuccess(res.Data),
	}
}

func (t *withdrawResponseMapper) ToGraphqlResponseWithdrawYearStatusSuccess(res *pb.ApiResponseWithdrawYearStatusSuccess) *model.APIResponseWithdrawYearStatusSuccess {
	return &model.APIResponseWithdrawYearStatusSuccess{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesYearStatusSuccess(res.Data),
	}
}

func (t *withdrawResponseMapper) ToGraphqlResponseWithdrawMonthStatusFailed(res *pb.ApiResponseWithdrawMonthStatusFailed) *model.APIResponseWithdrawMonthStatusFailed {
	return &model.APIResponseWithdrawMonthStatusFailed{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesMonthStatusFailed(res.Data),
	}
}

func (t *withdrawResponseMapper) ToGraphqlResponseWithdrawYearStatusFailed(res *pb.ApiResponseWithdrawYearStatusFailed) *model.APIResponseWithdrawYearStatusFailed {
	return &model.APIResponseWithdrawYearStatusFailed{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesYearStatusFailed(res.Data),
	}
}

func (t *withdrawResponseMapper) mapResponseWithdraw(Withdraw *pb.WithdrawResponse) *model.WithdrawResponse {
	return &model.WithdrawResponse{
		ID:             int32(Withdraw.WithdrawId),
		WithdrawNo:     Withdraw.WithdrawNo,
		CardNumber:     Withdraw.CardNumber,
		WithdrawAmount: int32(Withdraw.WithdrawAmount),
		WithdrawTime:   Withdraw.WithdrawTime,
		CreatedAt:      Withdraw.CreatedAt,
		UpdatedAt:      Withdraw.UpdatedAt,
	}
}

func (t *withdrawResponseMapper) mapResponsesWithdraw(Withdraws []*pb.WithdrawResponse) []*model.WithdrawResponse {
	var responses []*model.WithdrawResponse

	for _, Withdraw := range Withdraws {
		responses = append(responses, t.mapResponseWithdraw(Withdraw))
	}

	return responses
}

func (t *withdrawResponseMapper) mapResponseWithdrawDeleteAt(Withdraw *pb.WithdrawResponseDeleteAt) *model.WithdrawResponseDeleteAt {
	var deletedAt string

	if Withdraw.DeletedAt != nil {
		deletedAt = Withdraw.DeletedAt.Value
	}

	return &model.WithdrawResponseDeleteAt{
		ID:             int32(Withdraw.WithdrawId),
		WithdrawNo:     Withdraw.WithdrawNo,
		CardNumber:     Withdraw.CardNumber,
		WithdrawAmount: int32(Withdraw.WithdrawAmount),
		WithdrawTime:   Withdraw.WithdrawTime,
		CreatedAt:      Withdraw.CreatedAt,
		UpdatedAt:      Withdraw.UpdatedAt,
		DeletedAt:      &deletedAt,
	}
}

func (t *withdrawResponseMapper) mapResponsesWithdrawDeleteAt(Withdraws []*pb.WithdrawResponseDeleteAt) []*model.WithdrawResponseDeleteAt {
	var responses []*model.WithdrawResponseDeleteAt

	for _, Withdraw := range Withdraws {
		responses = append(responses, t.mapResponseWithdrawDeleteAt(Withdraw))
	}

	return responses
}

func (t *withdrawResponseMapper) mapResponseMonthStatusSuccess(data *pb.WithdrawMonthStatusSuccessResponse) *model.WithdrawMonthStatusSuccessResponse {
	return &model.WithdrawMonthStatusSuccessResponse{
		Year:         data.Year,
		Month:        data.Month,
		TotalSuccess: int32(data.TotalSuccess),
		TotalAmount:  int32(data.TotalAmount),
	}
}

func (t *withdrawResponseMapper) mapResponsesMonthStatusSuccess(Withdraws []*pb.WithdrawMonthStatusSuccessResponse) []*model.WithdrawMonthStatusSuccessResponse {
	var responses []*model.WithdrawMonthStatusSuccessResponse

	for _, Withdraw := range Withdraws {
		responses = append(responses, t.mapResponseMonthStatusSuccess(Withdraw))
	}

	return responses
}

func (t *withdrawResponseMapper) mapResponseYearStatusSuccess(data *pb.WithdrawYearStatusSuccessResponse) *model.WithdrawYearStatusSuccessResponse {
	return &model.WithdrawYearStatusSuccessResponse{
		Year:         data.Year,
		TotalSuccess: int32(data.TotalSuccess),
		TotalAmount:  int32(data.TotalAmount),
	}
}

func (t *withdrawResponseMapper) mapResponsesYearStatusSuccess(Withdraws []*pb.WithdrawYearStatusSuccessResponse) []*model.WithdrawYearStatusSuccessResponse {
	var responses []*model.WithdrawYearStatusSuccessResponse

	for _, Withdraw := range Withdraws {
		responses = append(responses, t.mapResponseYearStatusSuccess(Withdraw))
	}

	return responses
}

func (t *withdrawResponseMapper) mapResponseMonthStatusFailed(data *pb.WithdrawMonthStatusFailedResponse) *model.WithdrawMonthStatusFailedResponse {
	return &model.WithdrawMonthStatusFailedResponse{
		Year:        data.Year,
		Month:       data.Month,
		TotalFailed: int32(data.TotalFailed),
		TotalAmount: int32(data.TotalAmount),
	}
}

func (t *withdrawResponseMapper) mapResponsesMonthStatusFailed(Withdraws []*pb.WithdrawMonthStatusFailedResponse) []*model.WithdrawMonthStatusFailedResponse {
	var responses []*model.WithdrawMonthStatusFailedResponse

	for _, Withdraw := range Withdraws {
		responses = append(responses, t.mapResponseMonthStatusFailed(Withdraw))
	}

	return responses
}

func (t *withdrawResponseMapper) mapResponseYearStatusFailed(data *pb.WithdrawYearStatusFailedResponse) *model.WithdrawYearStatusFailedResponse {
	return &model.WithdrawYearStatusFailedResponse{
		Year:        data.Year,
		TotalFailed: int32(data.TotalFailed),
		TotalAmount: int32(data.TotalAmount),
	}
}

func (t *withdrawResponseMapper) mapResponsesYearStatusFailed(Withdraws []*pb.WithdrawYearStatusFailedResponse) []*model.WithdrawYearStatusFailedResponse {
	var responses []*model.WithdrawYearStatusFailedResponse

	for _, Withdraw := range Withdraws {
		responses = append(responses, t.mapResponseYearStatusFailed(Withdraw))
	}

	return responses
}

func (t *withdrawResponseMapper) mapResponseWithdrawMonthAmount(Withdraw *pb.WithdrawMonthlyAmountResponse) *model.WithdrawMonthlyAmountResponse {
	return &model.WithdrawMonthlyAmountResponse{
		Month:       Withdraw.Month,
		TotalAmount: int32(Withdraw.TotalAmount),
	}
}

func (t *withdrawResponseMapper) mapResponsesWithdrawMonthAmount(Withdraws []*pb.WithdrawMonthlyAmountResponse) []*model.WithdrawMonthlyAmountResponse {
	var responses []*model.WithdrawMonthlyAmountResponse

	for _, Withdraw := range Withdraws {
		responses = append(responses, t.mapResponseWithdrawMonthAmount(Withdraw))
	}

	return responses
}

func (t *withdrawResponseMapper) mapResponseWithdrawYearAmount(Withdraw *pb.WithdrawYearlyAmountResponse) *model.WithdrawYearlyAmountResponse {
	return &model.WithdrawYearlyAmountResponse{
		Year:        Withdraw.Year,
		TotalAmount: int32(Withdraw.TotalAmount),
	}
}

func (t *withdrawResponseMapper) mapResponsesWithdrawYearAmount(Withdraws []*pb.WithdrawYearlyAmountResponse) []*model.WithdrawYearlyAmountResponse {
	var responses []*model.WithdrawYearlyAmountResponse

	for _, Withdraw := range Withdraws {
		responses = append(responses, t.mapResponseWithdrawYearAmount(Withdraw))
	}

	return responses
}
