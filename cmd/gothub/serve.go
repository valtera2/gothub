package gothub

import (
	"github.com/spf13/cobra"

	"codeberg.org/gothub/gothub/serve"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the web server.",
	Long:  `Start the web server.`,
	Run: func(cmd *cobra.Command, args []string) {
		serve.Serve()
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}
