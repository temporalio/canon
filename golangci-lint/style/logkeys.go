package style

import (
	"fmt"
	"go/ast"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/logsyntax"
	"github.com/temporalio/canon/internal/setting"
)

// The rule IDs whose analyzers need settings or shared code.
const logKeyStyleID = "log-key-style"

// keyStyle is a naming style for structured log keys.
type keyStyle string

// The key styles.
const autoStyle keyStyle = "auto"

const snakeStyle keyStyle = "snake"

const camelStyle keyStyle = "camel"

const kebabStyle keyStyle = "kebab"

// neutralStyle keys, such as "id", fit every style.
const neutralStyle keyStyle = "neutral"

// noStyle keys, such as "Bad-Key", fit none.
const noStyle keyStyle = "none"

func defaultKeyStyle() keyStyle { return autoStyle }

// keyStyleSettings configures the key style rule.
type keyStyleSettings struct {
	Style keyStyle `json:"style"`
}

// checkKeyStyleSettings rejects a style other than auto, snake, camel and
// kebab.
func checkKeyStyleSettings(value keyStyleSettings) error {
	if !slices.Contains([]keyStyle{autoStyle, snakeStyle, camelStyle, kebabStyle}, value.Style) {
		return setting.Invalid("style", fmt.Errorf("style %q is not auto, snake, camel or kebab", value.Style))
	}
	return nil
}

func classifyKey(key string) keyStyle {
	if len(key) == 0 || key[0] < 'a' || key[0] > 'z' || strings.HasSuffix(key, "_") || strings.HasSuffix(key, "-") ||
		strings.Contains(key, "__") || strings.Contains(key, "--") {
		return noStyle
	}
	var marks []keyStyle
	for _, char := range key {
		switch {
		case char >= 'A' && char <= 'Z':
			marks = append(marks, camelStyle)
		case char == '_':
			marks = append(marks, snakeStyle)
		case char == '-':
			marks = append(marks, kebabStyle)
		case (char < 'a' || char > 'z') && (char < '0' || char > '9'):
			return noStyle
		}
	}
	slices.Sort(marks)
	switch marks = slices.Compact(marks); len(marks) {
	case 0:
		return neutralStyle
	case 1:
		return marks[0]
	}
	return noStyle
}

func checkLogKeyStyle(pass *analysis.Pass, style keyStyle) {
	logsyntax.LogKeys(pass, func(expr, _ ast.Expr, _ []ast.Node) {
		key, ok := logsyntax.ConstantKey(pass, expr)
		if !ok {
			return
		}
		got := classifyKey(key)
		if got == noStyle {
			pass.Reportf(expr.Pos(), "log key %q is not snake_case, camelCase or kebab-case", key)
			return
		}
		if got == neutralStyle {
			return
		}
		if style == autoStyle {
			style = got
		}
		if got != style {
			pass.Reportf(expr.Pos(), "log key %q is %s case but this package uses %s case", key, got, style)
		}
	}, func(ast.Expr) {})
}
