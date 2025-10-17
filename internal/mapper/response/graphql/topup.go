package graphql

import (
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/model"
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/pb"
)

type topupResponseMapper struct {
}

func NewTopupResponseMapper() *topupResponseMapper {
	return &topupResponseMapper{}
}

func (t *topupResponseMapper) ToGraphqlResponseTopup(res *pb.ApiResponseTopup) *model.APIResponseTopup {
	return &model.APIResponseTopup{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponseTopup(res.Data),
	}
}

func (t *topupResponseMapper) ToGraphqlResponseTopupDeleteAt(res *pb.ApiResponseTopupDeleteAt) *model.APIResponseTopupDeleteAt {
	return &model.APIResponseTopupDeleteAt{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponseTopupDeleteAt(res.Data),
	}
}

func (t *topupResponseMapper) ToGraphqlTopupAll(res *pb.ApiResponseTopupAll) *model.APIResponseTopupAll {
	return &model.APIResponseTopupAll{
		Status:  res.Status,
		Message: res.Message,
	}
}

func (t *topupResponseMapper) ToGraphqlTopupDelete(res *pb.ApiResponseTopupDelete) *model.APIResponseTopupDelete {
	return &model.APIResponseTopupDelete{
		Status:  res.Status,
		Message: res.Message,
	}
}

func (t *topupResponseMapper) ToGraphqlResponsePaginationTopup(res *pb.ApiResponsePaginationTopup) *model.APIResponsePaginationTopup {
	return &model.APIResponsePaginationTopup{
		Status:     res.Status,
		Message:    res.Message,
		Data:       t.mapResponsesTopup(res.Data),
		Pagination: mapPaginationMeta(res.Pagination),
	}
}

func (t *topupResponseMapper) ToGraphqlResponsePaginationTopupDeleteAt(res *pb.ApiResponsePaginationTopupDeleteAt) *model.APIResponsePaginationTopupDeleteAt {
	return &model.APIResponsePaginationTopupDeleteAt{
		Status:     res.Status,
		Message:    res.Message,
		Data:       t.mapResponsesTopupDeleteAt(res.Data),
		Pagination: mapPaginationMeta(res.Pagination),
	}
}

func (t *topupResponseMapper) ToGraphqlResponseTopupMonthStatusSuccess(res *pb.ApiResponseTopupMonthStatusSuccess) *model.APIResponseTopupMonthStatusSuccess {
	return &model.APIResponseTopupMonthStatusSuccess{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTopupMonthStatusSuccess(res.Data),
	}
}

func (t *topupResponseMapper) ToGraphqlResponseTopupYearStatusSuccess(res *pb.ApiResponseTopupYearStatusSuccess) *model.APIResponseTopupYearStatusSuccess {
	return &model.APIResponseTopupYearStatusSuccess{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTopupYearStatusSuccess(res.Data),
	}
}

func (t *topupResponseMapper) ToGraphqlResponseTopupMonthStatusFailed(res *pb.ApiResponseTopupMonthStatusFailed) *model.APIResponseTopupMonthStatusFailed {
	return &model.APIResponseTopupMonthStatusFailed{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTopupMonthStatusFailed(res.Data),
	}
}

func (t *topupResponseMapper) ToGraphqlResponseTopupYearStatusFailed(res *pb.ApiResponseTopupYearStatusFailed) *model.APIResponseTopupYearStatusFailed {
	return &model.APIResponseTopupYearStatusFailed{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTopupYearStatusFailed(res.Data),
	}
}

func (t *topupResponseMapper) ToGraphqlResponseTopupMonthMethod(res *pb.ApiResponseTopupMonthMethod) *model.APIResponseTopupMonthMethod {
	return &model.APIResponseTopupMonthMethod{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTopupMonthlyMethod(res.Data),
	}
}

func (t *topupResponseMapper) ToGraphqlResponseTopupYearMethod(res *pb.ApiResponseTopupYearMethod) *model.APIResponseTopupYearMethod {
	return &model.APIResponseTopupYearMethod{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTopupYearlyMethod(res.Data),
	}
}

