package todocommentary

// TODO(a): https://example.com/issues/1
//   More context.

/* TODO(a): https://example.com/issues/1 and more */ // want "TODO commentary starts on the next line"

// TODO(a): nothing linked // want "TODO has no ticket"

// Unrelated https://x.y and more.

/* TODO(https://example.com/issues/1): */ // want `write TODOs as`

/* TODO(https://example.com/issues/1): https://example.com/issues/1 */ // want "TODO commentary starts on the next line"

/* TODO(https://example.com/issues/1) */ // want `write TODOs as`
