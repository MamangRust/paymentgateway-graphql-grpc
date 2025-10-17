package graphql

import (
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/model"
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/pb"
)

type transactionResponseMapper struct {
}

func NewTransactionResponseMapper() *transactionResponseMapper {
	return &transactionResponseMapper{}
}

func (t *transactionResponseMapper) ToGraphqlResponseTransactionMonthStatusSuccess(res *pb.ApiResponseTransactionMonthStatusSuccess) *model.APIResponseTransactionMonthStatusSuccess {
	return &model.APIResponseTransactionMonthStatusSuccess{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTransactionMonthStatusSuccess(res.Data),
	}
}

func (t *transactionResponseMapper) ToGraphqlResponseTransactionYearStatusSuccess(res *pb.ApiResponseTransactionYearStatusSuccess) *model.APIResponseTransactionYearStatusSuccess {
	return &model.APIResponseTransactionYearStatusSuccess{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTransactionYearStatusSuccess(res.Data),
	}
}

func (t *transactionResponseMapper) ToGraphqlResponseTransactionMonthStatusFailed(res *pb.ApiResponseTransactionMonthStatusFailed) *model.APIResponseTransactionMonthStatusFailed {
	return &model.APIResponseTransactionMonthStatusFailed{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTransactionMonthStatusFailed(res.Data),
	}
}

func (t *transactionResponseMapper) ToGraphqlResponseTransactionYearStatusFailed(res *pb.ApiResponseTransactionYearStatusFailed) *model.APIResponseTransactionYearStatusFailed {
	return &model.APIResponseTransactionYearStatusFailed{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTransactionYearStatusFailed(res.Data),
	}
}

func (t *transactionResponseMapper) ToGraphqlResponseTransactionMonthMethod(res *pb.ApiResponseTransactionMonthMethod) *model.APIResponseTransactionMonthMethod {
	return &model.APIResponseTransactionMonthMethod{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTransactionMonthlyMethod(res.Data),
	}
}

func (t *transactionResponseMapper) ToGraphqlResponseTransactionYearMethod(res *pb.ApiResponseTransactionYearMethod) *model.APIResponseTransactionYearMethod {
	return &model.APIResponseTransactionYearMethod{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTransactionYearlyMethod(res.Data),
	}
}

func (t *transactionResponseMapper) ToGraphqlResponseTransactionMonthAmount(res *pb.ApiResponseTransactionMonthAmount) *model.APIResponseTransactionMonthAmount {
	return &model.APIResponseTransactionMonthAmount{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTransactionMonthlyAmount(res.Data),
	}
}

func (t *transactionResponseMapper) ToGraphqlResponseTransactionYearAmount(res *pb.ApiResponseTransactionYearAmount) *model.APIResponseTransactionYearAmount {
	return &model.APIResponseTransactionYearAmount{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTransactionYearlyAmount(res.Data),
	}
}

func (t *transactionResponseMapper) ToGraphqlTransactionAll(res *pb.ApiResponseTransactionAll) *model.APIResponseTransactionAll {
	return &model.APIResponseTransactionAll{
		Status:  res.Status,
		Message: res.Message,
	}
}

func (t *transactionResponseMapper) ToGraphqlTransactionDelete(res *pb.ApiResponseTransactionDelete) *model.APIResponseTransactionDelete {
	return &model.APIResponseTransactionDelete{
		Status:  res.Status,
		Message: res.Message,
	}
}

func (t *transactionResponseMapper) ToGraphqlResponseTransaction(res *pb.ApiResponseTransaction) *model.APIResponseTransaction {
	return &model.APIResponseTransaction{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponseTransaction(res.Data),
	}
}

func (t *transactionResponseMapper) ToGraphqlResponseTransactions(res *pb.ApiResponseTransactions) *model.APIResponseTransactions {
	return &model.APIResponseTransactions{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponsesTransaction(res.Data),
	}
}

func (t *transactionResponseMapper) ToGraphqlResponseTransactionDeleteAt(res *pb.ApiResponseTransactionDeleteAt) *model.APIResponseTransactionDeleteAt {
	return &model.APIResponseTransactionDeleteAt{
		Status:  res.Status,
		Message: res.Message,
		Data:    t.mapResponseTransactionDeleteAt(res.Data),
	}
}

func (t *transactionResponseMapper) ToGraphqlPaginationTransaction(res *pb.ApiResponsePaginationTransaction) *model.APIResponsePaginationTransaction {
	return &model.APIResponsePaginationTransaction{
		Status:     res.Status,
		Message:    res.Message,
		Data:       t.mapResponsesTransaction(res.Data),
		Pagination: mapPaginationMeta(res.Pagination),
	}
}

