package health

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/yaso09/tengiz/internal/config"
	"github.com/yaso09/tengiz/internal/runtime"
	"github.com/yaso09/tengiz/internal/types"
)

func TestNewChecker(t *testing.T) {
	rt := runtime.NewStub()
	store := config.NewStore(t.TempDir())
	c := New(rt, store)
	if c == nil {
		t.Fatal("New() returned nil")
	}
}

func TestCheckOnceSuccess(t *testing.T) {
	if err := checkOnceWithStatus(t, http.StatusOK); err != nil {
		t.Fatalf("CheckOnce: %v", err)
	}
}

func TestCheckOnceUnhealthy(t *testing.T) {
	if err := checkOnceWithStatus(t, http.StatusServiceUnavailable); err == nil {
		t.Fatal("CheckOnce returned nil for a 503 response")
	}
}

func checkOnceWithStatus(t *testing.T, status int) error {
	t.Helper()
	var called atomic.Bool
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called.Store(true)
		if r.URL.Path != "/health" {
			t.Errorf("health check path = %q, want /health", r.URL.Path)
		}
		w.WriteHeader(status)
	}))
	defer ts.Close()

	rt := runtime.NewStub()
	store := config.NewStore(t.TempDir())

	app := types.AppEntry{
		Name: "testapp",
		Port: ts.Listener.Addr().(*net.TCPAddr).Port,
		Config: types.AppConfig{
			HealthCheck: &types.HealthCheckConfig{
				Enabled:  true,
				Endpoint: "/health",
				Timeout:  2,
				Retries:  1,
			},
		},
	}
	if err := store.SaveApp(app); err != nil {
		t.Fatal(err)
	}

	c := New(rt, store)
	err := c.CheckOnce(context.Background(), app.Name)
	if !called.Load() {
		t.Fatal("CheckOnce did not contact the test server")
	}
	return err
}

func TestCheckOnceNoHealthConfig(t *testing.T) {
	rt := runtime.NewStub()
	store := config.NewStore(t.TempDir())

	app := types.AppEntry{
		Name: "testapp",
		Port: 9000,
		Config: types.AppConfig{
			HealthCheck: nil,
		},
	}
	store.SaveApp(app)

	c := New(rt, store)
	err := c.CheckOnce(context.Background(), "testapp")
	if err != nil {
		t.Fatalf("CheckOnce on app without health config: %v", err)
	}
}

func TestStartStopChecker(t *testing.T) {
	rt := runtime.NewStub()
	store := config.NewStore(t.TempDir())

	app := types.AppEntry{
		Name: "testapp",
		Port: 9001,
		Config: types.AppConfig{
			HealthCheck: &types.HealthCheckConfig{
				Enabled:  true,
				Endpoint: "/health",
				Interval: 1,
				Timeout:  1,
				Retries:  1,
			},
		},
	}
	store.SaveApp(app)

	c := New(rt, store)
	c.Start("testapp")
	c.Start("testapp")
	c.Stop("testapp")
	c.Stop("nonexistent")
	c.StopAll()
}
