package cmd

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestListAcrossParents(t *testing.T) {
	resetGlobalFlags()
	t.Setenv("TERRAKUBE_ORGANIZATION", "ambient")
	t.Setenv("TERRAKUBE_ORGANIZATION_ID", routeParents[0])
	ts := setupTestServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/api/v1/workspace" || q.Get("sort") != "-name" || q.Get("page[number]") != "2" || q.Get("page[size]") != "3" || q.Get("include") != "organization" {
			t.Errorf("unexpected request %s", r.URL)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		_, _ = fmt.Fprint(w, `{"data":[{"type":"workspace","id":"w","relationships":{"organization":{"data":{"type":"organization","id":"o"}}}}],"included":[{"type":"organization","id":"o","attributes":{"name":"parentname"}}]}`)
	}))
	defer ts.Close()
	got, err := executeCommand("workspace", "list", "--all", "--sort=-name", "--page", "2", "--page-size", "3", "--include", " organization , ")
	if err != nil || !strings.Contains(got, "parentname") {
		t.Fatalf("expected included organization, got %s (%v)", got, err)
	}
}

func TestListRejectsAmbiguousSelection(t *testing.T) {
	for _, args := range [][]string{{"--all", "--include", "organization", "--output", "table"}, {"--all", "-o", routeParents[0]}, {"--all", "--page", "0"}, {"--all", "--page-size", "-1"}} {
		resetGlobalFlags()
		ts := setupTestServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) { t.Error("unexpected request") }))
		if _, err := executeCommand(append([]string{"workspace", "list"}, args...)...); err == nil {
			t.Error("expected error", args)
		}
		ts.Close()
	}
}

func TestGlobalRunTriggers(t *testing.T) {
	resetGlobalFlags()
	t.Setenv("TERRAKUBE_ORGANIZATION", "ambient")
	t.Setenv("TERRAKUBE_WORKSPACE", "ambient")
	ts := setupTestServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/api/v1/runTrigger" || q.Get("filter[runTrigger]") != "enabled==false" || q.Get("sort") != "-id" || q.Get("include") != "sourceWorkspace" || len(q) != 3 {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		_, _ = fmt.Fprint(w, `{"data":[]}`)
	}))
	defer ts.Close()
	got, err := executeCommand("run-trigger", "list", "--all", "--filter", "enabled==false", "--sort=-id", "--include", "sourceWorkspace")
	if err != nil || !strings.Contains(got, `"data"`) {
		t.Fatalf("expected empty compound response, got %s (%v)", got, err)
	}
	for _, args := range [][]string{{"-o", routeParents[0]}, {"-w", routeParents[1]}, {"--page", "1"}, {"--page-size", "10"}} {
		resetGlobalFlags()
		if _, err := executeCommand(append([]string{"run-trigger", "list", "--all"}, args...)...); err == nil {
			t.Error("expected error", args)
		}
	}
}
