package todoname

// TODO(alice): https://example.com/issues/1

/* TODO: no name */ // want "TODO must name someone who knows about it"

/* TODO() empty */ // want "TODO must name someone"

// TODOS are not todos.

// Not a TODO at the start.

/* TODO( alice): spaced */ // want "TODO must name someone"

/* TODO(alice unclosed */ // want "TODO must name someone"

/* TODO */ // want "TODO must name someone"

// TODO (carly) part 2: a space before the parenthesized name. // want "TODO has no ticket"

// TODO	(alex): a tab before it. // want "TODO has no ticket"

/* TODO ( alex): spaced inside */ // want "TODO must name someone"

/* TODO () empty after a space */ // want "TODO must name someone"

/* TODO see https://example.com/issues/1 */ // want "TODO must name someone"
