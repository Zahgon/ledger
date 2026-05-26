// Code generated from NumScript.g4 by ANTLR 4.10.1. DO NOT EDIT.

package parser // NumScript

import (
	"fmt"
	"strconv"
	"sync"

	"github.com/antlr/antlr4/runtime/Go/antlr"
)

// Suppress unused import errors
var _ = fmt.Printf
var _ = strconv.Itoa
var _ = sync.Once{}

type NumScriptParser struct {
	*antlr.BaseParser
}

var numscriptParserStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	literalNames           []string
	symbolicNames          []string
	ruleNames              []string
	predictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func numscriptParserInit() { _ = "STUB: not implemented"; return }

// NumScriptParserInit initializes any static state used to implement NumScriptParser. By default the
// static state used to implement the parser is lazily initialized during the first call to
// NewNumScriptParser(). You can call this function if you wish to initialize the static state ahead
// of time.
func NumScriptParserInit() { _ = "STUB: not implemented"; return }

// NewNumScriptParser produces a new parser instance for the optional input antlr.TokenStream.
func NewNumScriptParser(input antlr.TokenStream) *NumScriptParser {
	_ = "STUB: not implemented"
	return nil
}

// NumScriptParser tokens.
const (
	NumScriptParserEOF               = antlr.TokenEOF
	NumScriptParserT__0              = 1
	NumScriptParserT__1              = 2
	NumScriptParserT__2              = 3
	NumScriptParserT__3              = 4
	NumScriptParserNEWLINE           = 5
	NumScriptParserWHITESPACE        = 6
	NumScriptParserMULTILINE_COMMENT = 7
	NumScriptParserLINE_COMMENT      = 8
	NumScriptParserVARS              = 9
	NumScriptParserMETA              = 10
	NumScriptParserSET_TX_META       = 11
	NumScriptParserSET_ACCOUNT_META  = 12
	NumScriptParserPRINT             = 13
	NumScriptParserFAIL              = 14
	NumScriptParserSEND              = 15
	NumScriptParserSOURCE            = 16
	NumScriptParserFROM              = 17
	NumScriptParserMAX               = 18
	NumScriptParserDESTINATION       = 19
	NumScriptParserTO                = 20
	NumScriptParserALLOCATE          = 21
	NumScriptParserOP_ADD            = 22
	NumScriptParserOP_SUB            = 23
	NumScriptParserLPAREN            = 24
	NumScriptParserRPAREN            = 25
	NumScriptParserLBRACK            = 26
	NumScriptParserRBRACK            = 27
	NumScriptParserLBRACE            = 28
	NumScriptParserRBRACE            = 29
	NumScriptParserEQ                = 30
	NumScriptParserTY_ACCOUNT        = 31
	NumScriptParserTY_ASSET          = 32
	NumScriptParserTY_NUMBER         = 33
	NumScriptParserTY_MONETARY       = 34
	NumScriptParserTY_PORTION        = 35
	NumScriptParserTY_STRING         = 36
	NumScriptParserSTRING            = 37
	NumScriptParserPORTION           = 38
	NumScriptParserREMAINING         = 39
	NumScriptParserKEPT              = 40
	NumScriptParserBALANCE           = 41
	NumScriptParserSAVE              = 42
	NumScriptParserNUMBER            = 43
	NumScriptParserPERCENT           = 44
	NumScriptParserVARIABLE_NAME     = 45
	NumScriptParserACCOUNT           = 46
	NumScriptParserASSET             = 47
)

// NumScriptParser rules.
const (
	NumScriptParserRULE_monetary               = 0
	NumScriptParserRULE_monetaryAll            = 1
	NumScriptParserRULE_literal                = 2
	NumScriptParserRULE_variable               = 3
	NumScriptParserRULE_expression             = 4
	NumScriptParserRULE_allotmentPortion       = 5
	NumScriptParserRULE_destinationInOrder     = 6
	NumScriptParserRULE_destinationAllotment   = 7
	NumScriptParserRULE_keptOrDestination      = 8
	NumScriptParserRULE_destination            = 9
	NumScriptParserRULE_sourceAccountOverdraft = 10
	NumScriptParserRULE_sourceAccount          = 11
	NumScriptParserRULE_sourceInOrder          = 12
	NumScriptParserRULE_sourceMaxed            = 13
	NumScriptParserRULE_source                 = 14
	NumScriptParserRULE_sourceAllotment        = 15
	NumScriptParserRULE_valueAwareSource       = 16
	NumScriptParserRULE_statement              = 17
	NumScriptParserRULE_type_                  = 18
	NumScriptParserRULE_origin                 = 19
	NumScriptParserRULE_varDecl                = 20
	NumScriptParserRULE_varListDecl            = 21
	NumScriptParserRULE_script                 = 22
)

// IMonetaryContext is an interface to support dynamic dispatch.
type IMonetaryContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetAmt returns the amt token.
	GetAmt() antlr.Token

	// SetAmt sets the amt token.
	SetAmt(antlr.Token)

	// GetAsset returns the asset rule contexts.
	GetAsset() IExpressionContext

	// SetAsset sets the asset rule contexts.
	SetAsset(IExpressionContext)

	// IsMonetaryContext differentiates from other interfaces.
	IsMonetaryContext()
}

type MonetaryContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
	asset  IExpressionContext
	amt    antlr.Token
}

func NewEmptyMonetaryContext() *MonetaryContext { _ = "STUB: not implemented"; return nil }

func (*MonetaryContext) IsMonetaryContext() { _ = "STUB: not implemented"; return }

func NewMonetaryContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *MonetaryContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *MonetaryContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *MonetaryContext) GetAmt() antlr.Token { _ = "STUB: not implemented"; return *new(antlr.Token) }

func (s *MonetaryContext) SetAmt(v antlr.Token) { _ = "STUB: not implemented"; return }

func (s *MonetaryContext) GetAsset() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *MonetaryContext) SetAsset(v IExpressionContext) { _ = "STUB: not implemented"; return }

func (s *MonetaryContext) LBRACK() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *MonetaryContext) RBRACK() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *MonetaryContext) Expression() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *MonetaryContext) NUMBER() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *MonetaryContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *MonetaryContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *MonetaryContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *MonetaryContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) Monetary() (localctx IMonetaryContext) {
	_ = "STUB: not implemented"
	return *new(IMonetaryContext)
}

// IMonetaryAllContext is an interface to support dynamic dispatch.
type IMonetaryAllContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetAsset returns the asset rule contexts.
	GetAsset() IExpressionContext

	// SetAsset sets the asset rule contexts.
	SetAsset(IExpressionContext)

	// IsMonetaryAllContext differentiates from other interfaces.
	IsMonetaryAllContext()
}

type MonetaryAllContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
	asset  IExpressionContext
}

func NewEmptyMonetaryAllContext() *MonetaryAllContext { _ = "STUB: not implemented"; return nil }

func (*MonetaryAllContext) IsMonetaryAllContext() { _ = "STUB: not implemented"; return }

func NewMonetaryAllContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *MonetaryAllContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *MonetaryAllContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *MonetaryAllContext) GetAsset() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *MonetaryAllContext) SetAsset(v IExpressionContext) { _ = "STUB: not implemented"; return }

func (s *MonetaryAllContext) LBRACK() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *MonetaryAllContext) RBRACK() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *MonetaryAllContext) Expression() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *MonetaryAllContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *MonetaryAllContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *MonetaryAllContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *MonetaryAllContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) MonetaryAll() (localctx IMonetaryAllContext) {
	_ = "STUB: not implemented"
	return *new(IMonetaryAllContext)
}

