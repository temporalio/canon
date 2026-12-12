package parsed

import (
	"regexp"
	"strings"
)

func unguarded(detail string) string {
	fields := strings.Fields(detail)
	return fields[2] // want "index 2 into strings.Fields result needs a length check"
}

func guarded(detail string) string {
	fields := strings.Fields(detail)
	if len(fields) <= 2 {
		return ""
	}
	return fields[2]
}

func wrongSlice(a, b string) string {
	pair, other := strings.Split(a, ":"), strings.Fields(b)
	if len(other) > 1 {
		return pair[1] // want "index 1 into strings.Split result needs a length check"
	}
	return pair[0]
}

func regex(re *regexp.Regexp, text string) string {
	match := re.FindStringSubmatch(text)
	if 1 < len(match) {
		return match[1]
	}
	return match[0] // want "index 0 into regexp.FindStringSubmatch result needs a length check"
}

func bypass(text string, checked bool) string {
	fields := strings.Fields(text)
	if checked && len(fields) < 1 {
		return ""
	}
	return fields[0] // want "index 0 into strings.Fields result needs a length check"
}

func eitherValidLength(text string) string {
	fields := strings.Fields(text)
	if len(fields) != 2 && len(fields) != 4 {
		return ""
	}
	return fields[1]
}

func nonNilMatch(re *regexp.Regexp, text string) string {
	match := re.FindStringSubmatch(text)
	if match == nil {
		return ""
	}
	return match[0]
}

func matchLocations(re *regexp.Regexp, text string) int {
	match := re.FindStringSubmatchIndex(text)
	if match != nil {
		return match[1]
	}
	return -1
}

func nonEmptyMatchLocations(re *regexp.Regexp, text string) int {
	match := re.FindStringSubmatchIndex(text)
	if len(match) > 0 {
		return match[1]
	}
	return -1
}

func nonNilDoesNotProveCapture(re *regexp.Regexp, text string) int {
	match := re.FindStringSubmatchIndex(text)
	if match != nil {
		return match[2] // want "index 2 into regexp.FindStringSubmatchIndex result needs a length check"
	}
	return -1
}

func nonNilDoesNotProveFields(text string) string {
	fields := strings.Fields(text)
	if fields != nil {
		return fields[0] // want "index 0 into strings.Fields result needs a length check"
	}
	return ""
}

func excludedShortLengths(text string) string {
	fields := strings.Fields(text)
	switch len(fields) {
	case 0, 1:
		return ""
	default:
		return fields[1]
	}
}

func outOfOrderExclusions(text string) string {
	fields := strings.Fields(text)
	switch len(fields) {
	case 1, 0:
		return ""
	default:
		return fields[1]
	}
}

func mergedParsers(text string, words bool) string {
	var parts []string
	if words {
		parts = strings.Fields(text)
		if len(parts) == 0 {
			return ""
		}
	} else {
		parts = strings.Split(text, "")
	}
	return parts[0] // want "index 0 into strings.Split result needs a length check"
}

func guardedMergedParsers(text string, words bool) string {
	var parts []string
	if words {
		parts = strings.Fields(text)
		if len(parts) == 0 {
			return ""
		}
	} else {
		parts = strings.Split(text, "")
		if len(parts) == 0 {
			return ""
		}
	}
	return parts[0]
}

func commonGuard(text string, words bool) string {
	var parts []string
	if words {
		parts = strings.Fields(text)
	} else {
		parts = strings.Split(text, "")
	}
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}

func loopMerge(text string, count int) string {
	parts := strings.Fields(text)
	for i := 0; i < count; i++ {
		if i%2 == 0 {
			parts = strings.Split(text, "")
		}
	}
	return parts[0] // want "index 0 into strings.(Fields|Split) result needs a length check"
}

func unknownOrigin(text string, supplied []string, words bool) string {
	if words {
		supplied = strings.Fields(text)
	}
	return supplied[0]
}

func namedSlice(text string) string {
	type fields []string
	return fields(strings.Fields(text))[0] // want "index 0 into strings.Fields result needs a length check"
}

func guardedNamedSlice(text string) string {
	type fields []string
	parts := strings.Fields(text)
	named := fields(parts)
	if len(named) > 0 {
		return parts[0]
	}
	return ""
}

func constantInputs(separator string) (string, string, string, string) {
	return strings.Fields("alpha beta")[1], strings.Split("a:b", ":")[1], strings.Split("a", separator)[0], strings.Split("å💡", "")[1]
}

func constantOutOfRange() (string, string) {
	return strings.Fields("alpha beta")[2], // want "index 2 into strings.Fields result needs a length check"
		strings.Split("", "")[0] // want "index 0 into strings.Split result needs a length check"
}
