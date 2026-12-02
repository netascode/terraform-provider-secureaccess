// Copyright © 2023 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The API cannot remove a CIDR block from a list (see doNotDecryptListCidrDiagnostics), so a change that would remove one
// is found before anything is sent.

func TestDoNotDecryptListCidrRemovals(t *testing.T) {
	state := []DoNotDecryptListDestinations{
		dndDestination("a.com", "x"), dndDestination("10.10.10.10", "y"), dndDestination("192.0.2.0/24", "z"), dndDestination("198.51.100.0/24", ""),
	}
	for name, tc := range map[string]struct {
		plan             []DoNotDecryptListDestinations
		removed, cleared []string
	}{
		"unchanged": {plan: state},
		"a domain and an IP address are removed without a problem": {
			plan: []DoNotDecryptListDestinations{dndDestination("192.0.2.0/24", "z"), dndDestination("198.51.100.0/24", "")},
		},
		"a CIDR block is removed": {
			plan:    []DoNotDecryptListDestinations{dndDestination("a.com", "x"), dndDestination("10.10.10.10", "y"), dndDestination("198.51.100.0/24", "")},
			removed: []string{"192.0.2.0/24"},
		},
		"a changed comment is an addition, not a removal": {
			plan: []DoNotDecryptListDestinations{dndDestination("a.com", "x"), dndDestination("10.10.10.10", "y"), dndDestination("192.0.2.0/24", "new"), dndDestination("198.51.100.0/24", "")},
		},
		"a removed comment removes and adds the block again": {
			plan:    []DoNotDecryptListDestinations{dndDestination("a.com", "x"), dndDestination("10.10.10.10", "y"), dndDestination("192.0.2.0/24", ""), dndDestination("198.51.100.0/24", "")},
			cleared: []string{"192.0.2.0/24"},
		},
		"no destinations remove every block": {
			plan:    nil,
			removed: []string{"192.0.2.0/24", "198.51.100.0/24"},
		},
		"a removed comment of a domain or an IP address is not a CIDR problem": {
			plan: []DoNotDecryptListDestinations{dndDestination("a.com", ""), dndDestination("10.10.10.10", ""), dndDestination("192.0.2.0/24", "z"), dndDestination("198.51.100.0/24", "")},
		},
		"a block that is added is not a removal": {
			plan: append(slices.Clone(state), dndDestination("203.0.113.0/25", "")),
		},
	} {
		t.Run(name, func(t *testing.T) {
			removed, cleared := doNotDecryptListCidrRemovals(state, tc.plan)
			if !slices.Equal(removed, tc.removed) || !slices.Equal(cleared, tc.cleared) {
				t.Errorf("removed %v, cleared %v, want %v and %v", removed, cleared, tc.removed, tc.cleared)
			}
		})
	}
}

