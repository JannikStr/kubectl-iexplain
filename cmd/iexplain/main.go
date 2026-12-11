package main

import (
	"fmt"
	"os"

	"github.com/JannikStr/kubectl-iexplain/pkg/cli"
	"github.com/spf13/cobra"
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "iexplain",
		Short: "An interactive version of kubectl explain",
		Long:  `kubectl iexplain is an interactive version of kubectl explain to learn about schemas of kubernetes resources.`,
		RunE:  cli.RunIExplain,
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
