// Copyright © 2026 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://mozilla.org/MPL/2.0/
//
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// accessRuleConfigForValues builds the ValidateConfig input from the resource
// schema: every attribute null, except the ones in values. No API is involved.
func accessRuleConfigForValues(t *testing.T, values map[string]attr.Value) tfsdk.Config {
	t.Helper()
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	(&AccessRuleResource{}).Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema is not an object")
	}
	raw := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attrType := range objectType.AttributeTypes {
		value, ok := values[name]
		if !ok {
			raw[name] = tftypes.NewValue(attrType, nil)
			continue
		}
		tfValue, err := value.ToTerraformValue(ctx)
		if err != nil {
			t.Fatalf("value for %s: %v", name, err)
		}
		raw[name] = tfValue
	}
	return tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, raw)}
}

func validateAccessRuleForTest(t *testing.T, values map[string]attr.Value) diag.Diagnostics {
	t.Helper()
	var diags diag.Diagnostics
	validateAccessRuleConditions(context.Background(), accessRuleConfigForValues(t, values), &diags)
	return diags
}

// netascode/terraform-provider-secureaccess#43: warn with destination_list_ids
// passes plan and fails at apply with a generic 400.
func TestValidateAccessRuleConditionsWarnRefusesDestinationList(t *testing.T) {
	diags := validateAccessRuleForTest(t, map[string]attr.Value{
		"traffic_type":         types.StringValue("PUBLIC_INTERNET"),
		"action":               types.StringValue("warn"),
		"destination_list_ids": types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(7)}),
	})
	if !diags.HasError() {
		t.Fatal("warn with destination_list_ids passed validation; want a plan-time error")
	}
	var found bool
	for _, d := range diags {
		if withPath, ok := d.(diag.DiagnosticWithPath); ok && withPath.Path().String() == "destination_list_ids" {
			found = true
			if d.Detail() == "" {
				t.Fatal("diagnostic has no detail")
			}
		}
	}
	if !found {
		t.Fatalf("no diagnostic on destination_list_ids: %v", diags)
	}
}

// The destinations warn does enforce on stay valid.
func TestValidateAccessRuleConditionsWarnAllowsCategoryAndApplicationDestinations(t *testing.T) {
	for name, value := range map[string]attr.Value{
		"destination_content_category_ids":      types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(1)}),
		"destination_content_category_list_ids": types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(2)}),
		"destination_application_ids":           types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(3)}),
		"destination_application_list_ids":      types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(4)}),
		"destination_application_category_ids":  types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(5)}),
	} {
		diags := validateAccessRuleForTest(t, map[string]attr.Value{
			"traffic_type": types.StringValue("PUBLIC_INTERNET"),
			"action":       types.StringValue("warn"),
			name:           value,
		})
		if diags.HasError() {
			t.Fatalf("warn with %s failed validation: %v", name, diags)
		}
	}
}

// allow keeps every destination type.
func TestValidateAccessRuleConditionsAllowKeepsDestinationList(t *testing.T) {
	diags := validateAccessRuleForTest(t, map[string]attr.Value{
		"traffic_type":         types.StringValue("PUBLIC_INTERNET"),
		"action":               types.StringValue("allow"),
		"destination_list_ids": types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(7)}),
	})
	if diags.HasError() {
		t.Fatalf("allow with destination_list_ids failed validation: %v", diags)
	}
}
