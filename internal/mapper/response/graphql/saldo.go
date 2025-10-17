package graphql

import (
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/model"
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/pb"
)

type saldoResponse struct {
}

func NewSaldoResponseMapper() *saldoResponse {
	return &saldoResponse{}
}

func (s *saldoResponse) ToGraphqlResponseSaldo(res *pb.ApiResponseSaldo) *model.APIResponseSaldoResponse {
	return &model.APIResponseSaldoResponse{
		Status:  res.Status,
		Message: res.Message,
		Data:    s.mapResponseSaldo(res.Data),
	}
}

func (s *saldoResponse) ToGraphqlResponsesSaldo(res *pb.ApiResponsesSaldo) *model.APIResponsesSaldo {
	return &model.APIResponsesSaldo{
		Status:  res.Status,
		Message: res.Message,
		Data:    s.mapResponsesSaldo(res.Data),
	}
}

func (s *saldoResponse) ToGraphqlResponseSaldoDeleteAt(res *pb.ApiResponseSaldoDeleteAt) *model.APIResponseSaldoResponseDeleteAt {
	return &model.APIResponseSaldoResponseDeleteAt{
		Status:  res.Status,
		Message: res.Message,
		Data:    s.mapResponseSaldoDeleteAt(res.Data),
	}
}

func (s *saldoResponse) ToGraphqlResponsePaginationSaldo(res *pb.ApiResponsePaginationSaldo) *model.APIResponsePaginationSaldo {
	return &model.APIResponsePaginationSaldo{
		Status:     res.Status,
		Message:    res.Message,
		Data:       s.mapResponsesSaldo(res.Data),
		Pagination: mapPaginationMeta(res.Pagination),
	}
}

func (s *saldoResponse) ToGraphqlResponsePaginationSaldoDeleteAt(res *pb.ApiResponsePaginationSaldoDeleteAt) *model.APIResponsePaginationSaldoDeleteAt {
	return &model.APIResponsePaginationSaldoDeleteAt{
		Status:     res.Status,
		Message:    res.Message,
		Data:       s.mapResponsesSaldoDeleteAt(res.Data),
		Pagination: mapPaginationMeta(res.Pagination),
	}
}

func (s *saldoResponse) ToGraphqlResponseDelete(res *pb.ApiResponseSaldoDelete) *model.APIResponseSaldoDelete {
	return &model.APIResponseSaldoDelete{
		Status:  res.Status,
		Message: res.Message,
	}
}
func (s *saldoResponse) ToGraphqlResponseAll(res *pb.ApiResponseSaldoAll) *model.APIResponseSaldoAll {
	return &model.APIResponseSaldoAll{
		Status:  res.Status,
		Message: res.Message,
	}
}

func (s *saldoResponse) ToGraphqlResponseMonthTotalSaldo(res *pb.ApiResponseMonthTotalSaldo) *model.APIResponseMonthTotalSaldo {
	return &model.APIResponseMonthTotalSaldo{
		Status:  res.Status,
		Message: res.Message,
		Data:    s.mapSaldoMonthTotalBalanceResponses(res.Data),
	}
}

func (s *saldoResponse) ToGraphqlResponseYearTotalSaldo(res *pb.ApiResponseYearTotalSaldo) *model.APIResponseYearTotalSaldo {
	return &model.APIResponseYearTotalSaldo{
		Status:  res.Status,
		Message: res.Message,
		Data:    s.mapSaldoYearTotalBalanceResponses(res.Data),
	}
}

func (s *saldoResponse) ToGraphqlResponseMonthSaldoBalances(res *pb.ApiResponseMonthSaldoBalances) *model.APIResponseMonthSaldoBalances {
	return &model.APIResponseMonthSaldoBalances{
		Status:  res.Status,
		Message: res.Message,
		Data:    s.mapSaldoMonthBalanceResponses(res.Data),
	}
}

func (s *saldoResponse) ToGraphqlResponseYearBalance(res *pb.ApiResponseYearSaldoBalances) *model.APIResponseYearSaldoBalances {
	return &model.APIResponseYearSaldoBalances{
		Status:  res.Status,
		Message: res.Message,
		Data:    s.mapSaldoYearBalanceResponses(res.Data),
	}
}

func (s *saldoResponse) mapResponseSaldo(saldo *pb.SaldoResponse) *model.SaldoResponse {
	withdrawAmount := int32(saldo.WithdrawAmount)

	return &model.SaldoResponse{
		ID:             int32(saldo.SaldoId),
		CardNumber:     saldo.CardNumber,
		TotalBalance:   int32(saldo.TotalBalance),
		WithdrawTime:   &saldo.WithdrawTime,
		WithdrawAmount: &withdrawAmount,
		CreatedAt:      saldo.CreatedAt,
		UpdatedAt:      saldo.UpdatedAt,
	}
}

