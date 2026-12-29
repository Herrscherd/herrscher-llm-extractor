package llmextractor

import (
	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/plugin"
	orchestrator "github.com/Herrscherd/herrscher-orchestrator"
)

const extractorKind = "llm"

func init() {
	orchestrator.RegisterExtractor(extractorKind, newDefault())
	plugin.Register(plugin.Plugin{
		Manifest: contracts.Manifest{Kind: extractorKind, Category: contracts.CategoryExtractor, Status: contracts.StatusLive},
		Catalog:  setupCatalog{},
		Setup:    setupDeclaration(),
	})
}

func newDefault() *LLMExtractor {
	return &LLMExtractor{newBackend: lazyBackend, threshold: defaultThreshold, max: defaultMax}
}
