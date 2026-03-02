package saldo_stats_cache

import (
	"context"

	"github.com/MamangRust/paymentgateway-graphql-grpc/internal/domain/requests"
	db "github.com/MamangRust/paymentgateway-graphql-grpc/pkg/database/schema"
)

type SaldoStatsTotalCache interface {
	GetMonthlyTotalSaldoBalanceCache(ctx context.Context, req *requests.MonthTotalSaldoBalance) ([]*db.GetMonthlyTotalSaldoBalanceRow, bool)
	SetMonthlyTotalSaldoCache(ctx context.Context, req *requests.MonthTotalSaldoBalance, data []*db.GetMonthlyTotalSaldoBalanceRow)

	GetYearTotalSaldoBalanceCache(ctx context.Context, year int) ([]*db.GetYearlyTotalSaldoBalancesRow, bool)
	SetYearTotalSaldoBalanceCache(ctx context.Context, year int, data []*db.GetYearlyTotalSaldoBalancesRow)
}

type SaldoStatsBalanceCache interface {
	GetMonthlySaldoBalanceCache(ctx context.Context, year int) ([]*db.GetMonthlySaldoBalancesRow, bool)
	SetMonthlySaldoBalanceCache(ctx context.Context, year int, data []*db.GetMonthlySaldoBalancesRow)

	GetYearlySaldoBalanceCache(ctx context.Context, year int) ([]*db.GetYearlySaldoBalancesRow, bool)
	SetYearlySaldoBalanceCache(ctx context.Context, year int, data []*db.GetYearlySaldoBalancesRow)
}