// ILiteralContext is an interface to support dynamic dispatch.
type ILiteralContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// IsLiteralContext differentiates from other interfaces.
	IsLiteralContext()
}

type LiteralContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyLiteralContext() *LiteralContext { _ = "STUB: not implemented"; return nil }

func (*LiteralContext) IsLiteralContext() { _ = "STUB: not implemented"; return }

func NewLiteralContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LiteralContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *LiteralContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *LiteralContext) CopyFrom(ctx *LiteralContext) { _ = "STUB: not implemented"; return }

func (s *LiteralContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *LiteralContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

type LitPortionContext struct {
	*LiteralContext
}

func NewLitPortionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LitPortionContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *LitPortionContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *LitPortionContext) PORTION() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *LitPortionContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *LitPortionContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type LitStringContext struct {
	*LiteralContext
}

func NewLitStringContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LitStringContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *LitStringContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *LitStringContext) STRING() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *LitStringContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *LitStringContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type LitAccountContext struct {
	*LiteralContext
}

func NewLitAccountContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LitAccountContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *LitAccountContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *LitAccountContext) ACCOUNT() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *LitAccountContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *LitAccountContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type LitAssetContext struct {
	*LiteralContext
}

func NewLitAssetContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LitAssetContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *LitAssetContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *LitAssetContext) ASSET() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *LitAssetContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *LitAssetContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type LitMonetaryContext struct {
	*LiteralContext
}

func NewLitMonetaryContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LitMonetaryContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *LitMonetaryContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *LitMonetaryContext) Monetary() IMonetaryContext {
	_ = "STUB: not implemented"
	return *new(IMonetaryContext)
}

func (s *LitMonetaryContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *LitMonetaryContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type LitNumberContext struct {
	*LiteralContext
}

func NewLitNumberContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LitNumberContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *LitNumberContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *LitNumberContext) NUMBER() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *LitNumberContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *LitNumberContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) Literal() (localctx ILiteralContext) {
	_ = "STUB: not implemented"
	return *new(ILiteralContext)
}

// IVariableContext is an interface to support dynamic dispatch.
type IVariableContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// IsVariableContext differentiates from other interfaces.
	IsVariableContext()
}

type VariableContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyVariableContext() *VariableContext { _ = "STUB: not implemented"; return nil }

func (*VariableContext) IsVariableContext() { _ = "STUB: not implemented"; return }

func NewVariableContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *VariableContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *VariableContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *VariableContext) VARIABLE_NAME() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *VariableContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *VariableContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *VariableContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *VariableContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) Variable() (localctx IVariableContext) {
	_ = "STUB: not implemented"
	return *new(IVariableContext)
}

// IExpressionContext is an interface to support dynamic dispatch.
type IExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// IsExpressionContext differentiates from other interfaces.
	IsExpressionContext()
}

type ExpressionContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyExpressionContext() *ExpressionContext { _ = "STUB: not implemented"; return nil }

func (*ExpressionContext) IsExpressionContext() { _ = "STUB: not implemented"; return }

func NewExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ExpressionContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *ExpressionContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *ExpressionContext) CopyFrom(ctx *ExpressionContext) { _ = "STUB: not implemented"; return }

func (s *ExpressionContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *ExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

type ExprAddSubContext struct {
	*ExpressionContext
	lhs IExpressionContext
	op  antlr.Token
	rhs IExpressionContext
}

func NewExprAddSubContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ExprAddSubContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *ExprAddSubContext) GetOp() antlr.Token {
	_ = "STUB: not implemented"
	return *new(antlr.Token)
}

func (s *ExprAddSubContext) SetOp(v antlr.Token) { _ = "STUB: not implemented"; return }

func (s *ExprAddSubContext) GetLhs() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *ExprAddSubContext) GetRhs() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *ExprAddSubContext) SetLhs(v IExpressionContext) { _ = "STUB: not implemented"; return }

func (s *ExprAddSubContext) SetRhs(v IExpressionContext) { _ = "STUB: not implemented"; return }

func (s *ExprAddSubContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *ExprAddSubContext) AllExpression() []IExpressionContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *ExprAddSubContext) Expression(i int) IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *ExprAddSubContext) OP_ADD() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *ExprAddSubContext) OP_SUB() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *ExprAddSubContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *ExprAddSubContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type ExprLiteralContext struct {
	*ExpressionContext
	lit ILiteralContext
}

func NewExprLiteralContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ExprLiteralContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *ExprLiteralContext) GetLit() ILiteralContext {
	_ = "STUB: not implemented"
	return *new(ILiteralContext)
}

func (s *ExprLiteralContext) SetLit(v ILiteralContext) { _ = "STUB: not implemented"; return }

func (s *ExprLiteralContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *ExprLiteralContext) Literal() ILiteralContext {
	_ = "STUB: not implemented"
	return *new(ILiteralContext)
}

func (s *ExprLiteralContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *ExprLiteralContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type ExprVariableContext struct {
	*ExpressionContext
	var_ IVariableContext
}

func NewExprVariableContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ExprVariableContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *ExprVariableContext) GetVar_() IVariableContext {
	_ = "STUB: not implemented"
	return *new(IVariableContext)
}

func (s *ExprVariableContext) SetVar_(v IVariableContext) { _ = "STUB: not implemented"; return }

func (s *ExprVariableContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *ExprVariableContext) Variable() IVariableContext {
	_ = "STUB: not implemented"
	return *new(IVariableContext)
}

func (s *ExprVariableContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *ExprVariableContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) Expression() (localctx IExpressionContext) {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (p *NumScriptParser) expression(_p int) (localctx IExpressionContext) {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

// TODO: To prevent unused variable warning.

// IAllotmentPortionContext is an interface to support dynamic dispatch.
type IAllotmentPortionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// IsAllotmentPortionContext differentiates from other interfaces.
	IsAllotmentPortionContext()
}

type AllotmentPortionContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyAllotmentPortionContext() *AllotmentPortionContext {
	_ = "STUB: not implemented"
	return nil
}

func (*AllotmentPortionContext) IsAllotmentPortionContext() { _ = "STUB: not implemented"; return }

func NewAllotmentPortionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *AllotmentPortionContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *AllotmentPortionContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *AllotmentPortionContext) CopyFrom(ctx *AllotmentPortionContext) {
	_ = "STUB: not implemented"
	return
}

func (s *AllotmentPortionContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *AllotmentPortionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

type AllotmentPortionRemainingContext struct {
	*AllotmentPortionContext
}

func NewAllotmentPortionRemainingContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AllotmentPortionRemainingContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *AllotmentPortionRemainingContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *AllotmentPortionRemainingContext) REMAINING() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *AllotmentPortionRemainingContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *AllotmentPortionRemainingContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type AllotmentPortionVarContext struct {
	*AllotmentPortionContext
	por IVariableContext
}

func NewAllotmentPortionVarContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AllotmentPortionVarContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *AllotmentPortionVarContext) GetPor() IVariableContext {
	_ = "STUB: not implemented"
	return *new(IVariableContext)
}

func (s *AllotmentPortionVarContext) SetPor(v IVariableContext) { _ = "STUB: not implemented"; return }

func (s *AllotmentPortionVarContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *AllotmentPortionVarContext) Variable() IVariableContext {
	_ = "STUB: not implemented"
	return *new(IVariableContext)
}

func (s *AllotmentPortionVarContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *AllotmentPortionVarContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type AllotmentPortionConstContext struct {
	*AllotmentPortionContext
}

func NewAllotmentPortionConstContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AllotmentPortionConstContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *AllotmentPortionConstContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *AllotmentPortionConstContext) PORTION() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *AllotmentPortionConstContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *AllotmentPortionConstContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) AllotmentPortion() (localctx IAllotmentPortionContext) {
	_ = "STUB: not implemented"
	return *new(IAllotmentPortionContext)
}

