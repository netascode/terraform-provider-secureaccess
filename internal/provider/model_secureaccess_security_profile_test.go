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
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TestSecurityProfileAdjustBody checks the one thing that adjustBody decides: a Create (no ID yet) keeps the body, as the POST needs
// the fixed values, and an Update removes `id` and the fixed values `bundleTypeId`, `priority` and `aupSettingGroupId` but keeps
// everything else. The bodies are literals, the ids are made up.
func TestSecurityProfileAdjustBody(t *testing.T) {
	const create = `{"bundleTypeId":2,"priority":0,"aupSettingGroupId":9,"name":"my_security_profile","securitySettingGroupId":11,"landerSettingGroupId":33}`

	tests := []struct {
		name string
		id   types.String
		body string
		want string
	}{
		{"update removes id and the fixed values", types.StringValue("77"), `{"id":"77","bundleTypeId":2,"priority":0,"aupSettingGroupId":9,"landerSettingGroupId":44}`, `{"landerSettingGroupId":44}`},
		{"update keeps the attributes that changed", types.StringValue("77"), `{"id":"77","bundleTypeId":2,"priority":0,"aupSettingGroupId":9,"securitySettingGroupId":12,"landerSettingGroupId":44}`, `{"securitySettingGroupId":12,"landerSettingGroupId":44}`},
		{"update with nothing else is an empty body", types.StringValue("77"), `{"id":"77","bundleTypeId":2,"priority":0,"aupSettingGroupId":9}`, `{}`},
		{"create with an unknown ID keeps the body", types.StringUnknown(), create, create},
		{"create with a null ID keeps the body", types.StringNull(), create, create},
		{"create with an empty ID keeps the body", types.StringValue(""), create, create},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SecurityProfile{Id: tt.id}.adjustBody(context.Background(), tt.body)
			if got != tt.want {
				t.Errorf("adjustBody() = %s, want %s", got, tt.want)
			}
		})
	}
}

func int64Set(ids ...int64) types.Set {
	elements := make([]attr.Value, 0, len(ids))
	for _, id := range ids {
		elements = append(elements, types.Int64Value(id))
	}
	return types.SetValueMust(types.Int64Type, elements)
}

// TestSecurityProfileSettings checks how the options are taken from the model: null options have the defaults of a new profile, a value that is
// not known yet gives ok = false, the file type ids are a sorted set.
func TestSecurityProfileSettings(t *testing.T) {
	known := func() SecurityProfile {
		return SecurityProfile{SingleSignOn: types.BoolValue(true), Decryption: types.StringValue("enabled"), DoNotDecryptListId: types.Int64Value(701), SafeSearch: types.BoolValue(true),
			FileInspection: types.BoolValue(true), MalwareAnalytics: types.BoolValue(true), BlockedFileTypeIds: int64Set(18, 16, 22)}
	}
	s, ok := known().settings()
	want := securityProfileSettings{SingleSignOn: true, Decryption: "enabled", DoNotDecryptListId: idp(701), SafeSearch: true, FileInspection: true, MalwareAnalytics: true, BlockedFileTypeIds: []int64{16, 18, 22}}
	if !ok || !sameSettings(s, want) {
		t.Errorf("settings() = %+v, %t, want %+v", s, ok, want)
	}

	// null options
	nulls := SecurityProfile{SingleSignOn: types.BoolNull(), Decryption: types.StringNull(), DoNotDecryptListId: types.Int64Null(), SafeSearch: types.BoolNull(),
		FileInspection: types.BoolNull(), MalwareAnalytics: types.BoolNull(), BlockedFileTypeIds: types.SetNull(types.Int64Type)}
	if s, ok := nulls.settings(); !ok || !sameSettings(s, securityProfileSettings{Decryption: securityProfileDecryptionDisabled}) {
		t.Errorf("null options: settings() = %+v, %t, want the defaults", s, ok)
	}

	// unknown values
	unknowns := map[string]func(*SecurityProfile){
		"single_sign_on":         func(d *SecurityProfile) { d.SingleSignOn = types.BoolUnknown() },
		"decryption":             func(d *SecurityProfile) { d.Decryption = types.StringUnknown() },
		"do_not_decrypt_list_id": func(d *SecurityProfile) { d.DoNotDecryptListId = types.Int64Unknown() },
		"safe_search":            func(d *SecurityProfile) { d.SafeSearch = types.BoolUnknown() },
		"file_inspection":        func(d *SecurityProfile) { d.FileInspection = types.BoolUnknown() },
		"malware_analytics":      func(d *SecurityProfile) { d.MalwareAnalytics = types.BoolUnknown() },
		"blocked_file_type_ids":  func(d *SecurityProfile) { d.BlockedFileTypeIds = types.SetUnknown(types.Int64Type) },
		"an unknown element": func(d *SecurityProfile) {
			d.BlockedFileTypeIds = types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(16), types.Int64Unknown()})
		},
	}
	for name, mod := range unknowns {
		d := known()
		mod(&d)
		if _, ok := d.settings(); ok {
			t.Errorf("%s unknown: settings() has ok = true, want false", name)
		}
	}
}

