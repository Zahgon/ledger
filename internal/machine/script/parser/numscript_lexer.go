// Code generated from NumScript.g4 by ANTLR 4.10.1. DO NOT EDIT.

package parser

import (
	"fmt"
	"sync"
	"unicode"

	"github.com/antlr/antlr4/runtime/Go/antlr"
)

// Suppress unused import error
var _ = fmt.Printf
var _ = sync.Once{}
var _ = unicode.IsLetter

type NumScriptLexer struct {
	*antlr.BaseLexer
	channelNames []string
	modeNames    []string
	// TODO: EOF string
}

var numscriptlexerLexerStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	channelNames           []string
	modeNames              []string
	literalNames           []string
	symbolicNames          []string
	ruleNames              []string
	predictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func numscriptlexerLexerInit() { _ = "STUB: not implemented"; return }

// NumScriptLexerInit initializes any static state used to implement NumScriptLexer. By default the
// static state used to implement the lexer is lazily initialized during the first call to
// NewNumScriptLexer(). You can call this function if you wish to initialize the static state ahead
// of time.
func NumScriptLexerInit() { _ = "STUB: not implemented"; return }

// NewNumScriptLexer produces a new lexer instance for the optional input antlr.CharStream.
func NewNumScriptLexer(input antlr.CharStream) *NumScriptLexer {
	_ = "STUB: not implemented"
	return nil
}

// TODO: l.EOF = antlr.TokenEOF

// NumScriptLexer tokens.
const (
	NumScriptLexerT__0              = 1
	NumScriptLexerT__1              = 2
	NumScriptLexerT__2              = 3
	NumScriptLexerT__3              = 4
	NumScriptLexerNEWLINE           = 5
	NumScriptLexerWHITESPACE        = 6
	NumScriptLexerMULTILINE_COMMENT = 7
	NumScriptLexerLINE_COMMENT      = 8
	NumScriptLexerVARS              = 9
	NumScriptLexerMETA              = 10
	NumScriptLexerSET_TX_META       = 11
	NumScriptLexerSET_ACCOUNT_META  = 12
	NumScriptLexerPRINT             = 13
	NumScriptLexerFAIL              = 14
	NumScriptLexerSEND              = 15
	NumScriptLexerSOURCE            = 16
	NumScriptLexerFROM              = 17
	NumScriptLexerMAX               = 18
	NumScriptLexerDESTINATION       = 19
	NumScriptLexerTO                = 20
	NumScriptLexerALLOCATE          = 21
	NumScriptLexerOP_ADD            = 22
	NumScriptLexerOP_SUB            = 23
	NumScriptLexerLPAREN            = 24
	NumScriptLexerRPAREN            = 25
	NumScriptLexerLBRACK            = 26
	NumScriptLexerRBRACK            = 27
	NumScriptLexerLBRACE            = 28
	NumScriptLexerRBRACE            = 29
	NumScriptLexerEQ                = 30
	NumScriptLexerTY_ACCOUNT        = 31
	NumScriptLexerTY_ASSET          = 32
	NumScriptLexerTY_NUMBER         = 33
	NumScriptLexerTY_MONETARY       = 34
	NumScriptLexerTY_PORTION        = 35
	NumScriptLexerTY_STRING         = 36
	NumScriptLexerSTRING            = 37
	NumScriptLexerPORTION           = 38
	NumScriptLexerREMAINING         = 39
	NumScriptLexerKEPT              = 40
	NumScriptLexerBALANCE           = 41
	NumScriptLexerSAVE              = 42
	NumScriptLexerNUMBER            = 43
	NumScriptLexerPERCENT           = 44
	NumScriptLexerVARIABLE_NAME     = 45
	NumScriptLexerACCOUNT           = 46
	NumScriptLexerASSET             = 47
)
