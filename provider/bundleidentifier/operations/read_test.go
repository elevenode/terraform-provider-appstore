package operations_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	openapi "github.com/elevenode/terraform-provider-appstore/internal/appstore"
	"github.com/elevenode/terraform-provider-appstore/provider/bundleidentifier"
	"github.com/elevenode/terraform-provider-appstore/provider/bundleidentifier/operations"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func testClient(t *testing.T, status int) *openapi.APIClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"errors":[{"status":"404","code":"NOT_FOUND","title":"not found","detail":"gone"}]}`))
	}))
	t.Cleanup(server.Close)
	cfg := openapi.NewConfiguration("test")
	cfg.Servers = openapi.ServerConfigurations{{URL: server.URL}}
	return openapi.NewAPIClient(cfg)
}

func TestReadRemovesBundleIdDeletedOutsideTerraform(t *testing.T) {
	d := schema.TestResourceDataRaw(t, bundleidentifier.Resource().Schema, map[string]any{"name": "n", "identifier": "com.example"})
	d.SetId("ABC")
	_ = d.Set("id", "ABC")

	if diags := operations.Read(context.Background(), d, testClient(t, http.StatusNotFound)); diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}
	if d.Id() != "" {
		t.Fatal("expected the resource to be removed from state")
	}
}

func TestReadKeepsOtherErrors(t *testing.T) {
	d := schema.TestResourceDataRaw(t, bundleidentifier.Resource().Schema, map[string]any{"name": "n", "identifier": "com.example"})
	d.SetId("ABC")
	_ = d.Set("id", "ABC")

	if diags := operations.Read(context.Background(), d, testClient(t, http.StatusForbidden)); !diags.HasError() {
		t.Fatal("expected a 403 to surface as an error")
	}
	if d.Id() != "ABC" {
		t.Fatal("expected the resource to stay in state")
	}
}