// IDestinationInOrderContext is an interface to support dynamic dispatch.
type IDestinationInOrderContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Get_expression returns the _expression rule contexts.
	Get_expression() IExpressionContext

	// Get_keptOrDestination returns the _keptOrDestination rule contexts.
	Get_keptOrDestination() IKeptOrDestinationContext

	// GetRemainingDest returns the remainingDest rule contexts.
	GetRemainingDest() IKeptOrDestinationContext

	// Set_expression sets the _expression rule contexts.
	Set_expression(IExpressionContext)

	// Set_keptOrDestination sets the _keptOrDestination rule contexts.
	Set_keptOrDestination(IKeptOrDestinationContext)

	// SetRemainingDest sets the remainingDest rule contexts.
	SetRemainingDest(IKeptOrDestinationContext)

	// GetAmounts returns the amounts rule context list.
	GetAmounts() []IExpressionContext

	// GetDests returns the dests rule context list.
	GetDests() []IKeptOrDestinationContext

	// SetAmounts sets the amounts rule context list.
	SetAmounts([]IExpressionContext)

	// SetDests sets the dests rule context list.
	SetDests([]IKeptOrDestinationContext)

	// IsDestinationInOrderContext differentiates from other interfaces.
	IsDestinationInOrderContext()
}

type DestinationInOrderContext struct {
	*antlr.BaseParserRuleContext
	parser             antlr.Parser
	_expression        IExpressionContext
	amounts            []IExpressionContext
	_keptOrDestination IKeptOrDestinationContext
	dests              []IKeptOrDestinationContext
	remainingDest      IKeptOrDestinationContext
}

func NewEmptyDestinationInOrderContext() *DestinationInOrderContext {
	_ = "STUB: not implemented"
	return nil
}

func (*DestinationInOrderContext) IsDestinationInOrderContext() { _ = "STUB: not implemented"; return }

func NewDestinationInOrderContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DestinationInOrderContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestinationInOrderContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *DestinationInOrderContext) Get_expression() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *DestinationInOrderContext) Get_keptOrDestination() IKeptOrDestinationContext {
	_ = "STUB: not implemented"
	return *new(IKeptOrDestinationContext)
}

func (s *DestinationInOrderContext) GetRemainingDest() IKeptOrDestinationContext {
	_ = "STUB: not implemented"
	return *new(IKeptOrDestinationContext)
}

func (s *DestinationInOrderContext) Set_expression(v IExpressionContext) {
	_ = "STUB: not implemented"
	return
}

func (s *DestinationInOrderContext) Set_keptOrDestination(v IKeptOrDestinationContext) {
	_ = "STUB: not implemented"
	return
}

func (s *DestinationInOrderContext) SetRemainingDest(v IKeptOrDestinationContext) {
	_ = "STUB: not implemented"
	return
}

func (s *DestinationInOrderContext) GetAmounts() []IExpressionContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestinationInOrderContext) GetDests() []IKeptOrDestinationContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestinationInOrderContext) SetAmounts(v []IExpressionContext) {
	_ = "STUB: not implemented"
	return
}

func (s *DestinationInOrderContext) SetDests(v []IKeptOrDestinationContext) {
	_ = "STUB: not implemented"
	return
}

func (s *DestinationInOrderContext) LBRACE() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *DestinationInOrderContext) AllNEWLINE() []antlr.TerminalNode {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestinationInOrderContext) NEWLINE(i int) antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *DestinationInOrderContext) REMAINING() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *DestinationInOrderContext) RBRACE() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *DestinationInOrderContext) AllKeptOrDestination() []IKeptOrDestinationContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestinationInOrderContext) KeptOrDestination(i int) IKeptOrDestinationContext {
	_ = "STUB: not implemented"
	return *new(IKeptOrDestinationContext)
}

func (s *DestinationInOrderContext) AllMAX() []antlr.TerminalNode {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestinationInOrderContext) MAX(i int) antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *DestinationInOrderContext) AllExpression() []IExpressionContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestinationInOrderContext) Expression(i int) IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *DestinationInOrderContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *DestinationInOrderContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *DestinationInOrderContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *DestinationInOrderContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) DestinationInOrder() (localctx IDestinationInOrderContext) {
	_ = "STUB: not implemented"
	return *new(IDestinationInOrderContext)
}

// IDestinationAllotmentContext is an interface to support dynamic dispatch.
type IDestinationAllotmentContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Get_allotmentPortion returns the _allotmentPortion rule contexts.
	Get_allotmentPortion() IAllotmentPortionContext

	// Get_keptOrDestination returns the _keptOrDestination rule contexts.
	Get_keptOrDestination() IKeptOrDestinationContext

	// Set_allotmentPortion sets the _allotmentPortion rule contexts.
	Set_allotmentPortion(IAllotmentPortionContext)

	// Set_keptOrDestination sets the _keptOrDestination rule contexts.
	Set_keptOrDestination(IKeptOrDestinationContext)

	// GetPortions returns the portions rule context list.
	GetPortions() []IAllotmentPortionContext

	// GetDests returns the dests rule context list.
	GetDests() []IKeptOrDestinationContext

	// SetPortions sets the portions rule context list.
	SetPortions([]IAllotmentPortionContext)

	// SetDests sets the dests rule context list.
	SetDests([]IKeptOrDestinationContext)

	// IsDestinationAllotmentContext differentiates from other interfaces.
	IsDestinationAllotmentContext()
}

type DestinationAllotmentContext struct {
	*antlr.BaseParserRuleContext
	parser             antlr.Parser
	_allotmentPortion  IAllotmentPortionContext
	portions           []IAllotmentPortionContext
	_keptOrDestination IKeptOrDestinationContext
	dests              []IKeptOrDestinationContext
}

func NewEmptyDestinationAllotmentContext() *DestinationAllotmentContext {
	_ = "STUB: not implemented"
	return nil
}

func (*DestinationAllotmentContext) IsDestinationAllotmentContext() {
	_ = "STUB: not implemented"
	return
}

func NewDestinationAllotmentContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DestinationAllotmentContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestinationAllotmentContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *DestinationAllotmentContext) Get_allotmentPortion() IAllotmentPortionContext {
	_ = "STUB: not implemented"
	return *new(IAllotmentPortionContext)
}

func (s *DestinationAllotmentContext) Get_keptOrDestination() IKeptOrDestinationContext {
	_ = "STUB: not implemented"
	return *new(IKeptOrDestinationContext)
}

func (s *DestinationAllotmentContext) Set_allotmentPortion(v IAllotmentPortionContext) {
	_ = "STUB: not implemented"
	return
}

func (s *DestinationAllotmentContext) Set_keptOrDestination(v IKeptOrDestinationContext) {
	_ = "STUB: not implemented"
	return
}

func (s *DestinationAllotmentContext) GetPortions() []IAllotmentPortionContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestinationAllotmentContext) GetDests() []IKeptOrDestinationContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestinationAllotmentContext) SetPortions(v []IAllotmentPortionContext) {
	_ = "STUB: not implemented"
	return
}

func (s *DestinationAllotmentContext) SetDests(v []IKeptOrDestinationContext) {
	_ = "STUB: not implemented"
	return
}

