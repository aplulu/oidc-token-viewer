package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"github.com/aplulu/oidc-token-viewer/internal/config"
	"github.com/aplulu/oidc-token-viewer/internal/infrastructure"
	ihttp "github.com/aplulu/oidc-token-viewer/internal/interface/http"
	"github.com/aplulu/oidc-token-viewer/internal/usecase"
)

var server *http.Server

func StartServer(log *slog.Logger) error {
	ctx := context.Background()
	oidcClient, err := infrastructure.NewOIDCClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to initialize OIDC client: %w", err)
	}

	authUsecase := usecase.NewAuthUsecase(oidcClient)
	handler := ihttp.NewHandler(authUsecase, log)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	handler.RegisterRoutes(mux)

	server = &http.Server{
		Addr:    net.JoinHostPort(config.Listen(), config.Port()),
		Handler: mux,
	}

	listenHost := config.Listen()
	if listenHost == "" {
		listenHost = "localhost"
	}

	log.Info(fmt.Sprintf("Server started at http://%s:%s", listenHost, config.Port()))
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func StopServer(ctx context.Context) error {
	if server != nil {
		if err := server.Shutdown(ctx); err != nil {
			return fmt.Errorf("server.StopServer: failed to stop server: %w", err)
		}
	}
	return nil
}