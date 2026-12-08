package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestPingAnswersPong(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/ping").AssertOK().AssertJSON(map[string]string{"message": "pong"})
}

func TestHealthIsOKWhenDependenciesAreUp(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/health").
		AssertOK().
		AssertJSONPath("status", "ok").
		AssertJSONPath("checks.database", "ok").
		AssertJSONPath("checks.redis", "ok")
}

func TestHealthIsUnavailableWhenRedisIsDown(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"REDIS_URL": "redis://127.0.0.1:1"}))

	client.GetJSON("/api/health").
		AssertStatus(http.StatusServiceUnavailable).
		AssertJSONPath("status", "down").
		AssertJSONPath("checks.database", "ok").
		AssertJSONPath("checks.redis", "down")
}

func TestUpAnswersWithoutMiddleware(t *testing.T) {
	client := tests.New(t)

	client.Get("/up").AssertOK()
}
