package graph

import (
	"fmt"

	errorstd "errors"

	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/cache"
	auth_cache "github.com/MamangRust/paymentgateway-graphql-grpc/internal/cache/api/auth"
	card_cache "github.com/MamangRust/paymentgateway-graphql-grpc/internal/cache/api/card"
	merchant_cache "github.com/MamangRust/paymentgateway-graphql-grpc/internal/cache/api/merchant"
	role_cache "github.com/MamangRust/paymentgateway-graphql-grpc/internal/cache/api/role"
	saldo_cache "github.com/MamangRust/paymentgateway-graphql-grpc/internal/cache/api/saldo"
	topup_cache "github.com/MamangRust/paymentgateway-graphql-grpc/internal/cache/api/topup"
	transaction_cache "github.com/MamangRust/paymentgateway-graphql-grpc/internal/cache/api/transaction"
	transfer_cache "github.com/MamangRust/paymentgateway-graphql-grpc/internal/cache/api/transfer"
	user_cache "github.com/MamangRust/paymentgateway-graphql-grpc/internal/cache/api/user"
	withdraw_cache "github.com/MamangRust/paymentgateway-graphql-grpc/internal/cache/api/withdraw"
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/mapper/graphql"
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/pb"
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/permission"
	"github.com/MamangRust/paymentgateway-graphql-grpc/pkg/errors"
	"github.com/MamangRust/paymentgateway-graphql-grpc/pkg/logger"
	"github.com/MamangRust/paymentgateway-graphql-grpc/pkg/observability"
	"github.com/go-playground/validator/v10"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	AuthGraphql        AuthHandleGraphql
	RoleGraphql        RoleHandleGraphql
	UserGraphql        UserHandleGraphql
	CardGraphql        CardHandleGraphql
	MerchantGraphql    MerchantHandleGraphql
	SaldoGraphql       SaldoHandleGraphql
	TopupGraphql       TopupHandleGraphql
	TransactionGraphql TransactionHandleGraphql
	TransferGraphql    TransferHandleGraphql
	WithdrawGraphql    WithdrawHandleGraphql
	ResolverHandle     *resolverHandler
}

type AuthHandleGraphql struct {
	AuthClient pb.AuthServiceClient
	Logger     logger.LoggerInterface
	Mapping    graphql.AuthGraphqlMapper
	Cache      auth_cache.AuthMencache
}

type RoleHandleGraphql struct {
	RoleClient pb.RoleServiceClient
	Logger     logger.LoggerInterface
	Mapping    graphql.RoleGraphqlMapper
	Cache      role_cache.RoleMencache
}

type UserHandleGraphql struct {
	UserClient pb.UserServiceClient
	Logger     logger.LoggerInterface
	Mapping    graphql.UserGraphqlMapper
	Cache      user_cache.UserMencache
}

type CardHandleGraphql struct {
	CardClient pb.CardServiceClient
	Logger     logger.LoggerInterface
	Mapping    graphql.CardGraphqlMapper
	Cache      card_cache.CardMencache
}

type MerchantHandleGraphql struct {
	MerchantClient pb.MerchantServiceClient
	Logger         logger.LoggerInterface
	Mapping        graphql.MerchantGraphqlMapper
	Cache          merchant_cache.MerchantMencache
}

type SaldoHandleGraphql struct {
	SaldoClient pb.SaldoServiceClient
	Logger      logger.LoggerInterface
	Mapping     graphql.SaldoGraphqMapper
	Cache       saldo_cache.SaldoMencache
}

type TopupHandleGraphql struct {
	TopupClient pb.TopupServiceClient
	Logger      logger.LoggerInterface
	Mapping     graphql.TopupGraphqlMapper
	Cache       topup_cache.TopupMencach
}

type TransactionHandleGraphql struct {
	TransactionClient pb.TransactionServiceClient
	Logger            logger.LoggerInterface
	Mapping           graphql.TransactionGraphqlMapper
	Permission        permission.Permission
	Cache             transaction_cache.TransactionMencache
}

type TransferHandleGraphql struct {
	TransferClient pb.TransferServiceClient
	Logger         logger.LoggerInterface
	Mapping        graphql.TransferGraphqlMapper
	Cache          transfer_cache.TransferMencache
}

type WithdrawHandleGraphql struct {
	WithdrawClient pb.WithdrawServiceClient
	Logger         logger.LoggerInterface
	Mapping        graphql.WithdrawGraphqlMapper
	Cache          withdraw_cache.WithdrawMencache
}

type GRPCClients struct {
	AuthClient        pb.AuthServiceClient
	RoleClient        pb.RoleServiceClient
	UserClient        pb.UserServiceClient
	CardClient        pb.CardServiceClient
	MerchantClient    pb.MerchantServiceClient
	SaldoClient       pb.SaldoServiceClient
	TopupClient       pb.TopupServiceClient
	TransactionClient pb.TransactionServiceClient
	TransferClient    pb.TransferServiceClient
	WithdrawClient    pb.WithdrawServiceClient
}

type Deps struct {
	Clients    *GRPCClients
	Mapper     *graphql.GraphqlMapper
	Logger     logger.LoggerInterface
	Permission permission.Permission
	Cache      *cache.CacheStore
}