func (t *topupResponseMapper) ToGraphqlResponseTopupMonthAmount(res *pb.ApiResponseTopupMonthAmount) *model.APIResponseTopupMonthAmount {
	return &model.APIResponseTopupMonthAmount{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTopupMonthlyAmount(res.Data),
	}
}

func (t *topupResponseMapper) ToGraphqlResponseTopupYearAmount(res *pb.ApiResponseTopupYearAmount) *model.APIResponseTopupYearAmount {
	return &model.APIResponseTopupYearAmount{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTopupYearlyAmount(res.Data),
	}
}

func (t *topupResponseMapper) mapResponseTopup(topup *pb.TopupResponse) *model.TopupResponse {
	return &model.TopupResponse{
		ID:          int32(topup.Id),
		CardNumber:  topup.CardNumber,
		TopupNo:     topup.TopupNo,
		TopupAmount: int32(topup.TopupAmount),
		TopupMethod: topup.TopupMethod,
		TopupTime:   &topup.TopupTime,
		CreatedAt:   topup.CreatedAt,
		UpdatedAt:   topup.UpdatedAt,
	}
}

func (t *topupResponseMapper) mapResponsesTopup(topups []*pb.TopupResponse) []*model.TopupResponse {
	var responses []*model.TopupResponse

	for _, topup := range topups {
		responses = append(responses, t.mapResponseTopup(topup))
	}

	return responses
}

func (t *topupResponseMapper) mapResponseTopupDeleteAt(topup *pb.TopupResponseDeleteAt) *model.TopupResponseDeleteAt {
	var deletedAt string

	if topup.DeletedAt != nil {
		deletedAt = topup.DeletedAt.Value
	}

	return &model.TopupResponseDeleteAt{
		ID:          int32(topup.Id),
		CardNumber:  topup.CardNumber,
		TopupNo:     topup.TopupNo,
		TopupAmount: int32(topup.TopupAmount),
		TopupMethod: topup.TopupMethod,
		TopupTime:   &topup.TopupTime,
		CreatedAt:   topup.CreatedAt,
		UpdatedAt:   topup.UpdatedAt,
		DeletedAt:   &deletedAt,
	}
}

func (t *topupResponseMapper) mapResponsesTopupDeleteAt(topups []*pb.TopupResponseDeleteAt) []*model.TopupResponseDeleteAt {
	var responses []*model.TopupResponseDeleteAt

	for _, topup := range topups {
		responses = append(responses, t.mapResponseTopupDeleteAt(topup))
	}

	return responses
}

func (t *topupResponseMapper) mapResponseTopupMonthStatusSuccess(s *pb.TopupMonthStatusSuccessResponse) *model.TopupMonthStatusSuccessResponse {
	return &model.TopupMonthStatusSuccessResponse{
		Year:         s.Year,
		Month:        s.Month,
		TotalSuccess: int32(s.TotalSuccess),
		TotalAmount:  int32(s.TotalAmount),
	}
}

func (t *topupResponseMapper) mapResponsesTopupMonthStatusSuccess(topups []*pb.TopupMonthStatusSuccessResponse) []*model.TopupMonthStatusSuccessResponse {
	var responses []*model.TopupMonthStatusSuccessResponse

	for _, topup := range topups {
		responses = append(responses, t.mapResponseTopupMonthStatusSuccess(topup))
	}

	return responses
}

func (t *topupResponseMapper) mapResponseTopupMonthStatusFailed(s *pb.TopupMonthStatusFailedResponse) *model.TopupMonthStatusFailedResponse {
	return &model.TopupMonthStatusFailedResponse{
		Year:        s.Year,
		Month:       s.Month,
		TotalFailed: int32(s.TotalFailed),
		TotalAmount: int32(s.TotalAmount),
	}
}

func (t *topupResponseMapper) mapResponsesTopupMonthStatusFailed(topups []*pb.TopupMonthStatusFailedResponse) []*model.TopupMonthStatusFailedResponse {
	var responses []*model.TopupMonthStatusFailedResponse

	for _, topup := range topups {
		responses = append(responses, t.mapResponseTopupMonthStatusFailed(topup))
	}

	return responses
}

