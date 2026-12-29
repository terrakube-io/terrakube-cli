package cmd

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
)

const routeAPI = "/api/v1/"

// Distinct UUIDs per parent position, so a closure that passes parent IDs in
// the wrong order (or the wrong one) produces a visibly different path.
var routeParents = []string{
	"11111111-1111-4111-8111-111111111111",
	"22222222-2222-4222-8222-222222222222",
	"33333333-3333-4333-8333-333333333333",
	"44444444-4444-4444-8444-444444444444",
}

const routeID = "99999999-9999-4999-8999-999999999999"

// routeCase describes one registered resource. base and itemBase are the
// expected API paths taken from the terrakube-go client source ({n} is the
// n-th parent flag value); itemBase defaults to base when empty. verbs
// defaults to all five.
type routeCase struct {
	name     string // subtest name, defaults to cmd
	cmd      string
	typ      string // JSON:API type of the response body
	parents  []string
	base     string
	itemBase string
	create   []string // required create flags
	update   []string // a field flag for update when create has none
	del      []string // extra delete flags (workspace --hard sends DELETE)
	// softDelete: delete sends PATCH to the item instead of DELETE.
	softDelete bool
	verbs      []string
	extra      []string // extra args for every verb (e.g. an optional parent)
}

var routeAllVerbs = []string{"list", "get", "create", "update", "delete"}

const (
	routeOrg   = "organization/{1}/"
	routeOrgWs = routeOrg + "workspace/{2}/"
)

