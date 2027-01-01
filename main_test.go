package main

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/protobomb/mcp-server-framework/pkg/mcp"
	"github.com/protobomb/mcp-server-framework/pkg/transport"
)

func TestParseTextWorkspaceList(t *testing.T) {
	// Test the parseTextWorkspaceList function
	testOutput := `NAME    STATUS    PROVIDER
test1   Running   docker
test2   Stopped   kubernetes`

	result := parseTextWorkspaceList(testOutput)
	workspaces, ok := result["workspaces"].([]map[string]string)
	if !ok {
		t.Fatal("Expected workspaces to be []map[string]string")
	}

	if len(workspaces) != 2 {
		t.Errorf("Expected 2 workspaces, got %d", len(workspaces))
	}

	if workspaces[0]["name"] != "test1" || workspaces[0]["status"] != "Running" {
		t.Errorf("Unexpected workspace data: %v", workspaces[0])
	}
}

func TestParseTextProviderList(t *testing.T) {
	// Test the parseTextProviderList function
	testOutput := `NAME         VERSION
docker       v0.1.0
kubernetes   v0.2.0`

	result := parseTextProviderList(testOutput)
	providers, ok := result["providers"].([]map[string]string)
	if !ok {
		t.Fatal("Expected providers to be []map[string]string")
	}

	if len(providers) != 2 {
		t.Errorf("Expected 2 providers, got %d", len(providers))
	}

	if providers[0]["name"] != "docker" || providers[0]["version"] != "v0.1.0" {
		t.Errorf("Unexpected provider data: %v", providers[0])
	}
}

func TestListTextFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX devpod test fixture")
	}
	dir := t.TempDir()
	fixture := `#!/bin/sh
case "$*" in
  version) echo "fixture" ;;
  "list --output json" | "provider list --output json") printf '%s\n' "$DEVPOD_TEST_OUTPUT" ;;
  *) exit 2 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "devpod"), []byte(fixture), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	server := mcp.NewServer(transport.NewSTDIOTransport())
	registerDevPodHandlers(server)
	for _, tc := range []struct {
		name, key, output string
		want              []map[string]string
	}{
		{"devpod_listWorkspaces", "workspaces", "NAME STATUS PROVIDER IDE\nexample Running docker vscode", []map[string]string{{"name": "example", "status": "Running", "provider": "docker", "ide": "vscode"}}},
		{"devpod_listProviders", "providers", "NAME VERSION\ndocker v0.1.0 *", []map[string]string{{"name": "docker", "version": "v0.1.0", "default": "true"}}},
		{"devpod_listWorkspaces", "workspaces", "NAME STATUS PROVIDER", []map[string]string{}},
		{"devpod_listProviders", "providers", "NAME VERSION", []map[string]string{}},
	} {
		t.Run(tc.name+"/"+tc.output, func(t *testing.T) {
			t.Setenv("DEVPOD_TEST_OUTPUT", tc.output)
			got, err := server.GetHandler(tc.name)(context.Background(), []byte("{}"))
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]interface{}{tc.key: tc.want}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %#v, want %#v", got, want)
			}
		})
	}
}
