package llmextractor

import (
	contracts "github.com/Herrscherd/herrscher-contracts"
	orchestrator "github.com/Herrscherd/herrscher-orchestrator"
)

const extractorKind = "llm"

func init() {
	orchestrator.RegisterExtractor(extractorKind, newDefault())
	contracts.Register(contracts.Plugin{
		Manifest: contracts.Manifest{Kind: extractorKind, Category: contracts.CategoryExtractor, Status: contracts.StatusLive},
		Catalog:  setupCatalog{},
		Setup:    setupDeclaration(),
	})
}

func newDefault() *LLMExtractor {
	return &LLMExtractor{newBackend: lazyBackend, threshold: defaultThreshold, max: defaultMax}
}
