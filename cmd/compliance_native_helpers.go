package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
	"io"
	"os"
	"sort"
	"strings"
)

func lenAny(value any) int { rows, _ := value.([]any); return len(rows) }

func selectKeys(source map[string]any, keys []string) map[string]any {
	selected := make(map[string]any, len(keys))
	for _, key := range keys {
		if value, ok := source[key]; ok {
			selected[key] = value
		}
	}
	return selected
}

func writeNativePage(cmd *cobra.Command, data map[string]any, key string, selectItem func(map[string]any) (map[string]any, error)) error {
	if data == nil {
		return fmt.Errorf("page response is missing its data object")
	}
	rawItems, ok := data[key].([]any)
	if !ok {
		return fmt.Errorf("page response is missing %s", key)
	}
	cursorRaw, exists := data["next_cursor"]
	if !exists {
		return fmt.Errorf("page response is missing next_cursor")
	}
	var cursor string
	if cursorRaw != nil {
		var valid bool
		cursor, valid = cursorRaw.(string)
		if !valid || cursor == "" {
			return fmt.Errorf("page next_cursor must be a string or null")
		}
	}
	items := make([]any, 0, len(rawItems))
	for i, raw := range rawItems {
		item, valid := raw.(map[string]any)
		if !valid {
			return fmt.Errorf("page item %d is not an object", i)
		}
		selected, err := selectItem(item)
		if err != nil {
			return err
		}
		items = append(items, selected)
	}
	if machine, _ := cmd.Flags().GetBool("json"); machine {
		return writeCommandJSON(cmd, map[string]any{"items": items, "next_cursor": nullableCursor(cursor)})
	}
	for _, raw := range items {
		item := raw.(map[string]any)
		fields := make([]string, 0, len(item))
		for k := range item {
			fields = append(fields, k)
		}
		sort.Strings(fields)
		if item["display_ref"] != nil && item["title"] != nil {
			fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", item["display_ref"], strings.Join(strings.Fields(fmt.Sprint(item["title"])), " "))
			continue
		}
		parts := make([]string, 0, len(fields))
		for _, k := range fields {
			value := fmt.Sprint(item[k])
			if k == "source" || k == "target" {
				if endpoint, ok := item[k].(map[string]any); ok {
					// SR-1609: older servers and unresolved files only supply the ID.
					name := fmt.Sprint(endpoint["id"])
					if label, ok := endpoint["label"].(string); endpoint["type"] == "source_file" && ok && label != "" {
						name = terminalLine(label)
					}
					value = fmt.Sprint(endpoint["type"]) + ":" + name
				}
			}
			parts = append(parts, k+"="+value)
		}
		fmt.Fprintln(cmd.OutOrStdout(), strings.Join(parts, "  "))
	}
	if cursor != "" {
		_, err := fmt.Fprintf(cmd.ErrOrStderr(), "next_cursor: %s\n", cursor)
		return err
	}
	return nil
}

func nativeGetData(env *cliEnv, route, what string, requireEntity bool) (map[string]any, error) {
	status, body, err := env.get(route)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, serverRefusal(what+" refused", status, body)
	}
	data, ok := body["data"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s response is missing its data object", what)
	}
	if requireEntity {
		entity, ok := data["entity"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s response is missing its entity", what)
		}
		if sid, ok := numberAsInt(entity["system_id"]); !ok || sid != int64(env.SystemID) {
			return nil, fmt.Errorf("%s belongs to a different System or has no System identity", what)
		}
	}
	if items, ok := data["items"].([]any); ok {
		for _, raw := range items {
			item, ok := raw.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%s response contains an invalid item", what)
			}
			if rawSystem, exists := item["system_id"]; exists {
				if sid, ok := numberAsInt(rawSystem); !ok || sid != int64(env.SystemID) {
					return nil, fmt.Errorf("%s contains an item from a different System or without System identity", what)
				}
			}
		}
	}
	return body, nil
}
func numberAsInt(v any) (int64, bool) {
	switch n := v.(type) {
	case json.Number:
		parsed, err := n.Int64()
		return parsed, err == nil
	case float64:
		return int64(n), float64(int64(n)) == n
	case int:
		return int64(n), true
	case int64:
		return n, true
	}
	return 0, false
}
func readObject(path string) (map[string]any, error) {
	if path == "" {
		return nil, fmt.Errorf("--file is required")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return decodeObject(bytes.NewReader(b))
}

func readObjectInput(cmd *cobra.Command, path string) (map[string]any, error) {
	if path == "-" {
		return decodeObject(cmd.InOrStdin())
	}
	return readObject(path)
}

func decodeObject(input io.Reader) (map[string]any, error) {
	const maxBytes = 48_000_000
	b, err := io.ReadAll(io.LimitReader(input, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxBytes {
		return nil, fmt.Errorf("JSON input exceeds 48 MB limit")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, fmt.Errorf("invalid JSON object: %w", err)
	}
	var trailing any
	if err := d.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("input must contain exactly one JSON object")
	}
	object, ok := v.(map[string]any)
	if !ok || object == nil {
		return nil, fmt.Errorf("input must be a JSON object")
	}
	return object, nil
}
