package considerlines

// CONSIDER(alice): use a map.
// CONSIDER: no name. // want `write CONSIDERs as "CONSIDER\(<name>\): <description>"`
// CONSIDER(alice):no space. // want `write CONSIDERs`
// CONSIDERATION is not an annotation.
/* CONSIDER block comments are checked too. */ // want `write CONSIDERs`
const X = 1

// CONSIDER(alice):  two spaces. // want `write CONSIDERs`

// CONSIDER(a b): space in the name. // want `write CONSIDERs`

// CONSIDER(alice):	tab. // want `write CONSIDERs`
const Y = 2
