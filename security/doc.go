// Package security holds analyzers for security and cryptography.
//
// Several rules decide what is security-sensitive from names. A name is
// split into lower-case words at underscores and case changes ("APIKey"
// becomes "api", "key"), and it is sensitive when one of its words, or two
// adjacent words joined, is in the rule's word list.
//
// Analyzers
//
//   - constant_time_compare: compare secrets in constant time
//   - no_hand_seeded_rng: do not seed random generators by hand for security purposes
//   - no_homemade_crypto: no home-made or unapproved cryptography
package security