func TestDoNotDecryptListCidrDiagnostics(t *testing.T) {
	if diags := doNotDecryptListCidrDiagnostics(nil, nil, false); len(diags) != 0 {
		t.Fatalf("nothing is removed, got %v", diags)
	}
	for _, asWarning := range []bool{false, true} {
		diags := doNotDecryptListCidrDiagnostics([]string{"192.0.2.0/24", "198.51.100.0/24"}, []string{"203.0.113.0/25"}, asWarning)
		if len(diags) != 1 {
			t.Fatalf("asWarning=%v: got %d diagnostics, want 1: %v", asWarning, len(diags), diags)
		}
		d := diags[0]
		if diags.HasError() == asWarning {
			t.Errorf("asWarning=%v: HasError = %v (the plan must only warn, an error would block -replace)", asWarning, diags.HasError())
		}
		if withPath, ok := d.(diag.DiagnosticWithPath); !ok || !withPath.Path().Equal(path.Root("destinations")) {
			t.Errorf("asWarning=%v: not attached to destinations: %#v", asWarning, d)
		}
		if d.Summary() != "Removing CIDR blocks is not supported" {
			t.Errorf("asWarning=%v: summary = %q", asWarning, d.Summary())
		}
		for _, part := range []string{"remove: 192.0.2.0/24, 198.51.100.0/24.", "description of: 203.0.113.0/25", "-replace", "new id"} {
			if !strings.Contains(d.Detail(), part) {
				t.Errorf("asWarning=%v: detail lacks %q: %s", asWarning, part, d.Detail())
			}
		}
		if got := strings.Contains(d.Detail(), "If the list is not replaced, applying this plan fails."); got != asWarning {
			t.Errorf("asWarning=%v: conditional failure sentence present = %v: %s", asWarning, got, d.Detail())
		}
		if got := strings.Contains(d.Detail(), "Nothing was changed."); got == asWarning {
			t.Errorf("asWarning=%v: 'Nothing was changed.' present = %v: %s", asWarning, got, d.Detail())
		}
	}
	// only what is affected is mentioned
	if d := doNotDecryptListCidrDiagnostics([]string{"192.0.2.0/24"}, nil, false)[0]; strings.Contains(d.Detail(), "description") {
		t.Errorf("no description is removed, but the detail says so: %s", d.Detail())
	}
	if d := doNotDecryptListCidrDiagnostics(nil, []string{"192.0.2.0/24"}, false)[0]; strings.Contains(d.Detail(), "would remove:") {
		t.Errorf("no block is removed, but the detail says so: %s", d.Detail())
	}
}

func TestDoNotDecryptListKnownDestinations(t *testing.T) {
	ctx := context.Background()
	s := dndTestSchema(t)
	elem := s.Attributes["destinations"].GetType().(types.SetType).ElemType.(types.ObjectType)
	set := func(destination attr.Value) types.Set {
		return types.SetValueMust(elem, []attr.Value{types.ObjectValueMust(elem.AttrTypes, map[string]attr.Value{
			"id": types.Int64Unknown(), "destination": destination, "description": types.StringNull(),
		})})
	}
	known := set(types.StringValue("a.com"))

	t.Run("known sets are read", func(t *testing.T) {
		state, plan, ok := doNotDecryptListKnownDestinations(ctx, known, set(types.StringValue("b.com")))
		if !ok || len(state) != 1 || state[0].Destination.ValueString() != "a.com" || len(plan) != 1 || plan[0].Destination.ValueString() != "b.com" {
			t.Errorf("got %v %v %v", state, plan, ok)
		}
	})
	t.Run("a null set is an empty list", func(t *testing.T) {
		state, plan, ok := doNotDecryptListKnownDestinations(ctx, known, types.SetNull(elem))
		if !ok || len(state) != 1 || len(plan) != 0 {
			t.Errorf("got %v %v %v", state, plan, ok)
		}
	})
	t.Run("an unknown set cannot be compared", func(t *testing.T) {
		if _, _, ok := doNotDecryptListKnownDestinations(ctx, known, types.SetUnknown(elem)); ok {
			t.Error("the plan is unknown")
		}
		if _, _, ok := doNotDecryptListKnownDestinations(ctx, types.SetUnknown(elem), known); ok {
			t.Error("the state is unknown")
		}
	})
	t.Run("an unknown element cannot be compared", func(t *testing.T) {
		withUnknownElement := types.SetValueMust(elem, []attr.Value{types.ObjectUnknown(elem.AttrTypes)})
		if _, _, ok := doNotDecryptListKnownDestinations(ctx, known, withUnknownElement); ok {
			t.Error("an element of the plan is unknown")
		}
	})
	t.Run("an unknown destination value cannot be compared", func(t *testing.T) {
		if _, _, ok := doNotDecryptListKnownDestinations(ctx, known, set(types.StringUnknown())); ok {
			t.Error("the value of a destination is unknown")
		}
	})
}

