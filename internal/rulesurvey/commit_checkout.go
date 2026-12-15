package rulesurvey

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

func (c *commitsConfig) preparePaths(ctx context.Context) (string, error) {
	top, err := surveyGit(ctx, c.root, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	if root := strings.TrimSuffix(string(top), "\n"); root != c.root {
		return "", fmt.Errorf("root must be the Git checkout root (%s)", root)
	}
	c.out, err = surveyDestination(c.root, c.out)
	if err != nil {
		return "", err
	}
	c.work, err = surveyDestination(c.root, c.work)
	if err != nil {
		return "", err
	}
	log, err := surveyDestination(c.root, filepath.Join(c.out, "commits.jsonl"))
	if err != nil {
		return "", err
	}
	if withinDir(c.work, c.out) || withinDir(c.work, log) || withinDir(c.work, c.root) {
		return "", errors.New("scratch clone must not contain the source checkout or commit survey output")
	}
	return log, nil
}

func surveyDestination(root, name string) (string, error) {
	abs, err := filepath.Abs(name)
	if err != nil {
		return "", fmt.Errorf("resolve survey destination: %w", err)
	}
	resolved, err := resolveDestination(abs)
	if err != nil {
		return "", fmt.Errorf("resolve survey destination %s: %w", name, err)
	}
	if withinDir(root, resolved) {
		return "", fmt.Errorf("survey destination %s is inside the source checkout", name)
	}
	return resolved, nil
}

// Resolve symlinks even when the destination has yet to be created.
func resolveDestination(abs string) (string, error) {
	_, err := os.Lstat(abs)
	if err == nil {
		return filepath.EvalSymlinks(abs)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	parent, err := resolveDestination(filepath.Dir(abs))
	if err != nil {
		return "", err
	}
	return filepath.Join(parent, filepath.Base(abs)), nil
}

func withinDir(dir, name string) bool {
	rel, err := filepath.Rel(dir, name)
	return err == nil && filepath.IsLocal(rel)
}

func prepareClone(ctx context.Context, root, work string) error {
	entries, err := os.ReadDir(work)
	if errors.Is(err, os.ErrNotExist) || (err == nil && len(entries) == 0) {
		if err := os.MkdirAll(filepath.Dir(work), 0o755); err != nil {
			return fmt.Errorf("create scratch parent directory: %w", err)
		}
		if _, err := surveyGit(ctx, root, "clone", "--shared", "--no-checkout", "--", root, work); err != nil {
			return err
		}
	} else if err != nil {
		return fmt.Errorf("read scratch directory: %w", err)
	}
	return verifyClone(ctx, root, work)
}

func verifyClone(ctx context.Context, root, work string) error {
	gitDir := filepath.Join(work, ".git")
	alternates := filepath.Join(gitDir, "objects", "info", "alternates")
	resolved, err := filepath.EvalSymlinks(alternates)
	if err != nil {
		return fmt.Errorf("read scratch clone alternates: %w", err)
	}
	if resolved != alternates {
		return errors.New("scratch clone alternates must be inside the scratch clone")
	}
	origin, err := surveyGit(ctx, work, "config", "--local", "--get", "remote.origin.url")
	if err != nil {
		return err
	}
	top, err := surveyGit(ctx, work, "rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	common, err := surveyGit(ctx, work, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return err
	}
	if strings.TrimSuffix(string(top), "\n") != work || strings.TrimSuffix(string(origin), "\n") != root ||
		strings.TrimSuffix(string(common), "\n") != gitDir {
		return errors.New("work directory must be a scratch clone of the source checkout")
	}
	return nil
}

func changedPackagePatterns(root string, changes []string) (map[string][]string, error) {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("resolve scratch checkout: %w", err)
	}
	dirs := make(map[string]bool)
	for _, file := range changes {
		dirs[filepath.Dir(filepath.FromSlash(file))] = true
	}
	patterns := make(map[string][]string)
	for _, dir := range slices.Sorted(maps.Keys(dirs)) {
		hasGo, err := hasGoSource(root, dir)
		if err != nil {
			return nil, err
		}
		if !hasGo {
			continue
		}
		module, err := containingModule(root, dir)
		if err != nil {
			return nil, err
		}
		rel, err := filepath.Rel(module, dir)
		if err != nil {
			return nil, fmt.Errorf("compute package pattern: %w", err)
		}
		pattern := "."
		if rel != "." {
			pattern = "./" + filepath.ToSlash(rel)
		}
		patterns[module] = append(patterns[module], pattern)
	}
	return patterns, nil
}

func hasGoSource(root, dir string) (bool, error) {
	name := filepath.Join(root, dir)
	resolved, err := filepath.EvalSymlinks(name)
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("resolve changed package directory: %w", err)
	}
	if resolved != name {
		return false, nil
	}
	entries, err := os.ReadDir(name)
	if errors.Is(err, syscall.ENOTDIR) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read changed package directory: %w", err)
	}
	return slices.ContainsFunc(entries, func(entry os.DirEntry) bool {
		return entry.Type().IsRegular() && filepath.Ext(entry.Name()) == ".go"
	}), nil
}

func containingModule(root, dir string) (string, error) {
	for ; dir != "."; dir = filepath.Dir(dir) {
		info, err := os.Lstat(filepath.Join(root, dir, "go.mod"))
		if err == nil && info.Mode().IsRegular() {
			return dir, nil
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("find module for changed package: %w", err)
		}
	}
	return ".", nil
}
