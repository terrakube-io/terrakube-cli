package cmd

import (
	"context"
	"errors"

	terrakube "github.com/terrakube-io/terrakube-go"

	"terrakube/internal/resource"
)

func init() {
	resource.Register(rootCmd, resource.Config[terrakube.NotificationTrigger]{
		Runtime: resource.Runtime{
			NewClient:  newClient,
			GetContext: getContext,
			GetOutput:  func() string { return output },
		},
		Name:    "notification-trigger",
		Aliases: []string{"nt", "notification-triggers", "trigger", "triggers"},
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
				Name:      "notification-configuration",
				Flag:      "notification-configuration",
				ShortFlag: "n",
				Aliases:   []string{"nc", "notification"},
				IDFlag:    "notification-configuration-id",
				Resolver:  notificationConfigurationResolver,
			},
		},
		Fields: []resource.FieldDef{
			{StructField: "EventType", Flag: "event-type", Type: resource.String, Description: "Trigger event (JOB_STATUS or DRIFT_DETECTED)", Choices: []string{"JOB_STATUS", "DRIFT_DETECTED"}},

			{StructField: "JobStatus", Flag: "job-status", Short: "s", Type: resource.String, Description: "Job status triggering notification (completed, failed, etc.)"},
		},
		ListTopLevel: func(ctx context.Context, c *terrakube.Client, opts *terrakube.ListOptions) ([]*terrakube.NotificationTrigger, error) {
			return c.NotificationTriggers.ListTopLevel(ctx, opts)
		},
		List: func(ctx context.Context, c *terrakube.Client, pIDs []string, opts *terrakube.ListOptions) ([]*terrakube.NotificationTrigger, error) {
			return c.NotificationTriggers.List(ctx, pIDs[0], pIDs[1], opts)
		},
		Get: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) (*terrakube.NotificationTrigger, error) {
			return c.NotificationTriggers.Get(ctx, pIDs[0], pIDs[1], id)
		},
		Create: func(ctx context.Context, c *terrakube.Client, pIDs []string, p terrakube.Patch) (*terrakube.NotificationTrigger, error) {
			if err := prepareTrigger(p, true); err != nil {
				return nil, err
			}
			return c.NotificationTriggers.CreateFields(ctx, pIDs[0], pIDs[1], p)
		},
		Update: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string, p terrakube.Patch) (*terrakube.NotificationTrigger, error) {
			if err := prepareTrigger(p, false); err != nil {
				return nil, err
			}
			return c.NotificationTriggers.UpdateFields(ctx, pIDs[0], pIDs[1], id, p)
		},
		Delete: func(ctx context.Context, c *terrakube.Client, pIDs []string, id string) error {
			return c.NotificationTriggers.Delete(ctx, pIDs[0], pIDs[1], id)
		},
	})
}

func prepareTrigger(p terrakube.Patch, create bool) error {
	event, _ := p.Attributes["eventType"].(*string)
	status, hasStatus := p.Attributes["jobStatus"].(string)
	if event != nil && *event == "DRIFT_DETECTED" {
		if hasStatus {
			return errors.New("--job-status cannot be used with DRIFT_DETECTED")
		}
		if !create {
			p.Attributes["jobStatus"] = nil
		}
	} else if (create || event != nil || hasStatus) && status == "" {
		return errors.New("--job-status is required for JOB_STATUS")
	}
	return nil
}
