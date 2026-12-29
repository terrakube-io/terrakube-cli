package cmd

import (
	"context"

	"github.com/google/uuid"
	terrakube "github.com/terrakube-io/terrakube-go"

	"terrakube/internal/resource"
)

func init() {
	resource.Register(rootCmd, resource.Config[terrakube.WebhookEvent]{
		Runtime: resource.Runtime{
			NewClient:  newClient,
			GetContext: getContext,
			GetOutput:  func() string { return output },
		},
		Name:    "webhook-event",
		Aliases: []string{"webhook-events"},
		Parents: []resource.ParentScope{
			{
				Name:      "organization",
				Flag:      "organization",
				ShortFlag: "o",
				Aliases:   []string{"org"},
				IDFlag:    "organization-id",
				Resolver:  orgResolver,
			},
			{
				Name:      "workspace",
				Flag:      "workspace",
				ShortFlag: "w",
				Aliases:   []string{"ws"},
				IDFlag:    "workspace-id",
				Resolver:  workspaceResolver,
			},
			{
				Name:   "webhook",
				Flag:   "webhook",
				IDFlag: "webhook-id",
			},
		},
		Fields: []resource.FieldDef{
			{StructField: "PRApplyRequirement", Flag: "pr-apply-requirement", Type: resource.String, Description: "Pull request apply requirement (WRITE or APPROVED)", Choices: []string{"WRITE", "APPROVED"}},

			{StructField: "Branch", Flag: "branch", Type: resource.String, Description: "Branch to watch"},
			{StructField: "Event", Flag: "event", Type: resource.String, Description: "Event type"},
			{StructField: "Path", Flag: "path", Required: true, Type: resource.String, Description: "Webhook event path"},
			{StructField: "PathType", Flag: "path-type", Choices: []string{"PATTERN", "REGEX"}, Type: resource.String, Description: "Path matching type (REGEX, PATTERN)"},
			{StructField: "Priority", Flag: "priority", Type: resource.Int, Description: "Priority"},
			{StructField: "TemplateID", Flag: "template-id", Type: resource.String, Resolver: templateResolver, Description: "Template, by name or ID"},
			{StructField: "PRWorkflowEnabled", Flag: "pr-workflow-enabled", Type: resource.Bool, Description: "Whether PR workflow is enabled"},
			{StructField: "PRApplyEnabled", Flag: "pr-apply-enabled", Type: resource.Bool, Description: "Whether PR apply is enabled"},
		},
		ListTopLevel: func(ctx context.Context, c *terrakube.Client, opts *terrakube.ListOptions) ([]*terrakube.WebhookEvent, error) {
			return c.WebhookEvents.ListTopLevel(ctx, opts)
		},
		List: func(ctx context.Context, c *terrakube.Client, pIDs []string, opts *terrakube.ListOptions) ([]*terrakube.WebhookEvent, error) {
			return c.WebhookEvents.List(ctx, pIDs[0], pIDs[1], pIDs[2], opts)
		},
		Get: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) (*terrakube.WebhookEvent, error) {
			return c.WebhookEvents.Get(ctx, pIDs[0], pIDs[1], pIDs[2], id)
		},
		Create: func(ctx context.Context, c *terrakube.Client, pIDs []string, p terrakube.Patch) (*terrakube.WebhookEvent, error) {
			p.CreateID = uuid.NewString()
			return c.WebhookEvents.CreateFields(ctx, pIDs[0], pIDs[1], pIDs[2], p)
		},
		Update: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string, p terrakube.Patch) (*terrakube.WebhookEvent, error) {
			return c.WebhookEvents.UpdateFields(ctx, pIDs[0], pIDs[1], pIDs[2], id, p)
		},
		Delete: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) error {
			return c.WebhookEvents.Delete(ctx, pIDs[0], pIDs[1], pIDs[2], id)
		},
	})
}
