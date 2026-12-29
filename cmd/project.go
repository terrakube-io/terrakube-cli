package cmd

import (
	"context"

	terrakube "github.com/terrakube-io/terrakube-go"

	"terrakube/internal/resource"
)

func init() {
	resource.Register(rootCmd, resource.Config[terrakube.Project]{
		Runtime: resource.Runtime{
			NewClient:  newClient,
			GetContext: getContext,
			GetOutput:  func() string { return output },
		},
		Name:    "project",
		Aliases: []string{"projects"},
		Parents: []resource.ParentScope{{
			Name:      "organization",
			Flag:      "organization",
			ShortFlag: "o",
			Aliases:   []string{"org"},
			IDFlag:    "organization-id",
			Resolver:  orgResolver,
		}},
		Fields: []resource.FieldDef{
			{StructField: "OwnerTeam", Flag: "owner-team", Type: resource.String, Description: "Owning team"},
			{StructField: "LandingTab", Flag: "landing-tab", Type: resource.String, Description: "Initial project tab", Choices: []string{"overview", "workspaces", "variables", "policies", "teams", "general"}},
			{StructField: "DefaultTerraformVersion", Flag: "default-terraform-version", Type: resource.String, Description: "Terraform version for new workspaces"},
			{StructField: "DefaultTemplate", Flag: "default-template", Type: resource.String, Description: "Workflow template name or ID", Resolver: templateResolver},
			{StructField: "DefaultExecutionMode", Flag: "default-execution-mode", Type: resource.String, Description: "Execution mode for workspaces (remote or local)", Choices: []string{"remote", "local"}},
			{StructField: "InheritAgent", Flag: "inherit-agent", Type: resource.Bool, Description: "Use the organization agent"},
			{StructField: "DefaultAgent", Flag: "default-agent", Type: resource.Relationship, Description: "Agent name or ID (empty to unlink)", RelType: "agent", Resolver: agentResolver},

			{StructField: "Name", Flag: "name", Short: "n", Type: resource.String, Required: true, Description: "Project name"},
			{StructField: "Description", Flag: "description", Short: "d", Type: resource.String, Description: "Project description"},
		},
		ListTopLevel: func(ctx context.Context, c *terrakube.Client, opts *terrakube.ListOptions) ([]*terrakube.Project, error) {
			return c.Projects.ListTopLevel(ctx, opts)
		},
		List: func(ctx context.Context, c *terrakube.Client, pIDs []string, opts *terrakube.ListOptions) ([]*terrakube.Project, error) {
			return c.Projects.List(ctx, pIDs[0], opts)
		},
		Get: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) (*terrakube.Project, error) {
			return c.Projects.Get(ctx, pIDs[0], id)
		},
		Create: func(ctx context.Context, c *terrakube.Client, pIDs []string, p terrakube.Patch) (*terrakube.Project, error) {
			return c.Projects.CreateFields(ctx, pIDs[0], p)
		},
		Update: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string, p terrakube.Patch) (*terrakube.Project, error) {
			return c.Projects.UpdateFields(ctx, pIDs[0], id, p)
		},
		Delete: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) error {
			return c.Projects.Delete(ctx, pIDs[0], id)
		},
	})
}
