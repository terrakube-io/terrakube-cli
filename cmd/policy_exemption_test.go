package cmd

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	terrakube "github.com/terrakube-io/terrakube-go"
)

const polEval = "c3d4e5f6-a7b8-4901-9cde-f12345678901"

// AC-33: policy-exemption create sends the rule, justification, expiry,
// ticket, policy set and target, with names resolved.
func TestCmdPolicyExemptionCreate(t *testing.T) {
	resetGlobalFlags()
	calls := fakeAPI(t, map[string]any{
		"policySet": []*terrakube.PolicySet{{ID: polSet, Name: polName("baseline")}},
		"workspace": []*terrakube.Workspace{{ID: polWs, Name: "prod"}},
	}, &terrakube.PolicyExemption{ID: "e1"})

	if _, err := executeCommand("policy-exemption", "create", "-o", polOrg, "--policy-set", "baseline",
		"--rule", "deny_public_s3", "--justification", "legacy bucket", "--expires-at", "2027-01-31T00:00:00Z",
		"--ticket", "SEC-1", "--workspace", "prod"); err != nil {
		t.Fatal(err)
	}
	path, attrs, rels := onlyWrite(t, calls())
	if !strings.HasSuffix(path, "/organization/"+polOrg+"/policyExemption") {
		t.Errorf("path %s", path)
	}
	want := map[string]any{"ruleId": "deny_public_s3", "justification": "legacy bucket", "expiresAt": "2027-01-31T00:00:00Z", "ticketReference": "SEC-1"}
	if len(attrs) != len(want) {
		t.Errorf("attributes %v, want %v", attrs, want)
	}
	for k, v := range want {
		if attrs[k] != v {
			t.Errorf("%s = %v, want %v", k, attrs[k], v)
		}
	}
	if relID(rels, "policySet") != polSet || relID(rels, "workspace") != polWs || len(rels) != 2 {
		t.Errorf("relationships %v", rels)
	}
}

// AC-33: --rule, --justification and --expires-at are required, and the
// target is a workspace or a project, not both. Each fails before any request.
func TestCmdPolicyExemptionValidation(t *testing.T) {
	full := []string{"--policy-set", polSet, "--rule", "r", "--justification", "j", "--expires-at", "2027-01-31T00:00:00Z", "--ticket", "OPS-1"}
	without := func(flag string) []string {
		var out []string
		for i := 0; i < len(full); i += 2 {
			if full[i] != flag {
				out = append(out, full[i], full[i+1])
			}
		}
		return out
	}
	cases := map[string]struct {
		args []string
		want string
	}{
		"no rule":          {without("--rule"), `"rule"`},
		"no justification": {without("--justification"), `"justification"`},
		"no expiry":        {without("--expires-at"), `"expires-at"`},
		"no ticket":        {without("--ticket"), `"ticket"`},
		"two targets":      {append(append([]string{}, full...), "--workspace", polWs, "--project", polWs), "workspace project"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			resetGlobalFlags()
			calls := fakeAPI(t, nil, nil)
			_, err := executeCommand(append([]string{"policy-exemption", "create", "-o", "my-org"}, c.args...)...)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("expected error naming %s, got %v", c.want, err)
			}
			if got := calls(); len(got) != 0 {
				t.Errorf("expected no request, got %v", got)
			}
		})
	}
}

// AC-34: policy-evaluation has list and get only.
func TestCmdPolicyEvaluationReadOnly(t *testing.T) {
	resetGlobalFlags()
	calls := fakeAPI(t, map[string]any{
		"policyEvaluation": []*terrakube.PolicyEvaluation{{ID: polEval, Status: polName("FAILED")}},
	}, nil)
	out, err := executeCommand("policy-evaluation", "list", "-o", polOrg, "--job", "42")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, polEval) || !strings.HasSuffix(calls()[0].path, "/organization/"+polOrg+"/job/42/policyEvaluation") {
		t.Errorf("out %s, calls %v", out, calls())
	}
	var verbs []string
	for _, sub := range findSubCmd("policy-evaluation").Commands() {
		verbs = append(verbs, sub.Name())
	}
	if strings.Join(verbs, ",") != "get,list" {
		t.Errorf("policy-evaluation verbs %v, want get and list only", verbs)
	}
}

// fakeJWT returns an unsigned token whose payload is claims.
func fakeJWT(claims string) string {
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"none"}`)) + "." + enc([]byte(claims)) + ".sig"
}

// AC-34: --justification is required.
func TestCmdPolicyOverrideNeedsJustification(t *testing.T) {
	resetGlobalFlags()
	calls := fakeAPI(t, nil, nil)
	_, err := executeCommand("policy-override", "create", "-o", polOrg, "--job", "42", "--policy-evaluation", polEval)
	if err == nil || !strings.Contains(err.Error(), `"justification"`) {
		t.Fatalf("expected a required-flag error, got %v", err)
	}
	if got := calls(); len(got) != 0 {
		t.Errorf("expected no request, got %v", got)
	}
}

func TestCmdPolicyOverrideCreate(t *testing.T) {
	for _, reason := range []string{"", "   ", "reviewed"} {
		resetGlobalFlags()
		ts := setupTestServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.TrimSpace(reason) == "" {
				t.Error("blank reason reached server")
			}
			w.Header().Set("Content-Type", "application/vnd.api+json")
			switch {
			case r.Method == http.MethodPost:
				if r.URL.Path != "/remote/tfe/v2/policy-checks/"+polEval+"/actions/override" {
					t.Errorf("path %s", r.URL.Path)
				}
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body) != 1 || body["justification"] != reason {
					t.Errorf("payload %v: %v", body, err)
				}
				_, _ = fmt.Fprint(w, `{}`)
			case strings.HasSuffix(r.URL.Path, "/override"):
				_, _ = fmt.Fprint(w, `{"data":{"type":"policy_override","id":"saved","attributes":{"justification":"reviewed","overriddenBy":"server-user"}}}`)
			default:
				_, _ = fmt.Fprintf(w, `{"data":{"type":"policy_evaluation","id":%q}}`, polEval)
			}
		}))
		out, err := executeCommand("policy-override", "create", "-o", routeParents[0], "--job", "42", "--policy-evaluation", polEval, "--justification", reason)
		ts.Close()
		if strings.TrimSpace(reason) == "" {
			if err == nil || !strings.Contains(err.Error(), "justification") {
				t.Errorf("expected validation error, got %v", err)
			}
		} else if err != nil || !strings.Contains(out, "server-user") || !strings.Contains(out, "saved") {
			t.Errorf("readback: %s %v", out, err)
		}
	}
}
