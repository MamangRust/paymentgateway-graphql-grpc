package graph

import (
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/mapper/response/graphql"
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/pb"
	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/permission"
	"github.com/MamangRust/paymentgateway-graphql-grpc/pkg/logger"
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
}

type AuthHandleGraphql struct {
	AuthClient pb.AuthServiceClient
	Logger     logger.LoggerInterface
	Mapping    graphql.AuthGraphqlMapper
}

type RoleHandleGraphql struct {
	RoleClient pb.RoleServiceClient
	Logger     logger.LoggerInterface
	Mapping    graphql.RoleGraphqlMapper
}

type UserHandleGraphql struct {
	UserClient pb.UserServiceClient
	Logger     logger.LoggerInterface
	Mapping    graphql.UserGraphqlMapper
}

type CardHandleGraphql struct {
	CardClient pb.CardServiceClient
	Logger     logger.LoggerInterface
	Mapping    graphql.CardGraphqlMapper
}

type MerchantHandleGraphql struct {
	MerchantClient pb.MerchantServiceClient
	Logger         logger.LoggerInterface
	Mapping        graphql.MerchantGraphqlMapper
}

type SaldoHandleGraphql struct {
	SaldoClient pb.SaldoServiceClient
	Logger      logger.LoggerInterface
	Mapping     graphql.SaldoGraphqMapper
}

type TopupHandleGraphql struct {
	TopupClient pb.TopupServiceClient
	Logger      logger.LoggerInterface
	Mapping     graphql.TopupGraphqlMapper
}

type TransactionHandleGraphql struct {
	TransactionClient pb.TransactionServiceClient
	Logger            logger.LoggerInterface
	Mapping           graphql.TransactionGraphqlMapper
	Permission        permission.Permission
}

type TransferHandleGraphql struct {
	TransferClient pb.TransferServiceClient
	Logger         logger.LoggerInterface
	Mapping        graphql.TransferGraphqlMapper
}

type WithdrawHandleGraphql struct {
	WithdrawClient pb.WithdrawServiceClient
	Logger         logger.LoggerInterface
	Mapping        graphql.WithdrawGraphqlMapper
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

func NewResolver(
	clients *GRPCClients,
	mapper *graphql.GraphqlMapper,
	logger logger.LoggerInterface,
	permission permission.Permission,
) *Resolver {
	return &Resolver{
		AuthGraphql: AuthHandleGraphql{
			AuthClient: clients.AuthClient,
			Logger:     logger,
			Mapping:    mapper.AuthGraphqlMapper,
		},
		RoleGraphql: RoleHandleGraphql{
			RoleClient: clients.RoleClient,
			Logger:     logger,
			Mapping:    mapper.RoleGraphqlMapper,
		},
		UserGraphql: UserHandleGraphql{
			UserClient: clients.UserClient,
			Logger:     logger,
			Mapping:    mapper.UserGraphqlMapper,
		},
		CardGraphql: CardHandleGraphql{
			CardClient: clients.CardClient,
			Logger:     logger,
			Mapping:    mapper.CardGraphqlMapper,
		},
		MerchantGraphql: MerchantHandleGraphql{
			MerchantClient: clients.MerchantClient,
			Logger:         logger,
			Mapping:        mapper.MerchantGraphqlMapper,
		},
		SaldoGraphql: SaldoHandleGraphql{
			SaldoClient: clients.SaldoClient,
			Logger:      logger,
			Mapping:     mapper.SaldoGraphqMapper,
		},
		TopupGraphql: TopupHandleGraphql{
			TopupClient: clients.TopupClient,
			Logger:      logger,
			Mapping:     mapper.TopupGraphqlMapper,
		},
		TransactionGraphql: TransactionHandleGraphql{
			TransactionClient: clients.TransactionClient,
			Logger:            logger,
			Mapping:           mapper.TransactionGraphqlMapper,
			Permission:        permission,
		},
		TransferGraphql: TransferHandleGraphql{
			TransferClient: clients.TransferClient,
			Logger:         logger,
			Mapping:        mapper.TransferGraphqlMapper,
		},
		WithdrawGraphql: WithdrawHandleGraphql{
			WithdrawClient: clients.WithdrawClient,
			Logger:         logger,
			Mapping:        mapper.WithdrawGraphqlMapper,
		},
	}
}
