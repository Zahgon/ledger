package compiler

import (
	"github.com/antlr/antlr4/runtime/Go/antlr"
)

type CompileError struct {
	StartL, StartC int
	EndL, EndC     int
	Msg            string
}

type CompileErrorList struct {
	Errors []CompileError
	Source string
}

func (c *CompileErrorList) Is(err error) bool { _ = "STUB: not implemented"; return false }

func (c *CompileErrorList) Error() string { _ = "STUB: not implemented"; return "" }

// line number padding
// error indicator

// initial empty line

// offending lines
// "print fail"

// because newline was erased

// message

type ErrorListener struct {
	*antlr.DefaultErrorListener
	Errors []CompileError
}

func (l *ErrorListener) SyntaxError(recognizer antlr.Recognizer, offendingSymbol interface{}, startL, startC int, msg string, e antlr.RecognitionException) {
	_ = "STUB: not implemented"
	return
}

// -1 so that end character is inside the offending token

func LogicError(c antlr.ParserRuleContext, err error) *CompileError {
	_ = "STUB: not implemented"
	return nil
}

const InternalErrorMsg = "internal compiler error, please report to the issue tracker"

func InternalError(c antlr.ParserRuleContext) *CompileError { _ = "STUB: not implemented"; return nil }
