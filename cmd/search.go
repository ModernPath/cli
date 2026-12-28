package cmd

import (
	"fmt"
	"maps"
	"net/url"
	"strconv"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

const searchMaxLimit = 100

var (
	docsOnly   bool
	filesOnly  bool
	limit      int
	searchJSON bool
)

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search documentation and code files",
	Long: fmt.Sprintf(`Search documentation and analyzed files with one combined result limit.
If you previously used a limit above %[1]d, lower it to %[1]d or less. Refine the
query if results are truncated at %[1]d.
JSON includes status, ordered results, errors, truncated, docs and files.
Success and partial results exit 0. Total failure exits 1 after output.

Examples:
  modernpath search "authentication"
  modernpath search "user login" --docs-only
  modernpath search "error handling" --files-only
  modernpath search "API" --limit=20`, searchMaxLimit),
	Args: cobra.MinimumNArgs(1),
	RunE: runSearch,
}

func init() {
	searchCmd.Flags().BoolVar(&searchJSON, "json", false, "Emit selected results as JSON")
	addRecordReadFlags(searchCmd)
	searchCmd.Flags().BoolVar(&docsOnly, "docs-only", false, "Search only documentation")
	searchCmd.Flags().BoolVar(&filesOnly, "files-only", false, "Search only file analyses")
	searchCmd.Flags().IntVar(&limit, "limit", 10, fmt.Sprintf("Maximum combined results across documentation and files (1 through %d, previously per category)", searchMaxLimit))
}