func (s *DestinationAllotmentContext) LBRACE() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *DestinationAllotmentContext) AllNEWLINE() []antlr.TerminalNode {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestinationAllotmentContext) NEWLINE(i int) antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *DestinationAllotmentContext) RBRACE() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *DestinationAllotmentContext) AllAllotmentPortion() []IAllotmentPortionContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestinationAllotmentContext) AllotmentPortion(i int) IAllotmentPortionContext {
	_ = "STUB: not implemented"
	return *new(IAllotmentPortionContext)
}

func (s *DestinationAllotmentContext) AllKeptOrDestination() []IKeptOrDestinationContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestinationAllotmentContext) KeptOrDestination(i int) IKeptOrDestinationContext {
	_ = "STUB: not implemented"
	return *new(IKeptOrDestinationContext)
}

func (s *DestinationAllotmentContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *DestinationAllotmentContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *DestinationAllotmentContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *DestinationAllotmentContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) DestinationAllotment() (localctx IDestinationAllotmentContext) {
	_ = "STUB: not implemented"
	return *new(IDestinationAllotmentContext)
}

// IKeptOrDestinationContext is an interface to support dynamic dispatch.
type IKeptOrDestinationContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// IsKeptOrDestinationContext differentiates from other interfaces.
	IsKeptOrDestinationContext()
}

type KeptOrDestinationContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyKeptOrDestinationContext() *KeptOrDestinationContext {
	_ = "STUB: not implemented"
	return nil
}

func (*KeptOrDestinationContext) IsKeptOrDestinationContext() { _ = "STUB: not implemented"; return }

func NewKeptOrDestinationContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *KeptOrDestinationContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *KeptOrDestinationContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *KeptOrDestinationContext) CopyFrom(ctx *KeptOrDestinationContext) {
	_ = "STUB: not implemented"
	return
}

func (s *KeptOrDestinationContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *KeptOrDestinationContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

type IsKeptContext struct {
	*KeptOrDestinationContext
}

func NewIsKeptContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *IsKeptContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *IsKeptContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *IsKeptContext) KEPT() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *IsKeptContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *IsKeptContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type IsDestinationContext struct {
	*KeptOrDestinationContext
}

func NewIsDestinationContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *IsDestinationContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *IsDestinationContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *IsDestinationContext) TO() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *IsDestinationContext) Destination() IDestinationContext {
	_ = "STUB: not implemented"
	return *new(IDestinationContext)
}

func (s *IsDestinationContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *IsDestinationContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) KeptOrDestination() (localctx IKeptOrDestinationContext) {
	_ = "STUB: not implemented"
	return *new(IKeptOrDestinationContext)
}

// IDestinationContext is an interface to support dynamic dispatch.
type IDestinationContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// IsDestinationContext differentiates from other interfaces.
	IsDestinationContext()
}

type DestinationContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyDestinationContext() *DestinationContext { _ = "STUB: not implemented"; return nil }

func (*DestinationContext) IsDestinationContext() { _ = "STUB: not implemented"; return }

func NewDestinationContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DestinationContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestinationContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *DestinationContext) CopyFrom(ctx *DestinationContext) { _ = "STUB: not implemented"; return }

func (s *DestinationContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *DestinationContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

type DestAccountContext struct {
	*DestinationContext
}

func NewDestAccountContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *DestAccountContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestAccountContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *DestAccountContext) Expression() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *DestAccountContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *DestAccountContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type DestAllotmentContext struct {
	*DestinationContext
}

func NewDestAllotmentContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *DestAllotmentContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestAllotmentContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *DestAllotmentContext) DestinationAllotment() IDestinationAllotmentContext {
	_ = "STUB: not implemented"
	return *new(IDestinationAllotmentContext)
}

func (s *DestAllotmentContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *DestAllotmentContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type DestInOrderContext struct {
	*DestinationContext
}

func NewDestInOrderContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *DestInOrderContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *DestInOrderContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *DestInOrderContext) DestinationInOrder() IDestinationInOrderContext {
	_ = "STUB: not implemented"
	return *new(IDestinationInOrderContext)
}

func (s *DestInOrderContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *DestInOrderContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) Destination() (localctx IDestinationContext) {
	_ = "STUB: not implemented"
	return *new(IDestinationContext)
}

// ISourceAccountOverdraftContext is an interface to support dynamic dispatch.
type ISourceAccountOverdraftContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// IsSourceAccountOverdraftContext differentiates from other interfaces.
	IsSourceAccountOverdraftContext()
}

type SourceAccountOverdraftContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptySourceAccountOverdraftContext() *SourceAccountOverdraftContext {
	_ = "STUB: not implemented"
	return nil
}

func (*SourceAccountOverdraftContext) IsSourceAccountOverdraftContext() {
	_ = "STUB: not implemented"
	return
}

func NewSourceAccountOverdraftContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SourceAccountOverdraftContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SourceAccountOverdraftContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *SourceAccountOverdraftContext) CopyFrom(ctx *SourceAccountOverdraftContext) {
	_ = "STUB: not implemented"
	return
}

func (s *SourceAccountOverdraftContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SourceAccountOverdraftContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

type SrcAccountOverdraftSpecificContext struct {
	*SourceAccountOverdraftContext
	specific IExpressionContext
}

func NewSrcAccountOverdraftSpecificContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SrcAccountOverdraftSpecificContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SrcAccountOverdraftSpecificContext) GetSpecific() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SrcAccountOverdraftSpecificContext) SetSpecific(v IExpressionContext) {
	_ = "STUB: not implemented"
	return
}

func (s *SrcAccountOverdraftSpecificContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SrcAccountOverdraftSpecificContext) Expression() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SrcAccountOverdraftSpecificContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *SrcAccountOverdraftSpecificContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type SrcAccountOverdraftUnboundedContext struct {
	*SourceAccountOverdraftContext
}

func NewSrcAccountOverdraftUnboundedContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SrcAccountOverdraftUnboundedContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SrcAccountOverdraftUnboundedContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SrcAccountOverdraftUnboundedContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *SrcAccountOverdraftUnboundedContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) SourceAccountOverdraft() (localctx ISourceAccountOverdraftContext) {
	_ = "STUB: not implemented"
	return *new(ISourceAccountOverdraftContext)
}

// ISourceAccountContext is an interface to support dynamic dispatch.
type ISourceAccountContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetAccount returns the account rule contexts.
	GetAccount() IExpressionContext

	// GetOverdraft returns the overdraft rule contexts.
	GetOverdraft() ISourceAccountOverdraftContext

	// SetAccount sets the account rule contexts.
	SetAccount(IExpressionContext)

	// SetOverdraft sets the overdraft rule contexts.
	SetOverdraft(ISourceAccountOverdraftContext)

	// IsSourceAccountContext differentiates from other interfaces.
	IsSourceAccountContext()
}

type SourceAccountContext struct {
	*antlr.BaseParserRuleContext
	parser    antlr.Parser
	account   IExpressionContext
	overdraft ISourceAccountOverdraftContext
}

func NewEmptySourceAccountContext() *SourceAccountContext { _ = "STUB: not implemented"; return nil }

func (*SourceAccountContext) IsSourceAccountContext() { _ = "STUB: not implemented"; return }

func NewSourceAccountContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SourceAccountContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SourceAccountContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *SourceAccountContext) GetAccount() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SourceAccountContext) GetOverdraft() ISourceAccountOverdraftContext {
	_ = "STUB: not implemented"
	return *new(ISourceAccountOverdraftContext)
}

func (s *SourceAccountContext) SetAccount(v IExpressionContext) { _ = "STUB: not implemented"; return }

func (s *SourceAccountContext) SetOverdraft(v ISourceAccountOverdraftContext) {
	_ = "STUB: not implemented"
	return
}

