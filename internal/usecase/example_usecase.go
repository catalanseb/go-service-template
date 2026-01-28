package usecase

import (
	"context"
	"time"
)

type ExampleUseCase struct {
	contextTimeout time.Duration
}

func NewExampleUseCase(timeout time.Duration) *ExampleUseCase {
	return &ExampleUseCase{contextTimeout: timeout}
}

type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

func (uc *ExampleUseCase) Health(ctx context.Context) (*HealthResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, uc.contextTimeout)
	defer cancel()

	_ = ctx
	return &HealthResponse{Status: "ok", Service: "{{SERVICE_NAME}}"}, nil
}