func runSearch(cmd *cobra.Command, args []string) error {
	// SR-5325-0: reject invalid limits before credential refresh or retrieval.
	if limit < 1 || limit > searchMaxLimit {
		return fmt.Errorf("--limit must be between 1 and %d", searchMaxLimit)
	}

	// REQ-CROSS-405: binding and credential statements before any request.
	env, err := apiClientCredentialLoad()
	if err != nil {
		printError("%v\n", err)
		return err
	}

	if docsOnly && filesOnly {
		return fmt.Errorf("--docs-only and --files-only cannot be combined")
	}
	allowedFields := []string{"id", "title", "summary", "tier", "angle", "relative_path", "language", "purpose"}
	if err := validateRecordSelection(cmd, allowedFields); err != nil {
		return err
	}
	query := strings.Join(args, " ")
	params := url.Values{"system_id": {strconv.Itoa(env.SystemID)}, "q": {query}, "limit": {strconv.Itoa(limit)}, "type": {"all"}}
	if docsOnly {
		params.Set("type", "docs")
	} else if filesOnly {
		params.Set("type", "files")
	}
	status, response, err := env.get("/api/search?" + params.Encode())
	if err != nil {
		return err
	}
	if status != 200 {
		return serverRefusal("search", status, response)
	}
	data, ok := response["data"].(map[string]any)
	if !ok {
		return fmt.Errorf("search response is missing data")
	}
	selectedDocs, err := projectSearchRows(cmd, anyRows(data["docs"]), []string{"id", "title", "tier", "angle"}, allowedFields, []string{"id", "title"})
	if err != nil {
		return err
	}
	selectedFiles, err := projectSearchRows(cmd, anyRows(data["files"]), []string{"id", "relative_path", "language"}, allowedFields, []string{"id", "relative_path"})
	if err != nil {
		return err
	}
	coverage, _ := data["status"].(string)
	failures := anyRows(data["errors"])
	ordered := anyRows(data["results"])
	truncated, _ := data["truncated"].(bool)
	if coverage == "" {
		coverage = "partial"
		failures = append(failures, map[string]any{"system_id": env.SystemID, "source": "server", "method": "search", "code": "coverage_unknown", "message": "The server did not report search coverage.", "retryable": false})
		ordered = nil
		for range selectedDocs {
			ordered = append(ordered, map[string]any{"kind": "doc"})
		}
		for range selectedFiles {
			ordered = append(ordered, map[string]any{"kind": "code"})
		}
		if len(ordered) > limit {
			ordered = ordered[:limit]
			selectedDocs = selectedDocs[:min(limit, len(selectedDocs))]
			selectedFiles = selectedFiles[:limit-len(selectedDocs)]
			truncated = true
		}
	}
	if coverage != "success" && coverage != "partial" && coverage != "error" {
		return fmt.Errorf("invalid search status")
	}
	groups := map[string][]map[string]any{"doc": selectedDocs, "code": selectedFiles}
	results := make([]map[string]any, 0, len(ordered))
	for _, row := range ordered {
		kind := str(row, "kind")
		group := groups[kind]
		if len(group) == 0 {
			return fmt.Errorf("inconsistent search results")
		}
		// SR-5325-0: keep ranked identity metadata out of the projected aliases.
		projected := maps.Clone(group[0])
		groups[kind] = group[1:]
		projected["kind"] = kind
		projected["system_id"] = env.SystemID
		if repo, ok := row["repository_id"]; ok {
			projected["repository_id"] = repo
		}
		results = append(results, projected)
	}
	if len(results) != len(selectedDocs)+len(selectedFiles) {
		return fmt.Errorf("missing ordered search results")
	}
	if searchJSON {
		if err := writeSearchJSON(cmd.OutOrStdout(), map[string]any{"status": coverage, "results": results, "errors": failures, "truncated": truncated, "docs": selectedDocs, "files": selectedFiles}); err != nil {
			return err
		}
	} else {
		for _, failure := range failures {
			advice := "Check the source before retrying."
			if failure["retryable"] == true {
				advice = "Retry the search later."
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "Search %s (%s/%s). %s %s\n", coverage, str(failure, "source"), str(failure, "method"), str(failure, "message"), advice)
		}
		if truncated {
			advice := "Results truncated. Refine the query."
			if limit < searchMaxLimit {
				advice = "Results truncated. Refine the query or raise --limit."
			}
			fmt.Fprintln(cmd.ErrOrStderr(), advice)
		}
	}
	if coverage == "error" {
		return reportedError{fmt.Errorf("search failed")}
	}
	if searchJSON {
		return nil
	}

	totalResults := 0

	// Display doc results
	if len(selectedDocs) > 0 {
		bold := color.New(color.Bold)
		bold.Printf("📚 Documentation (%d results)\n", len(selectedDocs))

		for _, row := range selectedDocs {
			fmt.Fprintf(cmd.OutOrStdout(), "%s [%s/%s] %s\n", str(row, "id"), str(row, "tier"), str(row, "angle"), str(row, "title"))
			printSearchDetails(cmd, row, "summary")
		}
		totalResults += len(selectedDocs)
	}

	// Display file results
	if len(selectedFiles) > 0 {
		bold := color.New(color.Bold)
		bold.Printf("📁 Files (%d results)\n", len(selectedFiles))

		for _, row := range selectedFiles {
			fmt.Fprintf(cmd.OutOrStdout(), "%s [%s]\n", str(row, "relative_path"), str(row, "language"))
			printSearchDetails(cmd, row, "purpose")
		}
		totalResults += len(selectedFiles)
	}

	if totalResults == 0 && coverage == "success" {
		printWarning("No results found for '%s'\n", query)
	} else if totalResults > 0 {
		printSuccess("Found %d results\n", totalResults)
	}

	return nil
}

func anyRows(value any) []map[string]any {
	raw, _ := value.([]any)
	rows := make([]map[string]any, 0, len(raw))
	for _, value := range raw {
		if row, ok := value.(map[string]any); ok {
			rows = append(rows, row)
		}
	}
	return rows
}

func projectSearchRows(cmd *cobra.Command, rows []map[string]any, defaults, allowed, required []string) ([]map[string]any, error) {
	selected, err := selectSearchItems(cmd, rows, defaults, allowed, required)
	if err != nil {
		return nil, err
	}
	for i := range selected {
		for key := range selected[i] {
			if _, exists := rows[i][key]; !exists && !containsField(required, key) {
				delete(selected[i], key)
			}
		}
	}
	return selected, nil
}

func containsField(fields []string, target string) bool {
	for _, field := range fields {
		if field == target {
			return true
		}
	}
	return false
}

func printSearchDetails(cmd *cobra.Command, row map[string]any, field string) {
	if value, ok := row[field].(string); ok && value != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "  %s\n", value)
	}
}