func (s *SourceAccountContext) Expression() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SourceAccountContext) SourceAccountOverdraft() ISourceAccountOverdraftContext {
	_ = "STUB: not implemented"
	return *new(ISourceAccountOverdraftContext)
}

func (s *SourceAccountContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SourceAccountContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *SourceAccountContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *SourceAccountContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) SourceAccount() (localctx ISourceAccountContext) {
	_ = "STUB: not implemented"
	return *new(ISourceAccountContext)
}

// ISourceInOrderContext is an interface to support dynamic dispatch.
type ISourceInOrderContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Get_source returns the _source rule contexts.
	Get_source() ISourceContext

	// Set_source sets the _source rule contexts.
	Set_source(ISourceContext)

	// GetSources returns the sources rule context list.
	GetSources() []ISourceContext

	// SetSources sets the sources rule context list.
	SetSources([]ISourceContext)

	// IsSourceInOrderContext differentiates from other interfaces.
	IsSourceInOrderContext()
}

type SourceInOrderContext struct {
	*antlr.BaseParserRuleContext
	parser  antlr.Parser
	_source ISourceContext
	sources []ISourceContext
}

func NewEmptySourceInOrderContext() *SourceInOrderContext { _ = "STUB: not implemented"; return nil }

func (*SourceInOrderContext) IsSourceInOrderContext() { _ = "STUB: not implemented"; return }

func NewSourceInOrderContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SourceInOrderContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SourceInOrderContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *SourceInOrderContext) Get_source() ISourceContext {
	_ = "STUB: not implemented"
	return *new(ISourceContext)
}

func (s *SourceInOrderContext) Set_source(v ISourceContext) { _ = "STUB: not implemented"; return }

func (s *SourceInOrderContext) GetSources() []ISourceContext { _ = "STUB: not implemented"; return nil }

func (s *SourceInOrderContext) SetSources(v []ISourceContext) { _ = "STUB: not implemented"; return }

func (s *SourceInOrderContext) LBRACE() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SourceInOrderContext) AllNEWLINE() []antlr.TerminalNode {
	_ = "STUB: not implemented"
	return nil
}

func (s *SourceInOrderContext) NEWLINE(i int) antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SourceInOrderContext) RBRACE() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SourceInOrderContext) AllSource() []ISourceContext { _ = "STUB: not implemented"; return nil }

func (s *SourceInOrderContext) Source(i int) ISourceContext {
	_ = "STUB: not implemented"
	return *new(ISourceContext)
}

func (s *SourceInOrderContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SourceInOrderContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *SourceInOrderContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *SourceInOrderContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) SourceInOrder() (localctx ISourceInOrderContext) {
	_ = "STUB: not implemented"
	return *new(ISourceInOrderContext)
}

// ISourceMaxedContext is an interface to support dynamic dispatch.
type ISourceMaxedContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetMax returns the max rule contexts.
	GetMax() IExpressionContext

	// GetSrc returns the src rule contexts.
	GetSrc() ISourceContext

	// SetMax sets the max rule contexts.
	SetMax(IExpressionContext)

	// SetSrc sets the src rule contexts.
	SetSrc(ISourceContext)

	// IsSourceMaxedContext differentiates from other interfaces.
	IsSourceMaxedContext()
}

type SourceMaxedContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
	max    IExpressionContext
	src    ISourceContext
}

func NewEmptySourceMaxedContext() *SourceMaxedContext { _ = "STUB: not implemented"; return nil }

func (*SourceMaxedContext) IsSourceMaxedContext() { _ = "STUB: not implemented"; return }

func NewSourceMaxedContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SourceMaxedContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SourceMaxedContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *SourceMaxedContext) GetMax() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SourceMaxedContext) GetSrc() ISourceContext {
	_ = "STUB: not implemented"
	return *new(ISourceContext)
}

func (s *SourceMaxedContext) SetMax(v IExpressionContext) { _ = "STUB: not implemented"; return }

func (s *SourceMaxedContext) SetSrc(v ISourceContext) { _ = "STUB: not implemented"; return }

func (s *SourceMaxedContext) MAX() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SourceMaxedContext) FROM() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SourceMaxedContext) Expression() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SourceMaxedContext) Source() ISourceContext {
	_ = "STUB: not implemented"
	return *new(ISourceContext)
}

func (s *SourceMaxedContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SourceMaxedContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *SourceMaxedContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *SourceMaxedContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) SourceMaxed() (localctx ISourceMaxedContext) {
	_ = "STUB: not implemented"
	return *new(ISourceMaxedContext)
}

// ISourceContext is an interface to support dynamic dispatch.
type ISourceContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// IsSourceContext differentiates from other interfaces.
	IsSourceContext()
}

type SourceContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptySourceContext() *SourceContext { _ = "STUB: not implemented"; return nil }

func (*SourceContext) IsSourceContext() { _ = "STUB: not implemented"; return }

func NewSourceContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SourceContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SourceContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *SourceContext) CopyFrom(ctx *SourceContext) { _ = "STUB: not implemented"; return }

func (s *SourceContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SourceContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

type SrcAccountContext struct {
	*SourceContext
}

func NewSrcAccountContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SrcAccountContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SrcAccountContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SrcAccountContext) SourceAccount() ISourceAccountContext {
	_ = "STUB: not implemented"
	return *new(ISourceAccountContext)
}

func (s *SrcAccountContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *SrcAccountContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type SrcMaxedContext struct {
	*SourceContext
}

func NewSrcMaxedContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SrcMaxedContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SrcMaxedContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SrcMaxedContext) SourceMaxed() ISourceMaxedContext {
	_ = "STUB: not implemented"
	return *new(ISourceMaxedContext)
}

func (s *SrcMaxedContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *SrcMaxedContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type SrcInOrderContext struct {
	*SourceContext
}

func NewSrcInOrderContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SrcInOrderContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SrcInOrderContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SrcInOrderContext) SourceInOrder() ISourceInOrderContext {
	_ = "STUB: not implemented"
	return *new(ISourceInOrderContext)
}

func (s *SrcInOrderContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *SrcInOrderContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) Source() (localctx ISourceContext) {
	_ = "STUB: not implemented"
	return *new(ISourceContext)
}

// ISourceAllotmentContext is an interface to support dynamic dispatch.
type ISourceAllotmentContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Get_allotmentPortion returns the _allotmentPortion rule contexts.
	Get_allotmentPortion() IAllotmentPortionContext

	// Get_source returns the _source rule contexts.
	Get_source() ISourceContext

	// Set_allotmentPortion sets the _allotmentPortion rule contexts.
	Set_allotmentPortion(IAllotmentPortionContext)

	// Set_source sets the _source rule contexts.
	Set_source(ISourceContext)

	// GetPortions returns the portions rule context list.
	GetPortions() []IAllotmentPortionContext

	// GetSources returns the sources rule context list.
	GetSources() []ISourceContext

	// SetPortions sets the portions rule context list.
	SetPortions([]IAllotmentPortionContext)

	// SetSources sets the sources rule context list.
	SetSources([]ISourceContext)

	// IsSourceAllotmentContext differentiates from other interfaces.
	IsSourceAllotmentContext()
}

type SourceAllotmentContext struct {
	*antlr.BaseParserRuleContext
	parser            antlr.Parser
	_allotmentPortion IAllotmentPortionContext
	portions          []IAllotmentPortionContext
	_source           ISourceContext
	sources           []ISourceContext
}

func NewEmptySourceAllotmentContext() *SourceAllotmentContext {
	_ = "STUB: not implemented"
	return nil
}

func (*SourceAllotmentContext) IsSourceAllotmentContext() { _ = "STUB: not implemented"; return }

func NewSourceAllotmentContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SourceAllotmentContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SourceAllotmentContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *SourceAllotmentContext) Get_allotmentPortion() IAllotmentPortionContext {
	_ = "STUB: not implemented"
	return *new(IAllotmentPortionContext)
}

func (s *SourceAllotmentContext) Get_source() ISourceContext {
	_ = "STUB: not implemented"
	return *new(ISourceContext)
}

func (s *SourceAllotmentContext) Set_allotmentPortion(v IAllotmentPortionContext) {
	_ = "STUB: not implemented"
	return
}

func (s *SourceAllotmentContext) Set_source(v ISourceContext) { _ = "STUB: not implemented"; return }

func (s *SourceAllotmentContext) GetPortions() []IAllotmentPortionContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SourceAllotmentContext) GetSources() []ISourceContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SourceAllotmentContext) SetPortions(v []IAllotmentPortionContext) {
	_ = "STUB: not implemented"
	return
}

func (s *SourceAllotmentContext) SetSources(v []ISourceContext) { _ = "STUB: not implemented"; return }

func (s *SourceAllotmentContext) LBRACE() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SourceAllotmentContext) AllNEWLINE() []antlr.TerminalNode {
	_ = "STUB: not implemented"
	return nil
}

func (s *SourceAllotmentContext) NEWLINE(i int) antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SourceAllotmentContext) RBRACE() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SourceAllotmentContext) AllFROM() []antlr.TerminalNode {
	_ = "STUB: not implemented"
	return nil
}

func (s *SourceAllotmentContext) FROM(i int) antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SourceAllotmentContext) AllAllotmentPortion() []IAllotmentPortionContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SourceAllotmentContext) AllotmentPortion(i int) IAllotmentPortionContext {
	_ = "STUB: not implemented"
	return *new(IAllotmentPortionContext)
}

func (s *SourceAllotmentContext) AllSource() []ISourceContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SourceAllotmentContext) Source(i int) ISourceContext {
	_ = "STUB: not implemented"
	return *new(ISourceContext)
}

func (s *SourceAllotmentContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SourceAllotmentContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *SourceAllotmentContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *SourceAllotmentContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) SourceAllotment() (localctx ISourceAllotmentContext) {
	_ = "STUB: not implemented"
	return *new(ISourceAllotmentContext)
}

// IValueAwareSourceContext is an interface to support dynamic dispatch.
type IValueAwareSourceContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// IsValueAwareSourceContext differentiates from other interfaces.
	IsValueAwareSourceContext()
}

type ValueAwareSourceContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyValueAwareSourceContext() *ValueAwareSourceContext {
	_ = "STUB: not implemented"
	return nil
}

func (*ValueAwareSourceContext) IsValueAwareSourceContext() { _ = "STUB: not implemented"; return }

func NewValueAwareSourceContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ValueAwareSourceContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *ValueAwareSourceContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *ValueAwareSourceContext) CopyFrom(ctx *ValueAwareSourceContext) {
	_ = "STUB: not implemented"
	return
}

func (s *ValueAwareSourceContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *ValueAwareSourceContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

type SrcContext struct {
	*ValueAwareSourceContext
}

func NewSrcContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SrcContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SrcContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SrcContext) Source() ISourceContext {
	_ = "STUB: not implemented"
	return *new(ISourceContext)
}

func (s *SrcContext) EnterRule(listener antlr.ParseTreeListener) { _ = "STUB: not implemented"; return }

func (s *SrcContext) ExitRule(listener antlr.ParseTreeListener) { _ = "STUB: not implemented"; return }

type SrcAllotmentContext struct {
	*ValueAwareSourceContext
}

func NewSrcAllotmentContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SrcAllotmentContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SrcAllotmentContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SrcAllotmentContext) SourceAllotment() ISourceAllotmentContext {
	_ = "STUB: not implemented"
	return *new(ISourceAllotmentContext)
}

func (s *SrcAllotmentContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *SrcAllotmentContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) ValueAwareSource() (localctx IValueAwareSourceContext) {
	_ = "STUB: not implemented"
	return *new(IValueAwareSourceContext)
}

// IStatementContext is an interface to support dynamic dispatch.
type IStatementContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// IsStatementContext differentiates from other interfaces.
	IsStatementContext()
}

type StatementContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyStatementContext() *StatementContext { _ = "STUB: not implemented"; return nil }

func (*StatementContext) IsStatementContext() { _ = "STUB: not implemented"; return }

func NewStatementContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *StatementContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *StatementContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *StatementContext) CopyFrom(ctx *StatementContext) { _ = "STUB: not implemented"; return }

func (s *StatementContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *StatementContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

type PrintContext struct {
	*StatementContext
	expr IExpressionContext
}

func NewPrintContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PrintContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *PrintContext) GetExpr() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *PrintContext) SetExpr(v IExpressionContext) { _ = "STUB: not implemented"; return }

func (s *PrintContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *PrintContext) PRINT() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *PrintContext) Expression() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *PrintContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *PrintContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type SaveFromAccountContext struct {
	*StatementContext
	mon    IExpressionContext
	monAll IMonetaryAllContext
	acc    IExpressionContext
}

func NewSaveFromAccountContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SaveFromAccountContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SaveFromAccountContext) GetMon() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SaveFromAccountContext) GetMonAll() IMonetaryAllContext {
	_ = "STUB: not implemented"
	return *new(IMonetaryAllContext)
}

func (s *SaveFromAccountContext) GetAcc() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SaveFromAccountContext) SetMon(v IExpressionContext) { _ = "STUB: not implemented"; return }

func (s *SaveFromAccountContext) SetMonAll(v IMonetaryAllContext) {
	_ = "STUB: not implemented"
	return
}

func (s *SaveFromAccountContext) SetAcc(v IExpressionContext) { _ = "STUB: not implemented"; return }

func (s *SaveFromAccountContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SaveFromAccountContext) SAVE() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SaveFromAccountContext) FROM() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SaveFromAccountContext) AllExpression() []IExpressionContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SaveFromAccountContext) Expression(i int) IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SaveFromAccountContext) MonetaryAll() IMonetaryAllContext {
	_ = "STUB: not implemented"
	return *new(IMonetaryAllContext)
}

func (s *SaveFromAccountContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *SaveFromAccountContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type SetTxMetaContext struct {
	*StatementContext
	key   antlr.Token
	value IExpressionContext
}

func NewSetTxMetaContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SetTxMetaContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SetTxMetaContext) GetKey() antlr.Token {
	_ = "STUB: not implemented"
	return *new(antlr.Token)
}

func (s *SetTxMetaContext) SetKey(v antlr.Token) { _ = "STUB: not implemented"; return }

func (s *SetTxMetaContext) GetValue() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SetTxMetaContext) SetValue(v IExpressionContext) { _ = "STUB: not implemented"; return }

func (s *SetTxMetaContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SetTxMetaContext) SET_TX_META() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SetTxMetaContext) LPAREN() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SetTxMetaContext) RPAREN() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SetTxMetaContext) STRING() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SetTxMetaContext) Expression() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SetTxMetaContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *SetTxMetaContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type SetAccountMetaContext struct {
	*StatementContext
	acc   IExpressionContext
	key   antlr.Token
	value IExpressionContext
}

func NewSetAccountMetaContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SetAccountMetaContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SetAccountMetaContext) GetKey() antlr.Token {
	_ = "STUB: not implemented"
	return *new(antlr.Token)
}

func (s *SetAccountMetaContext) SetKey(v antlr.Token) { _ = "STUB: not implemented"; return }