var routeCases = []routeCase{
	{cmd: "provider-signing-key", typ: "provider_signing_key", parents: []string{"organization"}, base: routeOrg + "providerSigningKey", create: []string{"--ascii-armor", "-----BEGIN PGP PUBLIC KEY BLOCK-----\nfixture\n-----END PGP PUBLIC KEY BLOCK-----"}, update: []string{"--description", "rotated"}},
	{cmd: "provider-publish-event", typ: "provider_publish_event", parents: []string{"organization"}, base: routeOrg + "providerPublishEvent", verbs: []string{"list", "get"}},
	{cmd: "provider-documentation", typ: "provider_documentation", parents: []string{"organization", "provider", "provider-version"}, base: routeOrg + "provider/{2}/version/{3}/documentation", verbs: []string{"get", "delete"}},
	{cmd: "provider-documentation-page", typ: "provider_documentation_page", parents: []string{"organization", "provider", "provider-version", "documentation"}, base: routeOrg + "provider/{2}/version/{3}/documentation/{4}/page", verbs: []string{"list", "get"}},
	{cmd: "announcement", typ: "announcement", parents: []string{"organization"}, base: routeOrg + "announcement", create: []string{"--title", "Maintenance", "--message", "Read only"}},
	{cmd: "project-tag", typ: "project_tag", parents: []string{"organization", "project"}, base: routeOrg + "project/{2}/projectTag", create: []string{"--tag-id", fieldID}},
	{cmd: "project-summary", typ: "project_summary", parents: []string{"organization"}, base: routeOrg + "projectSummary", verbs: []string{"list", "get"}},
	{cmd: "action", typ: "action", base: "action", create: []string{"--name", "n", "--id", "docs", "--type", "text", "--action", "{}", "--display-criteria", "{}", "--label", "example", "--category", "docs", "--version", "1"}, update: []string{"--name", "updated"}},
	{cmd: "address", typ: "address", parents: []string{"organization", "job"}, base: routeOrg + "job/{2}/address", create: []string{"--name", "n"}},
	{cmd: "agent", typ: "agent", parents: []string{"organization"}, base: routeOrg + "agent", create: []string{"--name", "n", "--url", "http://a"}},
	{cmd: "collection", typ: "collection", parents: []string{"organization"}, base: routeOrg + "collection", create: []string{"--name", "n"}},
	{cmd: "collection-item", typ: "item", parents: []string{"organization", "collection"}, base: routeOrg + "collection/{2}/item", create: []string{"--key", "k", "--value", "v"}},
	{
		cmd: "collection-reference", typ: "reference", parents: []string{"organization", "collection", "workspace"},
		base: routeOrg + "collection/{2}/reference", itemBase: "reference", update: []string{"--description", "d"},
	},
	{cmd: "federated", typ: "federated", base: "federated", create: []string{"--audience", "a", "--issuer-url", "http://i", "--name", "n"}},
	{cmd: "federated-claim", typ: "federated_claim", parents: []string{"federated"}, base: "federated/{1}/claims", create: []string{"--claim-key", "k", "--claim-value", "v"}},
	{cmd: "github-app-token", typ: "github_app_token", base: "github_app_token", create: []string{"--app-id", "1", "--installation-id", "2", "--owner", "o"}},
	{cmd: "history", typ: "history", parents: []string{"organization", "workspace"}, base: routeOrgWs + "history", update: []string{"--job-reference", "r"}},
	{
		cmd: "implementation", typ: "implementation", parents: []string{"organization", "provider", "provider-version"},
		base: routeOrg + "provider/{2}/version/{3}/implementation", create: []string{"--arch", "a", "--filename", "f", "--os", "o"},
	},
	{cmd: "job", typ: "job", parents: []string{"organization", "workspace"}, base: routeOrg + "job", update: []string{"--comments", "reviewed"}, create: []string{"--template-reference", "77777777-7777-4777-8777-777777777777"}},
	{cmd: "module", typ: "module", parents: []string{"organization"}, base: routeOrg + "module", create: []string{"--name", "n"}},
	{cmd: "module-version", typ: "module_version", parents: []string{"organization", "module"}, base: routeOrg + "module/{2}/version", create: []string{"--version", "1.0.0"}},
	{
		cmd: "notification-configuration", typ: "notification_configuration", parents: []string{"organization"},
		base: routeOrg + "notificationConfiguration", create: []string{"--name", "n", "--channel-type", "SLACK", "--destination-url", "http://d"},
	},
	{
		name: "notification-configuration-with-workspace", cmd: "notification-configuration", typ: "notification_configuration",
		parents: []string{"organization"}, base: routeOrgWs + "notificationConfiguration",
		create: []string{"--name", "n", "--channel-type", "SLACK", "--destination-url", "http://d"},
		extra:  []string{"--workspace", routeParents[1]}, verbs: []string{"list", "create"},
	},
	{
		cmd: "notification-trigger", typ: "notification_trigger", parents: []string{"organization", "notification-configuration"},
		base: routeOrg + "notificationConfiguration/{2}/triggers", create: []string{"--job-status", "COMPLETED"},
	},
	// organization delete is a soft delete: PATCH disabled=true instead of DELETE.
	{cmd: "organization", typ: "organization", base: "organization", create: []string{"--name", "n"}, del: []string{"--yes"}, softDelete: true},
	{
		cmd: "organization-variable", typ: "globalvar", parents: []string{"organization"}, base: routeOrg + "globalvar",
		create: []string{"--category", "TERRAFORM", "--key", "k", "--value", "v"},
	},
	{cmd: "policy-set", typ: "policy_set", parents: []string{"organization"}, base: routeOrg + "policySet", create: []string{"--name", "n"}},
	{
		cmd: "policy-set-parameter", typ: "policy_set_parameter", parents: []string{"organization", "policy-set"},
		base: routeOrg + "policySet/{2}/parameters", create: []string{"--key", "k", "--value", "v"},
	},
	{
		cmd: "policy-attachment", typ: "policy_attachment", parents: []string{"organization", "policy-set"},
		base: routeOrg + "policySet/{2}/attachments", create: []string{"--tag", "77777777-7777-4777-8777-777777777777"},
	},
	{
		cmd: "policy-exemption", typ: "policy_exemption", parents: []string{"organization"}, base: routeOrg + "policyExemption",
		create: []string{"--policy-set", "77777777-7777-4777-8777-777777777777", "--rule", "r", "--justification", "j", "--expires-at", "2027-01-02T15:04:05Z", "--ticket", "OPS-1"},
	},
	{cmd: "policy-evaluation", typ: "policy_evaluation", parents: []string{"organization", "job"}, base: routeOrg + "job/{2}/policyEvaluation", verbs: []string{"list", "get"}},
	{
		cmd: "policy-override", typ: "policy_override", parents: []string{"organization", "job", "policy-evaluation"},
		base: routeOrg + "job/{2}/policyEvaluation/{3}/override", create: []string{"--justification", "j"}, verbs: []string{"get", "create"},
	},
	{cmd: "project", typ: "project", parents: []string{"organization"}, base: routeOrg + "project", create: []string{"--name", "n"}},
	{cmd: "project-access", typ: "project_access", parents: []string{"organization", "project"}, base: routeOrg + "project/{2}/projectAccess", create: []string{"--name", "n"}},
	{cmd: "provider", typ: "provider", parents: []string{"organization"}, base: routeOrg + "provider", create: []string{"--name", "n"}},
	{cmd: "provider-version", typ: "version", parents: []string{"organization", "provider"}, base: routeOrg + "provider/{2}/version", create: []string{"--version-number", "1.0.0"}},
	{
		cmd: "run-trigger", typ: "runTrigger", parents: []string{"organization", "workspace"}, base: routeOrgWs + "runTriggers",
		create: []string{"--source", "77777777-7777-4777-8777-777777777777"}, update: []string{"--enabled"},
	},
	{cmd: "ssh", typ: "ssh", parents: []string{"organization"}, base: routeOrg + "ssh", create: []string{"--name", "n", "--private-key", "k", "--ssh-type", "rsa"}},
	{cmd: "step", typ: "step", parents: []string{"organization", "job"}, base: routeOrg + "job/{2}/step", create: []string{"--name", "n"}},
	{cmd: "tag", typ: "tag", parents: []string{"organization"}, base: routeOrg + "tag", create: []string{"--name", "n"}},
	{cmd: "team", typ: "team", parents: []string{"organization"}, base: routeOrg + "team", create: []string{"--name", "n"}},
	{cmd: "template", typ: "template", parents: []string{"organization"}, base: routeOrg + "template", create: []string{"--name", "n", "--content", "c"}},
	{cmd: "variable", typ: "variable", parents: []string{"organization", "workspace"}, base: routeOrgWs + "variable", create: []string{"--category", "TERRAFORM", "--key", "k", "--value", "v"}},
	{
		cmd: "vcs", typ: "vcs", parents: []string{"organization"}, base: routeOrg + "vcs",
		create: []string{
			"--name", "n", "--description", "d", "--vcs-type", "GITHUB", "--connection-type", "OAUTH",
			"--client-id", "i", "--client-secret", "s", "--endpoint", "http://e", "--vcs-api-url", "http://a",
		},
	},
	{cmd: "webhook", typ: "webhook", parents: []string{"organization", "workspace"}, base: routeOrgWs + "webhook", update: []string{"--remote-hook-id", "r"}},
	{cmd: "webhook-event", typ: "webhook_event", parents: []string{"organization", "workspace", "webhook"}, base: routeOrgWs + "webhook/{3}/events", create: []string{"--path", "**"}, update: []string{"--branch", "main"}},
	{cmd: "workspace", typ: "workspace", parents: []string{"organization"}, base: routeOrg + "workspace", create: []string{"--name", "n"}, del: []string{"--hard"}},
	{cmd: "workspace-access", typ: "access", parents: []string{"organization", "workspace"}, base: routeOrgWs + "access", create: []string{"--name", "n"}},
	// The schedule API is keyed by workspace alone; the org flag is not part of the path.
	{
		cmd: "workspace-schedule", typ: "schedule", parents: []string{"organization", "workspace"}, base: "workspace/{2}/schedule",
		create: []string{"--schedule", "0 0 * * *", "--template-id", "77777777-7777-4777-8777-777777777777"},
	},
	{cmd: "workspace-tag", typ: "workspacetag", parents: []string{"organization", "workspace"}, base: routeOrgWs + "workspaceTag", create: []string{"--tag-id", "77777777-7777-4777-8777-777777777777"}},
}