func NewResolver(deps Deps) *Resolver {
	observability, _ := observability.NewObservability(
		"graphql-client",
		deps.Logger,
	)

	resolverHandle := NewResolverHandler(observability, deps.Logger)

	cacheAuth := auth_cache.NewMencache(deps.Cache)
	cacheUser := user_cache.NewUserMencache(deps.Cache)
	cacheRole := role_cache.NewRoleMencache(deps.Cache)
	cacheSaldo := saldo_cache.NewSaldoMencache(deps.Cache)
	cacheTopup := topup_cache.NewTopupMencache(deps.Cache)
	cacheTransaction := transaction_cache.NewTransactionMencache(deps.Cache)
	cacheTransfer := transfer_cache.NewTransferMencache(deps.Cache)
	cacheWithdraw := withdraw_cache.NewWithdrawMencache(deps.Cache)
	cacheMerchant := merchant_cache.NewMerchantMencache(deps.Cache)
	cacheCard := card_cache.NewCardMencache(deps.Cache)

	return &Resolver{
		ResolverHandle: resolverHandle,

		AuthGraphql: AuthHandleGraphql{
			AuthClient: deps.Clients.AuthClient,
			Logger:     deps.Logger,
			Mapping:    deps.Mapper.AuthGraphqlMapper,
			Cache:      cacheAuth,
		},

		RoleGraphql: RoleHandleGraphql{
			RoleClient: deps.Clients.RoleClient,
			Logger:     deps.Logger,
			Mapping:    deps.Mapper.RoleGraphqlMapper,
			Cache:      cacheRole,
		},

		UserGraphql: UserHandleGraphql{
			UserClient: deps.Clients.UserClient,
			Logger:     deps.Logger,
			Mapping:    deps.Mapper.UserGraphqlMapper,
			Cache:      cacheUser,
		},

		CardGraphql: CardHandleGraphql{
			CardClient: deps.Clients.CardClient,
			Logger:     deps.Logger,
			Mapping:    deps.Mapper.CardGraphqlMapper,
			Cache:      cacheCard,
		},

		MerchantGraphql: MerchantHandleGraphql{
			MerchantClient: deps.Clients.MerchantClient,
			Logger:         deps.Logger,
			Mapping:        deps.Mapper.MerchantGraphqlMapper,
			Cache:          cacheMerchant,
		},

		SaldoGraphql: SaldoHandleGraphql{
			SaldoClient: deps.Clients.SaldoClient,
			Logger:      deps.Logger,
			Mapping:     deps.Mapper.SaldoGraphqMapper,
			Cache:       cacheSaldo,
		},

		TopupGraphql: TopupHandleGraphql{
			TopupClient: deps.Clients.TopupClient,
			Logger:      deps.Logger,
			Mapping:     deps.Mapper.TopupGraphqlMapper,
			Cache:       cacheTopup,
		},

		TransactionGraphql: TransactionHandleGraphql{
			TransactionClient: deps.Clients.TransactionClient,
			Logger:            deps.Logger,
			Mapping:           deps.Mapper.TransactionGraphqlMapper,
			Permission:        deps.Permission,
			Cache:             cacheTransaction,
		},

		TransferGraphql: TransferHandleGraphql{
			TransferClient: deps.Clients.TransferClient,
			Logger:         deps.Logger,
			Mapping:        deps.Mapper.TransferGraphqlMapper,
			Cache:          cacheTransfer,
		},

		WithdrawGraphql: WithdrawHandleGraphql{
			WithdrawClient: deps.Clients.WithdrawClient,
			Logger:         deps.Logger,
			Mapping:        deps.Mapper.WithdrawGraphqlMapper,
			Cache:          cacheWithdraw,
		},
	}
}

func (h *Resolver) handleGraphQLError(err error, operation string) *errors.AppError {
	if err == nil {
		return nil
	}

	var appErr *errors.AppError
	if errorstd.As(err, &appErr) {
		return appErr
	}

	return errors.NewInternalError(err).WithMessage("Failed to " + operation)
}

func (h *Resolver) parseValidationErrors(err error) []errors.ValidationError {
	var validationErrs []errors.ValidationError

	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range ve {
			validationErrs = append(validationErrs, errors.ValidationError{
				Field:   fe.Field(),
				Message: h.getValidationMessage(fe),
			})
		}
		return validationErrs
	}

	return []errors.ValidationError{
		{
			Field:   "general",
			Message: err.Error(),
		},
	}
}

func (h *Resolver) getValidationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email format"
	case "min":
		return fmt.Sprintf("Must be at least %s", fe.Param())
	case "max":
		return fmt.Sprintf("Must be at most %s", fe.Param())
	case "gte":
		return fmt.Sprintf("Must be greater than or equal to %s", fe.Param())
	case "lte":
		return fmt.Sprintf("Must be less than or equal to %s", fe.Param())
	case "oneof":
		return fmt.Sprintf("Must be one of: %s", fe.Param())
	default:
		return fmt.Sprintf("Validation failed on '%s' tag", fe.Tag())
	}
}
