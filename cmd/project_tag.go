package cmd

import (
	"context"

	terrakube "github.com/terrakube-io/terrakube-go"

	"terrakube/internal/resource"
)

func init() {
	resource.Register(rootCmd, resource.Config[terrakube.ProjectTag]{
		Runtime: resource.Runtime{
			NewClient:  newClient,
			GetContext: getContext,
			GetOutput:  func() string { return output },
		},
		Name:    "project-tag",
		Aliases: []string{"projtag", "project-tags", "projtags"},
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
				Name:      "project",
				Flag:      "project",
				ShortFlag: "p",
				Aliases:   []string{"proj"},
				IDFlag:    "project-id",
				Resolver:  projectResolver,
			},
		},
		Fields: []resource.FieldDef{
			{StructField: "TagID", Flag: "tag-id", Type: resource.String, Required: true, Resolver: tagResolver, Description: "Tag to associate, by name or ID"},
			{StructField: "Value", Flag: "value", Type: resource.String, Description: "Tag value"},
		},
		Paged: true,
		List: func(ctx context.Context, c *terrakube.Client, pIDs []string, opts *terrakube.ListOptions) ([]*terrakube.ProjectTag, error) {
			return c.ProjectTags.List(ctx, pIDs[0], pIDs[1], opts)
		},
		Get: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) (*terrakube.ProjectTag, error) {
			return c.ProjectTags.Get(ctx, pIDs[0], pIDs[1], id)
		},
		Create: func(ctx context.Context, c *terrakube.Client, pIDs []string, p terrakube.Patch) (*terrakube.ProjectTag, error) {
			return c.ProjectTags.CreateFields(ctx, pIDs[0], pIDs[1], p)
		},
		Update: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string, p terrakube.Patch) (*terrakube.ProjectTag, error) {
			return c.ProjectTags.UpdateFields(ctx, pIDs[0], pIDs[1], id, p)
		},
		Delete: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) error {
			return c.ProjectTags.Delete(ctx, pIDs[0], pIDs[1], id)
		},
	})
}
