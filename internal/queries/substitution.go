package queries

func ValidateStringTemplate[T any](s string, vars map[string]T) error {
	_ = "STUB: not implemented"
	return nil
}

func ReplaceVariables(s string, vars map[string]any) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func jsonToString(value any) (string, error) {
	_ = "STUB: not implemented"
	return "",

		// we might want to disallow this completely
		nil
}

type parserState struct {
	str   string
	index int
}

type ParsingError struct {
	state     parserState
	expecting string
}

func (p parserState) newParsingError(expecting string) *ParsingError {
	_ = "STUB: not implemented"
	return nil
}

var _ error = (*ParsingError)(nil)

func (e ParsingError) Error() string { _ = "STUB: not implemented"; return "" }

func (p parserState) isEOF() bool { _ = "STUB: not implemented"; return false }

// Panics on EOF
func (p parserState) peek() byte { _ = "STUB: not implemented"; return 0 }

// Panics on EOF
func (p *parserState) consume() byte { _ = "STUB: not implemented"; return 0 }

// Returns whether the lookahead is matched by the predicat.
// Consumes on match
func (p *parserState) tryConsuming(pred func(byte) bool) (byte, bool) {
	_ = "STUB: not implemented"
	return 0, false
}

func (p *parserState) tryConsumingCh(lookup byte) bool { _ = "STUB: not implemented"; return false }

// lowercase chars
func isVarHeadChar(b byte) bool { _ = "STUB: not implemented"; return false }

// alphanum chars or '_'
func isVarTailChar(b byte) bool { _ = "STUB: not implemented"; return false }

// Parse and consume the var identifier until we get a non-identifier char
func (p *parserState) parseVarIdent() (string, *ParsingError) {
	_ = "STUB: not implemented"
	return "", nil
}

// first non-identifier char means we are outside interpolation

// parse the $abc syntax
// PRE: already consumed opening '${'
func (p *parserState) parseSimpleVar() (string, *ParsingError) {
	_ = "STUB: not implemented"
	return "", nil
}

// parse the ${abc} syntax
// PRE: already consumed opening '${'
func (p *parserState) parseBracketVar() (string, *ParsingError) {
	_ = "STUB: not implemented"
	return "", nil
}

func ParseTemplate(str string) ([]string, []string, *ParsingError) {
	_ = "STUB: not implemented"
	return nil,

		// The following state is modelled as local scope by design
		nil, nil
}

// TODO do we append even empty str?
