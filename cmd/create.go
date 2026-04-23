package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
)

func CreateCommands() *cobra.Command {
	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create commands",
	}

	newCmd := &cobra.Command{
		Use:   "new <config-file>",
		Short: "Create new file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			filename := args[0]
			t := time.Now().Unix() * 1000
			dir, err := os.Getwd()

			if err != nil {
				return err
			}

			fmt.Println(filename, t, dir)

			return nil
		},
	}

	createCmd.AddCommand(newCmd)

	return createCmd
}

func init() {
	rootCmd.AddCommand(CreateCommands())
}