func (t *topupResponseMapper) mapResponseTopupYearStatusSuccess(s *pb.TopupYearStatusSuccessResponse) *model.TopupYearStatusSuccessResponse {
	return &model.TopupYearStatusSuccessResponse{
		Year:         s.Year,
		TotalSuccess: int32(s.TotalSuccess),
		TotalAmount:  int32(s.TotalAmount),
	}
}

func (t *topupResponseMapper) mapResponsesTopupYearStatusSuccess(topups []*pb.TopupYearStatusSuccessResponse) []*model.TopupYearStatusSuccessResponse {
	var responses []*model.TopupYearStatusSuccessResponse

	for _, topup := range topups {
		responses = append(responses, t.mapResponseTopupYearStatusSuccess(topup))
	}

	return responses
}

func (t *topupResponseMapper) mapResponseTopupYearStatusFailed(s *pb.TopupYearStatusFailedResponse) *model.TopupYearStatusFailedResponse {
	return &model.TopupYearStatusFailedResponse{
		Year:        s.Year,
		TotalFailed: int32(s.TotalFailed),
		TotalAmount: int32(s.TotalAmount),
	}
}

func (t *topupResponseMapper) mapResponsesTopupYearStatusFailed(topups []*pb.TopupYearStatusFailedResponse) []*model.TopupYearStatusFailedResponse {
	var responses []*model.TopupYearStatusFailedResponse

	for _, topup := range topups {
		responses = append(responses, t.mapResponseTopupYearStatusFailed(topup))
	}

	return responses
}

func (t *topupResponseMapper) mapResponseTopupMonthlyMethod(s *pb.TopupMonthMethodResponse) *model.TopupMonthMethodResponse {
	return &model.TopupMonthMethodResponse{
		Month:       s.Month,
		TopupMethod: s.TopupMethod,
		TotalTopups: int32(s.TotalTopups),
		TotalAmount: int32(s.TotalAmount),
	}
}

func (s *topupResponseMapper) mapResponsesTopupMonthlyMethod(topups []*pb.TopupMonthMethodResponse) []*model.TopupMonthMethodResponse {
	var responses []*model.TopupMonthMethodResponse

	for _, topup := range topups {
		responses = append(responses, s.mapResponseTopupMonthlyMethod(topup))
	}

	return responses
}

func (t *topupResponseMapper) mapResponseTopupYearlyMethod(s *pb.TopupYearlyMethodResponse) *model.TopupYearMethodResponse {
	return &model.TopupYearMethodResponse{
		Year:        s.Year,
		TopupMethod: s.TopupMethod,
		TotalTopups: int32(s.TotalTopups),
		TotalAmount: int32(s.TotalAmount),
	}
}

func (s *topupResponseMapper) mapResponsesTopupYearlyMethod(topups []*pb.TopupYearlyMethodResponse) []*model.TopupYearMethodResponse {
	var responses []*model.TopupYearMethodResponse

	for _, topup := range topups {
		responses = append(responses, s.mapResponseTopupYearlyMethod(topup))
	}

	return responses
}

func (t *topupResponseMapper) mapResponseTopupMonthlyAmount(s *pb.TopupMonthAmountResponse) *model.TopupMonthAmountResponse {
	return &model.TopupMonthAmountResponse{
		Month:       s.Month,
		TotalAmount: int32(s.TotalAmount),
	}
}

func (s *topupResponseMapper) mapResponsesTopupMonthlyAmount(topups []*pb.TopupMonthAmountResponse) []*model.TopupMonthAmountResponse {
	var responses []*model.TopupMonthAmountResponse

	for _, topup := range topups {
		responses = append(responses, s.mapResponseTopupMonthlyAmount(topup))
	}

	return responses
}

func (t *topupResponseMapper) mapResponseTopupYearlyAmount(s *pb.TopupYearlyAmountResponse) *model.TopupYearAmountResponse {
	return &model.TopupYearAmountResponse{
		Year:        s.Year,
		TotalAmount: int32(s.TotalAmount),
	}
}

func (s *topupResponseMapper) mapResponsesTopupYearlyAmount(topups []*pb.TopupYearlyAmountResponse) []*model.TopupYearAmountResponse {
	var responses []*model.TopupYearAmountResponse

	for _, topup := range topups {
		responses = append(responses, s.mapResponseTopupYearlyAmount(topup))
	}

	return responses
}
