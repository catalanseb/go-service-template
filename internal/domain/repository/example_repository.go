package repository

import "context"

type ExampleRepository interface {
	Ping(ctx context.Context) error
}
