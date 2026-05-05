package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/stannisl/event-booker/internal/config"
	"github.com/stannisl/event-booker/internal/infrastructure"
	"github.com/stannisl/event-booker/internal/repository/postgres"
	"github.com/stannisl/event-booker/internal/service"
	httptransport "github.com/stannisl/event-booker/internal/transport/http"

	"golang.org/x/sync/errgroup"
)

type App struct {
	cfg       config.Config
	logger    *slog.Logger
	server    *http.Server
	scheduler *service.ExpirationScheduler
	closer    *infrastructure.Closer
}

func New(ctx context.Context, cfg config.Config, logger *slog.Logger) (*App, error) {
	closer := infrastructure.NewCloser()

	pool, err := infrastructure.NewPostgresPool(ctx, cfg.Postgres.DSN)
	if err != nil {
		return nil, err
	}
	closer.Add(func(context.Context) error {
		pool.Close()
		return nil
	})

	eventRepo := postgres.NewEventRepository(pool)
	eventService := service.NewEventService(eventRepo, cfg.Booking.DefaultTTL, cfg.Booking.CleanupBatch, logger)
	scheduler := service.NewExpirationScheduler(eventService, cfg.Booking.CleanupInterval, logger)
	handler := httptransport.NewHandler(eventService)
	router := httptransport.NewRouter(handler)

	server := &http.Server{
		Addr:         cfg.HTTP.Addr,
		Handler:      router,
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
	}

	return &App{
		cfg:       cfg,
		logger:    logger,
		server:    server,
		scheduler: scheduler,
		closer:    closer,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	a.logger.Info("starting app", slog.String("config", a.cfg.String()))

	group, groupCtx := errgroup.WithContext(ctx)

	group.Go(func() error {
		return a.scheduler.Run(groupCtx)
	})

	group.Go(func() error {
		a.logger.Info("http server started", slog.String("addr", a.server.Addr))
		err := a.server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	})

	group.Go(func() error {
		<-groupCtx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), a.cfg.HTTP.ShutdownTimeout)
		defer cancel()
		return a.server.Shutdown(shutdownCtx)
	})

	err := group.Wait()

	closeCtx, cancel := context.WithTimeout(context.Background(), a.cfg.HTTP.ShutdownTimeout)
	defer cancel()
	if closeErr := a.closer.Close(closeCtx); closeErr != nil {
		err = errors.Join(err, closeErr)
	}

	if err == nil || errors.Is(err, context.Canceled) {
		a.logger.Info("app stopped")
		return nil
	}
	return err
}
