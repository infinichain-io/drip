package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create or import an encrypted wallet keystore",
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("not implemented yet — coming in v0.1")
	},
}

var (
	createChain    string
	createFrom     string
	createTo       string
	createAmount   string
	createEvery    string
	createSlippage string
	createRuns     uint
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new DCA job",
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("not implemented yet — coming in v0.1")
	},
}

func init() {
	createCmd.Flags().StringVar(&createChain, "chain", "base", "chain name (base, ethereum, arbitrum, optimism, polygon)")
	createCmd.Flags().StringVar(&createFrom, "from", "", "input token symbol or address")
	createCmd.Flags().StringVar(&createTo, "to", "", "output token symbol or address")
	createCmd.Flags().StringVar(&createAmount, "amount", "", "amount of input token per execution")
	createCmd.Flags().StringVar(&createEvery, "every", "1h", "interval (e.g. 1h, 30m, 24h)")
	createCmd.Flags().StringVar(&createSlippage, "slippage", "1%", "max slippage tolerance")
	createCmd.Flags().UintVar(&createRuns, "runs", 0, "max executions (0 = infinite)")
	_ = createCmd.MarkFlagRequired("from")
	_ = createCmd.MarkFlagRequired("to")
	_ = createCmd.MarkFlagRequired("amount")
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all DCA jobs",
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("not implemented yet — coming in v0.1")
	},
}

var stopCmd = &cobra.Command{
	Use:   "stop <job-id>",
	Short: "Stop a running DCA job",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("not implemented yet — coming in v0.1")
	},
}

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Start the scheduler daemon",
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("not implemented yet — coming in v0.1")
	},
}

var historyJobID string

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Show execution history",
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("not implemented yet — coming in v0.1")
	},
}

func init() {
	historyCmd.Flags().StringVar(&historyJobID, "job", "", "filter by job id")
}
