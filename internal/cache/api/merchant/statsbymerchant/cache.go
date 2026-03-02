package merchant_stats_bymerchant_cache

import "github.com/MamangRust/paymentgateway-graphql-grpc/internal/cache"

type MerchantStatsByMerchantCache interface {
	MerchantStatsAmountByMerchantCache
	MerchantStatsMethodByMerchantCache
	MerchantStatsTotalAmountByMerchantCache
}

type merchantStatsByMerchantCache struct {
	MerchantStatsAmountByMerchantCache
	MerchantStatsMethodByMerchantCache
	MerchantStatsTotalAmountByMerchantCache
}

func NewMerchantStatsByMerchantCache(store *cache.CacheStore) MerchantStatsByMerchantCache {
	return &merchantStatsByMerchantCache{
		MerchantStatsAmountByMerchantCache:      NewMerchantStatsAmountByMerchantCache(store),
		MerchantStatsMethodByMerchantCache:      NewMerchantStatsMethodByMerchantCache(store),
		MerchantStatsTotalAmountByMerchantCache: NewMerchantStatsTotalAmountByMerchantCache(store),
	}
}
