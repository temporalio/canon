package todoticket

// TODO(a): https://example.com/issues/123

// TODO(a): no link here // want "TODO has no ticket"

// See https://example.com for details.

/* TODO(a): the http docs, https:// alone, then https://example.com/issues/2 */ // want `write TODOs as "TODO\(<name>\): <ticket URL>"`

/* TODO(a): http://example.com/issues/1 */ // want `^TODO must link a ticket, not http://example[.]com/issues/1$`

/* TODO(a): ends with http:// */ // want "TODO has no ticket"

// TODO (https://example.com/issues/7): a ticket as owner // want "TODO commentary starts on the next line"

/* TODO(https://example.com/issues/5_(draft)): nested */ // want `TODO commentary starts on the next line`

/* TODO(alex): https://example.com/issues/2) */

/* TODO(unclosed https://example.com/issues/3 */ // want `TODO must name someone`

/* TODO(https://example.com/issues/4 alex): */ // want `TODO commentary starts on the next line`
