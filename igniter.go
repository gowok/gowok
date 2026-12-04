package gowok

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/gowok/fp/maps"
	"github.com/gowok/gowok/config"
	"github.com/gowok/gowok/runtime"
	"github.com/gowok/gowok/singleton"
)

type ConfigureFunc func(context.Context)

type Project struct {
	configures []ConfigureFunc
	runtime    *runtime.Runtime
}

var _project = singleton.New(func() *Project {
	return nil
})

func configure(configs ...any) (*Project, error) {
	p := *_project()
	if p != nil {
		if len(configs) <= 0 {
			return p, nil
		}
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	flagParse()
	flag.Parse()

	Hooks.Init()()

	project := &Project{
		configures: make([]ConfigureFunc, 0),
		runtime:    runtime.New(),
	}

	conf, confRaw := newConfigEmpty()
	configPath := Flags().Config
	if configPath == "" && !runningUnderTest() {
		configPath = configFilesDiscover(".")
		if configPath != "" {
			slog.Info("config: discovered", "file", configPath)
		}
	}
	if configPath != "" {
		_conf, _confRaw, err := newConfig(configPath, Flags().EnvFile)
		if err != nil {
			return nil, fmt.Errorf("config: failed to load %q: %w", configPath, err)
		}
		conf = _conf
		confRaw = _confRaw
	}

	if len(configs) > 0 {
		switch c := configs[0].(type) {
		case string:
			_conf, _confRaw, err := newConfig(c, "")
			if err != nil {
				return nil, fmt.Errorf("config: failed to load %q: %w", c, err)
			}
			conf = _conf
			confRaw = _confRaw
		case config.Config:
			conf = &c
			confRaw = maps.FromStruct(conf)
		}
	}

	Config = conf
	config.ConfigMap = confRaw
	project.runtime = runtime.New(
		runtime.WithRLimitEnabled(),
		runtime.WithGracefulStopFunc(stop),
	)

	SQL.configure(Config.SQLs)
	if !Config.Forever {
		Config.Forever = Config.Web.Enabled || Config.Net.Enabled
	}

	wg := sync.WaitGroup{}
	if Config.Web.Enabled {
		wg.Go(Web.configure)
	}

	if Config.Net.Enabled {
		wg.Go(Net.configure)
	}
	wg.Wait()

	if Config.Web.Enabled {
		Health.Configure()
	}

	_project(project)
	return project, nil
}

func (p *Project) run() {
	Hooks.OnStarting()()

	if Config.Web.Enabled {
		Web.run()
	}

	if Config.Net.Enabled {
		Net.run()
	}

	Hooks.OnStarted()()
}

func stop() {
	println()
	if Config.Web.Enabled {
		slog.Info("stopping web")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		_ = Web.Server.Shutdown(ctx)
	}
	if Config.Net.Enabled {
		slog.Info("stopping net")
		Net.Shutdown()
	}

	Hooks.OnStopped()()
}

func Shutdown() {
	p, err := configure()
	if err != nil {
		slog.Error("gowok: shutdown skipped, project is not configured", "error", err)
		return
	}
	p.runtime.Shutdown()
}

func RunE(config ...any) error {
	p, err := configure(config...)
	if err != nil {
		return err
	}
	p.runtime.AddRunFunc(p.run)
	p.runtime.Run(Config.Forever)
	return nil
}

func (p *Project) Run(config ...any) {
	if err := RunE(config...); err != nil {
		slog.Error("gowok: startup aborted", "error", err)
		os.Exit(1)
	}
}

func Run(config ...any) {
	if err := RunE(config...); err != nil {
		slog.Error("gowok: startup aborted", "error", err)
		os.Exit(1)
	}
}

func Configures(configures ...ConfigureFunc) (*Project, error) {
	p, err := configure()
	if err != nil {
		return nil, err
	}
	p.configures = append(p.configures, configures...)
	for _, configure := range configures {
		configure(p.runtime.Context())
	}
	return p, nil
}
