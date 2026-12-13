package namedresults

func plain() (n int) { // want "name results only to tell apart results of the same type"
	n = 1
	return n
}

func pair() (low, high int) { return 0, 1 }

func mixed() (a int, b string, c int) { return 0, "", 1 }

func deferred() (err error) {
	defer func() { err = nil }()
	return nil
}

func unnamed() int { return 1 }

func blank() (_ int) { return 1 }

func noResults() {}

var literal = func() (v int) { return 1 } // want "name results only"

type Response struct{}

type Command struct{}

// ExecuteTask names a bool whose meaning its type does not give.
func ExecuteTask() (taskDropped bool, err error) { return false, nil }

// paginate names a function result, which documents what calling it does.
func paginate() (resp *Response, merged []*Command, releaseBuffer func(), err error) {
	return nil, nil, nil, nil
}

func IsValid() (valid bool) { return true } // want "name results only"

func Parent() (response *Response) { return nil } // want "name results only"

func Count() (n int, err error) { return 0, nil } // want "name results only"

type Flag bool

func Lookup() (found Flag) { return false } // want "name results only"
