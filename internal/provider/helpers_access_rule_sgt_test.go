// Copyright © 2026 Cisco Systems, Inc. and its affiliates.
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
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// accessRuleConfigForTest builds a ValidateConfig input: every attribute null, then the values given.
func accessRuleConfigForTest(t *testing.T, values map[string]tftypes.Value) (context.Context, tfsdk.Config) {
	t.Helper()
	ctx := context.Background()
	var resp resource.SchemaResponse
	(&AccessRuleResource{}).Schema(ctx, resource.SchemaRequest{}, &resp)
	objType, ok := resp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is not an object: %T", resp.Schema.Type().TerraformType(ctx))
	}
	attrs := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, typ := range objType.AttributeTypes {
		attrs[name] = tftypes.NewValue(typ, nil)
	}
	for name, value := range values {
		attrs[name] = value
	}
	return ctx, tfsdk.Config{Schema: resp.Schema, Raw: tftypes.NewValue(objType, attrs)}
}

func accessRuleIntSet(t *testing.T, values ...int64) tftypes.Value {
	t.Helper()
	typ := tftypes.Set{ElementType: tftypes.Number}
	elements := make([]tftypes.Value, 0, len(values))
	for _, v := range values {
		elements = append(elements, tftypes.NewValue(tftypes.Number, v))
	}
	return tftypes.NewValue(typ, elements)
}

// TestAccessRuleValidateConfigSecurityGroupTagSource is #45: a Security Group Tag destination is accepted by
// `terraform plan` together with a source narrowed to network objects or geolocations, and the API refuses it
// at apply time.
func TestAccessRuleValidateConfigSecurityGroupTagSource(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
		value  tftypes.Value
	}{
		{"network objects", "source_network_object_ids", accessRuleIntSet(t, 1)},
		{"geolocations", "source_geolocations", tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "US")})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, config := accessRuleConfigForTest(t, map[string]tftypes.Value{
				"traffic_type":                       tftypes.NewValue(tftypes.String, accessRulePrivateNetwork),
				tc.source:                            tc.value,
				"destination_security_group_tag_all": tftypes.NewValue(tftypes.Bool, true),
			})

			var diags diag.Diagnostics
			validateAccessRuleConditions(ctx, config, &diags)

			if !diags.HasError() {
				t.Fatal("no diagnostic for a Security Group Tag destination next to a narrowed source")
			}
			message := diags.Errors()[0].Detail()
			if !strings.Contains(message, "destination_security_group_tag_all") || !strings.Contains(message, tc.source) {
				t.Errorf("detail = %q, want it to name %q and %q", message, "destination_security_group_tag_all", tc.source)
			}
		})
	}
}

// TestAccessRuleValidateConfigSecurityGroupTagSourceOK keeps the valid combinations quiet: the same destination
// with a source that is not narrowed, and a network-object destination with the narrowed source.
func TestAccessRuleValidateConfigSecurityGroupTagSourceOK(t *testing.T) {
	ctx, config := accessRuleConfigForTest(t, map[string]tftypes.Value{
		"traffic_type":                   tftypes.NewValue(tftypes.String, accessRulePrivateNetwork),
		"source_network_object_ids":      accessRuleIntSet(t, 1),
		"destination_network_object_ids": accessRuleIntSet(t, 2),
	})
	var diags diag.Diagnostics
	validateAccessRuleConditions(ctx, config, &diags)
	if diags.HasError() {
		t.Fatalf("diagnostics for a valid rule: %v", diags.Errors())
	}
}
