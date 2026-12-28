package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/jsonapi"

	"terrakube/testutil"
)

func TestCmdJobListE2E(t *testing.T) {
	resetGlobalFlags()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if !strings.Contains(r.URL.Path, "organization/a1b2c3d4-e5f6-7890-abcd-ef1234567890/job") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/vnd.api+json")
		_ = jsonapi.MarshalPayload(w, testutil.FixtureJobList())
	})

	ts := setupTestServer(handler)
	defer ts.Close()

	out, err := executeCommand("job", "list", "--organization-id", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "--workspace-id", "d4e5f6a7-b8c9-0123-defa-234567890123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(out, "plan") {
		t.Errorf("expected output to contain 'plan', got: %s", out)
	}
	if strings.Contains(out, "Apply complete") {
		t.Errorf("unexpected unscoped job 'Apply complete', got: %s", out)
	}
}

func TestCmdJobGetE2E(t *testing.T) {
	resetGlobalFlags()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if !strings.Contains(r.URL.Path, "organization/a1b2c3d4-e5f6-7890-abcd-ef1234567890/job/d0e1f2a3-b4c5-6789-defa-890123456789") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/vnd.api+json")
		_ = jsonapi.MarshalPayload(w, testutil.FixtureJob())
	})

	ts := setupTestServer(handler)
	defer ts.Close()

	out, err := executeCommand("job", "get", "--organization-id", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "--workspace-id", "d4e5f6a7-b8c9-0123-defa-234567890123", "--id", "d0e1f2a3-b4c5-6789-defa-890123456789")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(out, "plan") {
		t.Errorf("expected output to contain 'plan', got: %s", out)
	}
}

func TestCmdJobCreateE2E(t *testing.T) {
	resetGlobalFlags()

	var capturedBody []byte
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}

		capturedBody, _ = io.ReadAll(r.Body)

		w.Header().Set("Content-Type", "application/vnd.api+json")
		_ = jsonapi.MarshalPayload(w, testutil.FixtureJob())
	})

	ts := setupTestServer(handler)
	defer ts.Close()

	out, err := executeCommand(
		"job", "create",
		"--organization-id", "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		"--workspace-id", "d4e5f6a7-b8c9-0123-defa-234567890123",
		"--template-reference", "c3d4e5f6-a7b8-4901-9cde-f12345678901",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(out, "plan") {
		t.Errorf("expected output to contain 'plan', got: %s", out)
	}

	var bodyMap map[string]interface{}
	if err := json.Unmarshal(capturedBody, &bodyMap); err != nil {
		t.Fatalf("failed to parse request body: %v", err)
	}
	data, ok := bodyMap["data"].(map[string]interface{})
	if !ok {
		t.Fatal("expected request body to contain data")
	}
	attrs, ok := data["attributes"].(map[string]interface{})
	if !ok {
		t.Fatal("expected request body data to contain attributes")
	}
	if attrs["templateReference"] != "c3d4e5f6-a7b8-4901-9cde-f12345678901" {
		t.Errorf("expected templateReference 'c3d4e5f6-a7b8-4901-9cde-f12345678901', got %v", attrs["templateReference"])
	}
	relationships, ok := data["relationships"].(map[string]interface{})
	if !ok {
		t.Fatal("expected request body data to contain relationships")
	}
	wsRel, ok := relationships["workspace"].(map[string]interface{})
	if !ok {
		t.Fatal("expected workspace relationship")
	}
	wsData, ok := wsRel["data"].(map[string]interface{})
	if !ok {
		t.Fatal("expected workspace relationship data")
	}
	if wsData["id"] != "d4e5f6a7-b8c9-0123-defa-234567890123" {
		t.Errorf("expected workspace ID 'd4e5f6a7-b8c9-0123-defa-234567890123', got %v", wsData["id"])
	}
}

func TestCmdJobDeleteE2E(t *testing.T) {
	resetGlobalFlags()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if !strings.Contains(r.URL.Path, "job/job-del") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	ts := setupTestServer(handler)
	defer ts.Close()

	out, err := executeCommand("job", "delete", "--organization-id", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "--id", "job-del")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(out, "job deleted") {
		t.Errorf("expected 'job deleted' in output, got: %s", out)
	}
}

func TestCmdJobListMissingOrg(t *testing.T) {
	resetGlobalFlags()

	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	ts := setupTestServer(handler)
	defer ts.Close()

	_, err := executeCommand("job", "list")
	if err == nil {
		t.Fatal("expected error for job list without org flags, got nil")
	}
	if !strings.Contains(err.Error(), "organization") {
		t.Errorf("expected error to mention organization, got: %v", err)
	}
}

