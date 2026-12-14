// Command downconvert rewrites an OpenAPI 3.1 document into the OpenAPI 3.0
// subset that oapi-codegen understands. It is run by `go generate`.
//
// Usage: go run ./scripts/downconvert <in.json> <out.json>
//
// Rewrites applied to every schema object:
//   - type: [T, "null"]           -> type: T, nullable: true
//   - type: [A, B] (no null)      -> type removed (any JSON value)
//   - oneOf/anyOf with {type:null} -> null branch removed, nullable: true;
//     a single remaining branch replaces the composition
//   - const: "s"                  -> enum: ["s"]; non-string const removed
//   - exclusiveMinimum/Maximum: n -> minimum/maximum: n + boolean flag
//   - examples: [...]             -> example: first item
//   - type: number without format  -> format: double (float64 in Go)
//   - contentMediaType, $schema   -> removed
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: downconvert <in.json> <out.json>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fail(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		fail(err)
	}
	doc["openapi"] = "3.0.3"
	delete(doc, "jsonSchemaDialect")
	delete(doc, "webhooks")
	out := walk(doc)
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(os.Args[2], append(b, '\n'), 0o644); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "downconvert:", err)
	os.Exit(1)
}

func walk(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, child := range t {
			t[k] = walk(child)
		}
		return fixSchema(t)
	case []any:
		for i, child := range t {
			t[i] = walk(child)
		}
		return t
	default:
		return v
	}
}

func isNullSchema(v any) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	return m["type"] == "null" && len(m) <= 2
}

func fixSchema(m map[string]any) map[string]any {
	// type arrays
	if types, ok := m["type"].([]any); ok {
		var nonNull []any
		hasNull := false
		for _, ty := range types {
			if ty == "null" {
				hasNull = true
			} else {
				nonNull = append(nonNull, ty)
			}
		}
		switch {
		case len(nonNull) == 1:
			m["type"] = nonNull[0]
		default:
			delete(m, "type")
		}
		if hasNull {
			m["nullable"] = true
		}
	}
	// nullable compositions
	for _, key := range []string{"oneOf", "anyOf"} {
		branches, ok := m[key].([]any)
		if !ok {
			continue
		}
		var kept []any
		hasNull := false
		for _, b := range branches {
			if isNullSchema(b) {
				hasNull = true
			} else {
				kept = append(kept, b)
			}
		}
		if !hasNull {
			continue
		}
		if len(kept) == 1 {
			delete(m, key)
			only, _ := kept[0].(map[string]any)
			if _, isRef := only["$ref"]; isRef && len(m) > 0 {
				// keep the ref intact; siblings of $ref are ignored in 3.0
				m["allOf"] = []any{only}
			} else if isRef {
				return only
			} else {
				for k, v := range only {
					if _, exists := m[k]; !exists {
						m[k] = v
					}
				}
			}
		} else {
			m[key] = kept
		}
		m["nullable"] = true
	}
	// const
	if c, ok := m["const"]; ok {
		delete(m, "const")
		if s, isStr := c.(string); isStr {
			m["enum"] = []any{s}
		}
	}
	// exclusive bounds
	for _, pair := range [][2]string{{"exclusiveMinimum", "minimum"}, {"exclusiveMaximum", "maximum"}} {
		if n, ok := m[pair[0]].(float64); ok {
			m[pair[1]] = n
			m[pair[0]] = true
		}
	}
	if ex, ok := m["examples"].([]any); ok {
		// only schema-level examples are arrays; media-type examples are maps
		delete(m, "examples")
		if len(ex) > 0 {
			m["example"] = ex[0]
		}
	}
	// oapi-codegen maps a bare "number" to float32; prices and coordinates
	// need float64.
	if m["type"] == "number" {
		if _, ok := m["format"]; !ok {
			m["format"] = "double"
		}
	}
	delete(m, "contentMediaType")
	delete(m, "$schema")
	return m
}