// Update() refuses a CIDR removal before it sends anything: a resource without a client panics at the first request.
func TestDoNotDecryptListUpdateRefusesCidrRemoval(t *testing.T) {
	ctx := context.Background()
	s := dndTestSchema(t)
	state := dndTestModel(types.SetNull(types.Int64Type), nil)
	state.Destinations = []DoNotDecryptListDestinations{dndDestination("a.com", ""), dndDestination("192.0.2.0/24", "x")}
	update := func(t *testing.T, plan DoNotDecryptList) (diags diag.Diagnostics) {
		t.Helper()
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Errorf("Update() sent a request: %v", recovered)
			}
		}()
		resp := resource.UpdateResponse{State: dndTestState(t, s, &state)}
		(&DoNotDecryptListResource{}).Update(ctx, resource.UpdateRequest{Plan: dndTestPlan(t, s, &plan), State: dndTestState(t, s, &state)}, &resp)
		return resp.Diagnostics
	}
	for name, destinations := range map[string][]DoNotDecryptListDestinations{
		"the block is removed":                {dndDestination("a.com", "")},
		"the comment of the block is removed": {dndDestination("a.com", ""), dndDestination("192.0.2.0/24", "")},
	} {
		t.Run(name, func(t *testing.T) {
			plan := state
			plan.Destinations = destinations
			diags := update(t, plan)
			if !diags.HasError() || diags[0].Summary() != "Removing CIDR blocks is not supported" || !strings.Contains(diags[0].Detail(), "Nothing was changed.") {
				t.Errorf("got %v", diags)
			}
		})
	}
}

func TestDoNotDecryptListModifyPlanCidr(t *testing.T) {
	ctx := context.Background()
	s := dndTestSchema(t)
	stateModel := dndTestModel(types.SetNull(types.Int64Type), nil)
	stateModel.Destinations = []DoNotDecryptListDestinations{dndDestination("a.com", ""), dndDestination("192.0.2.0/24", "")}
	state := dndTestState(t, s, &stateModel)
	run := func(destinations []DoNotDecryptListDestinations) diag.Diagnostics {
		model := dndTestModel(types.SetNull(types.Int64Type), nil)
		model.Destinations = destinations
		plan := dndTestPlan(t, s, &model)
		resp := resource.ModifyPlanResponse{Plan: plan}
		NewDoNotDecryptListResource().(resource.ResourceWithModifyPlan).ModifyPlan(ctx, resource.ModifyPlanRequest{State: state, Plan: plan}, &resp)
		return resp.Diagnostics
	}

	if diags := run(stateModel.Destinations); len(diags) != 0 {
		t.Errorf("unchanged: got %v", diags)
	}
	if diags := run([]DoNotDecryptListDestinations{dndDestination("192.0.2.0/24", "")}); len(diags) != 0 {
		t.Errorf("a domain is removed: got %v", diags)
	}
	for name, destinations := range map[string][]DoNotDecryptListDestinations{
		"the block is removed":         {dndDestination("a.com", "")},
		"all destinations are removed": nil,
	} {
		diags := run(destinations)
		if len(diags) != 1 || diags[0].Summary() != "Removing CIDR blocks is not supported" || diags.HasError() {
			t.Errorf("%s: got %v (HasError %v), want one warning", name, diags, diags.HasError())
		}
	}
}

func TestDoNotDecryptListNotRemovableError(t *testing.T) {
	failure := errors.New(`HTTP Request failed: StatusCode 400, {"message":"destination '10.10.10.10' not found"}`)
	err := doNotDecryptListNotRemovableError(failure, "10.10.10.10")
	if !errors.Is(err, failure) {
		t.Errorf("the response of the API must stay in the error: %v", err)
	}
	for _, part := range []string{"destination '10.10.10.10' not found", "10.10.10.10 is in the list", "-replace", "new id"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("the error lacks %q: %v", part, err)
		}
	}
}
