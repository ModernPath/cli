package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"net/url"
)

func newEvidenceCommand(load func() (*cliEnv, error)) *cobra.Command {
	root := &cobra.Command{Use: "evidence", Short: "Record and read evidence observations"}
	root.AddCommand(&cobra.Command{Use: "record", Short: "Record current outcomes for a criterion", Args: cobra.NoArgs, Long: evidenceRecordHelp, RunE: func(cmd *cobra.Command, _ []string) error {
		f, _ := cmd.Flags().GetString("file")
		payload, err := readObjectInput(cmd, f)
		if err != nil {
			return err
		}
		env, err := load()
		if err != nil {
			return err
		}
		if items, batch := payload["items"]; batch {
			if _, top := payload["proposal_id"]; top {
				return fmt.Errorf("batch proposal selectors belong on each item")
			}
			if _, top := payload["proposal_generation"]; top {
				return fmt.Errorf("batch proposal selectors belong on each item")
			}
			if rows, ok := items.([]any); ok {
				for _, raw := range rows {
					if item, ok := raw.(map[string]any); ok {
						if err := validateProposalSelection(item); err != nil {
							return err
						}
					}
				}
			}
		} else if err := validateProposalSelection(payload); err != nil {
			return err
		}
		payload["system_id"] = env.SystemID
		route := "/api/v1/sync/evidence"
		if _, batch := payload["items"]; batch {
			// A batch updates several criteria in one transaction.
			route += "/batch"
		}
		status, body, err := env.write("POST", route, payload)
		if err != nil {
			return err
		}
		if status < 200 || status >= 300 {
			return serverRefusal("evidence record refused", status, body)
		}
		if _, ok := body["data"].(map[string]any); !ok {
			return fmt.Errorf("evidence response is missing its data object")
		}
		data, _ := body["data"].(map[string]any)
		if err := validateEvidenceProposalReceipt(payload, data); err != nil {
			return err
		}
		return writeRecord(cmd, data)
	}})
	root.Commands()[0].Flags().String("file", "", "evidence JSON file (required)")
	root.Commands()[0].MarkFlagRequired("file")
	root.Commands()[0].Flags().Bool("json", false, "emit JSON")
	c := &cobra.Command{Use: "latest", Short: "Read current criterion proof", Args: cobra.NoArgs}
	c.Flags().Bool("json", false, "emit JSON")
	c.Flags().Int("limit", 20, "page size (1–200)")
	c.Flags().String("cursor", "", "continue from a previous page")
	c.Flags().String("target-type", "", "filter criterion, requirement, or TestCase")
	c.Flags().String("target-id", "", "filter target ID")
	c.Flags().String("outcome", "", "filter outcome: pass, fail, error, inconclusive, skip")
	c.Flags().String("since", "", "include results recorded at or after RFC3339 time")
	c.Flags().String("until", "", "include results recorded before RFC3339 time")
	c.Flags().String("proposal-id", "", "select the current proposal UUID")
	c.Flags().Int64("proposal-generation", 0, "select the exact current proposal generation")
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		env, err := load()
		if err != nil {
			return err
		}
		p := url.Values{"system_id": {fmt.Sprint(env.SystemID)}, "page": {"true"}}
		if cmd.Flags().Changed("proposal-id") || cmd.Flags().Changed("proposal-generation") {
			id, _ := cmd.Flags().GetString("proposal-id")
			generation, _ := cmd.Flags().GetInt64("proposal-generation")
			if err := validateProposalSelection(map[string]any{"proposal_id": id, "proposal_generation": generation}); err != nil {
				return err
			}
			p.Set("proposal_id", id)
			p.Set("proposal_generation", fmt.Sprint(generation))
		}
		limit, _ := cmd.Flags().GetInt("limit")
		if limit < 1 || limit > 200 {
			return fmt.Errorf("--limit must be between 1 and 200")
		}
		p.Set("limit", fmt.Sprint(limit))
		for flag, param := range map[string]string{"cursor": "cursor", "target-type": "target_type", "target-id": "target_id", "outcome": "outcome", "since": "since", "until": "until"} {
			value, _ := cmd.Flags().GetString(flag)
			if value != "" {
				p.Set(param, value)
			}
		}
		body, err := nativeGetData(env, "/api/v1/sync/evidence/latest?"+p.Encode(), "evidence latest", false)
		if err != nil {
			return err
		}
		data, _ := body["data"].(map[string]any)
		return writeNativePage(cmd, data, "targets", func(item map[string]any) (map[string]any, error) {
			return selectKeys(item, []string{"id", "criterion_id", "target_id", "result", "state", "updated_by_id", "updated_at", "proposal_id", "proposal_generation", "writable", "stored_outcomes"}), nil
		})
	}
	root.AddCommand(c)

	return root
}

const evidenceRecordHelp = `Record actual TestCase outcomes for one requirement criterion.

  {"criterion_id":"<criterion UUID>","tests":[{"test_case_id":"<TestCase UUID>","result":"pass"}]}

A batch uses {"items":[<criterion update>, ...]} with at most 50 distinct
criteria and 500 distinct tests per criterion. The write is atomic. Each
TestCase must verify the criterion and have a scoped source Trace. Outcomes are
pass, fail, error, skip or inconclusive. The latest committed outcome for each
criterion and TestCase is current, including failures.
For a standalone proposal, put proposal_id and proposal_generation on each
operation (each batch item). For each proposal generation, record fresh outcomes
for every required TestCase on all active criteria, including retained criteria.
Retained criteria keep their test coverage. In legacy proposals without an
Additional work entry, retained criteria have read-only accepted proof.
Pending Epic and proposal writes return results and traces: [] until publication.
Direct writes return stored Traces. Identical retries preserve stored identities.
Use evidence latest with --proposal-id and --proposal-generation to read proposal
proof. Ordinary reads show accepted proof.

`

func validateEvidenceProposalReceipt(input, data map[string]any) error {
	if rows, ok := input["items"].([]any); ok {
		receipts, _ := data["items"].([]any)
		for i, raw := range rows {
			item, ok := raw.(map[string]any)
			if !ok || item["proposal_id"] == nil {
				continue
			}
			if i >= len(receipts) {
				return fmt.Errorf("evidence response is missing selected proposal receipts")
			}
			receipt, ok := receipts[i].(map[string]any)
			if !ok {
				return fmt.Errorf("invalid evidence proposal receipt")
			}
			if err := validateEvidenceProposalReceipt(item, receipt); err != nil {
				return err
			}
		}
		return nil
	}
	if input["proposal_id"] != nil {
		expected, _ := numberAsInt(input["proposal_generation"])
		actual, valid := numberAsInt(data["proposal_generation"])
		if input["proposal_id"] != data["proposal_id"] || !valid || expected != actual {
			return fmt.Errorf("evidence response does not confirm selected proposal identity and generation")
		}
	}
	return nil
}
