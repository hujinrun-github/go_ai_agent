// Package builtin 提供内置工具实现
package builtin

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"

	"github.com/go-ai-agent/helloagents/pkg/core"
)

// CalculatorTool 计算器工具
type CalculatorTool struct {
	*core.BaseTool
}

// NewCalculatorTool 创建计算器工具
func NewCalculatorTool() *CalculatorTool {
	tool := &CalculatorTool{
		BaseTool: &core.BaseTool{
			Name:        "calculator",
			Description: "执行数学计算。支持加减乘除、括号和基本数学运算。",
			Parameters: core.ToolParameters{
				Type: "object",
				Properties: map[string]core.ParameterProperty{
					"expression": {
						Type:        "string",
						Description: "要计算的数学表达式，如 '2 + 3 * 4' 或 '(10 - 5) / 2'",
					},
				},
				Required: []string{"expression"},
			},
		},
	}
	tool.ExecuteFunc = tool.calculate
	return tool
}

// calculate 执行计算
func (t *CalculatorTool) calculate(ctx context.Context, args map[string]interface{}) (string, error) {
	expr, ok := args["expression"].(string)
	if !ok {
		return "", fmt.Errorf("expression must be a string")
	}

	result, err := evalExpression(expr)
	if err != nil {
		return "", fmt.Errorf("calculation error: %w", err)
	}

	return fmt.Sprintf("%v", result), nil
}

// evalExpression 计算表达式（简单实现）
func evalExpression(expr string) (float64, error) {
	// 使用 Go 的 AST 解析器进行安全的表达式计算
	// fset := token.NewFileSet()
	node, err := parser.ParseExpr(expr)
	if err != nil {
		return 0, fmt.Errorf("invalid expression: %w", err)
	}

	return evalNode(node)
}

// evalNode 递归计算 AST 节点
func evalNode(node ast.Expr) (float64, error) {
	switch n := node.(type) {
	case *ast.BasicLit:
		// 数字字面量
		if n.Kind == token.INT || n.Kind == token.FLOAT {
			return strconv.ParseFloat(n.Value, 64)
		}
		return 0, fmt.Errorf("unsupported literal type: %v", n.Kind)

	case *ast.BinaryExpr:
		// 二元运算
		left, err := evalNode(n.X)
		if err != nil {
			return 0, err
		}
		right, err := evalNode(n.Y)
		if err != nil {
			return 0, err
		}

		switch n.Op {
		case token.ADD:
			return left + right, nil
		case token.SUB:
			return left - right, nil
		case token.MUL:
			return left * right, nil
		case token.QUO:
			if right == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			return left / right, nil
		case token.REM:
			if right == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			return float64(int64(left) % int64(right)), nil
		default:
			return 0, fmt.Errorf("unsupported operator: %v", n.Op)
		}

	case *ast.ParenExpr:
		// 括号表达式
		return evalNode(n.X)

	case *ast.UnaryExpr:
		// 一元运算
		val, err := evalNode(n.X)
		if err != nil {
			return 0, err
		}
		switch n.Op {
		case token.SUB:
			return -val, nil
		case token.ADD:
			return val, nil
		default:
			return 0, fmt.Errorf("unsupported unary operator: %v", n.Op)
		}

	default:
		return 0, fmt.Errorf("unsupported expression type: %T", node)
	}
}
