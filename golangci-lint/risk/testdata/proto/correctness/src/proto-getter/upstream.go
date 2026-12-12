package protogetter

import (
	"fmt"

	"example.com/pgpb"
)

// Alias is an alias of a message, as a package re-exporting one declares it.
type Alias = pgpb.Test

type holder struct {
	Opt  *bool
	Flag bool
	Any  any
}

func optional(*bool) {}

func variadic(...any) {}

func escape(any) {}

func reads(root *pgpb.Test, many []*pgpb.Test) {
	// t comes from a field and may change between reads, so each read may
	// find it nil.
	t := root.Embedded
	escape(&t)
	_ = t.S                 // want "read S through GetS"
	_ = t.Embedded.S        // want "read Embedded through GetEmbedded" "read S through GetS"
	_ = t.GetEmbedded().S   // want "read S through GetS"
	_ = t.Embedded.Embedded // want "read Embedded through GetEmbedded" "read Embedded through GetEmbedded"
	_ = t.Repeated[t.I].S   // want "read Repeated through GetRepeated" "read I through GetI"
	_ = many[0].S           // an element of a slice is not a field
	_ = root.S              // a parameter is not a field
	_ = *root.Opt           // want "read Opt through GetOpt"
	_ = (t).S               // want "read S through GetS"
	_ = t.Map               // want "read Map through GetMap"
	_ = t.Map["k"]          // want "read Map through GetMap"
	_ = t.Choice            // want "read Choice through GetChoice"
	_ = *t.Opt              // want "read Opt through GetOpt"
	_ = *t.OptEnum          // want "read OptEnum through GetOptEnum"
	_ = t.Opt               // want "read Opt through GetOpt"
	ch := make(chan *bool, 1)
	ch <- t.Opt              // want "read Opt through GetOpt"
	t.Embedded.SetS("x")     // want "read Embedded through GetEmbedded"
	switch t.Choice.(type) { // want "read Choice through GetChoice"
	}
	for range t.Repeated { // want "read Repeated through GetRepeated"
	}
	fmt.Println(t.S)   // want "read S through GetS"
	variadic(t.S, t.I) // want "read S through GetS" "read I through GetI"
	_ = t.GetS()
	_ = t.GetEmbedded().GetEmbedded().GetS()
	_ = t.GetRepeated()[0].GetS()
}

func writes(root *pgpb.Test, many []*pgpb.Test, x *pgpb.Test) {
	// t comes from a field and may change between reads, so each read may
	// find it nil.
	t := root.Embedded
	escape(&t)
	t.S = "x"
	t.Embedded.S = "x"
	t.Embedded.Embedded.S = "x"
	t.GetEmbedded().S = "x"
	t.Repeated[0].S = "x"
	t.Repeated[t.I].S = "x" // want "read I through GetI"
	many[0].Embedded.S = "x"
	(t.Embedded).S = "x"
	*t.Opt = true
	*t.Embedded = pgpb.Test{}
	t.Map["k"] = "v"
	t.I++
	t.Embedded.I--
	t.Embedded.I += 2
	_, t.Embedded.S = 1, "x"
	_ = &t.S
	_ = &t.Embedded.S
	_ = fmt.Sprint(&t.I)
	t.Repeated = append(t.Repeated, x)
	t.Embedded.Repeated = append(t.Embedded.Repeated, t.Embedded) // want "read Embedded through GetEmbedded"
	t.Embedded.Repeated = append(t.Embedded.Repeated, x.Embedded)
	t.Repeated = append(t.GetRepeated(), t.Repeated...) // want "read Repeated through GetRepeated"
	_ = -t.I                                            // want "read I through GetI"
	_ = map[*bool]int{t.Opt: 1}                         // want "read Opt through GetOpt"
	_ = t.S + "x"                                       // want "read S through GetS"
	x.S = t.S                                           // want "read S through GetS"
}

func nilComparisons(root *pgpb.Test) {
	// t comes from a field and may change between reads, so each read may
	// find it nil.
	t := root.Embedded
	escape(&t)
	_ = t.Opt == nil
	_ = t.Opt != nil
	_ = nil == t.Opt
	_ = (t.Opt) != nil
	_ = t.OptEnum != nil && *t.OptEnum == 1 // want "read OptEnum through GetOptEnum"
	_ = t.GetEmbedded().Opt == nil
	_ = t.Embedded.Opt == nil // want "read Embedded through GetEmbedded"
	_ = t.Embedded == nil     // want "read Embedded through GetEmbedded"
	_ = t.Map == nil          // want "read Map through GetMap"
	_ = t.B == nil            // want "read B through GetB"
	_ = t.Repeated == nil     // want "read Repeated through GetRepeated"
	_ = t.Choice == nil       // want "read Choice through GetChoice"
	_ = t.Weird == nil        // want "read Weird through GetWeird"
	_ = t.Odd == nil          // want "read Odd through GetOdd"
	var other *bool
	_ = t.Opt == other // want "read Opt through GetOpt"
	_ = t.Opt == t.Opt // want "read Opt through GetOpt" "read Opt through GetOpt"
}

func optionalPointers(root *pgpb.Test) *bool {
	// t comes from a field and may change between reads, so each read may
	// find it nil.
	t := root.Embedded
	escape(&t)
	optional(t.Opt)
	optional(t.GetEmbedded().Opt)
	optional(t.Embedded.Opt) // want "read Embedded through GetEmbedded"
	variadic(t.Opt, t.OptEnum)
	func(*bool) {}(t.Opt)
	fn := optional
	fn(t.Opt)
	fmt.Println(t.Opt)
	_ = (*bool)(t.Opt) // want "read Opt through GetOpt"
	println(t.Opt)     // want "read Opt through GetOpt"
	optional((t.Opt))
	q := t.Opt
	var r *bool = t.Opt
	var s = t.Opt
	var u, w *bool = t.Opt, t.GetEmbedded().Opt
	var a any = t.Opt // want "read Opt through GetOpt"
	var _ *bool = t.Opt
	_ = t.Opt // want "read Opt through GetOpt"
	q = t.Opt
	q, r = t.Opt, t.Opt
	_, _, _, _, _, _ = q, r, s, u, w, a
	var e any
	e = t.Opt // want "read Opt through GetOpt"
	_ = e
	_ = holder{Opt: t.Opt}
	_ = holder{Any: t.Opt} // want "read Opt through GetOpt"
	_ = []*bool{t.Opt}     // want "read Opt through GetOpt"
	_ = holder{Flag: t.GetOpt()}
	_ = holder{Opt: t.Embedded.Opt} // want "read Embedded through GetEmbedded"
	return t.Opt
}

func returnsEnum(t *pgpb.Test) *pgpb.Enum { return t.OptEnum }

func returnsScalar(t *pgpb.Test) (*bool, string) {
	return t.Opt, t.Embedded.S // want "read S through GetS"
}

func returnsMessage(t *pgpb.Test) (*pgpb.Test, *pgpb.Test) {
	return t.Embedded, t.Embedded.Embedded // want "read Embedded through GetEmbedded"
}

func aliases(root *Alias) string {
	// t comes from a field and may change between reads, so each read may
	// find it nil.
	var t *Alias = root.Embedded
	escape(&t)
	t.S = "x"
	_ = t.GetS()
	return t.Embedded.S // want "read Embedded through GetEmbedded" "read S through GetS"
}
