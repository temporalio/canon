package rulesurvey

import (
	"encoding/csv"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type commitStats struct {
	commits, lines int
	hits           map[string][]int
}

func (s *commitStats) add(result commitResult) {
	s.commits++
	s.lines += result.AddedGoLines
	counts := make(map[string]int)
	for _, f := range result.Findings {
		counts[f.Rule]++
	}
	for rule, count := range counts {
		s.hits[rule] = append(s.hits[rule], count)
	}
}

func (s commitStats) row(rule string) []string {
	hits := s.hits[rule]
	slices.Sort(hits)
	total := 0
	for _, count := range hits {
		total += count
	}
	return []string{
		rule, strconv.Itoa(s.commits), strconv.Itoa(len(hits)),
		decimal(ratio(len(hits), s.commits)), strconv.Itoa(total),
		strconv.Itoa(nearestRank(hits, 50)), strconv.Itoa(nearestRank(hits, 90)),
		strconv.Itoa(nearestRank(hits, 100)), decimal(1000 * ratio(total, s.lines)),
	}
}

func nearestRank(sorted []int, percentile int) int {
	if len(sorted) == 0 {
		return 0
	}
	return sorted[(percentile*len(sorted)-1)/100]
}

func ratio(numerator, denominator int) float64 {
	if denominator == 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}

func aggregateCommits(out string, names []string) error {
	pool := commitStats{hits: make(map[string][]int)}
	byRepo := make(map[string]*commitStats)
	logs, err := fs.Glob(os.DirFS(out), "*/commits.jsonl")
	if err != nil {
		return fmt.Errorf("find commit survey logs: %w", err)
	}
	if len(logs) == 0 {
		return fmt.Errorf("no commits.jsonl files under %s", out)
	}
	var labels []string
	for _, log := range logs {
		label := filepath.Base(filepath.Dir(log))
		labels = append(labels, label)
		repo := &commitStats{hits: make(map[string][]int)}
		byRepo[label] = repo
		if err := readJSONLines(filepath.Join(out, log), func(result commitResult) error {
			repo.add(result)
			pool.add(result)
			return nil
		}); err != nil {
			return fmt.Errorf("read commit survey for %s: %w", label, err)
		}
	}
	header := strings.Fields("rule commits_total commits_hit hit_rate findings_total median_per_hit p90_per_hit max_per_hit findings_per_1000_added_lines")
	if err := writeCSV(filepath.Join(out, "commits-summary.csv"), header, func(writer *csv.Writer) error {
		for _, name := range names {
			if err := writer.Write(pool.row(name)); err != nil {
				return fmt.Errorf("write pooled rule %s: %w", name, err)
			}
		}
		return nil
	}); err != nil {
		return fmt.Errorf("write pooled commit summary: %w", err)
	}
	return writeCSV(filepath.Join(out, "commits-summary-by-repo.csv"), slices.Insert(header, 1, "repo"), func(writer *csv.Writer) error {
		for _, name := range names {
			for _, label := range labels {
				row := slices.Insert(byRepo[label].row(name), 1, label)
				if err := writer.Write(row); err != nil {
					return fmt.Errorf("write rule %s for %s: %w", name, label, err)
				}
			}
		}
		return nil
	})
}
