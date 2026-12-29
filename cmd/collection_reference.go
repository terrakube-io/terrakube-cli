package cmd

import (
	"context"
	"errors"
	"strings"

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
				Resolver:  workspaceResolver, Optional: true,
			},
			{Name: "project", Flag: "project", IDFlag: "project-id", Resolver: projectResolver, Optional: true},
			{Name: "scope (WORKSPACE, PROJECT or ORGANIZATION)", Flag: "scope", RawID: true, Optional: true},
		},
		Fields: []resource.FieldDef{
			{StructField: "Description", Flag: "description", Short: "d", Type: resource.String, Description: "Reference description"},
		},
		ListTopLevel: func(ctx context.Context, c *terrakube.Client, opts *terrakube.ListOptions) ([]*terrakube.CollectionReference, error) {
			return c.CollectionReferences.ListTopLevel(ctx, opts)
		},
		List: func(ctx context.Context, c *terrakube.Client, pIDs []string, opts *terrakube.ListOptions) ([]*terrakube.CollectionReference, error) {
			target, err := referenceTargetFor(pIDs)
			if err != nil {
				return nil, err
			}
			refs, err := c.CollectionReferences.List(ctx, pIDs[0], pIDs[1], target.options(opts))
			if err != nil {
				return nil, err
			}
			selected := refs[:0]
			for _, ref := range refs {
				if target.matches(ref) {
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
			target, err := referenceTargetFor(pIDs)
			if err != nil {
				return nil, err
			}
			if target.scope != "WORKSPACE" || pIDs[4] != "" {
				p.Attributes["scope"] = target.scope
			}
			if target.id != "" {
				kind := strings.ToLower(target.scope)
				p.Relationships = map[string]terrakube.Relationship{kind: {Type: kind, ID: &target.id}}
			}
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

type referenceTarget struct{ scope, id string }

func referenceTargetFor(ids []string) (referenceTarget, error) {
	ws, project, scope := ids[2], ids[3], ids[4]
	switch {
	case ws != "" && project == "" && (scope == "" || scope == "WORKSPACE"):
		return referenceTarget{"WORKSPACE", ws}, nil
	case project != "" && ws == "" && (scope == "" || scope == "PROJECT"):
		return referenceTarget{"PROJECT", project}, nil
	case ws == "" && project == "" && scope == "ORGANIZATION":
		return referenceTarget{"ORGANIZATION", ""}, nil
	default:
		return referenceTarget{}, errors.New("select exactly one of --workspace, --project or --scope ORGANIZATION and ensure the scope matches")
	}
}

func (t referenceTarget) matches(ref *terrakube.CollectionReference) bool {
	if ref.Scope != nil && *ref.Scope != t.scope {
		return false
	}
	switch t.scope {
	case "WORKSPACE":
		return ref.Project == nil && matchesWorkspace(ref.Workspace, t.id)
	case "PROJECT":
		return ref.Workspace == nil && ref.Project != nil && strings.EqualFold(ref.Project.ID, t.id)
	default:
		return ref.Scope != nil && ref.Workspace == nil && ref.Project == nil
	}
}

func (t referenceTarget) options(opts *terrakube.ListOptions) *terrakube.ListOptions {
	if t.id == "" {
		return filteredOptions(opts, "scope=="+resource.QuoteRSQL(t.scope))
	}
	return filteredOptions(opts, strings.ToLower(t.scope)+".id=="+resource.QuoteRSQL(t.id))
}
