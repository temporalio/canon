package rulesurvey

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type commitFinding struct {
	Rule    string `json:"rule"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

type commitResult struct {
	commitRevision
	GoFilesChanged   int             `json:"go_files_changed"`
	AddedGoLines     int             `json:"added_go_lines"`
	PackagesAnalyzed int             `json:"packages_analyzed"`
	Findings         []commitFinding `json:"findings"`
	Errors           []failure       `json:"errors"`
}

type commitsConfig struct {
	scanConfig
	ref, out, work string
	limit          int
	timeout        time.Duration
	commitTimeout  time.Duration
	modules        []string
	moduleTags     map[string]string
}

func runCommitsCommand(flags *flag.FlagSet, args []string, out *string) error {
	var c commitsConfig
	addSurveyFlags(flags, &c.scanConfig)
	modules, cTags := addModuleFlags(flags)
	flags.StringVar(&c.ref, "ref", "HEAD", "start of the first-parent history")
	flags.IntVar(&c.limit, "n", 100, "number of commits to select")
	flags.DurationVar(&c.timeout, "timeout", 3*time.Hour, "total survey timeout")
	flags.DurationVar(&c.commitTimeout, "commit-timeout", 10*time.Minute, "timeout per commit")
	flags.StringVar(&c.work, "work", "", "scratch Git clone (defaults to <out>/<label>/work)")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse commits flags: %w", err)
	}
	if err := c.validate(); err != nil {
		return err
	}
	if c.limit <= 0 || c.timeout <= 0 || c.commitTimeout <= 0 {
		return errors.New("n, timeout, and commit-timeout must be positive")
	}
	var err error
	c.modules, err = normalizeModules(strings.Split(*modules, ","), cTags)
	if err != nil {
		return err
	}
	c.moduleTags = cTags
	c.out = filepath.Join(*out, c.label)
	if c.work == "" {
		c.work = filepath.Join(c.out, "work")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return surveyCommits(ctx, c)
}

func surveyCommits(ctx context.Context, c commitsConfig) (err error) {
	log, err := c.preparePaths(ctx)
	if err != nil {
		return err
	}
	selected, skipped, err := selectCommits(ctx, c.root, c.ref, c.limit)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Selected %d commits, skipped %d with no handwritten Go changes\n", len(selected), skipped)
	seen := make(map[string]bool)
	err = readJSONLines(log, func(result commitResult) error {
		seen[result.Commit] = true
		return nil
	})
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read commit survey log: %w", err)
	}
	pending := slices.DeleteFunc(selected, func(rev commitRevision) bool { return seen[rev.Commit] })
	if len(pending) > 0 {
		if err := prepareClone(ctx, c.root, c.work); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(c.out, 0o755); err != nil {
		return fmt.Errorf("create commit survey output: %w", err)
	}
	file, err := os.OpenFile(log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open commit survey log: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return c.appendCommits(ctx, pending, json.NewEncoder(file))
}

func (c commitsConfig) appendCommits(ctx context.Context, pending []commitRevision, encoder *json.Encoder) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate survey executable: %w", err)
	}
	for _, rev := range pending {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("commit survey interrupted: %w", err)
		}
		result := commitResult{commitRevision: rev, Findings: []commitFinding{}, Errors: []failure{}}
		commitCtx, cancel := context.WithTimeout(ctx, c.commitTimeout)
		err := c.analyzeCommit(commitCtx, executable, &result)
		contextErr := commitCtx.Err()
		cancel()
		if err := errors.Join(err, contextErr); err != nil {
			result.Errors = append(result.Errors, failure{
				Repo: c.label, Kind: "commit", Error: c.scratchConfig().redactor().Replace(err.Error()),
			})
		}
		if err := encoder.Encode(result); err != nil {
			return fmt.Errorf("append commit %s: %w", rev.Commit, err)
		}
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("commit survey interrupted: %w", err)
	}
	return nil
}

func (c commitsConfig) scratchConfig() scanConfig {
	scan := c.scanConfig
	scan.root = c.work
	scan.redact = append(slices.Clone(scan.redact), c.root)
	return scan
}

func (c commitsConfig) analyzeCommit(ctx context.Context, executable string, result *commitResult) error {
	changes, err := changedGoFiles(ctx, c.work, result.commitRevision, false)
	if err != nil {
		return err
	}
	result.GoFilesChanged = len(changes)
	diff, err := commitDiff(ctx, c.work, result.commitRevision, "-U0", "--inter-hunk-context=0",
		"--src-prefix=a/", "--dst-prefix=b/", "--output-indicator-new=+", "--text", "--no-textconv")
	if err != nil {
		return err
	}
	added, err := parseAddedLines(diff)
	if err != nil {
		return err
	}
	eligible := make(addedLines)
	for _, file := range changes {
		hunks := added[file]
		eligible[file] = hunks
		for _, hunk := range hunks {
			result.AddedGoLines += hunk.count
		}
	}
	if _, err := surveyGit(ctx, c.work, "-c", "core.hooksPath=/dev/null", "checkout", "--detach", "--force", result.Commit); err != nil {
		return err
	}
	patterns, err := changedPackagePatterns(c.work, changes)
	if err != nil {
		return err
	}
	return c.scanChangedPackages(ctx, executable, patterns, eligible, result)
}

func (c commitsConfig) scanChangedPackages(ctx context.Context, executable string, patterns map[string][]string, added addedLines, result *commitResult) (err error) {
	temp, err := os.MkdirTemp(c.out, ".scan-")
	if err != nil {
		return fmt.Errorf("create commit scan output: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
	dir := filepath.Join(temp, c.label)
	if err := os.Mkdir(dir, 0o755); err != nil {
		return fmt.Errorf("create module scan output: %w", err)
	}
	scan := c.scratchConfig()
	for _, module := range c.modules {
		if len(patterns[module]) == 0 {
			continue
		}
		scan.patterns = patterns[module]
		scan.tags = c.tags
		if override, ok := c.moduleTags[module]; ok {
			scan.tags = override
		}
		run, detail := runModule(ctx, executable, scan, temp, module)
		result.PackagesAnalyzed += run.Analyzed
		if detail != "" {
			result.Errors = append(result.Errors, failure{Repo: c.label, Module: module, Kind: run.Status, Error: scan.redactor().Replace(detail)})
		}
	}
	return result.collect(dir, added)
}

func (r *commitResult) collect(dir string, added addedLines) error {
	findingsErr := readJSONLines(filepath.Join(dir, "findings.jsonl"), func(f finding) error {
		if added.contains(f.File, f.Line) {
			r.Findings = append(r.Findings, commitFinding{f.Rule, f.File, f.Line, f.Message})
		}
		return nil
	})
	failuresErr := readJSONLines(filepath.Join(dir, "errors.jsonl"), func(f failure) error {
		r.Errors = append(r.Errors, f)
		return nil
	})
	return errors.Join(ignoreMissingLog(findingsErr), ignoreMissingLog(failuresErr))
}

func ignoreMissingLog(err error) error {
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
