package rulesurvey

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type moduleRun struct {
	Module          string   `json:"module"`
	Tags            []string `json:"tags"`
	DurationSeconds float64  `json:"duration_seconds"`
	Status          string   `json:"status"`
	packageCounts
}

type repoRun struct {
	Repo            string      `json:"repo"`
	Commit          string      `json:"commit"`
	Modules         []moduleRun `json:"modules"`
	Tags            []string    `json:"tags"`
	GoVersion       string      `json:"go_version"`
	DurationSeconds float64     `json:"duration_seconds"`
	Rules           int         `json:"rules"`
	GoLines         int         `json:"go_lines"`
	Findings        int         `json:"findings"`
	Errors          int         `json:"errors"`
	packageCounts
}

func scan(c scanConfig, out string) (err error) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	findings, err := os.OpenFile(filepath.Join(out, "findings.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, findings.Close()) }()
	failures, err := os.OpenFile(filepath.Join(out, "errors.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, failures.Close()) }()
	findingEncoder, failureEncoder := json.NewEncoder(findings), json.NewEncoder(failures)
	counts, err := scanModule(ctx, c, analyzers, func(f finding) error {
		return findingEncoder.Encode(f)
	}, func(f failure) error {
		return failureEncoder.Encode(f)
	})
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(counts)
}

func runRepo(c scanConfig, out string, modules []string, moduleTags map[string]string, timeout time.Duration) error {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	modules, err := normalizeModules(modules, moduleTags)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	meta := repoRun{
		Repo: c.label, Rules: len(analyzers), Tags: []string{},
		Modules: make([]moduleRun, 0, len(modules)),
	}
	if c.tags != "" {
		meta.Tags = strings.Split(c.tags, ",")
	}
	redact := c.redactor()
	for _, item := range []struct {
		command string
		args    []string
		target  *string
	}{
		{"git", []string{"rev-parse", "HEAD"}, &meta.Commit},
		{"go", []string{"version"}, &meta.GoVersion},
	} {
		cmd := exec.CommandContext(ctx, item.command, item.args...)
		cmd.Dir = c.root
		value, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%s (%s): %w", item.command, redact.Replace(strings.TrimSpace(string(value))), err)
		}
		*item.target = strings.TrimSpace(string(value))
	}
	lines, err := countGoLines(c.root)
	if err != nil {
		return fmt.Errorf("count Go lines: %w", err)
	}
	meta.GoLines = lines
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(out, "findings.jsonl"), func(io.Writer) error { return nil }); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(out, "errors.jsonl"), func(io.Writer) error { return nil }); err != nil {
		return err
	}
	if err := driveModules(ctx, executable, c, out, modules, moduleTags, &meta); err != nil {
		return err
	}
	loadErrors := make(map[string]bool)
	err = readJSONLines(filepath.Join(out, "errors.jsonl"), func(f failure) error {
		meta.Errors++
		loadErrors[f.Module] = loadErrors[f.Module] || f.Kind == "load"
		return nil
	})
	if err != nil {
		return err
	}
	for i, module := range meta.Modules {
		if module.Status == "completed" && module.Analyzed == 0 && loadErrors[module.Module] {
			meta.Modules[i].Status = "load-failed"
		}
	}
	err = readJSONLines(filepath.Join(out, "findings.jsonl"), func(finding) error {
		meta.Findings++
		return nil
	})
	if err != nil {
		return err
	}
	meta.DurationSeconds = time.Since(start).Seconds()
	return writeFile(filepath.Join(out, "run.json"), func(writer io.Writer) error {
		encoder := json.NewEncoder(writer)
		encoder.SetIndent("", "  ")
		return encoder.Encode(meta)
	})
}

func normalizeModules(modules []string, moduleTags map[string]string) ([]string, error) {
	for i, module := range modules {
		if !filepath.IsLocal(module) {
			return nil, fmt.Errorf("invalid module directory %q", module)
		}
		modules[i] = filepath.Clean(module)
	}
	slices.Sort(modules)
	modules = slices.Compact(modules)
	for module := range moduleTags {
		if !slices.Contains(modules, module) {
			return nil, fmt.Errorf("tag override for unlisted module %q", module)
		}
	}
	return modules, nil
}

func driveModules(ctx context.Context, executable string, c scanConfig, out string, modules []string, moduleTags map[string]string, meta *repoRun) (err error) {
	failures, err := os.OpenFile(filepath.Join(out, "errors.jsonl"), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, failures.Close()) }()
	encoder := json.NewEncoder(failures)
	redact := c.redactor()
	for _, module := range modules {
		moduleConfig := c
		if override, ok := moduleTags[module]; ok {
			moduleConfig.tags = override
		}
		result, detail := runModule(ctx, executable, moduleConfig, filepath.Dir(out), module)
		meta.Modules = append(meta.Modules, result)
		meta.Analyzed += result.Analyzed
		meta.Failed += result.Failed
		if detail != "" {
			if err := encoder.Encode(failure{Repo: c.label, Module: module, Kind: result.Status, Error: redact.Replace(detail)}); err != nil {
				return err
			}
		}
	}
	return nil
}

func runModule(ctx context.Context, executable string, c scanConfig, out, module string) (moduleRun, string) {
	result := moduleRun{Module: module, Tags: []string{}, Status: "not-started"}
	if c.tags != "" {
		result.Tags = strings.Split(c.tags, ",")
	}
	if err := ctx.Err(); err != nil {
		return result, err.Error()
	}
	start := time.Now()
	args := []string{"scan", "-root", c.root, "-label", c.label, "-module", module, "-out", out, "-tags", c.tags}
	for _, pattern := range c.patterns {
		args = append(args, "-package", pattern)
	}
	for _, name := range c.redact {
		args = append(args, "-redact", name)
	}
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Env = append(os.Environ(), "GOMAXPROCS=6", "GOWORK=off")
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 2 * time.Second
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	result.DurationSeconds = time.Since(start).Seconds()
	if err != nil {
		result.Status = "scan-failed"
		if ctx.Err() != nil {
			result.Status = "timed-out"
		}
		return result, fmt.Sprintf("%v: %s", err, strings.TrimSpace(stderr.String()))
	}
	if err := json.Unmarshal(data, &result.packageCounts); err != nil {
		result.Status = "scan-failed"
		return result, fmt.Sprintf("decode module counts: %v", err)
	}
	result.Status = "completed"
	return result, ""
}
