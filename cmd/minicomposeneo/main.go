package main

import (
	"github.com/CacheTide/mini-compose-Neo/pkg/compose"
	"github.com/CacheTide/mini-compose-Neo/pkg/engine"
	"github.com/spf13/cobra"
	"log"
)

func main() {
	var file string

	var upCmd = &cobra.Command{
		Use:   "up",
		Short: "Start and run services",
		Run: func(cmd *cobra.Command, args []string) {
			proj, err := compose.Parse(file)
			if err != nil {
				log.Fatalf("Failed to parse config: %v", err)
			}

			// containerd 默认 socket 路径
			eng, err := engine.NewEngine("/run/containerd/containerd.sock")
			if err != nil {
				log.Fatalf("Failed to connect to containerd: %v", err)
			}

			for name, svc := range proj.Services {
				if err := eng.RunService(name, svc.Image); err != nil {
					log.Printf("Failed to run %s: %v", name, err)
				}
			}
		},
	}

	upCmd.Flags().StringVarP(&file, "file", "f", "compose.yaml", "Specify an alternate compose file")

	var rootCmd = &cobra.Command{Use: "minicomposeneo"}
	rootCmd.AddCommand(upCmd)
	rootCmd.Execute()
}
