package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var port int

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "start server",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("test command", port)
		return nil
	},
}

func getCommands() *cobra.Command {
	getCmd := &cobra.Command{
		Use:   "get <config-file>",
		Short: "get value from json file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "data/" + args[0] + ".json"
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}

			var body any
			err = json.Unmarshal(data, &body)
			if err != nil {
				return err
			}

			pretty, _ := json.MarshalIndent(body, "", "  ")
			fmt.Println(string(pretty))

			return nil
		},
	}

	return getCmd
}

func init() {
	serveCmd.Flags().IntVarP(&port, "port", "p", 3000, "port number")
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(getCommands())
}
