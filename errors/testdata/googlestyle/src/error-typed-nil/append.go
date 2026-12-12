package typednil

import "github.com/hashicorp/go-multierror"

func appendIssue(issues *MyErr, next error) *MyErr {
	if issues == nil {
		issues = new(MyErr)
	}
	_ = next
	return issues
}

func collectedIssue(next error) error {
	var issues *MyErr
	issues = appendIssue(issues, next)
	return issues
}

func collectedErrors(next error) error {
	var issues *multierror.Error
	issues = multierror.Append(issues, next)
	return issues
}

func checkedIssue(issue *MyErr) error {
	if issue == nil {
		panic("missing issue")
	}
	return issue
}

func maybeCollected(next error, collect bool) error {
	var issues *MyErr
	if collect {
		issues = appendIssue(issues, next)
	}
	return issues // want "a nil .*MyErr returned as an error"
}

func maybeReplace(issue *MyErr, replace bool) *MyErr {
	if replace {
		issue = new(MyErr)
	}
	return issue
}

func collectedMaybe(collect bool) error {
	var issue *MyErr
	issue = maybeReplace(issue, collect)
	return issue // want "a nil .*MyErr returned as an error"
}

func clearedAfterCheck(issue *MyErr) error {
	if issue == nil {
		return nil
	} else {
		issue = nil
	}
	return issue // want "a nil .*MyErr returned as an error"
}
