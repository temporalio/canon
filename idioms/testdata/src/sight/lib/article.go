package lib

import (
	"errors"
	"log"
)

type thing struct{}

func (thing) OK() bool  { return true }
func (thing) Do() error { return nil }
func (thing) Lock()     {}
func (thing) Unlock()   {}

// article is the example of "Code: Align the happy path to the left edge".
func article(something thing) error {
	if something.OK() { // want "handle the short else case first"
		something.Lock()
		defer something.Unlock()
		err := something.Do()
		if err == nil { // want "handle the short else case first"
			log.Println("working...")
			log.Println("finished")
			return nil
		} else {
			return err
		}
	} else {
		return errors.New("something not ok")
	}
}

// flipped is the article's example rewritten as it recommends.
func flipped(something thing) error {
	if !something.OK() {
		return errors.New("something not ok")
	}
	something.Lock()
	defer something.Unlock()
	if err := something.Do(); err != nil {
		return err
	}
	log.Println("working...")
	log.Println("finished")
	return nil
}

// talk is the else-return example of the talk the article grew from.
func talk(something thing) (bool, error) {
	if something.OK() { // want "handle the short else case first"
		something.Lock()
		something.Unlock()
		return true, nil
	} else {
		return false, errors.New("something")
	}
}

// balanced chooses between two one-line returns: neither is the happy path.
func balanced(ok bool) (int, error) {
	if ok {
		return 1, nil
	} else {
		return 0, errors.New("x")
	}
}

// elseContinue ends its else with continue, not a return.
func elseContinue(xs []int) {
	for _, x := range xs {
		if x > 0 {
			log.Println(x)
			log.Println(x)
		} else {
			continue
		}
	}
}

// elsePanics ends its else with a panic, not a return.
func elsePanics(ok bool) {
	if ok {
		log.Println(1)
		log.Println(2)
	} else {
		panic("no")
	}
}
