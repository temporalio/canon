package todoindent

// TODO(alice): https://example.com/issues/123
//   More context.
//   Even more context.
//
// Unrelated text.

// TODO(alice): https://example.com/issues/1
// Not indented. // want `indent TODO commentary by at least two spaces after //`
//  Two spaces are enough.
/* A block comment in the group is commentary too. */ // want `indent TODO commentary`

// TODO: fix this. // want `TODO must name someone who knows about it: TODO\(<name>\)`

// TODO(bob): https://example.com/issues/2 trailing words // want `TODO commentary starts on the next line`

// TODOS are not annotations.

// TODOa
// TODO_

// TODO@ // want `TODO must name someone`

// TODO // want `TODO must name someone`

// TODO(carol): https://example.com/issues/3
// CONSIDER(carol): the commentary ends at another annotation.

// TODO(dave): https://example.com/issues/4
// TODO(dave): https://example.com/issues/5

/* TODO block comments are checked too. */ // want `TODO must name someone`

/*
	TODO(erin): https://example.com/issues/6
*/

// See the TODO below; mentions in the middle are not annotations.
const X = 1

/* TODO (a): https://example.com/issues/1 */ // want `write TODOs as "TODO\(<name>\): <ticket URL>"`

/* TODO(a b): https://example.com/issues/1 */ // want `write TODOs as`

/* TODO(a(b): https://example.com/issues/1 */ // want `write TODOs as`

/* TODO(a)https://example.com/issues/1 */ // want `write TODOs as`

/* TODO(a):  https://example.com/issues/1 */ // want `write TODOs as`

/* TODO(a): https://example.com/issues/1 */

const Y = 2
