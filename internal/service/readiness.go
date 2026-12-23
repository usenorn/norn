package service

import "context"

//go:generate go tool mockgen -source=readiness.go -destination=readiness/mock_readiness.go -package=readiness -mock_names=Readiness=MockReadiness

type Readiness interface {
	Check(ctx context.Context) error
}
