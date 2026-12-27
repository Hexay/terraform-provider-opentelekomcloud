package rds

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"

	"github.com/opentelekomcloud/terraform-provider-opentelekomcloud/opentelekomcloud/common/cfg"
)

func testRdsInstanceV3Config(t *testing.T, handler http.HandlerFunc) *cfg.Config {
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

func TestRdsInstanceV3CreateKeepsIDWhenWaitFails(t *testing.T) {
	config := testRdsInstanceV3Config(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"instance":{"id":"instance-id","status":"BUILD"},"job_id":"job-id"}`))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	})
	r := ResourceRdsInstanceV3()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"name":              "instance",
		"flavor":            "rds.pg.c2.large",
		"vpc_id":            "vpc",
		"subnet_id":         "subnet",
		"security_group_id": "group",
		"availability_zone": []interface{}{"eu-de-01"},
		"db": []interface{}{map[string]interface{}{
			"password": "password", "type": "PostgreSQL", "version": "16",
		}},
		"volume": []interface{}{map[string]interface{}{"type": "CLOUDSSD", "size": 100}},
	})

	if diags := r.CreateContext(context.Background(), d, config); !diags.HasError() {
		t.Fatal("expected an error when the creation job cannot be read")
	}
	if d.Id() != "instance-id" {
		t.Fatalf("expected the created instance to stay in state, ID is %q", d.Id())
	}
}

func TestRdsInstanceV3ReadWithoutSslStatus(t *testing.T) {
	config := testRdsInstanceV3Config(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/instances") {
			_, _ = w.Write([]byte(`{"instances":[{"id":"instance-id","name":"instance","status":"BUILD"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	})
	r := ResourceRdsInstanceV3()
	d := r.TestResourceData()
	d.SetId("instance-id")

	if diags := r.ReadContext(context.Background(), d, config); diags.HasError() {
		t.Fatalf("expected no error for an instance without SSL status, got: %v", diags)
	}
	if d.Id() != "instance-id" || d.Get("name") != "instance" {
		t.Fatalf("unexpected state: ID %q, name %q", d.Id(), d.Get("name"))
	}
}
