package cmd

import (
	"reflect"
	"testing"

	terrakube "github.com/terrakube-io/terrakube-go"
)

// fieldCase runs one create or update and expects exactly attrs in the body.
type fieldCase struct {
	name  string
	args  []string
	lists map[string]any
	resp  any
	attrs map[string]any
}

func runFieldCases(t *testing.T, cases []fieldCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resetGlobalFlags()
			calls := fakeAPI(t, c.lists, c.resp)
			if _, err := executeCommand(c.args...); err != nil {
				t.Fatal(err)
			}
			_, attrs, _ := onlyWrite(t, calls())
			if !reflect.DeepEqual(attrs, c.attrs) {
				t.Errorf("attributes %v, want %v", attrs, c.attrs)
			}
		})
	}
}

const fieldID = "99999999-9999-4999-8999-999999999999"

// AC-36 (plan 2.5): workspace settings are sent as attributes.
func TestCmdWorkspaceSettingsFields(t *testing.T) {
	ws := &terrakube.Workspace{ID: polWs, Name: "prod"}
	runFieldCases(t, []fieldCase{
		{
			name: "update booleans",
			args: []string{
				"workspace", "update", "-o", polOrg, "--id", polWs, "--require-approve-to-apply",
				"--restrict-apply-to-configured-branch", "--allow-remote-apply", "--global-remote-state=false",
			},
			resp: ws,
			attrs: map[string]any{
				"requireApproveToApply": true, "restrictApplyToConfiguredBranch": true,
				"allowRemoteApply": true, "globalRemoteState": false,
			},
		},
		{
			name:  "shared ids and module ssh key by name",
			args:  []string{"workspace", "update", "-o", polOrg, "--id", polWs, "--shared-ids", "a,b", "--module-ssh-key", "deploy"},
			lists: map[string]any{"ssh": []*terrakube.SSH{{ID: fieldID, Name: "deploy"}}},
			resp:  ws,
			attrs: map[string]any{"sharedIds": "a,b", "moduleSshKey": fieldID},
		},
		{
			name:  "clear module ssh key (null)",
			args:  []string{"workspace", "update", "-o", polOrg, "--id", polWs, "--module-ssh-key", ""},
			resp:  ws,
			attrs: map[string]any{"moduleSshKey": nil},
		},
	})
}

// AC-36 (plan 2.6): plan, approve and destroy permissions and roles.
func TestCmdWorkspaceAccessFields(t *testing.T) {
	runFieldCases(t, []fieldCase{{
		name: "create",
		args: []string{
			"workspace-access", "create", "-o", polOrg, "-w", polWs, "--name", "ops",
			"--plan-job", "--approve-job", "--destroy-job=false", "--role", "writer",
		},
		resp:  &terrakube.WorkspaceAccess{ID: "a1"},
		attrs: map[string]any{"name": "ops", "planJob": true, "approveJob": true, "destroyJob": false, "role": "writer"},
	}})
}

func TestCmdTeamFields(t *testing.T) {
	runFieldCases(t, []fieldCase{{
		name:  "update",
		args:  []string{"team", "update", "-o", polOrg, "--id", fieldID, "--manage-policies", "--destroy-job"},
		resp:  &terrakube.Team{ID: fieldID},
		attrs: map[string]any{"managePolicies": true, "destroyJob": true},
	}})
}

func TestCmdProjectAccessFields(t *testing.T) {
	runFieldCases(t, []fieldCase{{
		name:  "update",
		args:  []string{"project-access", "update", "-o", polOrg, "--project", fieldID, "--id", fieldID, "--destroy-job"},
		resp:  &terrakube.ProjectAccess{ID: fieldID},
		attrs: map[string]any{"destroyJob": true},
	}})
}

// AC-36 (plan 2.7): registry status, deprecation and namespace fields.
func TestCmdProviderAndModuleVersionFields(t *testing.T) {
	runFieldCases(t, []fieldCase{
		{
			name:  "module-version",
			args:  []string{"module-version", "update", "-o", polOrg, "--module", fieldID, "--id", fieldID, "--status", "DEPRECATED", "--deprecation-message", "use 2.x"},
			resp:  &terrakube.ModuleVersion{ID: fieldID},
			attrs: map[string]any{"status": "DEPRECATED", "deprecationMessage": "use 2.x"},
		},
		{
			name:  "provider-version",
			args:  []string{"provider-version", "update", "-o", polOrg, "--provider", fieldID, "--id", fieldID, "--status", "DEPRECATED", "--deprecation-message", "use 2.x"},
			resp:  &terrakube.ProviderVersion{ID: fieldID},
			attrs: map[string]any{"status": "DEPRECATED", "deprecationMessage": "use 2.x"},
		},
		{
			name:  "provider",
			args:  []string{"provider", "create", "-o", polOrg, "--name", "aws", "--imported", "--registry-namespace", "hashicorp"},
			resp:  &terrakube.Provider{ID: fieldID},
			attrs: map[string]any{"name": "aws", "imported": true, "registryNamespace": "hashicorp"},
		},
	})
}

