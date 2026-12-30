package cmd

import (
	"github.com/spf13/cobra"
)

func init() {
	cmds := newNativeComplianceCommands(cliEnvLoad)
	for _, cmd := range cmds {
		rootCmd.AddCommand(cmd)
	}
}

// SR-5464: register the native command groups once through their existing entry point.
func newNativeComplianceCommands(load func() (*cliEnv, error)) []*cobra.Command {
	requirementsCmd.AddCommand(newRequirementGetCommand(load))
	return []*cobra.Command{newTraceCommands(load), newTestCasesCommand(load), newEvidenceCommand(load), newModernizationCommand(load), newSourceFilesCommand(load)}
}
