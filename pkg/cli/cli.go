package cli

import (
	"fmt"

	"github.com/JannikStr/kubectl-iexplain/pkg/api"
	"github.com/spf13/cobra"
)

type IExplainRequest struct {
	CreateTemplate bool
	ResourceName   string
}

func RunIExplain(cmd *cobra.Command, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("Usage: kubectl iexplain <resource>")
	}

	request := api.NewAPIRequest(args[0])

	schema, _ := request.GetResourceSchema()

	for k,_ := range schema.Properties {
		fmt.Println(k)
	}

	return nil
}
