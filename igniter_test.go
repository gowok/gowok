package gowok

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golang-must/must"
	"github.com/gowok/gowok/config"
	"github.com/ngamux/ngamux"
)

func resetIgniter() {
	_project(nil)
	Config = &config.Config{}
	Web = &_web{
		HttpServeMux: ngamux.NewHttpServeMux(),
		Server:       &http.Server{},
		Handler:      &_webHandler{},
		Response:     &_webResponse{},
		Request:      &_webRequest{},
		Resource:     &_webResource{},
	}
}

func TestIgniter_Configure(t *testing.T) {
	defer resetIgniter()

	t.Run("positive/basic configuration", func(t *testing.T) {
		resetIgniter()
		p, err := configure()
		must.Nil(t, err)
		must.NotNil(t, p)
	})

	t.Run("positive/from config struct", func(t *testing.T) {
		resetIgniter()
		c := config.Config{
			ENV: "prod",
		}
		p, err := configure(c)
		must.Nil(t, err)
		must.Equal(t, "prod", Config.ENV)
		must.NotNil(t, p)
	})

	t.Run("positive/default logger is json", func(t *testing.T) {
		resetIgniter()
		oldLogger := slog.Default()
		defer slog.SetDefault(oldLogger)
		_, err := configure()
		must.Nil(t, err)
		_, ok := slog.Default().Handler().(*slog.JSONHandler)
		must.True(t, ok)
	})

	t.Run("negative/invalid file path", func(t *testing.T) {
		resetIgniter()

		_, err := configure("non-existent-file.yaml")
		must.NotNil(t, err)
		must.True(t, strings.Contains(err.Error(), "non-existent-file.yaml"))
	})

	t.Run("negative/malformed yaml reports line", func(t *testing.T) {
		resetIgniter()

		path := filepath.Join(t.TempDir(), "broken.yaml")
		content := "web:\n  enabled: true\n wrong: [unclosed\n"
		must.Nil(t, os.WriteFile(path, []byte(content), 0o600))

		_, err := configure(path)
		must.NotNil(t, err)
		must.True(t, strings.Contains(err.Error(), path))
		must.True(t, strings.Contains(err.Error(), "line"))
	})
}

func TestIgniter_Run(t *testing.T) {
	oldListenAndServe := webListenAndServe
	oldNetListen := netListen
	defer func() {
		webListenAndServe = oldListenAndServe
		netListen = oldNetListen
		resetIgniter()
	}()

	webListenAndServe = func(s *http.Server) error { return http.ErrServerClosed }
	netListen = func(network, address string) (net.Listener, error) { return nil, errors.New("mock error") }

	t.Run("positive/run web and net", func(t *testing.T) {
		resetIgniter()
		c := config.Config{
			Web: config.Web{Enabled: true},
			Net: config.Net{Enabled: true},
		}
		p, err := configure(c)
		must.Nil(t, err)
		Config.Forever = false

		startingCalled := false
		startedCalled := false
		Hooks.SetOnStarting(func() { startingCalled = true })
		Hooks.SetOnStarted(func() { startedCalled = true })

		p.run()

		must.True(t, startingCalled)
		must.True(t, startedCalled)

		time.Sleep(10 * time.Millisecond)
	})
}

func TestIgniter_Stop(t *testing.T) {
	oldNetListen := netListen
	defer func() {
		netListen = oldNetListen
		resetIgniter()
	}()

	netListen = func(network, address string) (net.Listener, error) { return nil, errors.New("mock error") }

	t.Run("positive/stop web and net", func(t *testing.T) {
		resetIgniter()
		c := config.Config{
			Web: config.Web{Enabled: true},
			Net: config.Net{Enabled: true},
		}

		configure(c)

		stoppedCalled := false
		Hooks.SetOnStopped(func() { stoppedCalled = true })

		stop()
		must.True(t, stoppedCalled)
	})
}

func TestIgniter_Shutdown(t *testing.T) {
	defer func() { resetIgniter() }()

	t.Run("positive/shutdown", func(t *testing.T) {
		resetIgniter()
		_, err := configure()
		must.Nil(t, err)
		Shutdown()
	})
}

func TestIgniter_RunPublic(t *testing.T) {
	defer func() { resetIgniter() }()

	t.Run("positive/run", func(t *testing.T) {
		resetIgniter()

		Config.Forever = false
		Run(config.Config{ENV: "prod"})
		must.Equal(t, "prod", Config.ENV)
		time.Sleep(10 * time.Millisecond)
	})
}

func TestIgniter_Configures(t *testing.T) {
	defer func() { resetIgniter() }()

	t.Run("positive/configures", func(t *testing.T) {
		resetIgniter()
		called := false
		p, err := Configures(func(context.Context) {
			called = true
		})
		must.Nil(t, err)
		must.NotNil(t, p)
		must.True(t, called)
		must.Equal(t, 1, len(p.configures))
	})
}
