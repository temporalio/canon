package rulesurvey

import (
	"cmp"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type ruleStats struct {
	count           int
	files, packages map[string]struct{}
}

type repoStats struct {
	label string
	lines int
	rules map[string]*ruleStats
}

type location struct {
	file string
	line int
}

type rulePair struct{ a, b string }

func aggregate(out string, names []string) error {
	logs, err := filepath.Glob(filepath.Join(out, "*", "findings.jsonl"))
	if err != nil {
		return err
	}
	if len(logs) == 0 {
		return fmt.Errorf("no findings.jsonl files under %s", out)
	}
	knownRules := make(map[string]bool)
	for _, name := range names {
		knownRules[name] = true
	}
	var repos []repoStats
	totals := make(map[string]int)
	cofires := make(map[rulePair]int)
	for _, log := range logs {
		stats, locations, err := readRepoStats(log, knownRules)
		if err != nil {
			return err
		}
		for name, record := range stats.rules {
			totals[name] += record.count
		}
		for _, hits := range locations {
			rules := slices.Sorted(maps.Keys(hits))
			for i, a := range rules {
				for _, b := range rules[i+1:] {
					cofires[rulePair{a, b}] += min(hits[a], hits[b])
				}
			}
		}
		repos = append(repos, stats)
	}
	if err := writeSummary(out, names, repos); err != nil {
		return err
	}
	if err := writeZeros(out, names, repos, totals); err != nil {
		return err
	}
	return writeCofires(out, cofires, totals)
}

func readRepoStats(log string, knownRules map[string]bool) (repoStats, map[location]map[string]int, error) {
	dir := filepath.Dir(log)
	label := filepath.Base(dir)
	data, err := os.ReadFile(filepath.Join(dir, "run.json"))
	if err != nil {
		return repoStats{}, nil, err
	}
	var run repoRun
	if err := json.Unmarshal(data, &run); err != nil {
		return repoStats{}, nil, fmt.Errorf("decode run metadata for %s: %w", label, err)
	}
	if run.Repo != label || run.GoLines < 0 {
		return repoStats{}, nil, fmt.Errorf("invalid run metadata for %s", label)
	}
	stats := repoStats{label: label, lines: run.GoLines, rules: make(map[string]*ruleStats)}
	locations := make(map[location]map[string]int)
	err = readJSONLines(log, func(f finding) error {
		if f.Repo != label || !knownRules[f.Rule] {
			return fmt.Errorf("invalid finding label or rule in %s: %q, %q", label, f.Repo, f.Rule)
		}
		record := stats.rules[f.Rule]
		if record == nil {
			record = &ruleStats{files: make(map[string]struct{}), packages: make(map[string]struct{})}
			stats.rules[f.Rule] = record
		}
		record.count++
		if f.Package != "" {
			record.packages[f.Package] = struct{}{}
		}
		if f.File != "" {
			record.files[f.File] = struct{}{}
		}
		if f.File != "" && f.Line > 0 {
			pos := location{f.File, f.Line}
			if locations[pos] == nil {
				locations[pos] = make(map[string]int)
			}
			locations[pos][f.Rule]++
		}
		return nil
	})
	return stats, locations, err
}

func writeSummary(out string, names []string, repos []repoStats) error {
	return writeCSV(filepath.Join(out, "summary.csv"), []string{
		"rule", "repo", "findings", "files", "packages", "go_lines", "findings_per_1000_lines",
	}, func(csv *csv.Writer) error {
		for _, name := range names {
			for _, repo := range repos {
				record := ruleStats{}
				if hit := repo.rules[name]; hit != nil {
					record = *hit
				}
				rate := 0.0
				if repo.lines > 0 {
					rate = 1000 * float64(record.count) / float64(repo.lines)
				}
				row := []string{
					name, repo.label, strconv.Itoa(record.count), strconv.Itoa(len(record.files)),
					strconv.Itoa(len(record.packages)), strconv.Itoa(repo.lines), decimal(rate),
				}
				if err := csv.Write(row); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func writeZeros(out string, names []string, repos []repoStats, totals map[string]int) error {
	var text strings.Builder
	for _, repo := range repos {
		fmt.Fprintln(&text, repo.label)
		for _, name := range names {
			if repo.rules[name] == nil {
				fmt.Fprintln(&text, name)
			}
		}
		fmt.Fprintln(&text)
	}
	fmt.Fprintln(&text, "all")
	for _, name := range names {
		if totals[name] == 0 {
			fmt.Fprintln(&text, name)
		}
	}
	return os.WriteFile(filepath.Join(out, "zero.txt"), []byte(text.String()), 0o644)
}

func writeCofires(out string, cofires map[rulePair]int, totals map[string]int) error {
	jaccard := func(pair rulePair) float64 {
		shared := cofires[pair]
		return float64(shared) / float64(totals[pair.a]+totals[pair.b]-shared)
	}
	var pairs []rulePair
	for pair, shared := range cofires {
		if shared >= 3 {
			pairs = append(pairs, pair)
		}
	}
	slices.SortFunc(pairs, func(a, b rulePair) int {
		return cmp.Or(cmp.Compare(cofires[b], cofires[a]), cmp.Compare(jaccard(b), jaccard(a)), cmp.Compare(a.a, b.a), cmp.Compare(a.b, b.b))
	})
	return writeCSV(filepath.Join(out, "cofiring.csv"), []string{
		"rule_a", "rule_b", "cofire", "findings_a", "findings_b", "jaccard",
	}, func(csv *csv.Writer) error {
		for _, pair := range pairs {
			row := []string{
				pair.a, pair.b, strconv.Itoa(cofires[pair]), strconv.Itoa(totals[pair.a]),
				strconv.Itoa(totals[pair.b]), decimal(jaccard(pair)),
			}
			if err := csv.Write(row); err != nil {
				return err
			}
		}
		return nil
	})
}

func writeCSV(path string, header []string, write func(*csv.Writer) error) error {
	return writeFile(path, func(writer io.Writer) error {
		csv := csv.NewWriter(writer)
		if err := csv.Write(header); err != nil {
			return err
		}
		if err := write(csv); err != nil {
			return err
		}
		csv.Flush()
		return csv.Error()
	})
}

func decimal(value float64) string { return strconv.FormatFloat(value, 'f', 6, 64) }