func (s *SetAccountMetaContext) GetAcc() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SetAccountMetaContext) GetValue() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SetAccountMetaContext) SetAcc(v IExpressionContext) { _ = "STUB: not implemented"; return }

func (s *SetAccountMetaContext) SetValue(v IExpressionContext) { _ = "STUB: not implemented"; return }

func (s *SetAccountMetaContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SetAccountMetaContext) SET_ACCOUNT_META() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SetAccountMetaContext) LPAREN() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SetAccountMetaContext) RPAREN() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SetAccountMetaContext) AllExpression() []IExpressionContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SetAccountMetaContext) Expression(i int) IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SetAccountMetaContext) STRING() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SetAccountMetaContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *SetAccountMetaContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type FailContext struct {
	*StatementContext
}

func NewFailContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *FailContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *FailContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *FailContext) FAIL() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *FailContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *FailContext) ExitRule(listener antlr.ParseTreeListener) { _ = "STUB: not implemented"; return }

type SendContext struct {
	*StatementContext
	mon    IExpressionContext
	monAll IMonetaryAllContext
	src    IValueAwareSourceContext
	dest   IDestinationContext
}

func NewSendContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SendContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *SendContext) GetMon() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SendContext) GetMonAll() IMonetaryAllContext {
	_ = "STUB: not implemented"
	return *new(IMonetaryAllContext)
}

func (s *SendContext) GetSrc() IValueAwareSourceContext {
	_ = "STUB: not implemented"
	return *new(IValueAwareSourceContext)
}

func (s *SendContext) GetDest() IDestinationContext {
	_ = "STUB: not implemented"
	return *new(IDestinationContext)
}

func (s *SendContext) SetMon(v IExpressionContext) { _ = "STUB: not implemented"; return }

func (s *SendContext) SetMonAll(v IMonetaryAllContext) { _ = "STUB: not implemented"; return }

func (s *SendContext) SetSrc(v IValueAwareSourceContext) { _ = "STUB: not implemented"; return }

func (s *SendContext) SetDest(v IDestinationContext) { _ = "STUB: not implemented"; return }

func (s *SendContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *SendContext) SEND() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SendContext) LPAREN() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SendContext) AllNEWLINE() []antlr.TerminalNode { _ = "STUB: not implemented"; return nil }

func (s *SendContext) NEWLINE(i int) antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SendContext) RPAREN() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SendContext) SOURCE() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SendContext) AllEQ() []antlr.TerminalNode { _ = "STUB: not implemented"; return nil }

func (s *SendContext) EQ(i int) antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SendContext) DESTINATION() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *SendContext) Expression() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *SendContext) MonetaryAll() IMonetaryAllContext {
	_ = "STUB: not implemented"
	return *new(IMonetaryAllContext)
}

func (s *SendContext) ValueAwareSource() IValueAwareSourceContext {
	_ = "STUB: not implemented"
	return *new(IValueAwareSourceContext)
}

func (s *SendContext) Destination() IDestinationContext {
	_ = "STUB: not implemented"
	return *new(IDestinationContext)
}

func (s *SendContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *SendContext) ExitRule(listener antlr.ParseTreeListener) { _ = "STUB: not implemented"; return }

func (p *NumScriptParser) Statement() (localctx IStatementContext) {
	_ = "STUB: not implemented"
	return *new(IStatementContext)
}

// IType_Context is an interface to support dynamic dispatch.
type IType_Context interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// IsType_Context differentiates from other interfaces.
	IsType_Context()
}

type Type_Context struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyType_Context() *Type_Context { _ = "STUB: not implemented"; return nil }

func (*Type_Context) IsType_Context() { _ = "STUB: not implemented"; return }

func NewType_Context(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *Type_Context {
	_ = "STUB: not implemented"
	return nil
}

func (s *Type_Context) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *Type_Context) TY_ACCOUNT() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *Type_Context) TY_ASSET() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *Type_Context) TY_NUMBER() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *Type_Context) TY_STRING() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *Type_Context) TY_MONETARY() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *Type_Context) TY_PORTION() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *Type_Context) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *Type_Context) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *Type_Context) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *Type_Context) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) Type_() (localctx IType_Context) {
	_ = "STUB: not implemented"
	return *new(IType_Context)
}

// IOriginContext is an interface to support dynamic dispatch.
type IOriginContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// IsOriginContext differentiates from other interfaces.
	IsOriginContext()
}

type OriginContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyOriginContext() *OriginContext { _ = "STUB: not implemented"; return nil }

func (*OriginContext) IsOriginContext() { _ = "STUB: not implemented"; return }

func NewOriginContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *OriginContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *OriginContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *OriginContext) CopyFrom(ctx *OriginContext) { _ = "STUB: not implemented"; return }

func (s *OriginContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *OriginContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

type OriginAccountBalanceContext struct {
	*OriginContext
	account IExpressionContext
	asset   IExpressionContext
}

func NewOriginAccountBalanceContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *OriginAccountBalanceContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *OriginAccountBalanceContext) GetAccount() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *OriginAccountBalanceContext) GetAsset() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *OriginAccountBalanceContext) SetAccount(v IExpressionContext) {
	_ = "STUB: not implemented"
	return
}

func (s *OriginAccountBalanceContext) SetAsset(v IExpressionContext) {
	_ = "STUB: not implemented"
	return
}

func (s *OriginAccountBalanceContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *OriginAccountBalanceContext) BALANCE() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *OriginAccountBalanceContext) LPAREN() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *OriginAccountBalanceContext) RPAREN() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *OriginAccountBalanceContext) AllExpression() []IExpressionContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *OriginAccountBalanceContext) Expression(i int) IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *OriginAccountBalanceContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *OriginAccountBalanceContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

type OriginAccountMetaContext struct {
	*OriginContext
	account IExpressionContext
	key     antlr.Token
}

func NewOriginAccountMetaContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *OriginAccountMetaContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *OriginAccountMetaContext) GetKey() antlr.Token {
	_ = "STUB: not implemented"
	return *new(antlr.Token)
}

func (s *OriginAccountMetaContext) SetKey(v antlr.Token) { _ = "STUB: not implemented"; return }

func (s *OriginAccountMetaContext) GetAccount() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *OriginAccountMetaContext) SetAccount(v IExpressionContext) {
	_ = "STUB: not implemented"
	return
}

func (s *OriginAccountMetaContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *OriginAccountMetaContext) META() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *OriginAccountMetaContext) LPAREN() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *OriginAccountMetaContext) RPAREN() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *OriginAccountMetaContext) Expression() IExpressionContext {
	_ = "STUB: not implemented"
	return *new(IExpressionContext)
}

func (s *OriginAccountMetaContext) STRING() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *OriginAccountMetaContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *OriginAccountMetaContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) Origin() (localctx IOriginContext) {
	_ = "STUB: not implemented"
	return *new(IOriginContext)
}

// IVarDeclContext is an interface to support dynamic dispatch.
type IVarDeclContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetTy returns the ty rule contexts.
	GetTy() IType_Context

	// GetName returns the name rule contexts.
	GetName() IVariableContext

	// GetOrig returns the orig rule contexts.
	GetOrig() IOriginContext

	// SetTy sets the ty rule contexts.
	SetTy(IType_Context)

	// SetName sets the name rule contexts.
	SetName(IVariableContext)

	// SetOrig sets the orig rule contexts.
	SetOrig(IOriginContext)

	// IsVarDeclContext differentiates from other interfaces.
	IsVarDeclContext()
}

type VarDeclContext struct {
	*antlr.BaseParserRuleContext
	parser antlr.Parser
	ty     IType_Context
	name   IVariableContext
	orig   IOriginContext
}

