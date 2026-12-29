package cmd

import (
	"context"
	"errors"
	"strings"

	terrakube "github.com/terrakube-io/terrakube-go"
	"terrakube/internal/resource"
)

var jobParents = func() []resource.ParentScope {
	parents := append([]resource.ParentScope(nil), runScope...)
	parents[1].Optional = true
	return parents
}()

func matchesWorkspace(ws *terrakube.Workspace, id string) bool {
	return id == "" || (ws != nil && strings.EqualFold(ws.ID, id))
}

var errOutsideWorkspace = errors.New("resource does not belong to the selected workspace or its membership could not be verified")

func scopedJob(ctx context.Context, c *terrakube.Client, ids []string, id string) (*terrakube.Job, error) {
	j, err := c.Jobs.Get(ctx, ids[0], id)
	if err != nil {
		return nil, err
	}
	if !matchesWorkspace(j.Workspace, ids[1]) {
		return nil, errOutsideWorkspace
	}
	return j, nil
}

func checkJobWorkspace(ctx context.Context, c *terrakube.Client, ids []string, id string) error {
	if ids[1] == "" {
		return nil
	}
	_, err := scopedJob(ctx, c, ids, id)
	return err
}

// Reference item routes are global. Verify the collection's organization too.
func scopedReference(ctx context.Context, c *terrakube.Client, ids []string, id string) (*terrakube.CollectionReference, error) {
	target, err := referenceTargetFor(ids)
	if err != nil {
		return nil, err
	}
	if _, err := c.Collections.Get(ctx, ids[0], ids[1]); err != nil {
		return nil, err
	}
	ref, err := c.CollectionReferences.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if ref.Collection == nil || !strings.EqualFold(ref.Collection.ID, ids[1]) || !target.matches(ref) {
		return nil, errors.New("reference does not match the selected collection and workspace, project or organization scope")
	}
	return ref, nil
}

func scopedNotification(ctx context.Context, c *terrakube.Client, ids []string, id string) (*terrakube.NotificationConfiguration, error) {
	n, err := c.NotificationConfigurations.Get(ctx, ids[0], id)
	if err != nil {
		return nil, err
	}
	if !matchesWorkspace(n.Workspace, ids[1]) {
		return nil, errOutsideWorkspace
	}
	return n, nil
}

// Scope the request before Elide paginates. Keep the response membership check
// too so a missing relationship never exposes an unverified record.
func workspaceOptions(opts *terrakube.ListOptions, id string) *terrakube.ListOptions {
	if id == "" {
		return opts
	}
	return filteredOptions(opts, "workspace.id=="+resource.QuoteRSQL(id))
}

func filteredOptions(opts *terrakube.ListOptions, filter string) *terrakube.ListOptions {
	var scoped terrakube.ListOptions
	if opts != nil {
		scoped = *opts
	}

	if scoped.Filter != "" {
		filter = "(" + scoped.Filter + ");" + filter
	}
	scoped.Filter = filter
	return &scoped
}