// AC-36 (plan 2.7): module --vcs and --ssh are relationships, by name.
func TestCmdModuleFields(t *testing.T) {
	resetGlobalFlags()
	calls := fakeAPI(t, map[string]any{
		"vcs": []*terrakube.VCS{{ID: testVcsID, Name: "github"}},
		"ssh": []*terrakube.SSH{{ID: fieldID, Name: "deploy"}},
	}, &terrakube.Module{ID: fieldID})
	if _, err := executeCommand("module", "create", "-o", polOrg, "--name", "vpc", "--vcs", "github", "--ssh", "deploy"); err != nil {
		t.Fatal(err)
	}
	_, attrs, rels := onlyWrite(t, calls())
	if len(attrs) != 1 || relID(rels, "vcs") != testVcsID || relID(rels, "ssh") != fieldID {
		t.Errorf("attributes %v, relationships %v", attrs, rels)
	}
}

// AC-36 (plan 2.8): leftover fields of job, schedule, workspace tag, variable and template.
func TestCmdJobScheduleTagVariableTemplateFields(t *testing.T) {
	tpl := writeTempFile(t, "flow.yaml", "flow:\n  - type: terraformPlan\n")
	runFieldCases(t, []fieldCase{
		{
			name: "job variables",
			args: []string{
				"job", "create", "-o", polOrg, "-w", polWs, "--template-reference", runTpl,
				"--variables", "region=eu-west-1", "--variables", "size=3",
			},
			resp:  &terrakube.Job{ID: "42"},
			attrs: map[string]any{"templateReference": runTpl, "variables": map[string]any{"region": "eu-west-1", "size": "3"}},
		},
		{
			name:  "workspace-schedule",
			args:  []string{"workspace-schedule", "update", "-o", polOrg, "-w", polWs, "--id", fieldID, "--enabled=false", "--description", "nightly"},
			resp:  &terrakube.WorkspaceSchedule{ID: fieldID},
			attrs: map[string]any{"enabled": false, "description": "nightly"},
		},
		{
			name:  "workspace-tag",
			args:  []string{"workspace-tag", "update", "-o", polOrg, "-w", polWs, "--id", fieldID, "--value", "prod"},
			resp:  &terrakube.WorkspaceTag{ID: fieldID},
			attrs: map[string]any{"value": "prod"},
		},
		{
			name:  "variable",
			args:  []string{"variable", "update", "-o", polOrg, "-w", polWs, "--id", fieldID, "--incomplete"},
			resp:  &terrakube.Variable{ID: fieldID},
			attrs: map[string]any{"incomplete": true},
		},
		{
			name:  "template content file",
			args:  []string{"template", "create", "-o", polOrg, "--name", "Plan", "--content-file", tpl},
			resp:  &terrakube.Template{ID: fieldID},
			attrs: map[string]any{"name": "Plan", "tcl": "flow:\n  - type: terraformPlan\n"},
		},
	})
}

// AC-36 (plan 2.8): notification-configuration --templates replaces the
// template set, by name; "" empties it.
func TestCmdNotificationConfigurationFields(t *testing.T) {
	for _, c := range []struct {
		arg  string
		want []any
	}{
		{"Plan,Apply", []any{runTpl, runTpl2}},
		{"", []any{}},
	} {
		t.Run(c.arg, func(t *testing.T) {
			resetGlobalFlags()
			calls := fakeAPI(t, map[string]any{
				"template": []*terrakube.Template{{ID: runTpl, Name: "Plan"}, {ID: runTpl2, Name: "Apply"}},
			}, &terrakube.NotificationConfiguration{ID: fieldID})
			if _, err := executeCommand("notification-configuration", "update", "-o", polOrg, "--id", fieldID, "--templates", c.arg); err != nil {
				t.Fatal(err)
			}
			_, _, rels := onlyWrite(t, calls())
			tpls, _ := rels["templates"].(map[string]any)
			data, ok := tpls["data"].([]any)
			if !ok || len(data) != len(c.want) {
				t.Fatalf("templates relationship %v", rels)
			}
			for i, d := range data {
				if m := d.(map[string]any); m["id"] != c.want[i] || m["type"] != "template" {
					t.Errorf("templates[%d] = %v", i, m)
				}
			}
		})
	}
}

