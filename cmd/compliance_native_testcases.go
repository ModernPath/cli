package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"net/url"
	"strings"
)

func newTestCasesCommand(load func() (*cliEnv, error)) *cobra.Command {
	root := &cobra.Command{
		Use: "test-cases", Short: "Read and update test identities",
		Long: `Create, read and update TestCase identities in the bound System.

To link an existing TestCase to its test source, use a trace-only request with
modernpath reverse-engineer record --file trace.json. This also works for new
small-change tests; it does not accept or publish a requirement. For example:

  {"requirements":[],"traces":[{"source_type":"test_case","source_id":"<test-case-uuid>","target_type":"source_file","repository_key":"<repository-key>","path":"test/example_test.exs","link_kind":"verifies"}]}

Read the scoped links with modernpath traces list --entity-type test_case
--entity-id <test-case-uuid>.`,
	}
	create := &cobra.Command{Use: "create", Short: "Create a test identity in the bound System", Args: cobra.NoArgs}
	createFile := ""
	create.Flags().StringVar(&createFile, "file", "", "JSON object with title (required)")
	_ = create.MarkFlagRequired("file")
	create.Flags().Bool("json", false, "emit JSON")
	create.Long = `Create a TestCase: {"title":"Sign in"}. The CLI supplies system_id; the server owns identity, revision and approval attribution.`
	create.RunE = func(cmd *cobra.Command, _ []string) error {
		payload, err := readObjectInput(cmd, createFile)
		if err != nil {
			return err
		}
		if err := validateTestCaseWrite(payload, true); err != nil {
			return err
		}
		env, err := load()
		if err != nil {
			return err
		}
		payload["system_id"] = env.SystemID
		status, body, err := env.write("POST", "/api/compliance/test-cases", payload)
		if err != nil {
			return err
		}
		if status < 200 || status >= 300 {
			return serverRefusal("test-case creation refused", status, body)
		}
		data, ok := body["data"].(map[string]any)
		if !ok {
			return fmt.Errorf("test-case creation response is missing its data object")
		}
		if sid, ok := numberAsInt(data["system_id"]); !ok || sid != int64(env.SystemID) {
			return fmt.Errorf("created test case belongs to a different System or has no System identity")
		}
		return writeRecord(cmd, selectKeys(data, []string{"id", "title", "revision"}))
	}
	list := &cobra.Command{Use: "list", Short: "List test cases in the bound System", Args: cobra.NoArgs}
	list.Flags().Int("limit", 20, "page size (1–200)")
	list.Flags().String("cursor", "", "continue from a previous page")
	list.Flags().String("query", "", "literal case-insensitive title or UUID match")
	list.Flags().String("order", "id", "order by id or title")
	list.Flags().Bool("json", false, "emit JSON")
	list.RunE = func(cmd *cobra.Command, _ []string) error {
		limit, _ := cmd.Flags().GetInt("limit")
		cursor, _ := cmd.Flags().GetString("cursor")
		query, _ := cmd.Flags().GetString("query")
		order, _ := cmd.Flags().GetString("order")
		if limit < 1 || limit > 200 {
			return fmt.Errorf("--limit must be between 1 and 200")
		}

		if order != "id" && order != "title" {
			return fmt.Errorf("--order must be id or title")
		}
		env, err := load()
		if err != nil {
			return err
		}
		p := url.Values{"system_id": {fmt.Sprint(env.SystemID)}, "limit": {fmt.Sprint(limit)}, "page": {"true"}, "order": {order}}
		if query != "" {
			p.Set("query", query)
		}

		if cursor != "" {
			p.Set("cursor", cursor)
		}
		body, err := nativeGetData(env, "/api/compliance/test-cases?"+p.Encode(), "test-case list", false)
		if err != nil {
			return err
		}
		data, _ := body["data"].(map[string]any)
		return writeNativePage(cmd, data, "items", func(item map[string]any) (map[string]any, error) {
			return selectKeys(item, []string{"id", "title", "revision"}), nil
		})
	}
	get := &cobra.Command{Use: "get <uuid>", Short: "Read one test case", Args: cobra.ExactArgs(1)}
	addRecordReadFlags(get)
	get.Flags().Bool("json", false, "emit JSON")
	get.RunE = func(cmd *cobra.Command, args []string) error {
		allowed := []string{"id", "title", "revision", "approved_by_id", "approved_at", "system_id", "inserted_at", "updated_at"}
		if err := validateRecordSelection(cmd, allowed); err != nil {
			return err
		}
		if !requirementUUIDPattern.MatchString(args[0]) {
			return fmt.Errorf("test case requires a UUID")
		}
		env, err := load()
		if err != nil {
			return err
		}
		route := testCaseDetailRoute(env.SystemID, args[0])
		body, err := nativeGetData(env, route, "test-case detail", true)
		if err != nil {
			return err
		}
		data, _ := body["data"].(map[string]any)
		entity, _ := data["entity"].(map[string]any)
		record := make(map[string]any, len(entity)+1)
		for key, value := range entity {
			record[key] = value
		}
		selected, err := selectRecordFields(cmd, record, []string{"id", "title", "revision"}, allowed, []string{"id"})
		if err != nil {
			return err
		}
		return writeRecord(cmd, selected)
	}
	update := &cobra.Command{Use: "update <uuid>", Short: "Update a TestCase title", Args: cobra.ExactArgs(1)}
	file := ""
	update.Flags().StringVar(&file, "file", "", "JSON object with title (required)")
	update.MarkFlagRequired("file")
	update.Flags().Bool("json", false, "emit JSON")
	update.Long = `Update a TestCase: {"title":"Login"}. A changed title advances its existing revision and invalidates earlier proof.`
	update.RunE = func(cmd *cobra.Command, args []string) error {
		payload, err := readObjectInput(cmd, file)
		if err != nil {
			return err
		}
		if err := validateTestCaseWrite(payload, false); err != nil {
			return err
		}
		env, err := load()
		if err != nil {
			return err
		}
		resolved, err := nativeGetData(env, testCaseDetailRoute(env.SystemID, args[0]), "test-case detail", true)
		if err != nil {
			return err
		}
		detail := resolved["data"].(map[string]any)
		entity := detail["entity"].(map[string]any)
		id, ok := entity["id"].(string)
		if !ok || strings.TrimSpace(id) == "" {
			return fmt.Errorf("test-case detail response is missing its ID")
		}
		id = url.PathEscape(id)
		status, body, err := env.write("PATCH", "/api/compliance/test-cases/"+id, payload)
		if err != nil {
			return err
		}
		if status < 200 || status >= 300 {
			return serverRefusal("test-case update refused", status, body)
		}
		data, ok := body["data"].(map[string]any)
		if !ok {
			return fmt.Errorf("test-case update response is missing its data object")
		}
		if sid, ok := numberAsInt(data["system_id"]); !ok || sid != int64(env.SystemID) {
			return fmt.Errorf("updated test case belongs to a different System or has no System identity")
		}
		return writeRecord(cmd, selectKeys(data, []string{"id", "title", "revision"}))
	}
	root.AddCommand(create, list, get, update)
	return root
}

func testCaseDetailRoute(systemID int, identity string) string {
	path := "/api/compliance/test-cases/"
	return path + url.PathEscape(identity) + "?system_id=" + fmt.Sprint(systemID)
}

func validateTestCaseWrite(payload map[string]any, creating bool) error {
	if len(payload) == 0 {
		return fmt.Errorf("input must include at least one editable field")
	}
	for k := range payload {
		if k != "title" {
			return fmt.Errorf("unsupported test-case field %q", k)
		}
	}
	if creating {
		if _, ok := payload["title"]; !ok {
			return fmt.Errorf("input must include title")
		}
	}
	return nil
}
