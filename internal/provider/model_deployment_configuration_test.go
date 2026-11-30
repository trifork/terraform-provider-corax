// Copyright (c) Trifork

package provider

import (
	"reflect"
	"testing"
)

func TestMergeDeploymentConfiguration(t *testing.T) {
	t.Run("returns string values when json is empty", func(t *testing.T) {
		got, err := mergeDeploymentConfiguration(map[string]string{"model_name": "stt"}, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := map[string]any{"model_name": "stt"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	})

	t.Run("adds non-string values from json", func(t *testing.T) {
		got, err := mergeDeploymentConfiguration(
			map[string]string{"model_name": "stt"},
			`{"languages":["da-DK","en-US"]}`,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := map[string]any{
			"model_name": "stt",
			"languages":  []any{"da-DK", "en-US"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	})

	invalid := map[string]string{
		"not an object":     `["da-DK"]`,
		"empty object":      `{}`,
		"string value":      `{"api_version":"2024"}`,
		"null value":        `{"languages":null}`,
		"key in both attrs": `{"model_name":["x"]}`,
	}
	for name, configurationJSON := range invalid {
		t.Run("rejects "+name, func(t *testing.T) {
			_, err := mergeDeploymentConfiguration(map[string]string{"model_name": "stt"}, configurationJSON)
			if err == nil {
				t.Fatalf("expected error for %s", configurationJSON)
			}
		})
	}
}

func TestSplitDeploymentConfiguration(t *testing.T) {
	t.Run("puts string values in the string map and nothing in json", func(t *testing.T) {
		strs, extra, err := splitDeploymentConfiguration(map[string]any{"model_name": "stt"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !reflect.DeepEqual(strs, map[string]string{"model_name": "stt"}) {
			t.Fatalf("unexpected strings: %#v", strs)
		}
		if extra != "" {
			t.Fatalf("expected empty json, got %q", extra)
		}
	})

	t.Run("puts non-string values in compact sorted json", func(t *testing.T) {
		strs, extra, err := splitDeploymentConfiguration(map[string]any{
			"model_name": "stt",
			"languages":  []any{"da-DK", "en-US"},
			"chunked":    true,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !reflect.DeepEqual(strs, map[string]string{"model_name": "stt"}) {
			t.Fatalf("unexpected strings: %#v", strs)
		}
		want := `{"chunked":true,"languages":["da-DK","en-US"]}`
		if extra != want {
			t.Fatalf("got %q, want %q", extra, want)
		}
	})
}
