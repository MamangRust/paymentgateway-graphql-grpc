package withdraw_stats_bycard_cache

import "github.com/MamangRust/paymentgateway-graphql-grpc/internal/cache"

type WithdrawStatsByCardCache interface {
	WithdrawStatsByCardAmountCache
	WithdrawStatsByCardStatusCache
}

type withdrawStatsByCardCache struct {
	WithdrawStatsByCardAmountCache
	WithdrawStatsByCardStatusCache
}

func NewWithdrawStatsByCardCache(store *cache.CacheStore) WithdrawStatsByCardCache {
	return &withdrawStatsByCardCache{
		WithdrawStatsByCardAmountCache: NewWithdrawStatsByCardAmountCache(store),
		WithdrawStatsByCardStatusCache: NewWithdrawStatsByCardStatusCache(store),
	}
}
