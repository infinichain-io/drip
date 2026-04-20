package cli

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "drip",
	Short: "DCA on-chain. From your terminal.",
	Long:  "drip — non-custodial DCA bot. Your keys, your machine, your shell.",
}

func Execute() error {
	rootCmd.AddCommand(initCmd, createCmd, listCmd, stopCmd, runCmd, historyCmd)
	return rootCmd.Execute()
}
