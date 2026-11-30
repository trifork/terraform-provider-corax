// Copyright (c) Trifork

package provider

import (
	"context"
	"errors"
	"math/big"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// hclObject builds what Terraform passes for a literal `{ ... }` block.
func hclObject(t *testing.T, attrs map[string]attr.Value) types.Dynamic {
	t.Helper()
	attrTypes := make(map[string]attr.Type, len(attrs))
	for k, v := range attrs {
		attrTypes[k] = v.Type(context.Background())
	}
	obj, diags := types.ObjectValue(attrTypes, attrs)
	if diags.HasError() {
		t.Fatalf("building object: %v", diags)
	}
	return types.DynamicValue(obj)
}

// hclTuple builds what Terraform passes for a literal `["a", "b"]`.
func hclTuple(t *testing.T, items ...string) attr.Value {
	t.Helper()
	elemTypes := make([]attr.Type, len(items))
	elems := make([]attr.Value, len(items))
	for i, s := range items {
		elemTypes[i] = types.StringType
		elems[i] = types.StringValue(s)
	}
	tuple, diags := types.TupleValue(elemTypes, elems)
	if diags.HasError() {
		t.Fatalf("building tuple: %v", diags)
	}
	return tuple
}

func TestConfigurationToAPI(t *testing.T) {
	t.Run("converts strings, lists, numbers and bools", func(t *testing.T) {
		got, err := configurationToAPI(hclObject(t, map[string]attr.Value{
			"model_name": types.StringValue("stt"),
			"languages":  hclTuple(t, "da-DK", "en-US"),
			"max_tokens": types.NumberValue(big.NewFloat(100)),
			"streaming":  types.BoolValue(true),
		}))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := map[string]any{
			"model_name": "stt",
			"languages":  []any{"da-DK", "en-US"},
			"max_tokens": int64(100),
			"streaming":  true,
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	})

	t.Run("accepts a map(string) value", func(t *testing.T) {
		m, _ := types.MapValue(types.StringType, map[string]attr.Value{"model_name": types.StringValue("stt")})
		got, err := configurationToAPI(types.DynamicValue(m))
		if err != nil || !reflect.DeepEqual(got, map[string]any{"model_name": "stt"}) {
			t.Fatalf("got %#v, err %v", got, err)
		}
	})

	t.Run("rejects a top level that is not an object", func(t *testing.T) {
		if _, err := configurationToAPI(types.DynamicValue(types.StringValue("x"))); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("rejects null values", func(t *testing.T) {
		_, err := configurationToAPI(hclObject(t, map[string]attr.Value{"languages": types.StringNull()}))
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("rejects numbers that would lose precision", func(t *testing.T) {
		huge, _ := new(big.Float).SetString("9007199254740993")
		_, err := configurationToAPI(hclObject(t, map[string]attr.Value{"n": types.NumberValue(huge)}))
		if err == nil {
			t.Fatal("expected error for integer above 2^53")
		}
		precise, _ := new(big.Float).SetPrec(200).SetString("0.1000000000000000000001")
		_, err = configurationToAPI(hclObject(t, map[string]attr.Value{"n": types.NumberValue(precise)}))
		if err == nil {
			t.Fatal("expected error for decimal beyond float64 precision")
		}
	})

	t.Run("reports unknown values", func(t *testing.T) {
		_, err := configurationToAPI(hclObject(t, map[string]attr.Value{"model_name": types.StringUnknown()}))
		if !errors.Is(err, errConfigurationUnknown) {
			t.Fatalf("expected errConfigurationUnknown, got %v", err)
		}
	})
}

func TestConfigurationFromAPI(t *testing.T) {
	got, err := configurationFromAPI(map[string]any{
		"model_name": "stt",
		"languages":  []any{"da-DK", "en-US"},
		"streaming":  true,
		"max_tokens": float64(100),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	back, err := configurationToAPI(got)
	if err != nil {
		t.Fatalf("round trip: %v", err)
	}
	want := map[string]any{
		"model_name": "stt",
		"languages":  []any{"da-DK", "en-US"},
		"streaming":  true,
		"max_tokens": int64(100),
	}
	if !reflect.DeepEqual(back, want) {
		t.Fatalf("got %#v, want %#v", back, want)
	}
}

func TestSameConfiguration(t *testing.T) {
	planned := hclObject(t, map[string]attr.Value{
		"model_name": types.StringValue("stt"),
		"languages":  hclTuple(t, "da-DK", "en-US"),
	})

	if !sameConfiguration(planned, map[string]any{"languages": []any{"da-DK", "en-US"}, "model_name": "stt"}) {
		t.Fatal("expected tuple and API list with the same values to be equal")
	}
	if sameConfiguration(planned, map[string]any{"languages": []any{"da-DK"}, "model_name": "stt"}) {
		t.Fatal("expected different languages to be unequal")
	}
	if !sameConfiguration(
		hclObject(t, map[string]attr.Value{"max_tokens": types.NumberValue(big.NewFloat(100))}),
		map[string]any{"max_tokens": float64(100)},
	) {
		t.Fatal("expected equal numbers to be equal")
	}
}

func TestUpgradeConfigurationFromV0(t *testing.T) {
	v0, _ := types.MapValue(types.StringType, map[string]attr.Value{
		"model_name":  types.StringValue("stt"),
		"api_version": types.StringValue("2024-11-01"),
	})

	got, diags := upgradeConfigurationFromV0(context.Background(), v0)
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags)
	}

	// A literal `configuration = { ... }` block in HCL is an object of strings.
	want := hclObject(t, map[string]attr.Value{
		"model_name":  types.StringValue("stt"),
		"api_version": types.StringValue("2024-11-01"),
	})
	if !got.Equal(want) {
		t.Fatalf("got %s, want %s", got, want)
	}
}
