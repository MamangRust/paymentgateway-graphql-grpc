package refreshtoken_errors

import (
	"github.com/MamangRust/paymentgateway-graphql-grpc/pkg/errors"
	"google.golang.org/grpc/codes"
)

var ErrGrpcRefreshToken = errors.NewGrpcError("refresh token failed", int(codes.Unauthenticated))
