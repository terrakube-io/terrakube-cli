package cmd

import (
	"context"
	"errors"

	"github.com/spf13/cobra"

	terrakube "github.com/terrakube-io/terrakube-go"

	"terrakube/internal/resource"
)

func init() {
	address := resource.Register(rootCmd, resource.Config[terrakube.Address]{
		Runtime: resource.Runtime{
			NewClient:  newClient,
			GetContext: getContext,
			GetOutput:  func() string { return output },
		},
		Name:    "address",
		Aliases: []string{"addresses"},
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
				Name:      "job",
				Flag:      "job",
				ShortFlag: "j",
				IDFlag:    "job-id",
				RawID:     true,
			},
		},
		Fields: []resource.FieldDef{
			{StructField: "Name", Flag: "name", Short: "n", Type: resource.String, Required: true, Description: "Address name"},
		},
		ListTopLevel: func(ctx context.Context, c *terrakube.Client, opts *terrakube.ListOptions) ([]*terrakube.Address, error) {
			return c.Addresses.ListTopLevel(ctx, opts)
		},
		List: func(ctx context.Context, c *terrakube.Client, pIDs []string, opts *terrakube.ListOptions) ([]*terrakube.Address, error) {
			return c.Addresses.List(ctx, pIDs[0], pIDs[1], opts)
		},
		Get: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) (*terrakube.Address, error) {
			return c.Addresses.Get(ctx, pIDs[0], pIDs[1], id)
		},
		Update: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string, p terrakube.Patch) (*terrakube.Address, error) {
			return c.Addresses.UpdateFields(ctx, pIDs[0], pIDs[1], id, p)
		},
		Delete: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) error {
			return c.Addresses.Delete(ctx, pIDs[0], pIDs[1], id)
		},
	})

	address.AddCommand(&cobra.Command{
		Use: "create", Hidden: true, DisableFlagParsing: true, SilenceUsage: true,
		RunE: func(*cobra.Command, []string) error {
			return errors.New("standalone address creation cannot set the required type on Terrakube 2.34.3. Use job create --target-addrs or --replace-addrs")
		},
	})
}
