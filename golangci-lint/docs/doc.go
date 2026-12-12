// Package docs holds analyzers for documentation and comments.
//
// Analyzers
//
//   - comment_why_not_what: comments explain why, not what
//   - consider_format: a CONSIDER reads CONSIDER(<name>): <description>
//   - doc_comment_sentence: doc comments are full sentences that begin with the name being documented
//   - doc_go: every package has a doc.go explaining its concepts and terminology
//   - marker_comments: no XXX, HACK or BUG markers in comments
//   - rewrite_not_apologize: don't comment bad code; rewrite it
//   - todo_format: a TODO reads TODO(<name>): <ticket URL>, with commentary indented on the lines after it
package docs
