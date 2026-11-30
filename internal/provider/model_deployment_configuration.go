// Copyright (c) Trifork

package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// mergeDeploymentConfiguration combines the string-valued `configuration` map with the
// JSON object from `configuration_json` into the payload sent to the Corax API.
// Keys must not appear in both.
func mergeDeploymentConfiguration(strs map[string]string, configurationJSON string) (map[string]any, error) {
	merged := make(map[string]any, len(strs))
	for k, v := range strs {
		merged[k] = v
	}
	if configurationJSON == "" {
		return merged, nil
	}

	var extra map[string]any
	if err := json.Unmarshal([]byte(configurationJSON), &extra); err != nil || extra == nil {
		return nil, fmt.Errorf("configuration_json must be a JSON object")
	}
	for k, v := range extra {
		if _, isString := v.(string); isString {
			return nil, fmt.Errorf("key %q in configuration_json is a string; put string values in configuration", k)
		}
		if _, exists := merged[k]; exists {
			return nil, fmt.Errorf("key %q is set in both configuration and configuration_json", k)
		}
		merged[k] = v
	}
	return merged, nil
}

// splitDeploymentConfiguration is the inverse of mergeDeploymentConfiguration: string values
// go to `configuration`, everything else is serialised as compact JSON with sorted keys
// (matching Terraform's jsonencode). Returns "" when there are no non-string values.
//
// priorStrs is the previous `configuration` state: a non-string value whose stringified form
// is already tracked there stays in `configuration`, so state written by older provider
// versions (which stringified every value) does not drift.
func splitDeploymentConfiguration(config map[string]any, priorStrs map[string]string) (map[string]string, string, error) {
	strs := make(map[string]string)
	extra := make(map[string]any)
	for k, v := range config {
		if s, ok := v.(string); ok {
			strs[k] = s
		} else if prior, tracked := priorStrs[k]; tracked && prior == fmt.Sprintf("%v", v) {
			strs[k] = prior
		} else {
			extra[k] = v
		}
	}
	if len(extra) == 0 {
		return strs, "", nil
	}

	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(extra); err != nil {
		return nil, "", fmt.Errorf("failed to encode configuration_json: %w", err)
	}
	return strs, string(bytes.TrimRight(buf.Bytes(), "\n")), nil
}

// resolveConfigurationJSON picks the state value for configuration_json given the prior value and
// the JSON derived from the API. The prior value is kept when semantically equal (including an
// explicit empty object) so user formatting does not cause drift.
func resolveConfigurationJSON(prior types.String, fromAPI string) types.String {
	priorKnown := !prior.IsNull() && !prior.IsUnknown()
	if fromAPI == "" {
		if priorKnown && jsonSemanticallyEqual(prior.ValueString(), "{}") {
			return prior
		}
		return types.StringNull()
	}
	if priorKnown && jsonSemanticallyEqual(prior.ValueString(), fromAPI) {
		return prior
	}
	return types.StringValue(fromAPI)
}

// jsonSemanticallyEqual reports whether two JSON documents decode to the same value.
func jsonSemanticallyEqual(a, b string) bool {
	var va, vb any
	if json.Unmarshal([]byte(a), &va) != nil || json.Unmarshal([]byte(b), &vb) != nil {
		return false
	}
	return reflect.DeepEqual(va, vb)
}
