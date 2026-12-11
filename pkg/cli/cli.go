package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

type IExplainRequest struct {
	CreateTemplate bool
	ResourceName   string
}

func RunIExplain(cmd *cobra.Command, args []string) error {
	fmt.Println("Run iexplain...")

	return nil
}
