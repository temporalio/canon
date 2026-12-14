package rulesurvey

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type commitRevision struct {
	Commit string `json:"commit"`
	Date   string `json:"date"`
	Parent string `json:"parent"`
}

func surveyGit(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(slices.DeleteFunc(os.Environ(), gitCheckoutOverride), "GIT_OPTIONAL_LOCKS=0", "GIT_NO_LAZY_FETCH=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %s: %w", args[0], strings.TrimSpace(stderr.String()), err)
	}
	return output, nil
}

func gitCheckoutOverride(entry string) bool {
	name, _, _ := strings.Cut(entry, "=")
	switch name {
	case "GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE",
		"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES",
		"GIT_CONFIG", "GIT_CONFIG_COUNT", "GIT_CONFIG_PARAMETERS":
		return true
	default:
		return false
	}
}

func selectCommits(ctx context.Context, root, ref string, limit int) ([]commitRevision, int, error) {
	head, err := surveyGit(ctx, root, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return nil, 0, err
	}
	log, err := surveyGit(ctx, root, "log", "--no-show-signature", "--first-parent", "--no-merges", "--format=%H %cI %P", strings.TrimSpace(string(head)), "--")
	if err != nil {
		return nil, 0, err
	}
	var selected []commitRevision
	skipped := 0
	for line := range strings.Lines(string(log)) {
		fields := strings.Fields(line)
		if len(fields) < 2 || len(fields) > 3 {
			return nil, skipped, fmt.Errorf("invalid Git log entry %q", line)
		}
		rev := commitRevision{Commit: fields[0], Date: fields[1]}
		if len(fields) == 3 {
			rev.Parent = fields[2]
		}
		changes, err := changedGoFiles(ctx, root, rev, true)
		if err != nil {
			return nil, skipped, fmt.Errorf("select commit %s: %w", rev.Commit, err)
		}
		if len(changes) == 0 {
			skipped++
			continue
		}
		selected = append(selected, rev)
		if len(selected) == limit {
			break
		}
	}
	return selected, skipped, nil
}

func commitDiff(ctx context.Context, root string, rev commitRevision, options ...string) ([]byte, error) {
	parent := rev.Parent
	if parent == "" {
		tree, err := surveyGit(ctx, root, "hash-object", "-t", "tree", "--stdin")
		if err != nil {
			return nil, err
		}
		parent = strings.TrimSpace(string(tree))
	}
	args := []string{"diff", "--find-renames", "--no-ext-diff", "--no-color"}
	args = append(args, options...)
	args = append(args, parent, rev.Commit, "--", "*.go")
	return surveyGit(ctx, root, args...)
}

func changedGoFiles(ctx context.Context, root string, rev commitRevision, firstOnly bool) ([]string, error) {
	// Raw diff entries provide the same paths as --name-only and identify
	// the blob to check for generated code, even when the file was deleted.
	diff, err := commitDiff(ctx, root, rev, "--raw", "-z", "--no-abbrev")
	if err != nil {
		return nil, err
	}
	var changes []string
	for len(diff) > 0 {
		entry, file, rest, err := nextRawChange(diff)
		if err != nil {
			return nil, fmt.Errorf("read changed paths for %s: %w", rev.Commit, err)
		}
		diff = rest
		if !surveyGoFile(file) {
			continue
		}
		handwritten, err := isHandwrittenBlob(ctx, root, entry)
		if err != nil {
			return nil, fmt.Errorf("classify %s: %w", file, err)
		}
		if !handwritten {
			continue
		}
		changes = append(changes, file)
		if firstOnly {
			break
		}
	}
	return changes, nil
}

func nextRawChange(diff []byte) (fields []string, file string, rest []byte, err error) {
	header, rest, _ := bytes.Cut(diff, []byte{0})
	fields = strings.Fields(string(header))
	if len(fields) != 5 {
		return nil, "", nil, fmt.Errorf("invalid raw Git diff entry %q", header)
	}
	name, rest, ok := bytes.Cut(rest, []byte{0})
	if ok && strings.HasPrefix(fields[4], "R") {
		name, rest, ok = bytes.Cut(rest, []byte{0})
	}
	if !ok {
		return nil, "", nil, fmt.Errorf("missing path for raw Git diff entry %q", header)
	}
	return fields, string(name), rest, nil
}

func isHandwrittenBlob(ctx context.Context, root string, fields []string) (bool, error) {
	mode, blob := fields[1], fields[3]
	if mode == "000000" {
		mode, blob = strings.TrimPrefix(fields[0], ":"), fields[2]
	}
	if !strings.HasPrefix(mode, "100") {
		return false, nil
	}
	source, err := surveyGit(ctx, root, "cat-file", "blob", blob)
	if err != nil {
		return false, err
	}
	return !isGenerated(source), nil
}

func surveyGoFile(file string) bool {
	return path.Ext(file) == ".go" && !slices.ContainsFunc(strings.Split(path.Dir(file), "/"), func(dir string) bool {
		return dir == "vendor" || dir == "testdata"
	})
}

type lineRange struct {
	start, count int
}

type addedLines map[string][]lineRange

var addedHunk = regexp.MustCompile(`^@@ -[0-9]+(?:,[0-9]+)? \+([0-9]+)(?:,([0-9]+))? @@`)

func parseAddedLines(diff []byte) (addedLines, error) {
	added := make(addedLines)
	var file string
	for line := range strings.Lines(string(diff)) {
		switch {
		case strings.HasPrefix(line, "diff --git "):
			file = ""
		case file == "" && strings.HasPrefix(line, "+++ "):
			var err error
			file, err = diffFile(strings.TrimSuffix(line[4:], "\n"))
			if err != nil {
				return nil, err
			}
		case file != "" && strings.HasPrefix(line, "@@ "):
			hunk, err := parseAddedHunk(line)
			if err != nil {
				return nil, err
			}
			if hunk.count > 0 {
				added[file] = append(added[file], hunk)
			}
		default:
			continue
		}
	}
	return added, nil
}

func diffFile(header string) (string, error) {
	header = strings.TrimSuffix(header, "\t")
	if strings.HasPrefix(header, `"`) {
		name, err := strconv.Unquote(header)
		if err != nil {
			return "", fmt.Errorf("decode Git diff path: %w", err)
		}
		header = name
	}
	file, ok := strings.CutPrefix(header, "b/")
	if header != "/dev/null" && !ok {
		return "", fmt.Errorf("invalid Git diff path %q", header)
	}
	return file, nil
}

func parseAddedHunk(line string) (lineRange, error) {
	match := addedHunk.FindStringSubmatch(line)
	if match == nil {
		return lineRange{}, fmt.Errorf("invalid Git diff hunk %q", line)
	}
	start, err := strconv.Atoi(match[1])
	if err != nil {
		return lineRange{}, fmt.Errorf("decode Git diff hunk start: %w", err)
	}
	count := 1
	if match[2] != "" {
		count, err = strconv.Atoi(match[2])
		if err != nil {
			return lineRange{}, fmt.Errorf("decode Git diff hunk length: %w", err)
		}
	}
	return lineRange{start, count}, nil
}

func (a addedLines) contains(file string, line int) bool {
	return slices.ContainsFunc(a[file], func(hunk lineRange) bool {
		return line >= hunk.start && line-hunk.start < hunk.count
	})
}
