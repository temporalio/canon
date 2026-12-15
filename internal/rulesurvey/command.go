package rulesurvey

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Run executes a survey subcommand with its flags.
func Run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: rulesurvey <run|scan|aggregate|commits|aggregate-commits> [flags]")
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	out := flags.String("out", "survey-out", "survey output directory")
	switch args[0] {
	case "commits":
		return runCommitsCommand(flags, args[1:], out)
	case "aggregate-commits":
		if err := flags.Parse(args[1:]); err != nil {
			return fmt.Errorf("parse aggregate-commits flags: %w", err)
		}
		return aggregateCommits(*out, ruleNames())
	case "aggregate":
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		return aggregate(*out, ruleNames())
	case "run", "scan":
		var config scanConfig
		addSurveyFlags(flags, &config)
		if args[0] == "scan" {
			flags.StringVar(&config.module, "module", ".", "module directory relative to the root")
			flags.Func("package", "Go package pattern (repeatable, defaults to ./...)", func(value string) error {
				config.patterns = append(config.patterns, value)
				return nil
			})
			if err := flags.Parse(args[1:]); err != nil {
				return err
			}
			if err := config.validate(); err != nil {
				return err
			}
			return scan(config, filepath.Join(*out, config.label))
		}
		modules, moduleTags := addModuleFlags(flags)
		timeout := flags.Duration("timeout", 90*time.Minute, "total repository timeout")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if err := config.validate(); err != nil {
			return err
		}
		if *timeout <= 0 {
			return errors.New("timeout must be positive")
		}
		return runRepo(config, filepath.Join(*out, config.label), strings.Split(*modules, ","), moduleTags, *timeout)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func addSurveyFlags(flags *flag.FlagSet, config *scanConfig) {
	flags.StringVar(&config.root, "root", "", "repository root")
	flags.StringVar(&config.label, "label", "", "repository label")
	flags.StringVar(&config.tags, "tags", "", "comma-separated Go build tags")
	flags.Func("redact", "replace this string in diagnostic text with the repository label (repeatable)", func(value string) error {
		config.redact = append(config.redact, value)
		return nil
	})
}

func addModuleFlags(flags *flag.FlagSet) (*string, map[string]string) {
	moduleTags := make(map[string]string)
	flags.Func("module-tags", "override build tags for a module (directory=tags, repeatable)", func(value string) error {
		module, tags, ok := strings.Cut(value, "=")
		if !ok || !filepath.IsLocal(module) {
			return fmt.Errorf("invalid module tag override %q", value)
		}
		moduleTags[filepath.Clean(module)] = tags
		return nil
	})
	modules := flags.String("modules", ".", "comma-separated module directories relative to the root")
	return modules, moduleTags
}

func (c *scanConfig) validate() error {
	if c.root == "" || c.label == "." || c.label == "all" || !filepath.IsLocal(c.label) || filepath.Base(c.label) != c.label {
		return errors.New("a repository root and a single-directory label other than all are required")
	}
	root, err := filepath.Abs(c.root)
	if err != nil {
		return err
	}
	c.root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("resolve repository root: %w", err)
	}
	if c.module != "" && !filepath.IsLocal(c.module) {
		return fmt.Errorf("invalid module directory %q", c.module)
	}
	return nil
}

func readJSONLines[T any](path string, visit func(T) error) (err error) {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	decoder := json.NewDecoder(file)
	for {
		var value T
		if err := decoder.Decode(&value); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("decode %s: %w", path, err)
		}
		if err := visit(value); err != nil {
			return err
		}
	}
}

func writeFile(path string, write func(io.Writer) error) (err error) {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return write(file)
}