func TestProjectDefaults(t *testing.T) {
	runFieldCases(t, []fieldCase{{name: "ProjectDefaults", args: []string{"project", "update", "-o", polOrg, "--id", fieldID, "--inherit-agent=false", "--landing-tab", "teams"}, resp: &terrakube.Project{ID: fieldID}, attrs: map[string]any{"inheritAgent": false, "landingTab": "teams"}}})
}

func TestOrganizationDefaults(t *testing.T) {
	runFieldCases(t, []fieldCase{{name: "OrganizationDefaults", args: []string{"organization", "update", "--id", polOrg, "--default-project-id", fieldID}, resp: &terrakube.Organization{ID: fieldID}, attrs: map[string]any{"default_project_id": "99999999-9999-4999-8999-999999999999"}}})
}

func TestWorkspaceDrift(t *testing.T) {
	runFieldCases(t, []fieldCase{{name: "WorkspaceDrift", args: []string{"workspace", "update", "-o", polOrg, "--id", fieldID, "--drift-auto-remediate=false", "--drift-schedule-mode", "NIGHTLY_BATCH", "--inherit-agent", "--project-remote-state=false"}, resp: &terrakube.Workspace{ID: fieldID}, attrs: map[string]any{"driftAutoRemediate": false, "driftScheduleMode": "NIGHTLY_BATCH", "inheritAgent": true, "projectRemoteState": false}}})
}

func TestDriftNotification(t *testing.T) {
	runFieldCases(t, []fieldCase{{name: "DriftNotification", args: []string{"notification-trigger", "create", "-o", polOrg, "--notification-configuration", polWs, "--event-type", "DRIFT_DETECTED"}, resp: &terrakube.NotificationTrigger{ID: fieldID}, attrs: map[string]any{"eventType": "DRIFT_DETECTED"}}})
}

func TestDriftTransition(t *testing.T) {
	runFieldCases(t, []fieldCase{{name: "DriftTransition", args: []string{"notification-trigger", "update", "-o", polOrg, "--notification-configuration", polWs, "--id", fieldID, "--event-type", "DRIFT_DETECTED"}, resp: &terrakube.NotificationTrigger{ID: fieldID}, attrs: map[string]any{"eventType": "DRIFT_DETECTED", "jobStatus": nil}}})
}

func TestApprovalFloor(t *testing.T) {
	runFieldCases(t, []fieldCase{{name: "ApprovalFloor", args: []string{"organization", "update", "--id", polOrg, "--pr-apply-min-requirement", "APPROVED"}, resp: &terrakube.Organization{ID: fieldID}, attrs: map[string]any{"prApplyMinRequirement": "APPROVED"}}})
}

func TestAnnouncementSchedule(t *testing.T) {
	runFieldCases(t, []fieldCase{{name: "AnnouncementSchedule", args: []string{"announcement", "update", "-o", polOrg, "--id", fieldID, "--starts-at", "2030-01-02T01:00:00+01:00", "--active=false"}, resp: &terrakube.Announcement{ID: fieldID}, attrs: map[string]any{"startsAt": "2030-01-02T00:00:00Z", "active": false}}})
}

func TestHostedProvider(t *testing.T) {
	runFieldCases(t, []fieldCase{{name: "HostedProvider", args: []string{"provider", "create", "-o", polOrg, "--name", "demo", "--hosted"}, resp: &terrakube.Provider{ID: fieldID}, attrs: map[string]any{"name": "demo", "hosted": true}}})
}

func TestRejectPrivateKeyArmor(t *testing.T) {
	private := "-----BEGIN PGP PRIVATE KEY BLOCK-----\nfixture\n-----END PGP PRIVATE KEY BLOCK-----"
	if validPublicArmor(private) || validPublicArmor("-----BEGIN PGP PUBLIC KEY BLOCK-----\n"+private+"\n-----END PGP PUBLIC KEY BLOCK-----") {
		t.Fatal("accepted private key armor")
	}
}

func TestWebhookApproval(t *testing.T) {
	runFieldCases(t, []fieldCase{{name: "WebhookApproval", args: []string{"webhook-event", "update", "-o", polOrg, "-w", polWs, "--webhook", fieldID, "--id", fieldID, "--pr-apply-requirement", "APPROVED"}, resp: &terrakube.WebhookEvent{ID: fieldID}, attrs: map[string]any{"prApplyRequirement": "APPROVED"}}})
}
