package ledger

import (
	"github.com/bluele/gcache"
)

//go:generate mockgen -write_source_comment=false -write_package_comment=false -source numscript_parser.go -destination numscript_parser_generated_test.go -package ledger . NumscriptParser

type NumscriptParser interface {
	// Parse can return following errors:
	//  * ErrCompilationFailed
	Parse(script string) (NumscriptRuntime, error)
}

type DefaultNumscriptParser struct{}

func (d *DefaultNumscriptParser) Parse(script string) (NumscriptRuntime, error) {
	_ = "STUB: not implemented"
	return *new(NumscriptRuntime), nil
}

func NewDefaultNumscriptParser() *DefaultNumscriptParser { _ = "STUB: not implemented"; return nil }

var _ NumscriptParser = (*DefaultNumscriptParser)(nil)

type InterpreterNumscriptParser struct{ featureFlags []string }

func (n *InterpreterNumscriptParser) Parse(script string) (NumscriptRuntime, error) {
	_ = "STUB: not implemented"
	return *new(NumscriptRuntime), nil
}

func NewInterpreterNumscriptParser(featureFlags []string) *InterpreterNumscriptParser {
	_ = "STUB: not implemented"
	return nil
}

var _ NumscriptParser = (*InterpreterNumscriptParser)(nil)

type CacheConfiguration struct {
	MaxCount uint
}

type CachedParser struct {
	underlying NumscriptParser
	cache      gcache.Cache
}

func (c *CachedParser) Parse(script string) (NumscriptRuntime, error) {
	_ = "STUB: not implemented"
	return *new(NumscriptRuntime), nil
}

func NewCachedNumscriptParser(parser NumscriptParser, configuration CacheConfiguration) *CachedParser {
	_ = "STUB: not implemented"
	return nil
}

var _ NumscriptParser = (*CachedParser)(nil)
