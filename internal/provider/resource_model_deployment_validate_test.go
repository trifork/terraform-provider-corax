// Copyright (c) Trifork

package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func modelDeploymentConfig(t *testing.T, configuration map[string]string, configurationJSON tftypes.Value) tfsdk.Config {
	t.Helper()
	r := &ModelDeploymentResource{}
	schemaResp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, schemaResp)
	schemaType := schemaResp.Schema.Type().TerraformType(context.Background())

	configValues := map[string]tftypes.Value{}
	for k, v := range configuration {
		configValues[k] = tftypes.NewValue(tftypes.String, v)
	}

	objectType, ok := schemaType.(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaType)
	}
	values := map[string]tftypes.Value{}
	for name, attrType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["name"] = tftypes.NewValue(tftypes.String, "stt")
	values["provider_id"] = tftypes.NewValue(tftypes.String, "prov-1")
	values["configuration"] = tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, configValues)
	values["configuration_json"] = configurationJSON

	return tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(schemaType, values)}
}

func validateModelDeployment(t *testing.T, configurationJSON tftypes.Value) diag.Diagnostics {
	t.Helper()
	resp := &resource.ValidateConfigResponse{}
	(&ModelDeploymentResource{}).ValidateConfig(context.Background(), resource.ValidateConfigRequest{
		Config: modelDeploymentConfig(t, map[string]string{"model_name": "stt"}, configurationJSON),
	}, resp)
	return resp.Diagnostics
}

func TestModelDeploymentValidateConfig(t *testing.T) {
	t.Run("accepts non-string values", func(t *testing.T) {
		diags := validateModelDeployment(t, tftypes.NewValue(tftypes.String, `{"languages":["da-DK"]}`))
		if diags.HasError() {
			t.Fatalf("unexpected error: %v", diags)
		}
	})

	t.Run("rejects invalid json content at plan time", func(t *testing.T) {
		diags := validateModelDeployment(t, tftypes.NewValue(tftypes.String, `{"model_name":["x"]}`))
		if !diags.HasError() {
			t.Fatal("expected error for key set in both attributes")
		}
	})

	t.Run("skips unknown values", func(t *testing.T) {
		diags := validateModelDeployment(t, tftypes.NewValue(tftypes.String, tftypes.UnknownValue))
		if diags.HasError() {
			t.Fatalf("unknown should not fail validation: %v", diags)
		}
	})
}

func TestDeploymentConfigurationPayload_RejectsUnknownJSON(t *testing.T) {
	config := modelDeploymentConfig(t, map[string]string{"model_name": "stt"}, tftypes.NewValue(tftypes.String, tftypes.UnknownValue))
	var plan ModelDeploymentResourceModel
	diags := config.Get(context.Background(), &plan)
	if diags.HasError() {
		t.Fatalf("setup: %v", diags)
	}

	_, err := deploymentConfigurationPayload(context.Background(), plan, &diags)
	if err == nil || !diags.HasError() {
		t.Fatal("expected error for unknown configuration_json at apply")
	}
}