// TestSecurityProfileSettingsToValidate checks that a value that is not known yet cannot cause an error and does not hide an error between
// the values that are known.
func TestSecurityProfileSettingsToValidate(t *testing.T) {
	configured := func(mod func(*SecurityProfile)) SecurityProfile {
		d := SecurityProfile{SingleSignOn: types.BoolNull(), Decryption: types.StringNull(), DoNotDecryptListId: types.Int64Null(), SafeSearch: types.BoolNull(),
			FileInspection: types.BoolNull(), MalwareAnalytics: types.BoolNull(), BlockedFileTypeIds: types.SetNull(types.Int64Type)}
		mod(&d)
		return d
	}
	problems := func(d SecurityProfile) []string {
		var attributes []string
		for _, p := range securityProfileSettingsProblems(d.settingsToValidate()) {
			attributes = append(attributes, p.Attribute)
		}
		return attributes
	}

	tests := []struct {
		name string
		d    SecurityProfile
		want []string
	}{
		{"defaults", configured(func(*SecurityProfile) {}), nil},
		{"SSO with the default Decryption", configured(func(d *SecurityProfile) { d.SingleSignOn = types.BoolValue(true) }), []string{"decryption"}},
		{"SSO with an unknown Decryption", configured(func(d *SecurityProfile) { d.SingleSignOn = types.BoolValue(true); d.Decryption = types.StringUnknown() }), nil},
		{"SSO with SafeSearch unknown", configured(func(d *SecurityProfile) { d.SingleSignOn = types.BoolValue(true); d.SafeSearch = types.BoolUnknown() }), []string{"decryption"}},
		{"SSO with an unknown file type element", configured(func(d *SecurityProfile) {
			d.SingleSignOn = types.BoolValue(true)
			d.BlockedFileTypeIds = types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Unknown()})
		}), []string{"decryption"}},
		{"an unknown SSO with Disable Decryption", configured(func(d *SecurityProfile) {
			d.SingleSignOn = types.BoolUnknown()
			d.Decryption = types.StringValue("disabled")
		}), nil},
		{"a list with the default Decryption", configured(func(d *SecurityProfile) { d.DoNotDecryptListId = types.Int64Value(701) }), []string{"do_not_decrypt_list_id"}},
		{"an unknown list", configured(func(d *SecurityProfile) { d.DoNotDecryptListId = types.Int64Unknown() }), nil},
		{"Malware Analytics without File Inspection", configured(func(d *SecurityProfile) { d.MalwareAnalytics = types.BoolValue(true) }), []string{"malware_analytics"}},
		{"Malware Analytics with an unknown File Inspection", configured(func(d *SecurityProfile) {
			d.MalwareAnalytics = types.BoolValue(true)
			d.FileInspection = types.BoolUnknown()
		}), nil},
		{"a file type id of 0 next to an unknown one", configured(func(d *SecurityProfile) {
			d.BlockedFileTypeIds = types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(0), types.Int64Unknown()})
		}), []string{"blocked_file_type_ids"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := problems(tt.d); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("problems = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestSecurityProfileSetSettings checks how the options are put into the model: the file types are null or an empty set as the model has it when the
// API has none, and the ids of the API win.
func TestSecurityProfileSetSettings(t *testing.T) {
	tests := []struct {
		name  string
		start types.Set
		api   []int64
		want  types.Set
	}{
		{"an empty set stays empty without ids from the API", int64Set(), nil, int64Set()},
		{"null stays null without ids from the API", types.SetNull(types.Int64Type), nil, types.SetNull(types.Int64Type)},
		{"unknown becomes null without ids from the API", types.SetUnknown(types.Int64Type), nil, types.SetNull(types.Int64Type)},
		{"ids of the API win over an empty set", int64Set(), []int64{16, 18}, int64Set(16, 18)},
		{"ids of the API win over null", types.SetNull(types.Int64Type), []int64{16}, int64Set(16)},
		{"no ids from the API empty a set with ids into null", int64Set(16), nil, types.SetNull(types.Int64Type)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := SecurityProfile{BlockedFileTypeIds: tt.start}
			d.setSettings(securityProfileSettings{Decryption: securityProfileDecryptionDisabled, BlockedFileTypeIds: tt.api})
			if !d.BlockedFileTypeIds.Equal(tt.want) {
				t.Errorf("blocked_file_type_ids = %s, want %s", d.BlockedFileTypeIds, tt.want)
			}
		})
	}

	// a list that the settings do not have is null
	d := SecurityProfile{DoNotDecryptListId: types.Int64Value(701), BlockedFileTypeIds: types.SetNull(types.Int64Type)}
	d.setSettings(securityProfileSettings{Decryption: securityProfileDecryptionDisabled})
	if !d.DoNotDecryptListId.IsNull() || d.Decryption.ValueString() != securityProfileDecryptionDisabled {
		t.Errorf("list = %s, decryption = %s, want null and disabled", d.DoNotDecryptListId, d.Decryption)
	}
}
