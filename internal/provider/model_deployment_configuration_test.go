// Copyright (c) Trifork

package provider

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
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

	t.Run("rejects keys present in both", func(t *testing.T) {
		_, err := mergeDeploymentConfiguration(
			map[string]string{"model_name": "stt"},
			`{"model_name":"other"}`,
		)
		if err == nil {
			t.Fatal("expected error for duplicate key")
		}
	})

	t.Run("rejects json that is not an object", func(t *testing.T) {
		_, err := mergeDeploymentConfiguration(map[string]string{}, `["da-DK"]`)
		if err == nil {
			t.Fatal("expected error for non-object json")
		}
	})

	t.Run("rejects string values in json", func(t *testing.T) {
		_, err := mergeDeploymentConfiguration(map[string]string{}, `{"model_name":"stt"}`)
		if err == nil {
			t.Fatal("expected error for string value in configuration_json")
		}
	})
}

func TestSplitDeploymentConfiguration(t *testing.T) {
	t.Run("puts string values in the string map and nothing in json", func(t *testing.T) {
		strs, extra, err := splitDeploymentConfiguration(map[string]any{"model_name": "stt"}, nil)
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
		}, nil)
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

func TestSplitDeploymentConfiguration_LegacyStringifiedValues(t *testing.T) {
	strs, extra, err := splitDeploymentConfiguration(
		map[string]any{"streaming": true, "languages": []any{"da-DK"}},
		map[string]string{"streaming": "true"},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(strs, map[string]string{"streaming": "true"}) {
		t.Fatalf("expected legacy key kept in configuration, got %#v", strs)
	}
	if extra != `{"languages":["da-DK"]}` {
		t.Fatalf("unexpected json: %q", extra)
	}
}

func TestResolveConfigurationJSON(t *testing.T) {
	cases := []struct {
		name, prior, fromAPI string
		priorNull            bool
		want                 string
		wantNull             bool
	}{
		{name: "no values and no prior", priorNull: true, fromAPI: "", wantNull: true},
		{name: "keeps prior empty object", prior: "{}", fromAPI: "", want: "{}"},
		{name: "keeps prior formatting when equal", prior: `{ "a": [1] }`, fromAPI: `{"a":[1]}`, want: `{ "a": [1] }`},
		{name: "uses api value when different", prior: `{"a":[1]}`, fromAPI: `{"a":[2]}`, want: `{"a":[2]}`},
		{name: "drops prior when api has none", prior: `{"a":[1]}`, fromAPI: "", wantNull: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prior := types.StringValue(tc.prior)
			if tc.priorNull {
				prior = types.StringNull()
			}
			got := resolveConfigurationJSON(prior, tc.fromAPI)
			if tc.wantNull {
				if !got.IsNull() {
					t.Fatalf("expected null, got %q", got.ValueString())
				}
				return
			}
			if got.ValueString() != tc.want {
				t.Fatalf("got %q, want %q", got.ValueString(), tc.want)
			}
		})
	}
}

func TestJSONSemanticallyEqual(t *testing.T) {
	if !jsonSemanticallyEqual(`{"b":1, "a":[ "x" ]}`, `{"a":["x"],"b":1}`) {
		t.Fatal("expected equal")
	}
	if jsonSemanticallyEqual(`{"a":["x"]}`, `{"a":["y"]}`) {
		t.Fatal("expected not equal")
	}
}