func NewEmptyVarDeclContext() *VarDeclContext { _ = "STUB: not implemented"; return nil }

func (*VarDeclContext) IsVarDeclContext() { _ = "STUB: not implemented"; return }

func NewVarDeclContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *VarDeclContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *VarDeclContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *VarDeclContext) GetTy() IType_Context {
	_ = "STUB: not implemented"
	return *new(IType_Context)
}

func (s *VarDeclContext) GetName() IVariableContext {
	_ = "STUB: not implemented"
	return *new(IVariableContext)
}

func (s *VarDeclContext) GetOrig() IOriginContext {
	_ = "STUB: not implemented"
	return *new(IOriginContext)
}

func (s *VarDeclContext) SetTy(v IType_Context) { _ = "STUB: not implemented"; return }

func (s *VarDeclContext) SetName(v IVariableContext) { _ = "STUB: not implemented"; return }

func (s *VarDeclContext) SetOrig(v IOriginContext) { _ = "STUB: not implemented"; return }

func (s *VarDeclContext) Type_() IType_Context {
	_ = "STUB: not implemented"
	return *new(IType_Context)
}

func (s *VarDeclContext) Variable() IVariableContext {
	_ = "STUB: not implemented"
	return *new(IVariableContext)
}

func (s *VarDeclContext) EQ() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *VarDeclContext) Origin() IOriginContext {
	_ = "STUB: not implemented"
	return *new(IOriginContext)
}

func (s *VarDeclContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *VarDeclContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *VarDeclContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *VarDeclContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) VarDecl() (localctx IVarDeclContext) {
	_ = "STUB: not implemented"
	return *new(IVarDeclContext)
}

// IVarListDeclContext is an interface to support dynamic dispatch.
type IVarListDeclContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Get_varDecl returns the _varDecl rule contexts.
	Get_varDecl() IVarDeclContext

	// Set_varDecl sets the _varDecl rule contexts.
	Set_varDecl(IVarDeclContext)

	// GetV returns the v rule context list.
	GetV() []IVarDeclContext

	// SetV sets the v rule context list.
	SetV([]IVarDeclContext)

	// IsVarListDeclContext differentiates from other interfaces.
	IsVarListDeclContext()
}

type VarListDeclContext struct {
	*antlr.BaseParserRuleContext
	parser   antlr.Parser
	_varDecl IVarDeclContext
	v        []IVarDeclContext
}

func NewEmptyVarListDeclContext() *VarListDeclContext { _ = "STUB: not implemented"; return nil }

func (*VarListDeclContext) IsVarListDeclContext() { _ = "STUB: not implemented"; return }

func NewVarListDeclContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *VarListDeclContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *VarListDeclContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *VarListDeclContext) Get_varDecl() IVarDeclContext {
	_ = "STUB: not implemented"
	return *new(IVarDeclContext)
}

func (s *VarListDeclContext) Set_varDecl(v IVarDeclContext) { _ = "STUB: not implemented"; return }

func (s *VarListDeclContext) GetV() []IVarDeclContext { _ = "STUB: not implemented"; return nil }

func (s *VarListDeclContext) SetV(v []IVarDeclContext) { _ = "STUB: not implemented"; return }

func (s *VarListDeclContext) VARS() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *VarListDeclContext) LBRACE() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *VarListDeclContext) AllNEWLINE() []antlr.TerminalNode {
	_ = "STUB: not implemented"
	return nil
}

func (s *VarListDeclContext) NEWLINE(i int) antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *VarListDeclContext) RBRACE() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *VarListDeclContext) AllVarDecl() []IVarDeclContext { _ = "STUB: not implemented"; return nil }

func (s *VarListDeclContext) VarDecl(i int) IVarDeclContext {
	_ = "STUB: not implemented"
	return *new(IVarDeclContext)
}

func (s *VarListDeclContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *VarListDeclContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *VarListDeclContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *VarListDeclContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) VarListDecl() (localctx IVarListDeclContext) {
	_ = "STUB: not implemented"
	return *new(IVarListDeclContext)
}

// IScriptContext is an interface to support dynamic dispatch.
type IScriptContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetVars returns the vars rule contexts.
	GetVars() IVarListDeclContext

	// Get_statement returns the _statement rule contexts.
	Get_statement() IStatementContext

	// SetVars sets the vars rule contexts.
	SetVars(IVarListDeclContext)

	// Set_statement sets the _statement rule contexts.
	Set_statement(IStatementContext)

	// GetStmts returns the stmts rule context list.
	GetStmts() []IStatementContext

	// SetStmts sets the stmts rule context list.
	SetStmts([]IStatementContext)

	// IsScriptContext differentiates from other interfaces.
	IsScriptContext()
}

type ScriptContext struct {
	*antlr.BaseParserRuleContext
	parser     antlr.Parser
	vars       IVarListDeclContext
	_statement IStatementContext
	stmts      []IStatementContext
}

func NewEmptyScriptContext() *ScriptContext { _ = "STUB: not implemented"; return nil }

func (*ScriptContext) IsScriptContext() { _ = "STUB: not implemented"; return }

func NewScriptContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ScriptContext {
	_ = "STUB: not implemented"
	return nil
}

func (s *ScriptContext) GetParser() antlr.Parser {
	_ = "STUB: not implemented"
	return *new(antlr.Parser)
}

func (s *ScriptContext) GetVars() IVarListDeclContext {
	_ = "STUB: not implemented"
	return *new(IVarListDeclContext)
}

func (s *ScriptContext) Get_statement() IStatementContext {
	_ = "STUB: not implemented"
	return *new(IStatementContext)
}

func (s *ScriptContext) SetVars(v IVarListDeclContext) { _ = "STUB: not implemented"; return }

func (s *ScriptContext) Set_statement(v IStatementContext) { _ = "STUB: not implemented"; return }

func (s *ScriptContext) GetStmts() []IStatementContext { _ = "STUB: not implemented"; return nil }

func (s *ScriptContext) SetStmts(v []IStatementContext) { _ = "STUB: not implemented"; return }

func (s *ScriptContext) EOF() antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *ScriptContext) AllStatement() []IStatementContext { _ = "STUB: not implemented"; return nil }

func (s *ScriptContext) Statement(i int) IStatementContext {
	_ = "STUB: not implemented"
	return *new(IStatementContext)
}

func (s *ScriptContext) AllNEWLINE() []antlr.TerminalNode { _ = "STUB: not implemented"; return nil }

func (s *ScriptContext) NEWLINE(i int) antlr.TerminalNode {
	_ = "STUB: not implemented"
	return *new(antlr.TerminalNode)
}

func (s *ScriptContext) VarListDecl() IVarListDeclContext {
	_ = "STUB: not implemented"
	return *new(IVarListDeclContext)
}

func (s *ScriptContext) GetRuleContext() antlr.RuleContext {
	_ = "STUB: not implemented"
	return *new(antlr.RuleContext)
}

func (s *ScriptContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	_ = "STUB: not implemented"
	return ""
}

func (s *ScriptContext) EnterRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (s *ScriptContext) ExitRule(listener antlr.ParseTreeListener) {
	_ = "STUB: not implemented"
	return
}

func (p *NumScriptParser) Script() (localctx IScriptContext) {
	_ = "STUB: not implemented"
	return *new(IScriptContext)
}

func (p *NumScriptParser) Sempred(localctx antlr.RuleContext, ruleIndex, predIndex int) bool {
	_ = "STUB: not implemented"
	return false
}

func (p *NumScriptParser) Expression_Sempred(localctx antlr.RuleContext, predIndex int) bool {
	_ = "STUB: not implemented"
	return false
}
