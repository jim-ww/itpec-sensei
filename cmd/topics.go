package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jim-ww/itpec-sensei/core"
)

// newTopicsCmd implements `itpec-sensei topics`, listing all known topics.
func newTopicsCmd(app *App) *cobra.Command {
	var source string
	cmd := &cobra.Command{
		Use:   "topics",
		Short: "List known topics",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			src, err := core.ParseSource(source)
			if err != nil {
				return err
			}
			if src == core.SourceGenerated {
				fmt.Println("Generated:")
				for _, topic := range sourceTopics(app.Core.Bank, src) {
					fmt.Println("  " + topic)
				}
				return nil
			}
			am, pm, other, err := app.Core.ListTopicsByPart(ctx)
			if err != nil {
				return fmt.Errorf("list topics: %w", err)
			}

			printGroup := func(label string, topics []string) {
				if len(topics) == 0 {
					return
				}
				fmt.Println(label + ":")
				for _, topic := range topics {
					fmt.Println("  " + topic)
				}
			}
			printGroup("AM", am)
			printGroup("PM", pm)
			printGroup("Other", other)
			return nil
		},
	}
	addSourceFlag(cmd.Flags(), &source)
	return cmd
}
