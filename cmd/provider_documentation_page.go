package cmd

import (
	"context"

	terrakube "github.com/terrakube-io/terrakube-go"

	"terrakube/internal/resource"
)

func init() {
	resource.Register(rootCmd, resource.Config[terrakube.ProviderDocumentationPage]{
		Runtime: resource.Runtime{
			NewClient:  newClient,
			GetContext: getContext,
			GetOutput:  func() string { return output },
		},
		Name:    "provider-documentation-page",
		Aliases: []string{"provider-documentation-pages"},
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
				Name:     "provider",
				Flag:     "provider",
				IDFlag:   "provider-id",
				Resolver: providerResolver,
			},
			{
				Name:   "provider version",
				Flag:   "provider-version",
				IDFlag: "provider-version-id",
			},
			{Name: "documentation", Flag: "documentation", IDFlag: "documentation-id"},
		},
		List: func(ctx context.Context, c *terrakube.Client, pIDs []string, opts *terrakube.ListOptions) ([]*terrakube.ProviderDocumentationPage, error) {
			return c.ProviderDocumentationPages.List(ctx, pIDs[0], pIDs[1], pIDs[2], pIDs[3], opts)
		},
		Get: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) (*terrakube.ProviderDocumentationPage, error) {
			return c.ProviderDocumentationPages.Get(ctx, pIDs[0], pIDs[1], pIDs[2], pIDs[3], id)
		},
	})
}