func (s *saldoResponse) mapResponsesSaldo(saldos []*pb.SaldoResponse) []*model.SaldoResponse {
	var responseSaldos []*model.SaldoResponse

	for _, saldo := range saldos {
		responseSaldos = append(responseSaldos, s.mapResponseSaldo(saldo))
	}

	return responseSaldos
}

func (s *saldoResponse) mapResponseSaldoDeleteAt(saldo *pb.SaldoResponseDeleteAt) *model.SaldoResponseDeleteAt {
	withdrawAmount := int32(saldo.WithdrawAmount)

	return &model.SaldoResponseDeleteAt{
		ID:             int32(saldo.SaldoId),
		CardNumber:     saldo.CardNumber,
		TotalBalance:   int32(saldo.TotalBalance),
		WithdrawTime:   &saldo.WithdrawTime,
		WithdrawAmount: &withdrawAmount,
		CreatedAt:      saldo.CreatedAt,
		UpdatedAt:      saldo.UpdatedAt,
	}
}

func (s *saldoResponse) mapResponsesSaldoDeleteAt(saldos []*pb.SaldoResponseDeleteAt) []*model.SaldoResponseDeleteAt {
	var responseSaldos []*model.SaldoResponseDeleteAt

	for _, saldo := range saldos {
		responseSaldos = append(responseSaldos, s.mapResponseSaldoDeleteAt(saldo))
	}

	return responseSaldos
}

func (s *saldoResponse) mapSaldoMonthTotalBalanceResponse(saldo *pb.SaldoMonthTotalBalanceResponse) *model.SaldoMonthTotalBalanceResponse {
	totalBalance := 0

	if saldo.TotalBalance != 0 {
		totalBalance = int(saldo.TotalBalance)
	}

	return &model.SaldoMonthTotalBalanceResponse{
		Month:        saldo.Month,
		Year:         saldo.Year,
		TotalBalance: int32(totalBalance),
	}
}

func (s *saldoResponse) mapSaldoMonthTotalBalanceResponses(saldos []*pb.SaldoMonthTotalBalanceResponse) []*model.SaldoMonthTotalBalanceResponse {
	var responsesSaldo []*model.SaldoMonthTotalBalanceResponse

	for _, saldo := range saldos {
		responsesSaldo = append(responsesSaldo, s.mapSaldoMonthTotalBalanceResponse(saldo))
	}

	return responsesSaldo
}

func (s *saldoResponse) mapSaldoYearTotalBalanceResponse(saldo *pb.SaldoYearTotalBalanceResponse) *model.SaldoYearTotalBalanceResponse {
	totalBalance := 0

	if saldo.TotalBalance != 0 {
		totalBalance = int(saldo.TotalBalance)
	}

	return &model.SaldoYearTotalBalanceResponse{
		Year:         saldo.Year,
		TotalBalance: int32(totalBalance),
	}
}

func (s *saldoResponse) mapSaldoYearTotalBalanceResponses(saldos []*pb.SaldoYearTotalBalanceResponse) []*model.SaldoYearTotalBalanceResponse {
	var responsesSaldo []*model.SaldoYearTotalBalanceResponse

	for _, saldo := range saldos {
		responsesSaldo = append(responsesSaldo, s.mapSaldoYearTotalBalanceResponse(saldo))
	}

	return responsesSaldo
}

func (s *saldoResponse) mapSaldoMonthBalanceResponse(saldo *pb.SaldoMonthBalanceResponse) *model.SaldoMonthBalanceResponse {
	totalBalance := 0

	if saldo.TotalBalance != 0 {
		totalBalance = int(saldo.TotalBalance)
	}

	return &model.SaldoMonthBalanceResponse{
		Month:        saldo.Month,
		TotalBalance: int32(totalBalance),
	}
}

func (s *saldoResponse) mapSaldoMonthBalanceResponses(saldos []*pb.SaldoMonthBalanceResponse) []*model.SaldoMonthBalanceResponse {
	var responsesSaldo []*model.SaldoMonthBalanceResponse

	for _, saldo := range saldos {
		responsesSaldo = append(responsesSaldo, s.mapSaldoMonthBalanceResponse(saldo))
	}

	return responsesSaldo
}

func (s *saldoResponse) mapSaldoYearBalanceResponse(saldo *pb.SaldoYearBalanceResponse) *model.SaldoYearBalanceResponse {
	totalBalance := 0

	if saldo.TotalBalance != 0 {
		totalBalance = int(saldo.TotalBalance)
	}

	return &model.SaldoYearBalanceResponse{
		Year:         saldo.Year,
		TotalBalance: int32(totalBalance),
	}
}

func (s *saldoResponse) mapSaldoYearBalanceResponses(saldos []*pb.SaldoYearBalanceResponse) []*model.SaldoYearBalanceResponse {
	var responsesSaldo []*model.SaldoYearBalanceResponse

	for _, saldo := range saldos {
		responsesSaldo = append(responsesSaldo, s.mapSaldoYearBalanceResponse(saldo))
	}

	return responsesSaldo
}
