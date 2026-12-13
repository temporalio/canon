package markers

// XXX: remove this. // want `XXX marker in comment`

// HACK(jane) work around it. // want `HACK marker in comment`

/* BUG: broken */ // want `BUG marker in comment`

/*
Explained first.

XXX the second line is a marker too. // want `XXX marker in comment`
*/

// A bug, but lower case, and XXXL is not a marker.
func fine() {}

// The format is XXX000YYY, where XXX is unique and BUG: is quoted.
func placeholder() {}
