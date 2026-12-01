package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/ishantanu/nines/client"
	"github.com/ishantanu/nines/internal/automation"
	"github.com/ishantanu/nines/internal/model"
)

// skillTestCommand runs a Skill file's evals in the contract tier, offline:
// no server, no model. It exits non-zero when a case fails, for CI.
func skillTestCommand(o *options) *cobra.Command {
	cmd := &cobra.Command{Use: "test", Args: cobra.NoArgs}
	file := cmd.Flags().StringP("file", "f", "", "Skill YAML file")
	cmd.RunE = func(c *cobra.Command, _ []string) error {
		if *file == "" {
			return usage("provide -f with a Skill file")
		}
		b, err := os.ReadFile(*file)
		if err != nil {
			return err
		}
		d, err := model.ParseDefinition(b)
		if err != nil {
			return err
		}
		if d.Skill == nil {
			return usage("the file is not a Skill")
		}
		skill, err := automation.CompileSkill(d.Skill.Metadata.Name, 0, d.Skill.Spec)
		if err != nil {
			return err
		}
		result, err := automation.Evaluate(c.Context(), "contract", nil, skill, d.Skill.Spec.Evals)
		if err != nil {
			return err
		}
		result.At, result.By = time.Now().UTC().Truncate(time.Second), "nines skills test"
		if err = render(c.OutOrStdout(), result, o.format("json"), "skill evaluation"); err != nil {
			return err
		}
		if result.Passed != result.Total {
			return fmt.Errorf("%d of %d evals failed the contract checks", result.Total-result.Passed, result.Total)
		}
		return nil
	}
	return mark(cmd, "offline", "read", "Run a Skill file's evals in the contract tier, without a server or model")
}

// skillEvaluateCommand asks the server to run a saved Skill revision's
// evals and record the result on it.
func skillEvaluateCommand(o *options) *cobra.Command {
	cmd := &cobra.Command{Use: "evaluate NAME", Args: cobra.ExactArgs(1)}
	revision := cmd.Flags().Int64("revision", 0, "Skill revision to evaluate")
	tier := cmd.Flags().String("tier", "contract", "contract (no model) or behaviour (the tenant's review model)")
	cmd.RunE = func(c *cobra.Command, args []string) error {
		cl, err := client.New(client.Config{URL: o.Server, Tenant: o.Tenant, Token: o.Token})
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(c.Context(), 5*time.Minute)
		defer cancel()
		result, err := cl.EvaluateSkill(ctx, args[0], *revision, *tier)
		if err != nil {
			return err
		}
		if err = render(c.OutOrStdout(), result, o.format("json"), "skill evaluation"); err != nil {
			return err
		}
		if result.Passed != result.Total {
			return fmt.Errorf("%d of %d evals failed", result.Total-result.Passed, result.Total)
		}
		return nil
	}
	return mark(cmd, "server", "model-call", "Run a saved Skill revision's evals on the server and record the result")
}