// routeNotChecked lists resource-shaped commands this table deliberately skips.
var routeNotChecked = map[string]string{
	"team-token": "hand-written command on /access-token/v1/teams, covered by team_token_test.go",
	"pat":        "hand-written command on /pat/v1, covered by pat_test.go",
}

func (c routeCase) verbList() []string {
	if c.verbs != nil {
		return c.verbs
	}
	return routeAllVerbs
}

func routeServer(t *testing.T, typ string) (reqs func() []string) {
	t.Helper()
	var mu sync.Mutex
	var got []string
	ts := setupTestServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		got = append(got, r.Method+" "+r.URL.Path)
		mu.Unlock()
		switch {
		case typ == "policy_override" && r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/policyEvaluation/"+routeParents[2]):
			w.Header().Set("Content-Type", "application/vnd.api+json")
			_, _ = fmt.Fprintf(w, `{"data":{"type":"policy_evaluation","id":%q}}`, routeParents[2])
			return
		case typ == "policy_override" && strings.HasSuffix(r.URL.Path, "/override") && r.Method == http.MethodGet:
			w.Header().Set("Content-Type", "application/vnd.api+json")
			_, _ = fmt.Fprintf(w, `{"data":{"type":"policy_override","id":%q}}`, routeID)
			return
		case typ == "reference" && strings.HasSuffix(r.URL.Path, "/collection/"+routeParents[1]):
			w.Header().Set("Content-Type", "application/vnd.api+json")
			_, _ = fmt.Fprintf(w, `{"data":{"type":"collection","id":%q}}`, routeParents[1])
			return
		case r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
			return
		case r.Method == http.MethodGet && !strings.HasSuffix(r.URL.Path, "/"+routeID):
			w.Header().Set("Content-Type", "application/vnd.api+json")
			_, _ = w.Write([]byte(`{"data":[]}`))
			return
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
		}
		if typ == "job" || typ == "reference" {
			ws := routeParents[1]
			if typ == "reference" {
				ws = routeParents[2]
			}
			_, _ = fmt.Fprintf(w, `{"data":{"type":%q,"id":%q,"relationships":{"workspace":{"data":{"type":"workspace","id":%q}},"collection":{"data":{"type":"collection","id":%q}}}}}`, typ, routeID, ws, routeParents[1])
			return
		}
		_, _ = fmt.Fprintf(w, `{"data":{"type":%q,"id":%q,"attributes":{}}}`, typ, routeID)
	}))
	t.Cleanup(ts.Close)
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(got)
	}
}

