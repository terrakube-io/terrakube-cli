package cmd

import (
	"net/http"
	"strings"
	"testing"

	terrakube "github.com/terrakube-io/terrakube-go"

	"github.com/google/jsonapi"

	"terrakube/testutil"
)

func TestWrongWorkspaceStopsBeforeMutation(t *testing.T) {
	for _, args := range [][]string{
		{"job", "delete", "--id", "42"},
		{"job", "update", "--id", "42", "--status", "cancelled"},
		{"job", "approve", "42"},
		{"job", "reject", "42"},
		{"notification-configuration", "update", "--id", routeID, "--name", "wrong"},
		{"collection-reference", "update", "--id", routeID, "--collection", routeParents[1], "--description", "wrong"},
		{"job", "cancel", "42"},
		{"job", "logs", "42"},
		{"job", "wait", "42"},
		{"notification-configuration", "delete", "--id", routeID},
		{"collection-reference", "delete", "--id", routeID, "--collection", routeParents[1]},
	} {
		t.Run(args[0]+"/"+args[1], func(t *testing.T) {
			resetGlobalFlags()
			ts := setupTestServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					t.Errorf("unexpected mutation %s", r.Method)
				}
				w.Header().Set("Content-Type", "application/vnd.api+json")
				if strings.Contains(r.URL.Path, "/collection/") {
					_ = jsonapi.MarshalPayload(w, testutil.FixtureCollection())
					return
				}
				switch args[0] {
				case "job":
					_ = jsonapi.MarshalPayload(w, testutil.FixtureJob())
				case "collection-reference":
					_ = jsonapi.MarshalPayload(w, testutil.FixtureCollectionReference())
				default:
					_ = jsonapi.MarshalPayload(w, testutil.FixtureNotificationConfiguration())
				}
			}))
			defer ts.Close()
			if _, err := executeCommand(append(args, "-o", routeParents[0], "-w", routeParents[2])...); err == nil {
				t.Fatal("expected parent mismatch")
			}
		})
	}
}

func TestJobCreateRequiresWorkspace(t *testing.T) {
	resetGlobalFlags()
	t.Setenv("TERRAKUBE_WORKSPACE", "")
	t.Setenv("TERRAKUBE_WORKSPACE_ID", "")
	ts := setupTestServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("unexpected request") }))
	defer ts.Close()
	_, err := executeCommand("job", "create", "-o", routeParents[0], "--template-reference", routeParents[1])
	if err == nil || !strings.Contains(err.Error(), "--workspace is required") {
		t.Fatalf("got %v", err)
	}
}

func TestWorkspaceFilterPreservesOptions(t *testing.T) {
	opts := &terrakube.ListOptions{Filter: "a==1,b==2", Page: 2}
	got := workspaceOptions(opts, "ws")
	if got.Filter != `(a==1,b==2);workspace.id=="ws"` || got.Page != 2 || opts.Filter != "a==1,b==2" {
		t.Fatalf("got %+v", got)
	}
}

func TestReferenceTargets(t *testing.T) {
	for _, ids := range [][]string{{"", "", "", "", ""}, {"", "", polWs, fieldID, ""}, {"", "", "", fieldID, "ORGANIZATION"}} {
		if _, err := referenceTargetFor(ids); err == nil {
			t.Errorf("accepted ambiguous target %v", ids)
		}
	}
	target := referenceTarget{"PROJECT", fieldID}
	if target.matches(&terrakube.CollectionReference{Project: &terrakube.Project{ID: polWs}}) || !target.matches(&terrakube.CollectionReference{Project: &terrakube.Project{ID: fieldID}}) {
		t.Fatal("project membership check failed")
	}
	if (referenceTarget{"ORGANIZATION", ""}).matches(&terrakube.CollectionReference{}) {
		t.Fatal("missing scope was treated as organization-wide")
	}
}
