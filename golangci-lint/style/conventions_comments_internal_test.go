package style

import (
	"strings"
	"testing"
)

// FuzzLink checks that a TODO line's link and the rest after it are parts
// of the line, in order, and that the link is a URL without the parenthesis
// that closes an owner holding it.
func FuzzLink(f *testing.F) {
	for _, seed := range []string{
		"TODO(alex): https://example.com/issues/1",
		"TODO(https://github.com/x/y/issues/1): text",
		"TODO(https://en.wikipedia.org/wiki/A_(b)): text",
		"TODO(unclosed https://x.y/1",
		"TODO(): https://x.y/1)",
		"no link",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		line := commentLine{text: text}
		link, rest := line.link()
		if link == "" {
			if rest != "" {
				t.Fatalf("link(%q) = %q, %q; want no rest without a link", text, link, rest)
			}
			return
		}
		at := strings.Index(text, link)
		if at < 0 || !strings.HasPrefix(link, "http") || !strings.HasSuffix(text, rest) || at+len(link) > len(text)-len(rest) {
			t.Fatalf("link(%q) = %q, %q; want a link and then the rest of the line", text, link, rest)
		}
		if closing := line.ownerEnd(); closing >= 0 && at < closing && at+len(link) > closing {
			t.Fatalf("link(%q) = %q runs past the owner's closing parenthesis at %d", text, link, closing)
		}
	})
}
