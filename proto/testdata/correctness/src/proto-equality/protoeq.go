package protoeq

import (
	"reflect"

	"example.com/pb"
)

func a(x, y *pb.Message, o, p pb.Other) bool {
	_ = reflect.DeepEqual(x, y) // want "reflect.DeepEqual on messages"
	_ = reflect.DeepEqual(o, p)
	_ = x == nil
	_ = nil != y
	_ = o == p
	return x == y // want "== on messages compares pointers"
}

type request struct {
	Attributes *pb.Message
	At         *pb.Message
}

func (r *request) GetAt(int) *pb.Message { return r.At }

func (r *request) ProtoReflect() {}

func (r *request) GetAttributes() *pb.Message { return r.Attributes }

func alias(m *pb.Message) (*pb.Message, error) { return m, nil }

func transform(m *pb.Message, prefix string) *pb.Message { return m }

func (r *request) Get() *pb.Message { return r.Attributes }

// Did the call return a new message or its argument?
func identity(m *pb.Message, req *request, other *pb.Message) bool {
	aliased, err := alias(m)
	_ = err
	if aliased != m {
		return true
	}
	if m == aliased {
		return true
	}
	unaliased := transform(req.GetAttributes(), "x")
	if unaliased != req.Attributes {
		return true
	}
	fromField := transform(req.Attributes, "x")
	if fromField != req.GetAttributes() {
		return true
	}
	if aliased != other { // want "== on messages compares pointers"
		return true
	}
	if req.Attributes != m { // want "== on messages compares pointers"
		return true
	}
	var plain *pb.Message = other
	if plain != m { // want "== on messages compares pointers"
		return true
	}
	viaGet := transform(req.Get(), "x")
	if viaGet != req.Attributes { // want "== on messages compares pointers"
		return true
	}
	var getter func() *pb.Message
	viaFunc := transform(getter(), "x")
	if viaFunc != req.Attributes { // want "== on messages compares pointers"
		return true
	}
	viaAt := transform(req.GetAt(0), "x")
	if viaAt != req.At { // want "== on messages compares pointers"
		return true
	}
	var holder notMessage
	viaOther := transform(holder.GetAttributes(), "x")
	return viaOther == holder.Attributes // want "== on messages compares pointers"
}

type notMessage struct {
	Attributes *pb.Message
}

func (n notMessage) GetAttributes() *pb.Message { return n.Attributes }

var first, second *pb.Message

var same = first == second // want "== on messages compares pointers"

// Equal when both are nil, different when only one is: == agrees with
// proto.Equal.
func nilOnly(expected, actual, other *pb.Message) bool {
	if expected == nil || nil == actual {
		return expected == actual
	}
	if expected == nil {
		if other != nil {
			return actual == expected
		}
	}
	if expected == nil || other == nil {
		return expected == actual // want "== on messages compares pointers"
	}
	if expected != nil || actual == nil {
		return expected == actual // want "== on messages compares pointers"
	}
	if expected == other { // want "== on messages compares pointers"
		return expected == actual // want "== on messages compares pointers"
	}
	if len(expected.Name) == 0 {
		return expected == actual // want "== on messages compares pointers"
	}
	if expected == nil {
	} else {
		return expected == actual // want "== on messages compares pointers"
	}
	if proto(true) {
		return expected == actual // want "== on messages compares pointers"
	}
	return proto(actual == nil)
}

func proto(b bool) bool { return b }

type action struct {
	overlapping []*pb.Message
	single      *pb.Message
}

// Which element of the slice is this one?
func which(act action, other *pb.Message) int {
	all := act.overlapping
	if act.single != nil {
		all = append(all, act.single)
	}
	count := 0
	for _, start := range all {
		if start == act.single {
			count++
		}
		if start == other { // want "== on messages compares pointers"
			count++
		}
	}
	for _, each := range []*pb.Message{act.single, other} {
		if act.single == each {
			count++
		}
	}
	for _, each := range []*pb.Message{act.single} {
		if each == other { // want "== on messages compares pointers"
			count++
		}
	}
	for index := range all {
		if all[index] == other { // want "== on messages compares pointers"
			count++
		}
	}
	others := act.overlapping
	others = append(others)
	for _, each := range others {
		if each == other { // want "== on messages compares pointers"
			count++
		}
	}
	return count
}
