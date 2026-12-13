package indenterror

import (
	"log"
	"os"
	"runtime"
	"testing"

	"pgregory.net/rapid"
)

func TestFlow(t *testing.T) {
	var err error
	func() {
		if err == nil {
			t.Fatal("want an error")
		}
	}()
	func() {
		if err == nil {
			t.Fatalf("want %s", "an error")
		}
	}()
	func() {
		if err == nil {
			t.FailNow()
		}
	}()
	func() {
		if err == nil {
			t.Skip("skipped")
		}
	}()
	func() {
		if err == nil {
			t.Skipf("skipped %d", 1)
		}
	}()
	func() {
		if err == nil {
			t.SkipNow()
		}
	}()
	rapidT := &rapid.T{}
	var tb testing.TB = t
	func() {
		if err == nil {
			tb.Fatal("want an error")
		}
	}()
	func() {
		if err == nil {
			os.Exit(1)
		}
	}()
	func() {
		if err == nil {
			runtime.Goexit()
		}
	}()
	func() {
		if err == nil {
			log.Fatal("x")
		}
	}()
	func() {
		if err == nil {
			log.Fatalf("x %d", 1)
		}
	}()
	func() {
		if err == nil {
			log.Fatalln("x")
		}
	}()
	func() {
		if err == nil {
			log.Panic("x")
		}
	}()
	func() {
		if err == nil {
			log.Panicf("x %d", 1)
		}
	}()
	func() {
		if err == nil {
			log.Panicln("x")
		}
	}()
	func() {
		if err == nil {
			t.Error("reports the failure")
		}
	}()
	func() {
		if err == nil {
			t.Errorf("reports %s", "the failure")
			t.Fail()
		}
	}()
	func() {
		if err == nil {
			rapidT.Errorf("reports the failure")
		}
	}()
	func() {
		if err == nil { // want "handle the error first"
			t.Error("reports the failure")
			t.Log("then keeps going")
		}
	}()
	func() {
		if err == nil { // want "handle the error first"
			t.Log("keeps going")
			t.Error("then reports the failure")
		}
	}()
	func() {
		if err == nil { // want "handle the error first"
			err = nil
			t.Error("then reports the failure")
		}
	}()
	func() {
		if err == nil { // want "handle the error first"
			<-make(chan int)
			t.Error("then reports the failure")
		}
	}()
	func() {
		if err == nil { // want "handle the error first"
			t.Log("keeps going")
		}
	}()
	func() {
		if err == nil { // want "handle the error first"
			os.Getpid()
		}
	}()
	func() {
		if err == nil { // want "handle the error first"
			log.Print("x")
		}
	}()
	func() {
		if err == nil { // want "handle the error first"
			func() {}()
		}
	}()
	func() {
		if err == nil { // want "handle the error first"
			<-make(chan int)
		}
	}()
	func() {
		if err == nil { // want "handle the error first"
			err = nil
		}
	}()
	func() {
		if err == nil {
			rapidT.Fatalf("x")
		}
	}()
	func() {
		if err == nil { // want "handle the error first"
			rapidT.Logf("x")
		}
	}()
}
