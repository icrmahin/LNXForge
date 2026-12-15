package config

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type Config struct {
	AutoExecute      []string
	SkipConfirmation bool
	SizeBypass       bool
}

// Parse accepts the deliberately small top-level TOML schema used by LNXForge.
// Unknown keys and malformed values are rejected instead of silently ignored.
func Parse(content string) (Config, error) {
	var result Config
	seen := map[string]bool{}
	scanner := bufio.NewScanner(strings.NewReader(content))
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(stripComment(scanner.Text()))
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return Config{}, fmt.Errorf("line %d: expected key = value", lineNumber)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if seen[key] {
			return Config{}, fmt.Errorf("line %d: duplicate key %q", lineNumber, key)
		}
		seen[key] = true
		switch key {
		case "auto_execute":
			items, err := parseStringArray(value)
			if err != nil {
				return Config{}, fmt.Errorf("line %d: auto_execute: %w", lineNumber, err)
			}
			result.AutoExecute = items
		case "skip_confirmation":
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return Config{}, fmt.Errorf("line %d: skip_confirmation must be true or false", lineNumber)
			}
			result.SkipConfirmation = parsed
		case "size_bypass":
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return Config{}, fmt.Errorf("line %d: size_bypass must be true or false", lineNumber)
			}
			result.SizeBypass = parsed
		default:
			return Config{}, fmt.Errorf("line %d: unknown configuration key %q", lineNumber, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return Config{}, fmt.Errorf("reading configuration: %w", err)
	}
	return result, nil
}

func parseStringArray(value string) ([]string, error) {
	if len(value) < 2 || value[0] != '[' || value[len(value)-1] != ']' {
		return nil, fmt.Errorf("expected an array of quoted strings")
	}
	body := strings.TrimSpace(value[1 : len(value)-1])
	if body == "" {
		return []string{}, nil
	}
	var result []string
	for len(body) > 0 {
		body = strings.TrimSpace(body)
		if len(body) == 0 {
			break
		}
		if body[0] != '"' {
			return nil, fmt.Errorf("expected a double-quoted string")
		}
		end := 1
		escaped := false
		for end < len(body) {
			if escaped {
				escaped = false
				end++
				continue
			}
			if body[end] == '\\' {
				escaped = true
				end++
				continue
			}
			if body[end] == '"' {
				end++
				break
			}
			end++
		}
		if end > len(body) || body[end-1] != '"' {
			return nil, fmt.Errorf("unterminated string")
		}
		item, err := strconv.Unquote(body[:end])
		if err != nil {
			return nil, fmt.Errorf("invalid string: %w", err)
		}
		if strings.TrimSpace(item) == "" {
			return nil, fmt.Errorf("task names cannot be empty")
		}
		result = append(result, item)
		body = strings.TrimSpace(body[end:])
		if body == "" {
			break
		}
		if body[0] != ',' {
			return nil, fmt.Errorf("expected a comma between array items")
		}
		body = body[1:]
		if strings.TrimSpace(body) == "" {
			return nil, fmt.Errorf("trailing commas are not supported")
		}
	}
	return result, nil
}

func stripComment(line string) string {
	inString := false
	escaped := false
	for index, char := range line {
		if escaped {
			escaped = false
			continue
		}
		if char == '\\' && inString {
			escaped = true
			continue
		}
		if char == '"' {
			inString = !inString
			continue
		}
		if char == '#' && !inString {
			return line[:index]
		}
	}
	return line
}
