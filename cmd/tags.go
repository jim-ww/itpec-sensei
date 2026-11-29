package cmd

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"

	"github.com/jim-ww/itpec-sensei/core"
)

// newTagsCmd implements `itpec-sensei tags`, listing all known fine-grained
// question tags (see pdfparse/tags.json) — unlike topics, tags aren't
// AM/PM-scoped, so there's just one flat sorted list.
func newTagsCmd(app *App) *cobra.Command {
	var source string
	cmd := &cobra.Command{
		Use:   "tags",
		Short: "List known question tags",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			src, err := core.ParseSource(source)
			if err != nil {
				return err
			}
			for _, tag := range sourceTags(app.Core.Bank, src) {
				fmt.Println(tag)
			}
			return nil
		},
	}
	addSourceFlag(cmd.Flags(), &source)
	return cmd
}

// sourceTags lists the tags carried by questions from source.
func sourceTags(b *core.Bank, source string) []string {
	set := map[string]bool{}
	for _, q := range core.FilterBySource(b.Questions("", ""), source) {
		for _, t := range q.Tags {
			set[t] = true
		}
	}
	tags := make([]string, 0, len(set))
	for t := range set {
		tags = append(tags, t)
	}
	sort.Strings(tags)
	return tags
}

// sourceTopics lists the topics of questions from source.
func sourceTopics(b *core.Bank, source string) []string {
	set := map[string]bool{}
	for _, q := range core.FilterBySource(b.Questions("", ""), source) {
		set[q.Topic()] = true
	}
	topics := make([]string, 0, len(set))
	for t := range set {
		topics = append(topics, t)
	}
	sort.Strings(topics)
	return topics
}
