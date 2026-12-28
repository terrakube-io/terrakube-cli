package cmd

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/google/jsonapi"

	"terrakube/testutil"
)

func TestWebhookCreateID(t *testing.T) {
	resetGlobalFlags()
	ts := setupTestServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var doc struct {
			Data struct {
				ID         string
				Attributes map[string]any
			}
		}
		// A server default must survive when the caller omits the flag.
		if err := json.NewDecoder(r.Body).Decode(&doc); err != nil || uuid.Validate(doc.Data.ID) != nil {
			t.Errorf("missing UUID: %v", err)
		}
		if _, present := doc.Data.Attributes["migratedV2"]; present {
			t.Error("omitted migratedV2 was sent")
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		_ = jsonapi.MarshalPayload(w, testutil.FixtureWebhook())
	}))
	defer ts.Close()
	if _, err := executeCommand("webhook", "create", "-o", routeParents[0], "-w", routeParents[1], "--remote-hook-id", "123"); err != nil {
		t.Fatal(err)
	}
}

func TestCmdWebhookListE2E(t *testing.T) {
	resetGlobalFlags()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if !strings.Contains(r.URL.Path, "organization/a1b2c3d4-e5f6-7890-abcd-ef1234567890/workspace/b2c3d4e5-f6a7-8901-bcde-f12345678901/webhook") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		items := testutil.FixtureWebhookList()
		w.Header().Set("Content-Type", "application/vnd.api+json")
		_ = jsonapi.MarshalPayload(w, items)
	})

	ts := setupTestServer(handler)
	defer ts.Close()

	out, err := executeCommand(
		"webhook", "list",
		"--organization-id", "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		"--workspace-id", "b2c3d4e5-f6a7-8901-bcde-f12345678901",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(out, "wh1a2b3c") {
		t.Errorf("expected output to contain 'wh1a2b3c', got: %s", out)
	}
	if !strings.Contains(out, "gh-hook-789") {
		t.Errorf("expected output to contain 'gh-hook-789', got: %s", out)
	}
}

func TestCmdWebhookDeleteE2E(t *testing.T) {
	resetGlobalFlags()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if !strings.Contains(r.URL.Path, "organization/a1b2c3d4-e5f6-7890-abcd-ef1234567890/workspace/b2c3d4e5-f6a7-8901-bcde-f12345678901/webhook/wh-789") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	ts := setupTestServer(handler)
	defer ts.Close()

	out, err := executeCommand(
		"webhook", "delete",
		"--organization-id", "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		"--workspace-id", "b2c3d4e5-f6a7-8901-bcde-f12345678901",
		"--id", "wh-789",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(out, "deleted") {
		t.Errorf("expected 'deleted' in output, got: %s", out)
	}
}

func TestCmdWebhookListMissingOrg(t *testing.T) {
	resetGlobalFlags()

	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	ts := setupTestServer(handler)
	defer ts.Close()

	_, err := executeCommand("webhook", "list", "--workspace-id", "b2c3d4e5-f6a7-8901-bcde-f12345678901")
	if err == nil {
		t.Fatal("expected error for webhook list without org flag, got nil")
	}
	if !strings.Contains(err.Error(), "organization") {
		t.Errorf("expected error to mention organization, got: %v", err)
	}
}

func TestWebhookExplicitSharedMode(t *testing.T) {
	resetGlobalFlags()
	ts := setupTestServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var doc struct {
			Data struct{ Attributes map[string]any }
		}
		if err := json.NewDecoder(r.Body).Decode(&doc); err != nil {
			t.Error(err)
		}
		if len(doc.Data.Attributes) != 1 || doc.Data.Attributes["migratedV2"] != false {
			t.Errorf("attributes: %v", doc.Data.Attributes)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		_ = jsonapi.MarshalPayload(w, testutil.FixtureWebhook())
	}))
	defer ts.Close()
	if _, err := executeCommand("webhook", "update", "-o", routeParents[0], "-w", routeParents[1], "--id", routeID, "--migrated-v2=false"); err != nil {
		t.Fatal(err)
	}
}