func (t *transactionResponseMapper) ToGraphqlPaginationTransactionDeleteAt(res *pb.ApiResponsePaginationTransactionDeleteAt) *model.APIResponsePaginationTransactionDeleteAt {
	return &model.APIResponsePaginationTransactionDeleteAt{
		Status:     res.Status,
		Message:    res.Message,
		Data:       t.mapResponsesTransactionDeleteAt(res.Data),
		Pagination: mapPaginationMeta(res.Pagination),
	}
}

func (t *transactionResponseMapper) mapResponseTransaction(transaction *pb.TransactionResponse) *model.TransactionResponse {
	return &model.TransactionResponse{
		ID:              int32(transaction.Id),
		TransactionNo:   transaction.TransactionNo,
		CardNumber:      transaction.CardNumber,
		Amount:          int32(transaction.Amount),
		PaymentMethod:   transaction.PaymentMethod,
		TransactionTime: transaction.TransactionTime,
		MerchantID:      int32(transaction.MerchantId),
		CreatedAt:       transaction.CreatedAt,
		UpdatedAt:       transaction.UpdatedAt,
	}
}

func (t *transactionResponseMapper) mapResponsesTransaction(transactions []*pb.TransactionResponse) []*model.TransactionResponse {
	var result []*model.TransactionResponse

	for _, transaction := range transactions {
		result = append(result, t.mapResponseTransaction(transaction))
	}

	return result
}

func (t *transactionResponseMapper) mapResponseTransactionDeleteAt(transaction *pb.TransactionResponseDeleteAt) *model.TransactionResponseDeleteAt {
	var deletedAt string

	if transaction.DeletedAt != nil {
		deletedAt = transaction.DeletedAt.Value
	}

	return &model.TransactionResponseDeleteAt{
		ID:              int32(transaction.Id),
		TransactionNo:   transaction.TransactionNo,
		CardNumber:      transaction.CardNumber,
		Amount:          int32(transaction.Amount),
		PaymentMethod:   transaction.PaymentMethod,
		TransactionTime: transaction.TransactionTime,
		MerchantID:      int32(transaction.MerchantId),
		CreatedAt:       transaction.CreatedAt,
		UpdatedAt:       transaction.UpdatedAt,
		DeletedAt:       &deletedAt,
	}
}

func (t *transactionResponseMapper) mapResponsesTransactionDeleteAt(transactions []*pb.TransactionResponseDeleteAt) []*model.TransactionResponseDeleteAt {
	var result []*model.TransactionResponseDeleteAt

	for _, transaction := range transactions {
		result = append(result, t.mapResponseTransactionDeleteAt(transaction))
	}

	return result
}

func (t *transactionResponseMapper) mapResponseTransactionMonthStatusSuccess(s *pb.TransactionMonthStatusSuccessResponse) *model.TransactionMonthStatusSuccessResponse {
	return &model.TransactionMonthStatusSuccessResponse{
		Year:         s.Year,
		Month:        s.Month,
		TotalSuccess: int32(s.TotalSuccess),
		TotalAmount:  int32(s.TotalAmount),
	}
}

func (t *transactionResponseMapper) mapResponsesTransactionMonthStatusSuccess(Transactions []*pb.TransactionMonthStatusSuccessResponse) []*model.TransactionMonthStatusSuccessResponse {
	var responses []*model.TransactionMonthStatusSuccessResponse

	for _, Transaction := range Transactions {
		responses = append(responses, t.mapResponseTransactionMonthStatusSuccess(Transaction))
	}

	return responses
}

func (t *transactionResponseMapper) mapResponseTransactionMonthStatusFailed(s *pb.TransactionMonthStatusFailedResponse) *model.TransactionMonthStatusFailedResponse {
	return &model.TransactionMonthStatusFailedResponse{
		Year:        s.Year,
		Month:       s.Month,
		TotalFailed: int32(s.TotalFailed),
		TotalAmount: int32(s.TotalAmount),
	}
}

func (t *transactionResponseMapper) mapResponsesTransactionMonthStatusFailed(Transactions []*pb.TransactionMonthStatusFailedResponse) []*model.TransactionMonthStatusFailedResponse {
	var responses []*model.TransactionMonthStatusFailedResponse

	for _, Transaction := range Transactions {
		responses = append(responses, t.mapResponseTransactionMonthStatusFailed(Transaction))
	}

	return responses
}

