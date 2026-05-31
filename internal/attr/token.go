package attr

import "fmt"

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
}

const (
	TokenIllegal = "ILLEGAL"
	TokenEOF     = "EOF"

	// Operators
	TokenNot = "!"
	TokenAnd = "+"
	TokenOr  = ","

	TokenAttribute = "ATTRIBUTE"

	// Attribute Keywords
	TokenArchive           = "ARCHIVE"
	TokenCompressed        = "COMPRESSED"
	TokenDevice            = "DEVICE"
	TokenDirectory         = "DIRECTORY"
	TokenEncrypted         = "ENCRYPTED"
	TokenHidden            = "HIDDEN"
	TokenIntegrityStream   = "INTEGRITYSTREAM"
	TokenNormal            = "NORMAL"
	TokenNoScrubData       = "NOSCRUBDATA"
	TokenNotContentIndexed = "NOTCONTENTINDEXED"
	TokenOffline           = "OFFLINE"
	TokenReadOnly          = "READONLY"
	TokenReparsePoint      = "REPARSEPOINT"
	TokenSparseFile        = "SPARSEFILE"
	TokenSystem            = "SYSTEM"
	TokenTemporary         = "TEMPORARY"
)

var attributeKeywords = map[string]TokenType{
	"ARCHIVE":           TokenArchive,
	"COMPRESSED":        TokenCompressed,
	"DEVICE":            TokenDevice,
	"DIRECTORY":         TokenDirectory,
	"ENCRYPTED":         TokenEncrypted,
	"HIDDEN":            TokenHidden,
	"INTEGRITYSTREAM":   TokenIntegrityStream,
	"NORMAL":            TokenNormal,
	"NOSCRUBDATA":       TokenNoScrubData,
	"NOTCONTENTINDEXED": TokenNotContentIndexed,
	"OFFLINE":           TokenOffline,
	"READONLY":          TokenReadOnly,
	"REPARSEPOINT":      TokenReparsePoint,
	"SPARSEFILE":        TokenSparseFile,
	"SYSTEM":            TokenSystem,
	"TEMPORARY":         TokenTemporary,
}

func LookupKeyword(attr string) (TokenType, error) {
	if tok, ok := attributeKeywords[attr]; ok {
		return tok, nil
	}

	return TokenType(""), fmt.Errorf("%q is not on the list of valid attribute", attr)
}
