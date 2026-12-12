package idioms

import (
	"go/constant"
	"math"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/ssa"
)

type parsedSlice struct {
	name      string
	minLength int64
	maxLength int64
	nilMatch  bool
}

func (p parsedSlice) permits(lengths possibleLengths) bool {
	if p.nilMatch && lengths.isNil {
		return true
	}
	return lengths.max >= p.minLength && lengths.min <= p.maxLength
}

// parserOrigins follows conversions and branch merges that preserve the slice.
// A join with an unknown origin falls outside the check.
func parserOrigins(value ssa.Value) map[*ssa.Call]parsedSlice {
	parsers := make(map[*ssa.Call]parsedSlice)
	seen := make(map[ssa.Value]bool)
	pending := []ssa.Value{value}
	for len(pending) > 0 {
		value := sliceValue(pending[len(pending)-1])
		pending = pending[:len(pending)-1]
		if seen[value] {
			continue
		}
		seen[value] = true
		switch value := value.(type) {
		case *ssa.Call:
			parser := parserResult(value)
			if parser.name == "" {
				return nil
			}
			parsers[value] = parser
		case *ssa.Phi:
			pending = append(pending, value.Edges...)
		default:
			return nil
		}
	}
	return parsers
}

func sliceValue(value ssa.Value) ssa.Value {
	for {
		conversion, ok := value.(*ssa.ChangeType)
		if !ok {
			return value
		}
		value = conversion.X
	}
}

func parserResult(call *ssa.Call) parsedSlice {
	callee := call.Common().StaticCallee()
	if callee == nil || callee.Pkg == nil {
		return parsedSlice{}
	}
	switch callee.Pkg.Pkg.Path() {
	case "strings":
		switch callee.Name() {
		case "Fields":
			result := parsedSlice{name: "strings.Fields", maxLength: math.MaxInt64}
			if text, ok := staticString(call.Call.Args[0]); ok {
				result.minLength = int64(len(strings.Fields(text)))
				result.maxLength = result.minLength
			}
			return result
		case "Split":
			return splitResult(call.Call.Args)
		}
	case "regexp":
		switch callee.Name() {
		case "FindSubmatch", "FindStringSubmatch":
			return parsedSlice{name: "regexp." + callee.Name(), minLength: 1, maxLength: math.MaxInt64, nilMatch: true}
		case "FindSubmatchIndex", "FindStringSubmatchIndex":
			return parsedSlice{name: "regexp." + callee.Name(), minLength: 2, maxLength: math.MaxInt64, nilMatch: true}
		}
	}
	return parsedSlice{}
}

func splitResult(args []ssa.Value) parsedSlice {
	result := parsedSlice{name: "strings.Split", maxLength: math.MaxInt64}
	text, staticText := staticString(args[0])
	separator, staticSeparator := staticString(args[1])
	switch {
	case staticText && staticSeparator:
		if separator == "" {
			result.minLength = int64(utf8.RuneCountInString(text))
		} else {
			result.minLength = int64(strings.Count(text, separator)) + 1
		}
		result.maxLength = result.minLength
	case text != "" || separator != "":
		result.minLength = 1
	}
	return result
}

func staticString(value ssa.Value) (string, bool) {
	c, ok := value.(*ssa.Const)
	if !ok || c.Value == nil || c.Value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(c.Value), true
}