func (t *transactionResponseMapper) mapResponseTransactionYearStatusSuccess(s *pb.TransactionYearStatusSuccessResponse) *model.TransactionYearStatusSuccessResponse {
	return &model.TransactionYearStatusSuccessResponse{
		Year:         s.Year,
		TotalSuccess: int32(s.TotalSuccess),
		TotalAmount:  int32(s.TotalAmount),
	}
}

func (t *transactionResponseMapper) mapResponsesTransactionYearStatusSuccess(Transactions []*pb.TransactionYearStatusSuccessResponse) []*model.TransactionYearStatusSuccessResponse {
	var responses []*model.TransactionYearStatusSuccessResponse

	for _, Transaction := range Transactions {
		responses = append(responses, t.mapResponseTransactionYearStatusSuccess(Transaction))
	}

	return responses
}

func (t *transactionResponseMapper) mapResponseTransactionYearStatusFailed(s *pb.TransactionYearStatusFailedResponse) *model.TransactionYearStatusFailedResponse {
	return &model.TransactionYearStatusFailedResponse{
		Year:        s.Year,
		TotalFailed: int32(s.TotalFailed),
		TotalAmount: int32(s.TotalAmount),
	}
}

func (t *transactionResponseMapper) mapResponsesTransactionYearStatusFailed(Transactions []*pb.TransactionYearStatusFailedResponse) []*model.TransactionYearStatusFailedResponse {
	var responses []*model.TransactionYearStatusFailedResponse

	for _, Transaction := range Transactions {
		responses = append(responses, t.mapResponseTransactionYearStatusFailed(Transaction))
	}

	return responses
}

func (t *transactionResponseMapper) mapResponseTransactionMonthlyMethod(s *pb.TransactionMonthMethodResponse) *model.TransactionMonthMethodResponse {
	return &model.TransactionMonthMethodResponse{
		Month:             s.Month,
		PaymentMethod:     s.PaymentMethod,
		TotalTransactions: int32(s.TotalTransactions),
		TotalAmount:       int32(s.TotalAmount),
	}
}

func (s *transactionResponseMapper) mapResponsesTransactionMonthlyMethod(Transactions []*pb.TransactionMonthMethodResponse) []*model.TransactionMonthMethodResponse {
	var responses []*model.TransactionMonthMethodResponse

	for _, Transaction := range Transactions {
		responses = append(responses, s.mapResponseTransactionMonthlyMethod(Transaction))
	}

	return responses
}

func (t *transactionResponseMapper) mapResponseTransactionYearlyMethod(s *pb.TransactionYearMethodResponse) *model.TransactionYearMethodResponse {
	return &model.TransactionYearMethodResponse{
		Year:              s.Year,
		PaymentMethod:     s.PaymentMethod,
		TotalTransactions: int32(s.TotalTransactions),
		TotalAmount:       int32(s.TotalAmount),
	}
}

func (s *transactionResponseMapper) mapResponsesTransactionYearlyMethod(Transactions []*pb.TransactionYearMethodResponse) []*model.TransactionYearMethodResponse {
	var responses []*model.TransactionYearMethodResponse

	for _, Transaction := range Transactions {
		responses = append(responses, s.mapResponseTransactionYearlyMethod(Transaction))
	}

	return responses
}

func (t *transactionResponseMapper) mapResponseTransactionMonthlyAmount(s *pb.TransactionMonthAmountResponse) *model.TransactionMonthAmountResponse {
	return &model.TransactionMonthAmountResponse{
		Month:       s.Month,
		TotalAmount: int32(s.TotalAmount),
	}
}

func (s *transactionResponseMapper) mapResponsesTransactionMonthlyAmount(Transactions []*pb.TransactionMonthAmountResponse) []*model.TransactionMonthAmountResponse {
	var responses []*model.TransactionMonthAmountResponse

	for _, Transaction := range Transactions {
		responses = append(responses, s.mapResponseTransactionMonthlyAmount(Transaction))
	}

	return responses
}

func (t *transactionResponseMapper) mapResponseTransactionYearlyAmount(s *pb.TransactionYearlyAmountResponse) *model.TransactionYearlyAmountResponse {
	return &model.TransactionYearlyAmountResponse{
		Year:        s.Year,
		TotalAmount: int32(s.TotalAmount),
	}
}

func (s *transactionResponseMapper) mapResponsesTransactionYearlyAmount(Transactions []*pb.TransactionYearlyAmountResponse) []*model.TransactionYearlyAmountResponse {
	var responses []*model.TransactionYearlyAmountResponse

	for _, Transaction := range Transactions {
		responses = append(responses, s.mapResponseTransactionYearlyAmount(Transaction))
	}

	return responses
}
