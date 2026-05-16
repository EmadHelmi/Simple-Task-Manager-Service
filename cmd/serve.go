package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/emad/todo_app/internal/adapter/httpapi"
	"github.com/emad/todo_app/internal/adapter/postgres"
	"github.com/emad/todo_app/internal/config"
	"github.com/emad/todo_app/internal/observability"
	"github.com/emad/todo_app/internal/usecase"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/cobra"
)

func newServeCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start the HTTP API server",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.Load()
			ctx := cmd.Context()
			pool, err := pgxpool.New(ctx, cfg.DatabaseDSN)
			if err != nil {
				return err
			}
			defer pool.Close()
			if err := pool.Ping(ctx); err != nil {
				return err
			}
			if cfg.AutoMigrate {
				if err := postgres.RunMigrations(ctx, pool, "migrations"); err != nil {
					return err
				}
			}

			metrics := observability.NewMetrics()
			taskService := usecase.NewTaskService(postgres.NewTaskRepository(pool))
			router := httpapi.NewRouterWithOptions(taskService, metrics, httpapi.RouterOptions{
				EnablePprof: cfg.EnablePprof,
			})

			server := &http.Server{
				Addr:              fmt.Sprintf(":%s", cfg.HTTPPort),
				Handler:           router,
				ReadHeaderTimeout: 5 * time.Second,
			}

			errCh := make(chan error, 1)
			go func() {
				errCh <- server.ListenAndServe()
			}()

			shutdownCh := make(chan os.Signal, 1)
			signal.Notify(shutdownCh, syscall.SIGINT, syscall.SIGTERM)

			select {
			case sig := <-shutdownCh:
				fmt.Fprintf(cmd.ErrOrStderr(), "received signal %s, shutting down\n", sig)
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				return server.Shutdown(ctx)
			case err := <-errCh:
				if errors.Is(err, http.ErrServerClosed) {
					return nil
				}
				return err
			}
		},
	}
}
