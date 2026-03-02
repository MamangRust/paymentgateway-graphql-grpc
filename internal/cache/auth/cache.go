package auth_cache

import "github.com/MamangRust/paymentgateway-graphql-grpc/internal/cache"

type AuthMencache struct {
	IdentityCache IdentityCache
	LoginCache    LoginCache
}

func NewMencache(cacheStore *cache.CacheStore) *AuthMencache {
	return &AuthMencache{
		IdentityCache: NewidentityCache(cacheStore),
		LoginCache:    NewLoginCache(cacheStore),
	}
}
