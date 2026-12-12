// Package pgpb stubs generated protocol buffer messages for the proto getter
// rule: scalar, optional, message, repeated, map, bytes and oneof fields.
package pgpb

type reflection struct{}

type Enum int32

type isTest_Choice interface{ isTest_Choice() }

type Test struct {
	S        string
	I        int64
	B        []byte
	Opt      *bool
	OptEnum  *Enum
	Embedded *Test
	Repeated []*Test
	Map      map[string]string
	Choice   isTest_Choice
	Weird    *bool
	Odd      *bool
}

func (x *Test) ProtoReflect() reflection { return reflection{} }

func (x *Test) GetS() string              { return "" }
func (x *Test) GetI() int64               { return 0 }
func (x *Test) GetB() []byte              { return nil }
func (x *Test) GetOpt() bool              { return false }
func (x *Test) GetOptEnum() Enum          { return 0 }
func (x *Test) GetEmbedded() *Test        { return nil }
func (x *Test) GetRepeated() []*Test      { return nil }
func (x *Test) GetMap() map[string]string { return nil }
func (x *Test) GetChoice() isTest_Choice  { return nil }
func (x *Test) GetWeird()                 {}
func (x *Test) GetOdd() (bool, bool)      { return false, false }
func (x *Test) SetS(string)               {}

// GetComputed is a method named like a getter for a field Test lacks.
func (x *Test) GetComputed() *Test { return nil }
