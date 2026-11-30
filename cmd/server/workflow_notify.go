package main

import (
	"context"

	"github.com/ishantanu/nines/internal/automation"
	"github.com/ishantanu/nines/internal/workflowhook"
)

// webhookNotifier sends a workflow's notify steps to the tenant's workflow
// webhook, signed like its other events.
type webhookNotifier struct{ d *workflowhook.Dispatcher }

func (n webhookNotifier) Notify(ctx context.Context, x automation.Notification) error {
	return n.d.Send(ctx, workflowhook.Event{ID: x.ID, Action: "workflow.notify", Outcome: "sent", At: x.At, Version: 1, Workflow: x.Workflow, WorkflowRun: x.Run, Step: x.Step, Burn: x.Burn, Message: x.Message})
}
