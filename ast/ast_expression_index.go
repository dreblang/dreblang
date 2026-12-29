package ast

import (
	"bytes"

	"github.com/dreblang/dreblang/token"
)

type IndexExpression struct {
	Token      token.Token // The [ token
	Left       Expression
	Index      Expression
	HasUpper   bool
	IndexUpper Expression
	HasSkip    bool
	IndexSkip  Expression
}

func (ie *IndexExpression) expressionNode()      {}
func (ie *IndexExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *IndexExpression) String() string {
	var out bytes.Buffer

	out.WriteString(token.LeftParen)
	out.WriteString(ie.Left.String())
	out.WriteString(token.LeftBracket)
	// Any of the three parts may be left out, as in a[,2]
	if ie.Index != nil {
		out.WriteString(ie.Index.String())
	}
	if ie.HasUpper {
		out.WriteString(token.Comma)
		if ie.IndexUpper != nil {
			out.WriteString(ie.IndexUpper.String())
		}
	}
	if ie.HasSkip {
		out.WriteString(token.Comma)
		if ie.IndexSkip != nil {
			out.WriteString(ie.IndexSkip.String())
		}
	}
	out.WriteString(token.RightBracket)
	out.WriteString(token.RightParen)

	return out.String()
}
