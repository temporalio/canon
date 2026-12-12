package handleonce

import (
	"errors"
	"fmt"
	"log"
)

func work() error { return errors.New("x") }

func f() error {
	if err := work(); err != nil {
		log.Println("failed:", err) // want "error err is logged and returned; handle it once"
		return err
	}
	if err := work(); err != nil {
		log.Println("failed:", err) // want "error err is logged and returned"
		return fmt.Errorf("wrap: %w", err)
	}
	if err := work(); err != nil {
		log.Println("failed")
		return err
	}
	if err := work(); err != nil {
		return err
	}
	other := errors.New("y")
	if err := work(); err != nil {
		log.Println(other)
		return err
	}
	if err := work(); err != nil {
		fmt.Println(err)
		<-make(chan int)
		return err
	}
	return nil
}

func respond(err error) (int, error) { return 0, err }

func report(err error) error { return nil }

// After the log, err holds the error of another call, not the logged one.
func reassigned() error {
	if err := work(); err != nil {
		log.Println("failed:", err)
		_, err = respond(err)
		return err
	}
	if err := work(); err != nil {
		log.Println("failed:", err)
		err = work()
		return err
	}
	if err := work(); err != nil {
		log.Println("failed:", err) // want "error err is logged and returned"
		err = fmt.Errorf("wrap: %w", err)
		return err
	}
	if err := work(); err != nil {
		log.Println("failed:", err) // want "error err is logged and returned"
		other := work()
		_ = other
		return err
	}
	if err := work(); err != nil {
		log.Println("failed:", err) // want "error err is logged and returned"
		if true {
			err = report(err)
		}
		return err
	}
	if err := work(); err != nil {
		log.Println("failed:", err) // want "error err is logged and returned"
		x := []int{0}
		x[0] = 1
		return err
	}
	if err := work(); err != nil {
		return err
	}
	return nil
}

func returnedFirst() error {
	err := work()
	if err != nil {
		return err
	}
	log.Println(err)
	return nil
}

func secondLogged(other error) error {
	if err := work(); err != nil {
		log.Println(err, other) // want "error other is logged and returned"
		return other
	}
	return nil
}
