package cmd

import (
	"context"

	terrakube "github.com/terrakube-io/terrakube-go"

	"terrakube/internal/resource"
)

func init() {
	resource.Register(rootCmd, resource.Config[terrakube.CollectionReference]{
		Runtime: resource.Runtime{
			NewClient:  newClient,
			GetContext: getContext,
			GetOutput:  func() string { return output },
		},
		Name:    "collection-reference",
		Aliases: []string{"collection-references", "collection-refs"},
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
				Name:     "collection",
				Flag:     "collection",
				IDFlag:   "collection-id",
				Resolver: collectionResolver,
			},
			{
				Name:      "workspace",
				Flag:      "workspace",
				ShortFlag: "w",
				Aliases:   []string{"ws"},
				IDFlag:    "workspace-id",
				Resolver:  workspaceResolver,
			},
		},
		Fields: []resource.FieldDef{
			{StructField: "Description", Flag: "description", Short: "d", Type: resource.String, Description: "Reference description"},
		},
		ListTopLevel: func(ctx context.Context, c *terrakube.Client, opts *terrakube.ListOptions) ([]*terrakube.CollectionReference, error) {
			return c.CollectionReferences.ListTopLevel(ctx, opts)
		},
		List: func(ctx context.Context, c *terrakube.Client, pIDs []string, opts *terrakube.ListOptions) ([]*terrakube.CollectionReference, error) {
			refs, err := c.CollectionReferences.List(ctx, pIDs[0], pIDs[1], workspaceOptions(opts, pIDs[2]))
			if err != nil {
				return nil, err
			}
			selected := refs[:0]
			for _, ref := range refs {
				if matchesWorkspace(ref.Workspace, pIDs[2]) {
					selected = append(selected, ref)
				}
			}
			clear(refs[len(selected):])
			return selected, nil
		},
		Get: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) (*terrakube.CollectionReference, error) {
			return scopedReference(ctx, c, pIDs, id)
		},
		Create: func(ctx context.Context, c *terrakube.Client, pIDs []string, p terrakube.Patch) (*terrakube.CollectionReference, error) {
			p.Relationships = map[string]terrakube.Relationship{"workspace": {Type: "workspace", ID: &pIDs[2]}}
			return c.CollectionReferences.CreateFields(ctx, pIDs[0], pIDs[1], p)
		},
		Update: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string, p terrakube.Patch) (*terrakube.CollectionReference, error) {
			if _, err := scopedReference(ctx, c, pIDs, id); err != nil {
				return nil, err
			}
			return c.CollectionReferences.UpdateFields(ctx, id, p)
		},
		Delete: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) error {
			if _, err := scopedReference(ctx, c, pIDs, id); err != nil {
				return err
			}
			return c.CollectionReferences.Delete(ctx, id)
		},
	})
}