func TestCmdJobCreateTargetAndReplaceAddrs(t *testing.T) {
	resetGlobalFlags()

	var reqBody []byte
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		reqBody, _ = io.ReadAll(r.Body)

		w.Header().Set("Content-Type", "application/vnd.api+json")
		w.WriteHeader(http.StatusCreated)
		_ = jsonapi.MarshalPayload(w, testutil.FixtureJob())
	})

	ts := setupTestServer(handler)
	defer ts.Close()

	_, err := executeCommand(
		"job", "create",
		"--organization-id", "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		"--workspace-id", "d4e5f6a7-b8c9-0123-defa-234567890123",
		"--template-reference", "c3d4e5f6-a7b8-4901-9cde-f12345678902",
		"--target-addrs", "module.vpc.aws_subnet.public[0]",
		"--replace-addrs", "aws_instance.web",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !bytes.Contains(reqBody, []byte("module.vpc.aws_subnet.public[0]")) {
		t.Errorf("expected request body to contain targetAddrs, got: %s", string(reqBody))
	}
	if !bytes.Contains(reqBody, []byte("aws_instance.web")) {
		t.Errorf("expected request body to contain replaceAddrs, got: %s", string(reqBody))
	}
}

func TestCmdJobCreateOutputFlags(t *testing.T) {
	resetGlobalFlags()

	var capturedBody []byte
	ts := setupTestServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/vnd.api+json")
		_ = jsonapi.MarshalPayload(w, testutil.FixtureJob())
	}))
	defer ts.Close()

	out, err := executeCommand(
		"job", "create",
		"--organization-id", "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		"--workspace-id", "d4e5f6a7-b8c9-0123-defa-234567890123",
		"--template-reference", "c3d4e5f6-a7b8-4901-9cde-f12345678901",
		"--job-output", "log-text",
		"--output", "table",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.HasPrefix(strings.TrimSpace(out), "{") || !strings.Contains(out, "completed") {
		t.Errorf("expected table output, got: %s", out)
	}

	var body struct {
		Data struct {
			Attributes map[string]any `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(capturedBody, &body); err != nil {
		t.Fatalf("failed to parse request body: %v", err)
	}
	if body.Data.Attributes["output"] != "log-text" {
		t.Errorf("expected output attribute 'log-text', got %v", body.Data.Attributes["output"])
	}
}

// captureJobCreate runs `job create` with args and returns the attributes of the POST body.
func captureJobCreate(t *testing.T, args ...string) map[string]interface{} {
	t.Helper()
	resetGlobalFlags()

	var body []byte
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/vnd.api+json")
		w.WriteHeader(http.StatusCreated)
		_ = jsonapi.MarshalPayload(w, testutil.FixtureJob())
	})
	ts := setupTestServer(handler)
	defer ts.Close()

	base := []string{"job", "create", "--organization-id", "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "--workspace-id", "d4e5f6a7-b8c9-0123-defa-234567890123", "--template-reference", "b2c3d4e5-f6a7-8901-bcde-f12345678901"}
	if _, err := executeCommand(append(base, args...)...); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var payload struct {
		Data struct {
			Attributes map[string]interface{} `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("failed to parse POST body %q: %v", body, err)
	}
	return payload.Data.Attributes
}

// AC-2: an explicit false reaches the server instead of being dropped.
func TestCmdJobCreateSendsExplicitFalse(t *testing.T) {
	attrs := captureJobCreate(t, "--refresh=false", "--plan-changes=false")
	for _, key := range []string{"refresh", "planChanges"} {
		v, ok := attrs[key]
		if !ok || v != false {
			t.Errorf("expected %s=false in the body, got %v (present=%v); attributes: %v", key, v, ok, attrs)
		}
	}
}

// AC-1, AC-3: only the flags the user set are sent, so server defaults apply to the rest.
func TestCmdJobCreateSendsOnlySetFlags(t *testing.T) {
	attrs := captureJobCreate(t, "--refresh-only")
	if len(attrs) != 2 || attrs["templateReference"] != "b2c3d4e5-f6a7-8901-bcde-f12345678901" || attrs["refreshOnly"] != true {
		t.Errorf("expected only templateReference and refreshOnly=true, got %v", attrs)
	}
}

func TestJobComments(t *testing.T) {
	if attrs := captureJobCreate(t, "--comments", "reviewed"); attrs["comments"] != "reviewed" {
		t.Fatalf("unexpected attributes: %v", attrs)
	}
}

func TestJobUpdateRejectsCreateOnlyFlags(t *testing.T) {
	for _, flag := range []string{"--template-reference", "--variables"} {
		resetGlobalFlags()
		_, err := executeCommand("job", "update", "-o", routeParents[0], "--id", "42", flag, "test")
		if err == nil || !strings.Contains(err.Error(), "unknown flag") {
			t.Fatalf("%s: %v", flag, err)
		}
	}
}
