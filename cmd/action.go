package cmd

import (
	"context"

	terrakube "github.com/terrakube-io/terrakube-go"

	"terrakube/internal/resource"
)

func init() {
	resource.Register(rootCmd, resource.Config[terrakube.Action]{
		Runtime: resource.Runtime{
			NewClient:  newClient,
			GetContext: getContext,
			GetOutput:  func() string { return output },
		},
		Name:     "action",
		Aliases:  []string{"actions"},
		ClientID: true,
		Fields: []resource.FieldDef{
			{StructField: "Action", Flag: "action", Required: true, Type: resource.String, Description: "Action identifier"},
			{StructField: "Active", Flag: "active", Type: resource.Bool, Description: "Whether the action is active"},
			{StructField: "Category", Flag: "category", Required: true, Type: resource.String, Description: "Action category"},
			{StructField: "Description", Flag: "description", Short: "d", Type: resource.String, Description: "Action description"},
			{StructField: "DisplayCriteria", Flag: "display-criteria", Required: true, Type: resource.String, Description: "Display criteria"},
			{StructField: "Label", Flag: "label", Required: true, Type: resource.String, Description: "Action label"},
			{StructField: "Name", Flag: "name", Short: "n", Type: resource.String, Required: true, Description: "Action name"},
			{StructField: "Type", Flag: "type", Required: true, Type: resource.String, Description: "Action type"},
			{StructField: "Version", Flag: "version", Required: true, Type: resource.String, Description: "Action version"},
		},
		Paged: true,
		List: func(ctx context.Context, c *terrakube.Client, _ []string, opts *terrakube.ListOptions) ([]*terrakube.Action, error) {
			return c.Actions.List(ctx, opts)
		},
		Get: func(ctx context.Context, c *terrakube.Client, _ []string, id string) (*terrakube.Action, error) {
			return c.Actions.Get(ctx, id)
		},
		Create: func(ctx context.Context, c *terrakube.Client, _ []string, p terrakube.Patch) (*terrakube.Action, error) {
			return c.Actions.CreateFields(ctx, p)
		},
		Update: func(ctx context.Context, c *terrakube.Client, _ []string, id string, p terrakube.Patch) (*terrakube.Action, error) {
			return c.Actions.UpdateFields(ctx, id, p)
		},
		Delete: func(ctx context.Context, c *terrakube.Client, _ []string, id string) error {
			return c.Actions.Delete(ctx, id)
		},
	})
}
