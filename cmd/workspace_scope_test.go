package cmd

import (
	"net/http"
	"testing"

	"github.com/google/jsonapi"

	"terrakube/testutil"
)

func TestWrongWorkspaceStopsBeforeMutation(t *testing.T) {
	for _, args := range [][]string{
		{"job", "delete", "--id", "42"},
		{"job", "update", "--id", "42", "--status", "cancelled"},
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
