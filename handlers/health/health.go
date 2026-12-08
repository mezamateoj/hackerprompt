package health

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/redis"
	"go.laravel.com/web"
)

const checkTimeout = 2 * time.Second

type Report struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

// Show reports whether the app's dependencies are reachable. The framework's
// /up route only says the process is running; this one is for readiness.
func Show(r *web.Request) *web.Response {
	checks := map[string]func(context.Context) error{
		"database": func(ctx context.Context) error { return db.From(ctx).Pool().PingContext(ctx) },
		"redis":    func(ctx context.Context) error { return redis.From(ctx).Ping(ctx).Err() },
	}

	report := Report{Status: "ok", Checks: map[string]string{}}
	for name, check := range checks {
		ctx, cancel := context.WithTimeout(r, checkTimeout)
		err := check(ctx)
		cancel()

		if err != nil {
			// Keep error details in the logs, not in a public response.
			slog.ErrorContext(r, "Health check failed.", "check", name, "error", err)
			report.Checks[name] = "down"
			report.Status = "down"
			continue
		}
		report.Checks[name] = "ok"
	}

	if report.Status != "ok" {
		return web.JSON(report).WithStatus(http.StatusServiceUnavailable)
	}
	return web.JSON(report)
}
