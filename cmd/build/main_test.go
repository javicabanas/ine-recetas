package main

import (
	"strings"
	"testing"
	"testing/fstest"
)

const validQuery = `---
id: ipv-barcelona
title: Precio de la vivienda en Barcelona
tags: [vivienda, barcelona]
operation: IPV
table: "25171"
params:
  territorio: Barcelona
  periodo: últimos 8 trimestres
period: trimestral
summary:
  value: "+6,2 %"
  period: 2026T3
  change: variación anual
source_url: https://www.ine.es/jaxiT3/Tabla.htm?t=25171
updatedAt: 2026-12-01
---

## Para qué

Saber si el mercado sube.
`

func TestParseQueryValid(t *testing.T) {
	q, err := parseQuery([]byte(validQuery))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.ID != "ipv-barcelona" || q.Table != "25171" {
		t.Errorf("unexpected fields: %+v", q)
	}
	if q.Params["territorio"] != "Barcelona" {
		t.Errorf("params not parsed: %v", q.Params)
	}
	if q.Summary.Value != "+6,2 %" {
		t.Errorf("summary not parsed: %+v", q.Summary)
	}
	if !strings.HasPrefix(q.Body, "## Para qué") {
		t.Errorf("body not trimmed: %q", q.Body)
	}
}

func TestParseQueryMissingSourceURL(t *testing.T) {
	broken := strings.Replace(validQuery, "source_url: https://www.ine.es/jaxiT3/Tabla.htm?t=25171\n", "", 1)
	_, err := parseQuery([]byte(broken))
	if err == nil || !strings.Contains(err.Error(), "source_url") {
		t.Fatalf("expected source_url error, got %v", err)
	}
}

func TestParseQueryBadDate(t *testing.T) {
	broken := strings.Replace(validQuery, "updatedAt: 2026-12-01", "updatedAt: 1/12/2026", 1)
	_, err := parseQuery([]byte(broken))
	if err == nil || !strings.Contains(err.Error(), "updatedAt") {
		t.Fatalf("expected updatedAt error, got %v", err)
	}
}

func TestParseQueryNoFrontMatter(t *testing.T) {
	_, err := parseQuery([]byte("# Sin front matter\n"))
	if err == nil {
		t.Fatal("expected error for missing front matter")
	}
}

func TestLoadDirSortsAndRejectsDuplicates(t *testing.T) {
	second := strings.Replace(validQuery, "id: ipv-barcelona", "id: paro-ccaa", 1)
	second = strings.Replace(second, "title: Precio de la vivienda en Barcelona", "title: Paro por CCAA", 1)

	fsys := fstest.MapFS{
		"b.md":      {Data: []byte(validQuery)},
		"a.md":      {Data: []byte(second)},
		"notes.txt": {Data: []byte("ignored")},
	}
	queries, err := loadDir(fsys)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(queries) != 2 || queries[0].ID != "paro-ccaa" || queries[1].ID != "ipv-barcelona" {
		t.Errorf("unexpected order/content: %+v", queries)
	}

	fsys["c.md"] = &fstest.MapFile{Data: []byte(validQuery)}
	if _, err := loadDir(fsys); err == nil || !strings.Contains(err.Error(), "duplicate id") {
		t.Fatalf("expected duplicate id error, got %v", err)
	}
}

func TestParseFrontMatterRejectsDeepNesting(t *testing.T) {
	_, err := parseFrontMatter([]byte("params:\n  a:\n    b: c\n"))
	if err == nil {
		t.Fatal("expected error for nested maps deeper than one level")
	}
}

func TestParseFrontMatterQuotesAndComments(t *testing.T) {
	fm, err := parseFrontMatter([]byte("table: \"25171\" # id\ntags: [a, 'b c']\nnote: x # y\n"))
	if err != nil {
		t.Fatal(err)
	}
	if fm.scalars["table"] != "25171" || fm.scalars["note"] != "x" {
		t.Errorf("scalars: %v", fm.scalars)
	}
	if len(fm.lists["tags"]) != 2 || fm.lists["tags"][1] != "b c" {
		t.Errorf("lists: %v", fm.lists)
	}
}
