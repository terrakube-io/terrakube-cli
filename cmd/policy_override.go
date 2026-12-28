package cmd

import (
	"context"

	terrakube "github.com/terrakube-io/terrakube-go"

	"terrakube/internal/resource"
)

func init() {
	resource.Register(rootCmd, resource.Config[terrakube.PolicyOverride]{
		Runtime: resource.Runtime{
			NewClient:  newClient,
			GetContext: getContext,
			GetOutput:  func() string { return output },
		},
		Name:    "policy-override",
		Aliases: []string{"policy-overrides"},
		Parents: append(jobScope[:2:2], resource.ParentScope{
			Name:   "policy-evaluation",
			Flag:   "policy-evaluation",
			IDFlag: "policy-evaluation-id",
		}),
		Fields: []resource.FieldDef{
			{StructField: "Justification", Flag: "justification", Type: resource.String, Required: true, Description: "Why the soft-mandatory failure is accepted"},
		},
		Get: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) (*terrakube.PolicyOverride, error) {
			return c.PolicyOverrides.Get(ctx, pIDs[0], pIDs[1], pIDs[2], id)
		},
		Create: func(ctx context.Context, c *terrakube.Client, pIDs []string, p terrakube.Patch) (*terrakube.PolicyOverride, error) {
			justification, _ := p.Attributes["justification"].(*string)
			if justification == nil {
				return nil, &terrakube.ValidationError{Field: "justification", Message: "is required"}
			}
			return c.PolicyOverrides.Apply(ctx, pIDs[0], pIDs[1], pIDs[2], *justification)
		},
	})
}
