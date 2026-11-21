package regresql

import (
	"path/filepath"
	"regexp"
	"strings"
)

type (
	filters struct {
		run    *regexp.Regexp
		runRaw string
		paths  []string
	}

	skips struct{ noTest, noBaseline bool }
)

func newFilters(run string, paths []string) filters {
	if run == "" {
		return filters{paths: paths}
	}
	if re, err := regexp.Compile(run); err == nil {
		return filters{run: re, paths: paths}
	}
	return filters{runRaw: run, paths: paths}
}

func (f filters) selects(pq *PlannedQuery, s skips) (ok bool, reason string) {
	if !f.matchesRun(filepath.Base(pq.SQLPath), pq.Query.Name) || !f.matchesPath(pq.RelPath) {
		return false, ""
	}

	opts := pq.Query.GetRegressQLOptions()
	if s.noTest && opts.NoTest {
		return false, "notest"
	}
	if s.noBaseline && opts.NoBaseline {
		return false, "nobaseline"
	}
	return true, ""
}

func (f filters) matchesRun(fileName, queryName string) bool {
	switch {
	case f.run != nil:
		return f.run.MatchString(fileName) || f.run.MatchString(queryName)
	case f.runRaw != "":
		return strings.Contains(fileName, f.runRaw) || strings.Contains(queryName, f.runRaw)
	default:
		return true
	}
}

func (f filters) matchesPath(filePath string) bool {
	if len(f.paths) == 0 {
		return true
	}

	cleanPath := filepath.Clean(filePath)

	for _, pattern := range f.paths {
		cleanPattern := filepath.Clean(pattern)

		// "orders" matches "orders/get.sql" but not "orders_old/get.sql"
		if cleanPath == cleanPattern || strings.HasPrefix(cleanPath, cleanPattern+string(filepath.Separator)) {
			return true
		}

		if matched, _ := filepath.Match(cleanPattern, cleanPath); matched {
			return true
		}
	}
	return false
}
