package cmd

import (
	"context"

	terrakube "github.com/terrakube-io/terrakube-go"

	"terrakube/internal/resource"
)

func init() {
	resource.Register(rootCmd, resource.Config[terrakube.ProviderDocumentation]{
		Runtime: resource.Runtime{
			NewClient:  newClient,
			GetContext: getContext,
			GetOutput:  func() string { return output },
		},
		Name:    "provider-documentation",
		Aliases: []string{"provider-documentations"},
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
		},
		Get: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) (*terrakube.ProviderDocumentation, error) {
			return c.ProviderDocumentations.Get(ctx, pIDs[0], pIDs[1], pIDs[2], id)
		},
		Delete: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) error {
			return c.ProviderDocumentations.Delete(ctx, pIDs[0], pIDs[1], pIDs[2], id)
		},
	})
}
