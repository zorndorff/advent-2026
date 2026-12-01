package cmd

import (
	"errors"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "advent-2026",
	Short: "Solves for 2026",
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := CheckFlags()
	cobra.CheckErr(err)

	err = rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func CheckFlags() error {
	data, err := rootCmd.Flags().GetString("data")
	if err != nil {
		slog.Error("BAIL", "err", err)
		return errors.New("error reading flag")
	}

	if data == "" {
		slog.Error("BAIL", "err", err)
		return errors.New("need data")
	}
	return nil
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.advent-2026.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.PersistentFlags().String("data", "", "The days data file")
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