func TestResourceRoutes(t *testing.T) {
	for _, c := range routeCases {
		args := []string{}
		fill := strings.NewReplacer("{1}", routeParents[0], "{2}", routeParents[1], "{3}", routeParents[2], "{4}", routeParents[3]).Replace
		for i, name := range c.parents {
			args = append(args, "--"+name, routeParents[i])
		}
		args = append(args, c.extra...)
		base := routeAPI + fill(c.base)
		item := base
		if c.itemBase != "" {
			item = routeAPI + fill(c.itemBase)
		}
		item += "/" + routeID

		for _, verb := range c.verbList() {
			var verbArgs []string
			var want string
			switch verb {
			case "list":
				want = "GET " + base
			case "get":
				verbArgs, want = []string{"--id", routeID}, "GET "+item
			case "create":
				verbArgs, want = c.create, "POST "+base
			case "update":
				// An update needs at least one field flag; the create flags are valid on update too.
				upd := c.update
				if upd == nil {
					upd = c.create
				}
				verbArgs, want = append([]string{"--id", routeID}, upd...), "PATCH "+item
			case "delete":
				verbArgs, want = append([]string{"--id", routeID}, c.del...), "DELETE "+item
				if c.softDelete {
					want = "PATCH " + item
				}
			}
			name := c.name
			if name == "" {
				name = c.cmd
			}
			t.Run(name+"/"+verb, func(t *testing.T) {
				resetGlobalFlags()
				reqs := routeServer(t, c.typ)
				full := slices.Concat([]string{c.cmd, verb}, args, verbArgs)
				if c.cmd == "address" && verb == "create" {
					if _, err := executeCommand(full...); err == nil || !strings.Contains(err.Error(), "--target-addrs") || len(reqs()) != 0 {
						t.Fatalf("expected local job guidance, got %v", err)
					}
					return
				}
				if out, err := executeCommand(full...); err != nil {
					t.Fatalf("%v: %v (out=%q)", full, err, out)
				}
				expected := []string{want}
				if c.cmd == "policy-override" && verb == "create" {
					expected = []string{"GET " + strings.TrimSuffix(base, "/override"), "POST /remote/tfe/v2/policy-checks/" + routeParents[2] + "/actions/override", "GET " + base}
				}
				if c.cmd == "job" && (verb == "delete" || verb == "update") {
					expected = []string{"GET " + item, want}
				}
				if c.cmd == "collection-reference" && (verb == "get" || verb == "update" || verb == "delete") {
					expected = []string{"GET " + strings.TrimSuffix(base, "/reference"), "GET " + item}
					if verb != "get" {
						expected = append(expected, want)
					}
				}
				if got := reqs(); !slices.Equal(got, expected) {
					t.Errorf("%v\n got requests %q\nwant requests %q", full, got, expected)
				}
			})
		}
	}
}

