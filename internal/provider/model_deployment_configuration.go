// Copyright (c) Trifork

package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// mergeDeploymentConfiguration combines the string-valued `configuration` map with the
// `configuration_json` object into the payload sent to the Corax API.
// configuration_json may only hold non-null, non-string values, and no key may be in both.
func mergeDeploymentConfiguration(strs map[string]string, configurationJSON string) (map[string]any, error) {
	merged := make(map[string]any, len(strs))
	for k, v := range strs {
		merged[k] = v
	}
	if configurationJSON == "" {
		return merged, nil
	}

	var extra map[string]any
	if err := json.Unmarshal([]byte(configurationJSON), &extra); err != nil || len(extra) == 0 {
		return nil, fmt.Errorf("configuration_json must be a non-empty JSON object")
	}
	for k, v := range extra {
		switch v.(type) {
		case nil:
			return nil, fmt.Errorf("key %q in configuration_json is null; omit it instead", k)
		case string:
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
// go to `configuration`, everything else is returned as compact JSON ("" if there is none).
func splitDeploymentConfiguration(config map[string]any) (map[string]string, string, error) {
	strs := make(map[string]string)
	extra := make(map[string]any)
	for k, v := range config {
		if s, ok := v.(string); ok {
			strs[k] = s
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
