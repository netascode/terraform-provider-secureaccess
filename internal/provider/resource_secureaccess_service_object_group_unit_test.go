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
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestServiceObjectGroupDescriptionValidator(t *testing.T) {
	ctx := context.Background()
	r := NewServiceObjectGroupResource()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)

	attr, ok := schemaResp.Schema.Attributes["description"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected description attribute to be schema.StringAttribute")
	}
	if len(attr.Validators) == 0 {
		t.Fatalf("expected description attribute to have at least one validator")
	}

	validate := func(val string) bool {
		req := validator.StringRequest{
			Path:        path.Root("description"),
			ConfigValue: types.StringValue(val),
		}
		var resp validator.StringResponse
		for _, v := range attr.Validators {
			v.ValidateString(ctx, req, &resp)
		}
		return !resp.Diagnostics.HasError()
	}

	for _, valid := range []string{
		"This is my service object group.",
		"group: prod-1",
		"service_object_group, v1/2",
	} {
		if !validate(valid) {
			t.Errorf("expected description %q to pass validation, but got error", valid)
		}
	}

	for _, invalid := range []string{
		"Example group (notes — see docs)",
		"group (test)",
		"notes — docs",
	} {
		if validate(invalid) {
			t.Errorf("expected description %q to fail validation, but it passed", invalid)
		}
	}
}
