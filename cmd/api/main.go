package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"{{MODULE_PATH}}/internal/config"
	"{{MODULE_PATH}}/internal/delivery/http/handler"
	"{{MODULE_PATH}}/internal/delivery/http/router"
	"{{MODULE_PATH}}/internal/usecase"
)

func main() {
	cfg := config.LoadConfig()

	exampleUC := usecase.NewExampleUseCase(cfg.Server.RequestTimeout)
	exampleHandler := handler.NewExampleHandler(exampleUC)

	r := router.SetupRouter(exampleHandler)

	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	slog.Info("Starting server", "service", "{{SERVICE_NAME}}", "address", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}
