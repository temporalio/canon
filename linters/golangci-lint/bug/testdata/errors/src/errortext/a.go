package errortext

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type codes struct{}

func (codes) Error() int { return 0 }

func f(err error, other fmt.Stringer, pattern *regexp.Regexp) bool {
	if err.Error() == "boom" { // want "error text inspected; use errors.Is, errors.As or the error's behaviour"
		return true
	}
	if "boom" != err.Error() { // want "error text inspected"
		return true
	}
	switch err.Error() { // want "error text inspected"
	case "x":
	}
	switch {
	case true:
	}
	_ = strings.Contains(err.Error(), "x") // want "error text inspected"
	_ = pattern.MatchString(err.Error())   // want "error text inspected"
	_ = pattern.FindString(err.Error())    // want "error text inspected"
	_ = errors.New("x").Error() == ""      // want "error text inspected"
	_ = pattern.ReplaceAllString(err.Error(), "")
	_ = strings.ToUpper(err.Error())
	fmt.Println(err.Error())
	_ = len(err.Error())
	_ = err.Error() + "x"
	switch x := err.Error(); x {
	}
	_ = other.String()
	_ = strings.Repeat("x", 2)
	_ = codes{}.Error() == 1
	return false
}
