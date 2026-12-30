package validators

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
)

// TestCostGroupDimensionsAreTheContracts holds the list to the values in the contract the client was
// generated from, an extensible enum's x-extensible-enum or a closed one's enum: a dimension left out
// is one the provider refuses at plan time though the API groups by it.
func TestCostGroupDimensionsAreTheContracts(t *testing.T) {
	raw, err := os.ReadFile("../costnative/testdata/public.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var contract struct {
		Components struct {
			Schemas struct {
				CostGroupDimension struct {
					Extensible []costnative.CostGroupDimension `json:"x-extensible-enum"`
					Enum       []costnative.CostGroupDimension `json:"enum"`
				} `json:"CostGroupDimension"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &contract); err != nil {
		t.Fatal(err)
	}
	want := append(contract.Components.Schemas.CostGroupDimension.Extensible, contract.Components.Schemas.CostGroupDimension.Enum...)
	if len(want) == 0 {
		t.Fatal("the contract lists no cost group dimension")
	}

	got := CostGroupDimensions()
	for _, dimension := range want {
		if !slices.Contains(got, dimension) {
			t.Errorf("CostGroupDimensions leaves out %q, which the API groups by", dimension)
		}
	}
	listed := map[costnative.CostGroupDimension]bool{}
	for _, dimension := range got {
		if !slices.Contains(want, dimension) {
			t.Errorf("CostGroupDimensions offers %q, which the API does not know", dimension)
		}
		if listed[dimension] {
			t.Errorf("CostGroupDimensions lists %q more than once", dimension)
		}
		listed[dimension] = true
	}
}