// TestResourceRoutesCoverAllResources fails when a registered resource command
// is missing from routeCases (or lists different verbs), so new resources
// cannot skip route coverage.
func TestResourceRoutesCoverAllResources(t *testing.T) {
	covered := map[string][]string{}
	for _, c := range routeCases {
		covered[c.cmd] = append(covered[c.cmd], c.verbList()...)
	}
	for _, cmd := range rootCmd.Commands() {
		var verbs []string
		for _, sub := range cmd.Commands() {
			if slices.Contains(routeAllVerbs, sub.Name()) {
				verbs = append(verbs, sub.Name())
			}
		}
		if len(verbs) == 0 {
			continue
		}
		if _, skip := routeNotChecked[cmd.Name()]; skip {
			continue
		}
		have, ok := covered[cmd.Name()]
		if !ok {
			t.Errorf("resource command %q (verbs %v) has no entry in routeCases", cmd.Name(), verbs)
			continue
		}
		for _, v := range verbs {
			if !slices.Contains(have, v) {
				t.Errorf("resource command %q verb %q has no route case", cmd.Name(), v)
			}
		}
	}
	for cmd := range covered {
		if findSubCmd(cmd) == nil {
			t.Errorf("routeCases names unknown command %q", cmd)
		}
	}
}

func TestReleaseCommandValidation(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"action", "create", "--name", "docs", "--id", "docs"}, `"action", "category", "display-criteria", "label", "type", "version"`},
		{[]string{"webhook-event", "create", "-o", routeParents[0], "-w", routeParents[1], "--webhook", routeParents[2]}, `"path"`},
		{[]string{"webhook-event", "create", "-o", routeParents[0], "-w", routeParents[1], "--webhook", routeParents[2], "--path", "*", "--path-type", "GLOB"}, "PATTERN, REGEX"},
		{[]string{"run-trigger", "create", "-o", routeParents[0], "-w", routeParents[1], "--source", " "}, "--source cannot be blank"},
		{[]string{"policy-exemption", "update", "-o", routeParents[0], "--id", routeID, "--policy-set", ""}, "--policy-set cannot be blank"},
		{[]string{"policy-exemption", "update", "-o", routeParents[0], "--id", routeID, "--policy-set", "  "}, "--policy-set cannot be blank"},
		{[]string{"run-trigger", "update", "--source", routeParents[0]}, "unknown flag: --source"},
	} {
		resetGlobalFlags()
		ts := setupTestServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("unexpected request") }))
		_, err := executeCommand(tc.args...)
		ts.Close()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: %v", tc.args, err)
		}
	}
	step, _, err := rootCmd.Find([]string{"step", "update"})
	if err != nil || step.Name() != "update" || !step.Hidden {
		t.Error("expected hidden step update")
	}
}
