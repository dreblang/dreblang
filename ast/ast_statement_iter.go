package ast

import (
	"fmt"
	"sync/atomic"

	"github.com/dreblang/dreblang/token"
)

type IterStatement struct {
	Token      token.Token // the token.Let token
	Identifier *Identifier
	Expression Expression
	Statements *BlockStatement
}

func (is *IterStatement) statementNode()       {}
func (ls *IterStatement) TokenLiteral() string { return ls.Token.Literal }
func (ls *IterStatement) String() string {
	return ""
}

// iterCount numbers the hidden variables of each iter statement
var iterCount atomic.Int64

func (is *IterStatement) ConvertToLoop() []Statement {
	stmts := []Statement{}

	// `$` cannot appear in source, so these can't clash with the program's names
	n := iterCount.Add(1)
	identName := fmt.Sprintf("$index%d", n)
	ident := &Identifier{Value: identName}
	sequence := &Identifier{Value: fmt.Sprintf("$sequence%d", n)}

	// The sequence expression is evaluated once
	stmts = append(stmts, &LetStatement{
		Token: token.Token{Type: token.Let},
		Name:  sequence,
		Value: is.Expression,
	})

	stmt1 := &LetStatement{
		Token: token.Token{Type: token.Let},
		Name:  ident,
		Value: &IntegerLiteral{
			Token: token.Token{Type: token.Int, Literal: "0"},
			Value: 0,
		},
	}

	consequence := []Statement{}
	consequence = append(
		consequence,
		&LetStatement{
			Name: is.Identifier,
			Value: &IndexExpression{
				Left:     sequence,
				Index:    ident,
				HasSkip:  false,
				HasUpper: false,
			},
		},
	)
	consequence = append(consequence, is.Statements.Statements...)
	consequence = append(
		consequence,
		&LetStatement{
			Name: ident,
			Value: &InfixExpression{
				Left:     ident,
				Operator: token.Plus,
				Right: &IntegerLiteral{
					Token: token.Token{Type: token.Int, Literal: "1"},
					Value: 1,
				},
			},
		},
	)

	stmt2 := &ExpressionStatement{
		Expression: &LoopExpression{
			Token: token.Token{Type: token.Loop},
			Condition: &InfixExpression{
				Left:     &Identifier{Value: identName},
				Operator: token.LessThan,
				Right: &CallExpression{
					Function:  &Identifier{Value: "$len"},
					Arguments: []Expression{sequence},
				},
			},
			Consequence: &BlockStatement{
				Statements: consequence,
			},
		},
	}

	stmts = append(stmts, stmt1)
	stmts = append(stmts, stmt2)

	return stmts
}
