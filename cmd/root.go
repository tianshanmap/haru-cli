package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)
var cfgFile string
var logLevel string

var rootCmd = &cobra.Command{
	Use:   "taskmanager",
	Short: "Task Manager CLI Application",
	Long:  "Task Manager is a simple CLI tool to manage your tasks, supporting add, list, mark done, and delete operations.",
}

func Execute() {
	cobra.CheckErr(rootCmd.Execute())
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.youtubedr.yaml)")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "info", "Set log level (error/warn/info/debug)")
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(doneCmd)
	rootCmd.AddCommand(deleteCmd)
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	fmt.Printf("Using log level: %s\n", logLevel)
	fmt.Printf("Using config file: %s\n", cfgFile)
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	}

	viper.AutomaticEnv() // read in environment variables that match

}
