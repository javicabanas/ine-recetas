package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"strings"
)

// frontMatter is the parsed subset of YAML used by query files:
//
//	key: value
//	key: "quoted value"
//	key: [a, b, c]
//	key:
//	  sub: value
//
// Anything else (multi-line strings, nested lists, anchors) is rejected with a
// clear error. Keeping the grammar this small avoids a YAML dependency and
// makes malformed files fail loudly instead of silently.
type frontMatter struct {
	scalars map[string]string
	lists   map[string][]string
	maps    map[string]map[string]string
}

func parseFrontMatter(raw []byte) (*frontMatter, error) {
	fm := &frontMatter{
		scalars: map[string]string{},
		lists:   map[string][]string{},
		maps:    map[string]map[string]string{},
	}

	scanner := bufio.NewScanner(bytes.NewReader(raw))
	var currentMap string // key of the map being filled by indented lines
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimRight(scanner.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}

		indented := strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
		key, value, err := splitKeyValue(strings.TrimSpace(line))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}

		switch {
		case indented && currentMap != "":
			if value == "" {
				return nil, fmt.Errorf("line %d: nested maps deeper than one level are not supported", lineNo)
			}
			fm.maps[currentMap][key] = unquote(value)
		case indented:
			return nil, fmt.Errorf("line %d: unexpected indentation", lineNo)
		case value == "":
			currentMap = key
			fm.maps[key] = map[string]string{}
		case strings.HasPrefix(value, "["):
			currentMap = ""
			list, err := parseList(value)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNo, err)
			}
			fm.lists[key] = list
		default:
			currentMap = ""
			fm.scalars[key] = unquote(value)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return fm, nil
}

func splitKeyValue(line string) (key, value string, err error) {
	idx := strings.Index(line, ":")
	if idx <= 0 {
		return "", "", errors.New("expected 'key: value'")
	}
	key = strings.TrimSpace(line[:idx])
	value = strings.TrimSpace(line[idx+1:])
	if strings.ContainsAny(key, " \t") {
		return "", "", fmt.Errorf("invalid key %q", key)
	}
	return key, stripComment(value), nil
}

// stripComment removes a trailing " # comment" outside quotes.
func stripComment(value string) string {
	if strings.HasPrefix(value, `"`) || strings.HasPrefix(value, `'`) {
		if end := strings.IndexByte(value[1:], value[0]); end >= 0 {
			return value[:end+2]
		}
		return value
	}
	if idx := strings.Index(value, " #"); idx >= 0 {
		return strings.TrimSpace(value[:idx])
	}
	return value
}

func parseList(value string) ([]string, error) {
	if !strings.HasSuffix(value, "]") {
		return nil, errors.New("list must be written on one line as [a, b, c]")
	}
	inner := strings.TrimSpace(value[1 : len(value)-1])
	if inner == "" {
		return []string{}, nil
	}
	parts := strings.Split(inner, ",")
	list := make([]string, 0, len(parts))
	for _, p := range parts {
		item := unquote(strings.TrimSpace(p))
		if item == "" {
			return nil, errors.New("empty list item")
		}
		list = append(list, item)
	}
	return list, nil
}

func unquote(value string) string {
	if len(value) >= 2 {
		first, last := value[0], value[len(value)-1]
		if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
}
