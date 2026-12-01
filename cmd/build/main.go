// Command build reads every query file in consultas/ and writes docs/datos.json,
// the single data file the static page loads.
//
// Usage:
//
//	go run ./cmd/build [-in consultas] [-out docs/datos.json]
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Query is one "recipe": a reproducible request to the INE API.
// Field names mirror the front matter keys of consultas/<id>.md.
type Query struct {
	ID        string            `json:"id"`
	Title     string            `json:"title"`
	Tags      []string          `json:"tags"`
	Operation string            `json:"operation"`
	Table     string            `json:"table"`
	Params    map[string]string `json:"params"`
	Period    string            `json:"period"`
	Summary   Summary           `json:"summary"`
	SourceURL string            `json:"source_url"`
	UpdatedAt string            `json:"updatedAt"`
	Body      string            `json:"body"`
	Series    []Point           `json:"series,omitempty"`
}

// Point is one observation of an optional series stored in datos/<id>.json.
type Point struct {
	Period string  `json:"period"`
	Value  float64 `json:"value"`
}

// Summary is the headline figure shown in the list view.
type Summary struct {
	Value  string `json:"value"`
	Period string `json:"period"`
	Change string `json:"change"`
}

// Output is the shape of docs/datos.json.
type Output struct {
	GeneratedAt string  `json:"generated_at"`
	Queries     []Query `json:"queries"`
}

const frontMatterDelim = "---"

func main() {
	in := flag.String("in", "consultas", "directory with <id>.md query files")
	out := flag.String("out", "docs/datos.json", "output JSON file")
	series := flag.String("series", "datos", "directory with optional <id>.json series")
	flag.Parse()

	if err := run(*in, *series, *out); err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		os.Exit(1)
	}
}

func run(inDir, seriesDir, outPath string) error {
	queries, err := loadDir(os.DirFS(inDir))
	if err != nil {
		return err
	}
	for i := range queries {
		series, err := loadSeries(filepath.Join(seriesDir, queries[i].ID+".json"))
		if err != nil {
			return err
		}
		queries[i].Series = series
	}

	output := Output{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Queries:     queries,
	}
	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Errorf("encode output: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}
	// datos.js lets the page work from file:// too, where fetch() is blocked.
	jsPath := strings.TrimSuffix(outPath, filepath.Ext(outPath)) + ".js"
	js := append([]byte("window.INE_DATOS = "), data...)
	js = append(js, []byte(";\n")...)
	if err := os.WriteFile(jsPath, js, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", jsPath, err)
	}
	fmt.Printf("build: %d queries -> %s, %s\n", len(queries), outPath, jsPath)
	return nil
}

// loadSeries reads an optional series file. A missing file is not an error.
func loadSeries(path string) ([]Point, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var series []Point
	if err := json.Unmarshal(raw, &series); err != nil {
		return nil, fmt.Errorf("%s: expected [{\"period\":..., \"value\":...}]: %w", path, err)
	}
	return series, nil
}

// loadDir parses every *.md file in fsys, sorted by title.
// It accepts an fs.FS so tests can use fstest.MapFS.
func loadDir(fsys fs.FS) ([]Query, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read query dir: %w", err)
	}

	var queries []Query
	seen := make(map[string]string)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".md") {
			continue
		}
		raw, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		q, err := parseQuery(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if other, dup := seen[q.ID]; dup {
			return nil, fmt.Errorf("%s: duplicate id %q (also in %s)", name, q.ID, other)
		}
		seen[q.ID] = name
		queries = append(queries, q)
	}
	if len(queries) == 0 {
		return nil, errors.New("no query files found")
	}
	sort.Slice(queries, func(i, j int) bool { return queries[i].Title < queries[j].Title })
	return queries, nil
}

// parseQuery splits YAML front matter from the Markdown body and validates
// the required fields. A query without a source_url is rejected on purpose:
// every figure must be traceable to the official INE table.
func parseQuery(raw []byte) (Query, error) {
	front, body, err := splitFrontMatter(raw)
	if err != nil {
		return Query{}, err
	}

	fm, err := parseFrontMatter(front)
	if err != nil {
		return Query{}, fmt.Errorf("invalid front matter: %w", err)
	}
	q := Query{
		ID:        fm.scalars["id"],
		Title:     fm.scalars["title"],
		Tags:      fm.lists["tags"],
		Operation: fm.scalars["operation"],
		Table:     fm.scalars["table"],
		Params:    fm.maps["params"],
		Period:    fm.scalars["period"],
		SourceURL: fm.scalars["source_url"],
		UpdatedAt: fm.scalars["updatedAt"],
		Body:      strings.TrimSpace(string(body)),
	}
	if summary := fm.maps["summary"]; summary != nil {
		q.Summary = Summary{Value: summary["value"], Period: summary["period"], Change: summary["change"]}
	}
	if q.Params == nil {
		q.Params = map[string]string{}
	}
	if q.Tags == nil {
		q.Tags = []string{}
	}

	required := []struct{ name, value string }{
		{"id", q.ID},
		{"title", q.Title},
		{"operation", q.Operation},
		{"table", q.Table},
		{"source_url", q.SourceURL},
		{"updatedAt", q.UpdatedAt},
	}
	var missing []string
	for _, f := range required {
		if strings.TrimSpace(f.value) == "" {
			missing = append(missing, f.name)
		}
	}
	if len(missing) > 0 {
		return Query{}, fmt.Errorf("missing required fields: %s", strings.Join(missing, ", "))
	}
	if !strings.HasPrefix(q.SourceURL, "https://") {
		return Query{}, fmt.Errorf("source_url must start with https://, got %q", q.SourceURL)
	}
	if _, err := time.Parse("2006-01-02", q.UpdatedAt); err != nil {
		return Query{}, fmt.Errorf("updatedAt must be YYYY-MM-DD, got %q", q.UpdatedAt)
	}
	return q, nil
}

// splitFrontMatter returns the YAML between the first two "---" lines and the
// remaining Markdown. The file must start with the delimiter.
func splitFrontMatter(raw []byte) (front, body []byte, err error) {
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) // tolerate a BOM from Windows editors
	lines := bytes.SplitN(raw, []byte("\n"), 2)
	if len(lines) < 2 || strings.TrimRight(string(lines[0]), "\r") != frontMatterDelim {
		return nil, nil, errors.New("file must start with a '---' front matter line")
	}
	rest := lines[1]
	idx := bytes.Index(rest, []byte("\n"+frontMatterDelim))
	if idx < 0 {
		return nil, nil, errors.New("front matter is not closed with '---'")
	}
	front = rest[:idx]
	body = rest[idx+len("\n"+frontMatterDelim):]
	return front, body, nil
}
