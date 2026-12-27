package cce

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"

	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
)

func testCceClusterV3Config(t *testing.T, handler http.HandlerFunc) *cfg.Config {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return &cfg.Config{
		Region: "eu-de",
		HwClient: &golangsdk.ProviderClient{
			HTTPClient: *server.Client(),
			EndpointLocator: func(golangsdk.EndpointOpts) (string, error) {
				return server.URL + "/", nil
			},
		},
	}
}

func TestCceClusterV3CreateKeepsIDWhenWaitFails(t *testing.T) {
	config := testCceClusterV3Config(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"metadata":{"uid":"cluster-id"},"status":{"phase":"Creating"}}`))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	})
	r := ResourceCCEClusterV3()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"name":                   "cluster",
		"flavor_id":              "cce.s1.small",
		"cluster_type":           "VirtualMachine",
		"vpc_id":                 "vpc",
		"subnet_id":              "subnet",
		"container_network_type": "overlay_l2",
	})

	if diags := r.CreateContext(context.Background(), d, config); !diags.HasError() {
		t.Fatal("expected an error when the cluster status cannot be read")
	}
	if d.Id() != "cluster-id" {
		t.Fatalf("expected the created cluster to stay in state, ID is %q", d.Id())
	}
}

func TestCceClusterV3ReadWithoutEndpoints(t *testing.T) {
	config := testCceClusterV3Config(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/api/v3/projects//clusters/cluster-id" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"metadata":{"name":"cluster","uid":"cluster-id"},"status":{"phase":"Creating"}}`))
	})
	r := ResourceCCEClusterV3()
	d := r.TestResourceData()
	d.SetId("cluster-id")

	if diags := r.ReadContext(context.Background(), d, config); diags.HasError() {
		t.Fatalf("expected no error for a cluster that is still being created, got: %v", diags)
	}
	if d.Id() != "cluster-id" || d.Get("status") != "Creating" {
		t.Fatalf("unexpected state: ID %q, status %q", d.Id(), d.Get("status"))
	}
}
