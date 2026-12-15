package driver

import (
	"context"
	"net/http"

	"github.com/adlandh/mid-checker/driven"
	"github.com/labstack/echo/v5"
	"go.uber.org/fx"
)

func NewHttpServer(lc fx.Lifecycle, cfg *driven.Config) (*echo.Echo, error) {
	e := echo.New()
	e.GET("/", func(c *echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	// The OnStart context expires once startup is over, so the server needs its own.
	serverCtx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				sc := echo.StartConfig{Address: ":" + cfg.HttpPort}
				if err := sc.Start(serverCtx, e); err != nil {
					e.Logger.Error("http server failed", "error", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			stop()
			select {
			case <-done:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	})
	return e, nil
}
