package llmextractor

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/Herrscherd/herrscher-contracts/backend"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

func curationEnv(base func(string) string) func(string) string {
	override := base("HERRSCHER_CURATION_MODEL")
	return func(key string) string {
		if override != "" && strings.HasSuffix(key, "MODEL") {
			return override
		}
		return base(key)
	}
}

var errNoBackend = errors.New("no curation backend registered")

func backendFrom(ctx context.Context, plugins []plugin.Plugin, getenv func(string) string) (backend.Backend, error) {
	for index := range plugins {
		declared := &plugins[index]
		if declared.Backend == nil {
			continue
		}
		cfg, err := plugin.Resolve(declared.Manifest.Config, getenv)
		if err != nil {
			return nil, err
		}
		return declared.Backend(ctx, cfg)
	}
	return nil, errNoBackend
}

func lazyBackend(ctx context.Context) (backend.Backend, error) {
	return backendFrom(ctx, plugin.Default.Backends(), curationEnv(os.Getenv))
}
