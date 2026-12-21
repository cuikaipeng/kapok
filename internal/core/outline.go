package core

import (
	"regexp"
	"strings"
)

// OutlineItem represents a navigable structural symbol or heading in a document.
type OutlineItem struct {
	Title string
	Kind  string // "heading", "func", "type", "class", "section", "key"
	Level int    // 0-based nesting level for indentation
	Line  int    // 0-based line number
}

var (
	reMDHeading  = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*#*$`)
	reGoFunc     = regexp.MustCompile(`^func\s+(?:\([^)]*\)\s*)?([A-Za-z_]\w*)\s*\(`)
	reGoType     = regexp.MustCompile(`^type\s+([A-Za-z_]\w*)\s+(struct|interface|func|\w+)`)
	reRustItem   = regexp.MustCompile(`^\s*(?:pub(?:\([^)]*\))?\s+)?(?:async\s+)?(fn|struct|enum|trait|impl|mod)\s+([A-Za-z_]\w*)`)
	rePyDef      = regexp.MustCompile(`^(\s*)(?:async\s+)?(def|class)\s+([A-Za-z_]\w*)`)
	reJSFunc     = regexp.MustCompile(`^\s*(?:export\s+)?(?:default\s+)?(?:async\s+)?(function|class|interface|type)\s+([A-Za-z_$][\w$]*)`)
	reJSArrow    = regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let)\s+([A-Za-z_$][\w$]*)\s*=\s*(?:async\s+)?(?:\([^)]*\)|[A-Za-z_$][\w$]*)\s*=>`)
	reTOMLHeader = regexp.MustCompile(`^\s*\[+([^\[\]]+)\]+\s*$`)
	reYAMLKey    = regexp.MustCompile(`^([A-Za-z0-9_.-]+):\s*(?:#.*)?$`)
	reJSONKey    = regexp.MustCompile(`^\s{0,2}"([^"]+)"\s*:\s*[\{\[]`)
	reCSSRule    = regexp.MustCompile(`^([.#@][A-Za-z0-9_.:@\- >,+~()]+)\s*\{`)
	reSQLCreate  = regexp.MustCompile(`(?i)^\s*CREATE\s+(?:OR\s+REPLACE\s+)?(?:TABLE|VIEW|FUNCTION|INDEX|TRIGGER)\s+(?:IF\s+NOT\s+EXISTS\s+)?([A-Za-z0-9_."` + "`" + `]+)`)
)

// ExtractOutline extracts structural outline items from text based on language name.
func ExtractOutline(language, text string) []OutlineItem {
	if text == "" {
		return nil
	}
	lang := strings.ToLower(strings.TrimSpace(language))
	lines := strings.Split(text, "\n")
	var items []OutlineItem
	inCodeFence := false

	for i, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		switch lang {
		case "markdown":
			if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
				inCodeFence = !inCodeFence
				continue
			}
			if inCodeFence {
				continue
			}
			if m := reMDHeading.FindStringSubmatch(trimmed); m != nil {
				items = append(items, OutlineItem{
					Title: m[2],
					Kind:  "heading",
					Level: len(m[1]) - 1,
					Line:  i,
				})
			}

		case "go":
			if m := reGoFunc.FindStringSubmatch(line); m != nil {
				items = append(items, OutlineItem{Title: m[1] + "()", Kind: "func", Line: i})
			} else if m := reGoType.FindStringSubmatch(line); m != nil {
				items = append(items, OutlineItem{Title: m[1], Kind: "type", Line: i})
			}

		case "rust":
			if m := reRustItem.FindStringSubmatch(line); m != nil {
				kind := "type"
				title := m[2]
				if m[1] == "fn" {
					kind = "func"
					title += "()"
				}
				items = append(items, OutlineItem{Title: title, Kind: kind, Level: indentLevel(line), Line: i})
			}

		case "python":
			if m := rePyDef.FindStringSubmatch(line); m != nil {
				kind := "func"
				title := m[3] + "()"
				if m[2] == "class" {
					kind = "class"
					title = m[3]
				}
				items = append(items, OutlineItem{Title: title, Kind: kind, Level: len(m[1]) / 4, Line: i})
			}

		case "javascript", "typescript", "svelte":
			if m := reJSFunc.FindStringSubmatch(line); m != nil {
				kind := "type"
				title := m[2]
				switch m[1] {
				case "function":
					kind = "func"
					title += "()"
				case "class":
					kind = "class"
				}
				items = append(items, OutlineItem{Title: title, Kind: kind, Level: indentLevel(line), Line: i})
			} else if m := reJSArrow.FindStringSubmatch(line); m != nil {
				items = append(items, OutlineItem{Title: m[1] + "()", Kind: "func", Level: indentLevel(line), Line: i})
			}

		case "toml":
			if m := reTOMLHeader.FindStringSubmatch(line); m != nil {
				level := strings.Count(m[1], ".")
				items = append(items, OutlineItem{Title: m[1], Kind: "section", Level: level, Line: i})
			}

		case "yaml":
			if m := reYAMLKey.FindStringSubmatch(line); m != nil {
				items = append(items, OutlineItem{Title: m[1], Kind: "key", Line: i})
			}

		case "json":
			if m := reJSONKey.FindStringSubmatch(line); m != nil {
				items = append(items, OutlineItem{Title: m[1], Kind: "key", Line: i})
			}

		case "css":
			if m := reCSSRule.FindStringSubmatch(trimmed); m != nil {
				items = append(items, OutlineItem{Title: strings.TrimSpace(m[1]), Kind: "section", Line: i})
			}

		case "sql":
			if m := reSQLCreate.FindStringSubmatch(line); m != nil {
				items = append(items, OutlineItem{Title: m[1], Kind: "type", Line: i})
			}

		default:
			// Plain text / fallback: pick Markdown-style headings or INI/TOML sections.
			if m := reMDHeading.FindStringSubmatch(trimmed); m != nil {
				items = append(items, OutlineItem{Title: m[2], Kind: "heading", Level: len(m[1]) - 1, Line: i})
			} else if m := reTOMLHeader.FindStringSubmatch(line); m != nil {
				items = append(items, OutlineItem{Title: m[1], Kind: "section", Line: i})
			}
		}
	}
	return items
}

func indentLevel(line string) int {
	spaces := 0
	for _, r := range line {
		if r == '\t' {
			spaces += 4
		} else if r == ' ' {
			spaces++
		} else {
			break
		}
	}
	if spaces >= 4 {
		return 1
	}
	return 0
}
