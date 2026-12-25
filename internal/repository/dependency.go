package repository

import "context"

//go:generate go tool mockgen -source=dependency.go -destination=dependency/mock_dependency.go -package=dependency -mock_names=Dependency=MockDependency

type Dependency interface {
	Reach(ctx context.Context) error
}
