package protogetter

import "example.com/pgpb"

// A getter only protects a read from a nil message. These reads are on
// messages that cannot be nil where they are read.

var (
	root   pgpb.Test
	global = root.Embedded
)

func value(v pgpb.Test, many []pgpb.Test) {
	_ = v.S
	_ = many[0].Embedded   // a value, but its field may be nil
	_ = many[0].Embedded.S // want "read S through GetS"
}

func fresh() {
	t := &pgpb.Test{}
	_ = t.S
	u := new(pgpb.Test)
	_ = u.S
	var w = &pgpb.Test{}
	_ = w.S
	var x, y *pgpb.Test = (&pgpb.Test{}), new(pgpb.Test)
	_, _ = x.S, y.S
	var z *pgpb.Test
	_ = z.S          // nil, but not read from a field
	_ = w.Embedded.S // want "read S through GetS"
}

func reassigned(t *pgpb.Test, other pgpb.Test, get func() (*pgpb.Test, error)) {
	t = &pgpb.Test{}
	_ = t.S
	t = t.GetEmbedded()
	_ = t.S // want "read S through GetS"
	t = &other
	_ = t.S // want "read S through GetS"
	t, _ = get()
	_ = t.S // want "read S through GetS"
	u := t
	_ = u.S // want "read S through GetS"
}

func dereferenced(r *pgpb.Test) {
	t, u, w := r.Embedded, r.Embedded, r.Embedded
	_ = t.S // want "read S through GetS"
	_ = t.I
	_ = *u
	_ = u.S
	w.S = "x"
	_ = w.I
	_ = t.Embedded.S // want "read S through GetS"
}

func sameStatement(r *pgpb.Test) {
	t := r.Embedded
	_ = t.S + t.Embedded.S // want "read S through GetS" "read S through GetS" "read Embedded through GetEmbedded"
}

func earlyReturn(r *pgpb.Test, ok bool) {
	t, u := r.Embedded, r.Embedded
	if t == nil {
		return
	}
	_ = t.S
	if nil == u || !ok {
		panic("no message")
	}
	_ = u.S
}

func onlyOnePath(r *pgpb.Test, ok bool) {
	t, u := r.Embedded, r.Embedded
	if ok {
		if t == nil {
			return
		}
		_ = u.S // want "read S through GetS"
	}
	_ = t.S // want "read S through GetS"
	_ = u.I // want "read I through GetI"
}

func guarded(r *pgpb.Test) {
	t, u := r.Embedded, r.Embedded
	if t != nil {
		_ = t.S
	}
	if !(u == nil) {
		_ = u.S
	}
}

func guardedElse(r *pgpb.Test) {
	t := r.Embedded
	if t != nil {
		return
	} else {
		_ = t.S // want "read S through GetS"
	}
}

func guardedBoth(r *pgpb.Test) {
	t, u := r.Embedded, r.Embedded
	if t != nil && u != nil {
		_, _ = t.S, u.S
	}
}

func guardedEither(r *pgpb.Test, ok bool) {
	t := r.Embedded
	if t != nil || ok {
		_ = t.S // want "read S through GetS"
	}
	if (t != nil && ok) || (t != nil && !ok) {
		_ = t.I
	}
}

func returnsUnlessBoth(r *pgpb.Test, ok bool) {
	t := r.Embedded
	if t == nil && ok {
		return
	}
	_ = t.S // want "read S through GetS"
}

func comparedWithOther(r *pgpb.Test) {
	t, u := r.Embedded, r.Embedded
	if t != u {
		_ = u.S // want "read S through GetS"
	}
}

func shortCircuit(r *pgpb.Test, ok bool) {
	t, u := r.Embedded, r.Embedded
	_ = t != nil && t.S != ""
	_ = u == nil || u.S != ""
	_ = t != nil || t.S != "" // want "read S through GetS"
	_ = ok && t.S != ""       // want "read S through GetS"
	_ = t.I > 0 && t.S != ""  // want "read I through GetI"
	_ = u.I                   // want "read I through GetI"
}

func switches(r *pgpb.Test, x int) {
	t, u := r.Embedded, r.Embedded
	switch {
	case t == nil:
		return
	case x > 0:
		_ = t.S
	}
	_ = t.I
	switch u {
	case nil:
		return
	}
	_ = u.S // want "read S through GetS"
}

func loops(r *pgpb.Test, many []*pgpb.Test, ch chan *pgpb.Test, arr *[2]int) {
	t := r.Embedded
	for t != nil {
		_ = t.S
		t = t.GetEmbedded()
	}
	_ = t.S // want "read S through GetS"
	for _, t = range many {
		_ = t.S // want "read S through GetS"
	}
	for range arr {
	}
	for t = range ch {
		_ = t.I // want "read I through GetI"
	}
}

func selects(r *pgpb.Test, ch chan *pgpb.Test, done chan struct{}) {
	t := r.Embedded
	_ = t.S // want "read S through GetS"
	select {
	case t = <-ch:
		_ = t.I // want "read I through GetI"
	case <-done:
	}
	ok := true
	select {
	case <-done:
	}
	_ = ok
}

func conditions(r *pgpb.Test, ok bool, flags chan bool) {
	t := r.Embedded
	if ok {
		_ = t.S // want "read S through GetS"
	}
	if <-flags {
		_ = t.I // want "read I through GetI"
	}
}

func closures(r *pgpb.Test, many []*pgpb.Test, ch chan *pgpb.Test) {
	t, u, w := r.Embedded, r.Embedded, r.Embedded
	if t == nil || u == nil || w == nil {
		return
	}
	_ = t.S
	func() {
		_ = t.I // want "read I through GetI"
	}()
	func() {
		if t == nil {
			return
		}
		_ = t.S
	}()
	func() { u = nil }()
	_ = u.S // want "read S through GetS"
	func() {
		for _, w = range many {
		}
		for w = range ch {
		}
	}()
	_ = w.S // want "read S through GetS"
}

func globals() {
	_ = global.S // want "read S through GetS"
	_ = global.I // want "read I through GetI"
}

func unreachable(r *pgpb.Test) {
	t := r.Embedded
	return
	_ = t.S // want "read S through GetS"
}

func selectComms(r *pgpb.Test, ch chan *pgpb.Test, texts chan string) {
	t, u := r.Embedded, r.Embedded
	select {
	case u.Embedded = <-ch:
	case texts <- t.S: // want "read S through GetS"
	default:
	}
	_ = t.I
	_ = u.S // want "read S through GetS"
}
