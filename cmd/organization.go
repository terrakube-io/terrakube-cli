package cmd

import (
	"context"

	terrakube "github.com/terrakube-io/terrakube-go"

	"terrakube/internal/resource"
)

func init() {
	resource.Register(rootCmd, resource.Config[terrakube.Organization]{
		Runtime: resource.Runtime{
			NewClient:  newClient,
			GetContext: getContext,
			GetOutput:  func() string { return output },
		},
		Name:    "organization",
		Aliases: []string{"org", "orgs", "organizations"},
		Fields: []resource.FieldDef{
			{StructField: "PRApplyMinRequirement", Flag: "pr-apply-min-requirement", Type: resource.String, Description: "Minimum pull request apply requirement (WRITE or APPROVED)", Choices: []string{"WRITE", "APPROVED"}},

			{StructField: "ManagedInCodeRepository", Flag: "managed-in-code-repository", Type: resource.String, Description: "HTTP or HTTPS repository URL"},
			{StructField: "ManagedInCodeMode", Flag: "managed-in-code-mode", Type: resource.String, Description: "UI management mode (warn or readonly)", Choices: []string{"warn", "readonly"}},
			{StructField: "ProjectLandingTab", Flag: "project-landing-tab", Type: resource.String, Description: "Default project tab", Choices: []string{"overview", "workspaces", "variables", "policies", "teams", "general"}},
			{StructField: "DefaultAgent", Flag: "default-agent", Type: resource.Relationship, Description: "Default agent UUID (empty to unlink)", RelType: "agent", UpdateOnly: true},
			{StructField: "DefaultProjectID", Flag: "default-project-id", Type: resource.String, Description: "Default project UUID (schedules migration of unassigned workspaces)", UpdateOnly: true},

			{StructField: "Name", Flag: "name", Short: "n", Type: resource.String, Required: true, Description: "Organization name"},
			{StructField: "Description", Flag: "description", Short: "d", Type: resource.String, Description: "Organization description"},
			{StructField: "ExecutionMode", Flag: "execution-mode", Short: "e", Type: resource.String, Description: "Execution mode (remote or local)"},
			{StructField: "Icon", Flag: "icon", Short: "i", Type: resource.String, Description: "Organization icon"},
			{StructField: "Disabled", Flag: "disabled", Type: resource.Bool, Description: "Whether organization is disabled"},
		},
		List: func(ctx context.Context, c *terrakube.Client, _ []string, opts *terrakube.ListOptions) ([]*terrakube.Organization, error) {
			return c.Organizations.List(ctx, opts)
		},
		Get: func(ctx context.Context, c *terrakube.Client, _ []string, id string) (*terrakube.Organization, error) {
			return c.Organizations.Get(ctx, id)
		},
		Create: func(ctx context.Context, c *terrakube.Client, _ []string, p terrakube.Patch) (*terrakube.Organization, error) {
			return c.Organizations.CreateFields(ctx, p)
		},
		Update: func(ctx context.Context, c *terrakube.Client, _ []string, id string, p terrakube.Patch) (*terrakube.Organization, error) {
			return c.Organizations.UpdateFields(ctx, id, p)
		},
		// No hard delete: the server disables organizations, it never removes them.
		SoftDelete: &resource.SoftDelete{Attribute: "disabled", Done: "disabled", Confirm: true},
	})
}
