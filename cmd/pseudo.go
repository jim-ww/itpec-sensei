package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/jim-ww/itpec-sensei/pseudo"
)

// newPseudoCmd implements `itpec-sensei pseudo run|trace <file>`: running
// Subject B pseudocode, optionally with a line-by-line trace. It needs no
// question data, so it skips the root command's data setup.
func newPseudoCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pseudo",
		Short: "Run or trace Subject B pseudocode programs",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}
	cmd.AddCommand(newPseudoRunCmd(false), newPseudoRunCmd(true))
	return cmd
}

func newPseudoRunCmd(trace bool) *cobra.Command {
	var call string

	cmd := &cobra.Command{
		Use:   "run <file>",
		Short: "Run a pseudocode file",
		Args:  cobra.ExactArgs(1),
		Example: `  itpec-sensei pseudo run sort.pseudo
  itpec-sensei pseudo run sort.pseudo --call 'sort({3, 1, 2})'`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runPseudo(args[0], call, trace)
		},
	}
	if trace {
		cmd.Use = "trace <file>"
		cmd.Short = "Run a pseudocode file, printing every executed line and the variables it changed"
		cmd.Example = `  itpec-sensei pseudo trace search.pseudo --call 'binarySearch({1, 2, 3, 4, 5, 6}, 5, 1, 6)'`
	}
	cmd.Flags().StringVarP(&call, "call", "c", "", "after the top-level code, evaluate this call (or any expression) and print its value")
	return cmd
}

func runPseudo(path, call string, trace bool) error {
	var src []byte
	var err error
	if path == "-" {
		src, err = io.ReadAll(os.Stdin)
		path = "stdin"
	} else {
		src, err = os.ReadFile(path)
	}
	if err != nil {
		return err
	}
	prog, err := pseudo.Parse(string(src))
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	opts := pseudo.Options{Output: os.Stdout}
	if trace {
		// output text is shown inline in the trace
		opts.Output = io.Discard
		opts.Tracer = pseudo.NewTextTracer(os.Stdout, !color.NoColor)
	}
	in := pseudo.New(prog, opts)
	if err := in.Run(); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if call == "" {
		return nil
	}
	v, err := in.Eval(call)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if v != nil {
		fmt.Printf("%s = %s\n", call, pseudo.Format(v))
	}
	return nil
}
