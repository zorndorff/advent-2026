package cmd

import (
	"log/slog"

	"github.com/spf13/cobra"
)

// day1Cmd represents the day1 command
var day1Cmd = &cobra.Command{
	Use:   "day1",
	Short: "Run the day 1 solver",
	Long:  `Run the day 1 advent of code solver.`,
	Run:   RunDay1Cmd,
}

func RunDay1Cmd(cmd *cobra.Command, args []string) {
	data, err := cmd.Flags().GetString("data")
	if err != nil {
		slog.Error("error", "err", err)
		cobra.CheckErr(err)
	}

	slog.Info("CALLED", "data", data)
}

func init() {
	rootCmd.AddCommand(day1Cmd)
	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// day1Cmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// day1Cmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
