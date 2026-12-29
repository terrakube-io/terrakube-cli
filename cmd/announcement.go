package cmd

import (
	"context"

	terrakube "github.com/terrakube-io/terrakube-go"

	"terrakube/internal/resource"
)

func init() {
	resource.Register(rootCmd, resource.Config[terrakube.Announcement]{
		Runtime: resource.Runtime{
			NewClient:  newClient,
			GetContext: getContext,
			GetOutput:  func() string { return output },
		},
		Name:    "announcement",
		Aliases: []string{"announcements"},
		Parents: []resource.ParentScope{{
			Name:      "organization",
			Flag:      "organization",
			ShortFlag: "o",
			Aliases:   []string{"org"},
			IDFlag:    "organization-id",
			Resolver:  orgResolver,
		}},
		Fields: []resource.FieldDef{
			{StructField: "Title", Flag: "title", Type: resource.String, Description: "Announcement title", Required: true},
			{StructField: "Message", Flag: "message", Type: resource.String, Description: "Announcement text", Required: true, FileFlag: "message-file"},
			{StructField: "Severity", Flag: "severity", Type: resource.String, Description: "Severity (INFO, WARNING or CRITICAL)", Choices: []string{"INFO", "WARNING", "CRITICAL"}},
			{StructField: "ScheduleType", Flag: "schedule-type", Type: resource.String, Description: "Schedule (IMMEDIATE or SCHEDULED)", Choices: []string{"IMMEDIATE", "SCHEDULED"}},
			{StructField: "StartsAt", Flag: "starts-at", Type: resource.String, Description: "Start timestamp (RFC 3339)"},
			{StructField: "EndsAt", Flag: "ends-at", Type: resource.String, Description: "End timestamp (RFC 3339)"},
			{StructField: "Active", Flag: "active", Type: resource.Bool, Description: "Enable announcement"},
			{StructField: "Dismissible", Flag: "dismissible", Type: resource.Bool, Description: "Allow dismissal"},
		},
		List: func(ctx context.Context, c *terrakube.Client, pIDs []string, opts *terrakube.ListOptions) ([]*terrakube.Announcement, error) {
			return c.Announcements.List(ctx, pIDs[0], opts)
		},
		Get: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) (*terrakube.Announcement, error) {
			return c.Announcements.Get(ctx, pIDs[0], id)
		},
		Create: func(ctx context.Context, c *terrakube.Client, pIDs []string, p terrakube.Patch) (*terrakube.Announcement, error) {
			return c.Announcements.CreateFields(ctx, pIDs[0], p)
		},
		Update: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string, p terrakube.Patch) (*terrakube.Announcement, error) {
			return c.Announcements.UpdateFields(ctx, pIDs[0], id, p)
		},
		Delete: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) error {
			return c.Announcements.Delete(ctx, pIDs[0], id)
		},
	})
}
