package cmd

import (
	"context"
	"errors"
	"strings"

	terrakube "github.com/terrakube-io/terrakube-go"

	"terrakube/internal/resource"
)

func init() {
	resource.Register(rootCmd, resource.Config[terrakube.ProviderSigningKey]{
		Runtime: resource.Runtime{
			NewClient:  newClient,
			GetContext: getContext,
			GetOutput:  func() string { return output },
		},
		Name:    "provider-signing-key",
		Aliases: []string{"provider-signing-keys"},
		Parents: []resource.ParentScope{{
			Name:      "organization",
			Flag:      "organization",
			ShortFlag: "o",
			Aliases:   []string{"org"},
			IDFlag:    "organization-id",
			Resolver:  orgResolver,
		}},
		Fields: []resource.FieldDef{
			{StructField: "ASCIIArmor", Flag: "ascii-armor", Type: resource.String, Description: "Armored OpenPGP public key", Required: true, CreateOnly: true, FileFlag: "ascii-armor-file"},
			{StructField: "Description", Flag: "description", Type: resource.String, Description: "Key description"},
		},
		List: func(ctx context.Context, c *terrakube.Client, pIDs []string, opts *terrakube.ListOptions) ([]*terrakube.ProviderSigningKey, error) {
			return c.ProviderSigningKeys.List(ctx, pIDs[0], opts)
		},
		Get: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) (*terrakube.ProviderSigningKey, error) {
			return c.ProviderSigningKeys.Get(ctx, pIDs[0], id)
		},
		Create: func(ctx context.Context, c *terrakube.Client, pIDs []string, p terrakube.Patch) (*terrakube.ProviderSigningKey, error) {
			armor, _ := p.Attributes["asciiArmor"].(*string)
			if armor == nil || !validPublicArmor(*armor) {
				return nil, errors.New("provide one armored OpenPGP public key block")
			}
			return c.ProviderSigningKeys.CreateFields(ctx, pIDs[0], p)
		},
		Update: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string, p terrakube.Patch) (*terrakube.ProviderSigningKey, error) {
			return c.ProviderSigningKeys.UpdateFields(ctx, pIDs[0], id, p)
		},
		Delete: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) error {
			return c.ProviderSigningKeys.Delete(ctx, pIDs[0], id)
		},
	})
}

func validPublicArmor(key string) bool {
	key = strings.TrimSpace(key)
	return strings.HasPrefix(key, "-----BEGIN PGP PUBLIC KEY BLOCK-----") && strings.HasSuffix(key, "-----END PGP PUBLIC KEY BLOCK-----") && strings.Count(key, "-----BEGIN") == 1 && strings.Count(key, "-----END") == 1
}
