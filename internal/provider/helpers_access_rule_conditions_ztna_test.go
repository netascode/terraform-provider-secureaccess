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

// accessRuleConfigForZTNA builds a ValidateConfig input from the resource
// schema: every attribute null, except the ones in values. No API is involved.
func accessRuleConfigForZTNA(t *testing.T, values map[string]attr.Value) tfsdk.Config {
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

func validateAccessRuleForZTNA(t *testing.T, values map[string]attr.Value) diag.Diagnostics {
	t.Helper()
	var diags diag.Diagnostics
	validateAccessRuleConditions(context.Background(), accessRuleConfigForZTNA(t, values), &diags)
	return diags
}

// netascode/terraform-provider-secureaccess#44: a ZTNA client device source
// with a destination the ZTNA engine cannot route passes plan and fails at
// apply with a generic 400.
func TestValidateAccessRuleConditionsZTNADeviceSourceRefusesNonPrivateDestinations(t *testing.T) {
	for name, value := range map[string]attr.Value{
		"destination_network_object_ids":       types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(1)}),
		"destination_network_object_group_ids": types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(2)}),
		"destination_service_object_ids":       types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(3)}),
		"destination_service_object_group_ids": types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(4)}),
		"destination_security_group_tag_ids":   types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(5)}),
		"destination_security_group_tag_all":   types.BoolValue(true),
		"destination_literals": types.SetValueMust(types.ObjectType{AttrTypes: map[string]attr.Type{
			"ips":      types.SetType{ElemType: types.StringType},
			"ports":    types.SetType{ElemType: types.StringType},
			"protocol": types.StringType,
		}}, []attr.Value{types.ObjectValueMust(map[string]attr.Type{
			"ips":      types.SetType{ElemType: types.StringType},
			"ports":    types.SetType{ElemType: types.StringType},
			"protocol": types.StringType,
		}, map[string]attr.Value{
			"ips":      types.SetValueMust(types.StringType, []attr.Value{types.StringValue("192.168.1.1")}),
			"ports":    types.SetValueMust(types.StringType, []attr.Value{types.StringValue("443")}),
			"protocol": types.StringValue("TCP"),
		})}),
	} {
		values := map[string]attr.Value{
			"traffic_type":                     types.StringValue("PRIVATE_NETWORK"),
			"action":                           types.StringValue("allow"),
			"source_zta_enrolled_device_types": types.SetValueMust(types.StringType, []attr.Value{types.StringValue("macos")}),
			name:                               value,
		}
		diags := validateAccessRuleForZTNA(t, values)
		if !diags.HasError() {
			t.Fatalf("%s with source_zta_enrolled_device_types passed validation; want a plan-time error", name)
		}
		var found bool
		for _, d := range diags {
			if withPath, ok := d.(diag.DiagnosticWithPath); ok && withPath.Path().String() == name {
				found = true
				if d.Detail() == "" {
					t.Fatalf("%s: diagnostic has no detail", name)
				}
			}
		}
		if !found {
			t.Fatalf("%s: no diagnostic on the attribute: %v", name, diags)
		}
	}
}

// The destinations the ZTNA engine does route stay valid.
func TestValidateAccessRuleConditionsZTNADeviceSourceAllowsPrivateResources(t *testing.T) {
	for name, value := range map[string]attr.Value{
		"destination_private_resource_ids":       types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(1)}),
		"destination_private_resource_group_ids": types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(2)}),
		"destination_private_resource_types":     types.SetValueMust(types.StringType, []attr.Value{types.StringValue("private_resource")}),
	} {
		diags := validateAccessRuleForZTNA(t, map[string]attr.Value{
			"traffic_type":                     types.StringValue("PRIVATE_NETWORK"),
			"action":                           types.StringValue("allow"),
			"source_zta_enrolled_device_types": types.SetValueMust(types.StringType, []attr.Value{types.StringValue("macos")}),
			name:                               value,
		})
		if diags.HasError() {
			t.Fatalf("%s is a ZTNA destination but got errors: %v", name, diags)
		}
	}
}
