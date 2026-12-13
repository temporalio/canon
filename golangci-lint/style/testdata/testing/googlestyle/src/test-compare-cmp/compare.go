package compare

import "reflect"

type Message struct{ Name string }

func (*Message) ProtoReflect() int { return 0 }

type Plain struct {
	Name string
	Age  int
}

func Same(a, b Plain) bool { return reflect.DeepEqual(a, b) }
