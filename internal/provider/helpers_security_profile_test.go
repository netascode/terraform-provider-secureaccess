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
	"reflect"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

// These tests cover the logic that is written by hand: how the options are read from what the API stores, which combinations of options the
// Web UI does not offer, and which PUTs change one state into another. The expected PUT bodies are literals. The ids are made up.

func idp(id int64) *int64 { return &id }

func TestSecurityProfileDecryptionMode(t *testing.T) {
	tests := []struct {
		https, blockPage bool
		want             string
	}{
		{false, false, securityProfileDecryptionDisabled},
		{false, true, securityProfileDecryptionEndUserNotificationOnly},
		{true, false, securityProfileDecryptionEnabled},
		{true, true, securityProfileDecryptionEnabled},
	}
	for _, tt := range tests {
		if got := securityProfileDecryptionMode(tt.https, tt.blockPage); got != tt.want {
			t.Errorf("securityProfileDecryptionMode(https %t, block page %t) = %q, want %q", tt.https, tt.blockPage, got, tt.want)
		}
	}
}

func TestSecurityProfileTypeOf(t *testing.T) {
	tests := []struct {
		bundleTypeId int64
		want         string
	}{
		{2, "internet"},
		{5, "private"},
		{1, "unknown"},
		{0, "unknown"},
	}
	for _, tt := range tests {
		if got := securityProfileTypeOf(tt.bundleTypeId); got != tt.want {
			t.Errorf("securityProfileTypeOf(%d) = %q, want %q", tt.bundleTypeId, got, tt.want)
		}
	}
}

// profileBody is the answer of a GET with `optionalFields`: the list of the profile, the policy setting and the file inspection setting as JSON.
func profileBody(list, policy, fileInspection string) string {
	return `{"settingGroupBypassInspectionGroupId":` + list + `,"policySetting":` + policy + `,"fileInspectionSetting":` + fileInspection + `}`
}

const (
	policyOff           = `{"saml":0,"intelligentProxyHttps":false,"swgDisplayBlockPage":0,"safeSearch":false}`
	fileInspectionOff   = `{"fileEngines":false,"tgSandbox":false,"fileTypeControlStatus":false,"fileTypeBlockedForDownload":[],"fileTypeBlockedForUpload":[]}`
	fileInspectionOnAll = `{"fileEngines":true,"tgSandbox":true,"fileTypeControlStatus":true,"fileTypeBlockedForDownload":[22,16,18],"fileTypeBlockedForUpload":[21]}`
)

func TestSecurityProfileStateFromBody(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		wantOK      bool
		wantState   securityProfileState
		wantOptions securityProfileSettings
	}{
		{
			name:        "made in the Web UI: SSO on, Enable Decryption, list None",
			body:        profileBody(`null`, `{"saml":1,"intelligentProxyHttps":true,"swgDisplayBlockPage":0,"safeSearch":false}`, fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{Saml: true, Https: true},
			wantOptions: securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionEnabled},
		},
		{
			name:        "Enable Decryption with a list and SafeSearch",
			body:        profileBody(`701`, `{"saml":0,"intelligentProxyHttps":true,"swgDisplayBlockPage":0,"safeSearch":true}`, fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{Https: true, List: idp(701), SafeSearch: true},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(701), SafeSearch: true},
		},
		{
			name:        "a list with Decryption off is stored but not an option",
			body:        profileBody(`701`, policyOff, fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{List: idp(701)},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionDisabled},
		},
		{
			name:        "End-User Notification Only",
			body:        profileBody(`null`, `{"saml":0,"intelligentProxyHttps":false,"swgDisplayBlockPage":1,"safeSearch":false}`, fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{BlockPage: true},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionEndUserNotificationOnly},
		},
		{
			name:        "SSO alone does not decrypt, so it is read as SSO with Disable Decryption",
			body:        profileBody(`null`, `{"saml":1,"intelligentProxyHttps":false,"swgDisplayBlockPage":0,"safeSearch":false}`, fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{Saml: true},
			wantOptions: securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionDisabled},
		},
		{
			name:        "the id 0 is not a list",
			body:        profileBody(`0`, `{"saml":0,"intelligentProxyHttps":true,"swgDisplayBlockPage":0,"safeSearch":false}`, fileInspectionOff),
			wantOK:      true,
			wantState:   securityProfileState{Https: true},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionEnabled},
		},
		{
			name:        "File Inspection, Malware Analytics and File Type Blocking: the ids are sorted, the upload list is not read",
			body:        profileBody(`null`, policyOff, fileInspectionOnAll),
			wantOK:      true,
			wantState:   securityProfileState{FileEngines: true, TgSandbox: true, FileTypeControl: true, BlockedDownload: []int64{16, 18, 22}},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionDisabled, FileInspection: true, MalwareAnalytics: true, BlockedFileTypeIds: []int64{16, 18, 22}},
		},
		{
			name:        "ids that the API keeps with File Type Blocking off are not an option",
			body:        profileBody(`null`, policyOff, `{"fileEngines":true,"tgSandbox":false,"fileTypeControlStatus":false,"fileTypeBlockedForDownload":[16],"fileTypeBlockedForUpload":[]}`),
			wantOK:      true,
			wantState:   securityProfileState{FileEngines: true, BlockedDownload: []int64{16}},
			wantOptions: securityProfileSettings{Decryption: securityProfileDecryptionDisabled, FileInspection: true},
		},
		{name: "no policy setting", body: `{"settingGroupBypassInspectionGroupId":null,"fileInspectionSetting":` + fileInspectionOff + `}`},
		{name: "no file inspection setting", body: `{"settingGroupBypassInspectionGroupId":null,"policySetting":` + policyOff + `}`},
		{name: "a policy setting without swgDisplayBlockPage", body: profileBody(`null`, `{"saml":0,"intelligentProxyHttps":false,"safeSearch":false}`, fileInspectionOff)},
		{name: "a policy setting without safeSearch", body: profileBody(`null`, `{"saml":0,"intelligentProxyHttps":false,"swgDisplayBlockPage":0}`, fileInspectionOff)},
		{name: "a policy setting without saml", body: profileBody(`null`, `{"intelligentProxyHttps":false,"swgDisplayBlockPage":0,"safeSearch":false}`, fileInspectionOff)},
		{name: "a policy setting without intelligentProxyHttps", body: profileBody(`null`, `{"saml":0,"swgDisplayBlockPage":0,"safeSearch":false}`, fileInspectionOff)},
		{name: "a file inspection setting without tgSandbox", body: profileBody(`null`, policyOff, `{"fileEngines":false,"fileTypeControlStatus":false}`)},
		{name: "a file inspection setting without fileEngines", body: profileBody(`null`, policyOff, `{"tgSandbox":false,"fileTypeControlStatus":false}`)},
		{name: "a file inspection setting without fileTypeControlStatus", body: profileBody(`null`, policyOff, `{"fileEngines":false,"tgSandbox":false}`)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st, ok := securityProfileStateFromBody(gjson.Parse(tt.body))
			if ok != tt.wantOK {
				t.Fatalf("ok = %t, want %t", ok, tt.wantOK)
			}
			if !ok {
				return
			}
			if !reflect.DeepEqual(st, tt.wantState) {
				t.Errorf("state = %+v, want %+v", st, tt.wantState)
			}
			if got := st.options(); !sameSettings(got, tt.wantOptions) {
				t.Errorf("options = %+v, want %+v", got, tt.wantOptions)
			}
		})
	}
}

func TestSecurityProfileSettingsProblems(t *testing.T) {
	tests := []struct {
		name string
		s    securityProfileSettings
		want []string // attributes
	}{
		{"defaults", securityProfileSettings{Decryption: securityProfileDecryptionDisabled}, nil},
		{"SSO with Enable Decryption", securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionEnabled}, nil},
		{"SSO with Disable Decryption", securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionDisabled}, []string{"decryption"}},
		{"SSO with End-User Notification Only", securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionEndUserNotificationOnly}, []string{"decryption"}},
		{"a list with Enable Decryption", securityProfileSettings{Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(701)}, nil},
		{"a list with Disable Decryption", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, DoNotDecryptListId: idp(701)}, []string{"do_not_decrypt_list_id"}},
		{"the list 0", securityProfileSettings{Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(0)}, []string{"do_not_decrypt_list_id"}},
		{"Malware Analytics with File Inspection", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, FileInspection: true, MalwareAnalytics: true}, nil},
		{"Malware Analytics without File Inspection", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, MalwareAnalytics: true}, []string{"malware_analytics"}},
		{"file types", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, BlockedFileTypeIds: []int64{16, 18}}, nil},
		{"the file type id 0", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, BlockedFileTypeIds: []int64{16, 0}}, []string{"blocked_file_type_ids"}},
		{"SSO and a list with Disable Decryption", securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionDisabled, DoNotDecryptListId: idp(701)}, []string{"decryption", "do_not_decrypt_list_id"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, p := range securityProfileSettingsProblems(tt.s) {
				got = append(got, p.Attribute)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("attributes with a problem = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPlanSecurityProfileSettings(t *testing.T) {
	const (
		list701      = `{"settingGroupBypassInspectionGroupId":701}`
		list702      = `{"settingGroupBypassInspectionGroupId":702}`
		listNull     = `{"settingGroupBypassInspectionGroupId":null}`
		list0        = `{"settingGroupBypassInspectionGroupId":0}`
		blockOn      = `{"swgDisplayBlockPage":1}`
		blockOff     = `{"swgDisplayBlockPage":0}`
		samlOn       = `{"saml":1}`
		samlOff      = `{"saml":0}`
		safeOn       = `{"safeSearch":true}`
		safeOff      = `{"safeSearch":false}`
		samlList701  = `{"saml":1,"settingGroupBypassInspectionGroupId":701}`
		samlList0    = `{"saml":1,"settingGroupBypassInspectionGroupId":0}`
		safeList701  = `{"safeSearch":true,"settingGroupBypassInspectionGroupId":701}`
		safeList0    = `{"safeSearch":true,"settingGroupBypassInspectionGroupId":0}`
		safeSamlOff  = `{"safeSearch":true,"saml":0}`
		enabled      = securityProfileDecryptionEnabled
		notification = securityProfileDecryptionEndUserNotificationOnly
		disabled     = securityProfileDecryptionDisabled
	)
	off := securityProfileState{}
	offStaleList := securityProfileState{List: idp(701)}
	notificationOnly := securityProfileState{BlockPage: true}
	enabledNone := securityProfileState{Https: true}
	enabledList := securityProfileState{Https: true, List: idp(701)}
	ssoEnabledNone := securityProfileState{Saml: true, Https: true}
	ssoEnabledList := securityProfileState{Saml: true, Https: true, List: idp(701)}
	ssoOnly := securityProfileState{Saml: true}

	// rejected marks the one request whose 403 is accepted (the list id 0 that switches Decryption on without a list)
	tests := []struct {
		name         string
		cur          securityProfileState
		want         securityProfileSettings
		bodies       []string
		rejectedStep int // index of the step with ExpectRejected, -1 for none
	}{
		{"nothing to do", off, securityProfileSettings{Decryption: disabled}, nil, -1},
		{"nothing to do with Enable Decryption", enabledList, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701)}, nil, -1},
		{"nothing to do with SSO", ssoEnabledNone, securityProfileSettings{SingleSignOn: true, Decryption: enabled}, nil, -1},

		// Decryption
		{"off to Enable Decryption with a list", off, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{list701}, -1},
		{"off to Enable Decryption with the list None", off, securityProfileSettings{Decryption: enabled}, []string{list0}, 0},
		{"off with a stored list to Enable Decryption with the list None", offStaleList, securityProfileSettings{Decryption: enabled}, []string{list0, listNull}, 0},
		{"End-User Notification Only to Enable Decryption with the list None", notificationOnly, securityProfileSettings{Decryption: enabled}, []string{list0}, 0},
		{"End-User Notification Only to Enable Decryption with a list", notificationOnly, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{list701}, -1},
		{"Enable Decryption: None to a list", enabledNone, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{list701}, -1},
		{"Enable Decryption: a list to another list", enabledList, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(702)}, []string{list702}, -1},
		{"Enable Decryption: a list to None", enabledList, securityProfileSettings{Decryption: enabled}, []string{listNull}, -1},
		{"Enable Decryption to End-User Notification Only", enabledNone, securityProfileSettings{Decryption: notification}, []string{blockOn}, -1},
		{"Enable Decryption with a list to End-User Notification Only", enabledList, securityProfileSettings{Decryption: notification}, []string{blockOn}, -1},
		{"Enable Decryption to Disable Decryption takes two requests", enabledList, securityProfileSettings{Decryption: disabled}, []string{blockOn, blockOff}, -1},
		{"End-User Notification Only to Disable Decryption", notificationOnly, securityProfileSettings{Decryption: disabled}, []string{blockOff}, -1},
		{"Disable Decryption to End-User Notification Only", off, securityProfileSettings{Decryption: notification}, []string{blockOn}, -1},
		{"nothing to do with End-User Notification Only", notificationOnly, securityProfileSettings{Decryption: notification}, nil, -1},

		// Single Sign-On
		{"SSO with Enable Decryption and a list is one request", off, securityProfileSettings{SingleSignOn: true, Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{samlList701}, -1},
		{"SSO with Enable Decryption and the list None is one request", off, securityProfileSettings{SingleSignOn: true, Decryption: enabled}, []string{samlList0}, 0},
		{"SSO on when Decryption is enabled already", enabledNone, securityProfileSettings{SingleSignOn: true, Decryption: enabled}, []string{samlOn}, -1},
		{"SSO on with a new list when Decryption is enabled already is one request", enabledNone, securityProfileSettings{SingleSignOn: true, Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{samlList701}, -1},
		{"SSO off, Decryption stays enabled", ssoEnabledList, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{samlOff}, -1},
		{"SSO off before Decryption is switched off", ssoEnabledList, securityProfileSettings{Decryption: disabled}, []string{samlOff, blockOn, blockOff}, -1},
		{"SSO off before End-User Notification Only", ssoEnabledNone, securityProfileSettings{Decryption: notification}, []string{samlOff, blockOn}, -1},
		{"SSO alone is cleared without a request for Decryption", ssoOnly, securityProfileSettings{Decryption: disabled}, []string{samlOff}, -1},
		{"SSO alone with Enable Decryption and the list None switches Decryption on", ssoOnly, securityProfileSettings{SingleSignOn: true, Decryption: enabled}, []string{list0}, 0},
		{"SSO alone with Enable Decryption and a list", ssoOnly, securityProfileSettings{SingleSignOn: true, Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{list701}, -1},

		// SafeSearch
		{"SafeSearch on", off, securityProfileSettings{Decryption: disabled, SafeSearch: true}, []string{safeOn}, -1},
		{"SafeSearch off", securityProfileState{SafeSearch: true}, securityProfileSettings{Decryption: disabled}, []string{safeOff}, -1},
		{"SafeSearch goes with a list", off, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701), SafeSearch: true}, []string{safeList701}, -1},
		{"SafeSearch goes with the list 0", off, securityProfileSettings{Decryption: enabled, SafeSearch: true}, []string{safeList0}, 0},
		{"SafeSearch goes with SSO alone", enabledNone, securityProfileSettings{SingleSignOn: true, Decryption: enabled, SafeSearch: true}, []string{`{"safeSearch":true,"saml":1}`}, -1},
		{"SafeSearch goes with SSO off", ssoEnabledNone, securityProfileSettings{Decryption: enabled, SafeSearch: true}, []string{safeSamlOff}, -1},
		{"SafeSearch has its own request next to SSO and a list", off, securityProfileSettings{SingleSignOn: true, Decryption: enabled, DoNotDecryptListId: idp(701), SafeSearch: true}, []string{samlList701, safeOn}, -1},
		{"SafeSearch has its own request next to the block page", off, securityProfileSettings{Decryption: notification, SafeSearch: true}, []string{blockOn, safeOn}, -1},
		{"the list None is never merged with SafeSearch", enabledList, securityProfileSettings{Decryption: enabled, SafeSearch: true}, []string{listNull, safeOn}, -1},
		{"the list None is never merged with SSO", enabledList, securityProfileSettings{SingleSignOn: true, Decryption: enabled}, []string{listNull, samlOn}, -1},
		{"SafeSearch off goes with a new list", securityProfileState{Https: true, SafeSearch: true}, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{`{"safeSearch":false,"settingGroupBypassInspectionGroupId":701}`}, -1},
		{"Decryption on with the block page on is handled like off: None", securityProfileState{Https: true, BlockPage: true}, securityProfileSettings{Decryption: enabled}, []string{list0}, 0},
		{"Decryption on with the block page on is handled like off: a list and SSO", securityProfileState{Https: true, BlockPage: true}, securityProfileSettings{SingleSignOn: true, Decryption: enabled, DoNotDecryptListId: idp(701)}, []string{samlList701}, -1},
		{"Decryption on with the block page on to End-User Notification Only", securityProfileState{Https: true, BlockPage: true}, securityProfileSettings{Decryption: notification}, []string{blockOn}, -1},
		{"SafeSearch goes with the request that switches Decryption on, SSO is on already", ssoOnly, securityProfileSettings{SingleSignOn: true, Decryption: enabled, SafeSearch: true}, []string{safeList0}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps, err := planSecurityProfileSettings(tt.cur, tt.want, allSecurityProfileOptions)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			var bodies []string
			rejected := -1
			for i, s := range steps {
				bodies = append(bodies, s.Body)
				if s.ExpectRejected {
					if rejected != -1 {
						t.Errorf("more than one step is marked ExpectRejected")
					}
					rejected = i
				}
			}
			if !reflect.DeepEqual(bodies, tt.bodies) {
				t.Errorf("bodies = %v, want %v", bodies, tt.bodies)
			}
			if rejected != tt.rejectedStep {
				t.Errorf("ExpectRejected is on step %d, want %d", rejected, tt.rejectedStep)
			}
		})
	}
}

func TestPlanSecurityProfileSettingsFileInspection(t *testing.T) {
	disabled := securityProfileDecryptionDisabled
	enabled := securityProfileDecryptionEnabled
	fileInspectionOn := securityProfileState{FileEngines: true}
	allOn := securityProfileState{FileEngines: true, TgSandbox: true, FileTypeControl: true, BlockedDownload: []int64{16, 18}}
	tests := []struct {
		name   string
		cur    securityProfileState
		want   securityProfileSettings
		bodies []string
	}{
		{"nothing to do", fileInspectionOn, securityProfileSettings{Decryption: disabled, FileInspection: true}, nil},
		{"File Inspection on", securityProfileState{}, securityProfileSettings{Decryption: disabled, FileInspection: true}, []string{`{"fileEngines":true,"tgSandbox":false}`}},
		{"Malware Analytics on is sent with File Inspection", fileInspectionOn, securityProfileSettings{Decryption: disabled, FileInspection: true, MalwareAnalytics: true}, []string{`{"fileEngines":true,"tgSandbox":true}`}},
		{"File Inspection off is sent with Malware Analytics off", securityProfileState{FileEngines: true, TgSandbox: true}, securityProfileSettings{Decryption: disabled}, []string{`{"fileEngines":false,"tgSandbox":false}`}},
		{"File Inspection and Malware Analytics on together", securityProfileState{}, securityProfileSettings{Decryption: disabled, FileInspection: true, MalwareAnalytics: true}, []string{`{"fileEngines":true,"tgSandbox":true}`}},
		{"File Type Blocking on", securityProfileState{}, securityProfileSettings{Decryption: disabled, BlockedFileTypeIds: []int64{18, 16}}, []string{`{"fileTypeBlockedForDownload":[16,18],"fileTypeControlStatus":true}`}},
		{"the ids are a set", securityProfileState{}, securityProfileSettings{Decryption: disabled, BlockedFileTypeIds: []int64{16, 16, 18}}, []string{`{"fileTypeBlockedForDownload":[16,18],"fileTypeControlStatus":true}`}},
		{"File Type Blocking: other ids", allOn, securityProfileSettings{Decryption: disabled, FileInspection: true, MalwareAnalytics: true, BlockedFileTypeIds: []int64{16, 22}}, []string{`{"fileTypeBlockedForDownload":[16,22],"fileTypeControlStatus":true}`}},
		{"File Type Blocking: the same ids in another order", allOn, securityProfileSettings{Decryption: disabled, FileInspection: true, MalwareAnalytics: true, BlockedFileTypeIds: []int64{18, 16}}, nil},
		{"File Type Blocking off empties both lists", allOn, securityProfileSettings{Decryption: disabled, FileInspection: true, MalwareAnalytics: true}, []string{`{"fileTypeBlockedForDownload":[],"fileTypeBlockedForUpload":[],"fileTypeControlStatus":false}`}},
		{"ids that the API keeps with File Type Blocking off are left alone", securityProfileState{FileEngines: true, BlockedDownload: []int64{16}}, securityProfileSettings{Decryption: disabled, FileInspection: true}, nil},
		{"an upload list alone is not an option and is left alone", securityProfileState{FileTypeControl: true}, securityProfileSettings{Decryption: disabled, SafeSearch: true}, []string{`{"safeSearch":true}`}},
		{"File Type Blocking on with the ids that the API kept", securityProfileState{BlockedDownload: []int64{16}}, securityProfileSettings{Decryption: disabled, BlockedFileTypeIds: []int64{16}}, []string{`{"fileTypeBlockedForDownload":[16],"fileTypeControlStatus":true}`}},
		{"all the file inspection keys in one request", securityProfileState{}, securityProfileSettings{Decryption: disabled, FileInspection: true, MalwareAnalytics: true, BlockedFileTypeIds: []int64{16}},
			[]string{`{"fileEngines":true,"fileTypeBlockedForDownload":[16],"fileTypeControlStatus":true,"tgSandbox":true}`}},
		{"the file inspection request is last", securityProfileState{}, securityProfileSettings{Decryption: enabled, DoNotDecryptListId: idp(701), SafeSearch: true, FileInspection: true},
			[]string{`{"safeSearch":true,"settingGroupBypassInspectionGroupId":701}`, `{"fileEngines":true,"tgSandbox":false}`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps, err := planSecurityProfileSettings(tt.cur, tt.want, allSecurityProfileOptions)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			var bodies []string
			for _, s := range steps {
				bodies = append(bodies, s.Body)
				if s.ExpectRejected {
					t.Errorf("step %s is marked ExpectRejected", s.Body)
				}
			}
			if !reflect.DeepEqual(bodies, tt.bodies) {
				t.Errorf("bodies = %v, want %v", bodies, tt.bodies)
			}
		})
	}
}

func TestPlanSecurityProfileSettingsRefusesWhatTheWebUiLocks(t *testing.T) {
	_, err := planSecurityProfileSettings(securityProfileState{}, securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionDisabled}, allSecurityProfileOptions)
	if err == nil || !strings.Contains(err.Error(), "Decryption must be enabled for SSO enforcement") {
		t.Errorf("SSO with Disable Decryption: error = %v", err)
	}
	_, err = planSecurityProfileSettings(securityProfileState{}, securityProfileSettings{Decryption: securityProfileDecryptionEndUserNotificationOnly, DoNotDecryptListId: idp(701)}, allSecurityProfileOptions)
	if err == nil || !strings.Contains(err.Error(), "only exists with Enable Decryption") {
		t.Errorf("a list with End-User Notification Only: error = %v", err)
	}
}

// TestPlanSecurityProfileSettingsUnmanaged checks the options that the configuration does not manage: nothing is written for them, they have the
// stored value in the rules between options, and only a rule that involves an option that is managed can refuse the plan.
func TestPlanSecurityProfileSettingsUnmanaged(t *testing.T) {
	storedEverything := securityProfileState{Saml: true, Https: true, List: idp(701), SafeSearch: true, FileEngines: true, TgSandbox: true, FileTypeControl: true, BlockedDownload: []int64{16}}
	ssoOnly := securityProfileState{Saml: true}
	enabledNone := securityProfileState{Https: true}
	enabledList := securityProfileState{Https: true, List: idp(701)}
	ssoEnabledNone := securityProfileState{Saml: true, Https: true}
	sandboxOnly := securityProfileState{TgSandbox: true}

	tests := []struct {
		name    string
		cur     securityProfileState
		want    securityProfileSettings
		managed securityProfileManaged
		bodies  []string
		wantErr string
	}{
		{"nothing is managed, nothing is written", storedEverything, securityProfileSettings{}, securityProfileManaged{}, nil, ""},
		{"a stored combination that the configuration does not touch is no error", ssoOnly, securityProfileSettings{SafeSearch: true}, securityProfileManaged{SafeSearch: true}, []string{`{"safeSearch":true}`}, ""},

		// the rules between options use the stored value of the one that is not managed
		{"SSO on with a stored Enable Decryption", enabledNone, securityProfileSettings{SingleSignOn: true}, securityProfileManaged{SingleSignOn: true}, []string{`{"saml":1}`}, ""},
		{"SSO on with a stored Disable Decryption is refused", securityProfileState{}, securityProfileSettings{SingleSignOn: true}, securityProfileManaged{SingleSignOn: true}, nil, "Decryption must be enabled for SSO"},
		{"Disable Decryption with a stored SSO is refused", ssoEnabledNone, securityProfileSettings{Decryption: securityProfileDecryptionDisabled}, securityProfileManaged{Decryption: true}, nil, "Decryption must be enabled for SSO"},
		{"a list with a stored Enable Decryption", enabledList, securityProfileSettings{DoNotDecryptListId: idp(702)}, securityProfileManaged{List: true}, []string{`{"settingGroupBypassInspectionGroupId":702}`}, ""},
		{"a list with a stored Disable Decryption is refused", securityProfileState{}, securityProfileSettings{DoNotDecryptListId: idp(701)}, securityProfileManaged{List: true}, nil, "only exists with Enable Decryption"},
		{"Enable Decryption without a list is the list None", enabledList, securityProfileSettings{Decryption: securityProfileDecryptionEnabled}, securityProfileManaged{Decryption: true, List: true}, []string{`{"settingGroupBypassInspectionGroupId":null}`}, ""},
		{"SafeSearch is left alone next to a Decryption change", securityProfileState{SafeSearch: true}, securityProfileSettings{Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(701)}, securityProfileManaged{Decryption: true, List: true}, []string{`{"settingGroupBypassInspectionGroupId":701}`}, ""},

		// File Inspection and Malware Analytics are sent together, the one that is not managed with its stored value
		{"File Inspection on, Malware Analytics stored on", sandboxOnly, securityProfileSettings{FileInspection: true}, securityProfileManaged{FileInspection: true}, []string{`{"fileEngines":true,"tgSandbox":true}`}, ""},
		{"File Inspection off with a stored Malware Analytics is refused", securityProfileState{FileEngines: true, TgSandbox: true}, securityProfileSettings{}, securityProfileManaged{FileInspection: true}, nil, "requires File Inspection"},
		{"Malware Analytics on with a stored File Inspection off is refused", securityProfileState{}, securityProfileSettings{MalwareAnalytics: true}, securityProfileManaged{MalwareAnalytics: true}, nil, "requires File Inspection"},
		{"Malware Analytics on with a stored File Inspection on", securityProfileState{FileEngines: true}, securityProfileSettings{MalwareAnalytics: true}, securityProfileManaged{MalwareAnalytics: true}, []string{`{"fileEngines":true,"tgSandbox":true}`}, ""},
		{"file types that are not managed are left alone", securityProfileState{FileTypeControl: true, BlockedDownload: []int64{16}}, securityProfileSettings{FileInspection: true}, securityProfileManaged{FileInspection: true}, []string{`{"fileEngines":true,"tgSandbox":false}`}, ""},
		{"no file types with File Inspection not managed", securityProfileState{FileEngines: true, FileTypeControl: true, BlockedDownload: []int64{16}}, securityProfileSettings{}, securityProfileManaged{BlockedFileTypeIds: true},
			[]string{`{"fileTypeBlockedForDownload":[],"fileTypeBlockedForUpload":[],"fileTypeControlStatus":false}`}, ""},

		// Decryption is managed without a list: the list is not managed, a stored list goes with the mode and is no error
		{"Disable Decryption from Enable Decryption with a stored list", enabledList, securityProfileSettings{Decryption: securityProfileDecryptionDisabled}, securityProfileManaged{Decryption: true},
			[]string{`{"swgDisplayBlockPage":1}`, `{"swgDisplayBlockPage":0}`}, ""},
		{"End-User Notification Only from Enable Decryption with a stored list", enabledList, securityProfileSettings{Decryption: securityProfileDecryptionEndUserNotificationOnly}, securityProfileManaged{Decryption: true},
			[]string{`{"swgDisplayBlockPage":1}`}, ""},
		{"Disable Decryption from Enable Decryption", enabledNone, securityProfileSettings{Decryption: securityProfileDecryptionDisabled}, securityProfileManaged{Decryption: true},
			[]string{`{"swgDisplayBlockPage":1}`, `{"swgDisplayBlockPage":0}`}, ""},
		{"End-User Notification Only from Disable Decryption", securityProfileState{}, securityProfileSettings{Decryption: securityProfileDecryptionEndUserNotificationOnly}, securityProfileManaged{Decryption: true},
			[]string{`{"swgDisplayBlockPage":1}`}, ""},
		{"Disable Decryption from End-User Notification Only", securityProfileState{BlockPage: true}, securityProfileSettings{Decryption: securityProfileDecryptionDisabled}, securityProfileManaged{Decryption: true},
			[]string{`{"swgDisplayBlockPage":0}`}, ""},

		// what the configuration does not manage is not touched, whatever is stored
		{"Decryption that is not managed is left alone, also with the stored block page and Decryption both on", securityProfileState{Https: true, BlockPage: true}, securityProfileSettings{SafeSearch: true}, securityProfileManaged{SafeSearch: true},
			[]string{`{"safeSearch":true}`}, ""},
		{"a stored Malware Analytics without File Inspection that is not touched is no error", sandboxOnly, securityProfileSettings{SafeSearch: true}, securityProfileManaged{SafeSearch: true},
			[]string{`{"safeSearch":true}`}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps, err := planSecurityProfileSettings(tt.cur, tt.want, tt.managed)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want one with %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			var bodies []string
			for _, s := range steps {
				bodies = append(bodies, s.Body)
			}
			if !reflect.DeepEqual(bodies, tt.bodies) {
				t.Errorf("bodies = %v, want %v", bodies, tt.bodies)
			}
		})
	}
}

func TestSecurityProfileStateMismatches(t *testing.T) {
	enabledNone := securityProfileSettings{Decryption: securityProfileDecryptionEnabled}
	tests := []struct {
		name string
		want securityProfileSettings
		got  securityProfileState
		n    int // number of differences
	}{
		{"as wanted", enabledNone, securityProfileState{Https: true}, 0},
		{"as wanted with a stale list that is not an option", securityProfileSettings{Decryption: securityProfileDecryptionDisabled}, securityProfileState{List: idp(701)}, 0},
		{"Enable Decryption needs intelligentProxyHttps, SSO alone does not decrypt", enabledNone, securityProfileState{Saml: true}, 2},
		{"Disable Decryption but the API has Enable Decryption", securityProfileSettings{Decryption: securityProfileDecryptionDisabled}, securityProfileState{Https: true}, 1},
		{"a different list", securityProfileSettings{Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(701)}, securityProfileState{Https: true, List: idp(702)}, 1},
		{"SSO is not on", securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionEnabled}, securityProfileState{Https: true}, 1},
		{"SafeSearch is not on", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, SafeSearch: true}, securityProfileState{}, 1},
		{"File Inspection is not on", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, FileInspection: true}, securityProfileState{}, 1},
		{"Malware Analytics is not on", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, FileInspection: true, MalwareAnalytics: true}, securityProfileState{FileEngines: true}, 1},
		{"the file types as wanted", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, BlockedFileTypeIds: []int64{18, 16}}, securityProfileState{FileTypeControl: true, BlockedDownload: []int64{16, 18}}, 0},
		{"other file types", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, BlockedFileTypeIds: []int64{16}}, securityProfileState{FileTypeControl: true, BlockedDownload: []int64{17}}, 1},
		{"File Type Blocking is off in the API", securityProfileSettings{Decryption: securityProfileDecryptionDisabled, BlockedFileTypeIds: []int64{16}}, securityProfileState{BlockedDownload: []int64{16}}, 1},
		{"a Decryption that the API did not switch off is one difference, the list is only compared with Enable Decryption", securityProfileSettings{Decryption: securityProfileDecryptionDisabled}, securityProfileState{Https: true, List: idp(701)}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := securityProfileStateMismatches(tt.want, tt.got, allSecurityProfileOptions); len(got) != tt.n {
				t.Errorf("%d differences %v, want %d", len(got), got, tt.n)
			}
		})
	}
}

// TestSecurityProfileStateMismatchesUnmanaged checks that only the options that the configuration manages can differ.
func TestSecurityProfileStateMismatchesUnmanaged(t *testing.T) {
	stored := securityProfileState{Saml: true, Https: true, List: idp(701), SafeSearch: true, FileEngines: true, TgSandbox: true, FileTypeControl: true, BlockedDownload: []int64{16}}
	tests := []struct {
		name    string
		want    securityProfileSettings
		managed securityProfileManaged
		n       int
	}{
		{"nothing is managed", securityProfileSettings{}, securityProfileManaged{}, 0},
		{"SafeSearch is managed and differs", securityProfileSettings{}, securityProfileManaged{SafeSearch: true}, 1},
		{"SafeSearch is managed and as wanted", securityProfileSettings{SafeSearch: true}, securityProfileManaged{SafeSearch: true}, 0},
		{"the list with the stored Enable Decryption differs", securityProfileSettings{DoNotDecryptListId: idp(702)}, securityProfileManaged{List: true}, 1},
		{"the list with the stored Enable Decryption as wanted", securityProfileSettings{DoNotDecryptListId: idp(701)}, securityProfileManaged{List: true}, 0},
		{"the file types are managed and differ", securityProfileSettings{BlockedFileTypeIds: []int64{17}}, securityProfileManaged{BlockedFileTypeIds: true}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := securityProfileStateMismatches(tt.want, stored, tt.managed); len(got) != tt.n {
				t.Errorf("%d differences %v, want %d", len(got), got, tt.n)
			}
		})
	}
}

func TestSameSettings(t *testing.T) {
	base := securityProfileSettings{SingleSignOn: true, Decryption: securityProfileDecryptionEnabled, DoNotDecryptListId: idp(701), SafeSearch: true, FileInspection: true, MalwareAnalytics: true, BlockedFileTypeIds: []int64{16, 18}}
	same := func(mod func(*securityProfileSettings)) securityProfileSettings {
		c := base
		c.BlockedFileTypeIds = []int64{16, 18}
		mod(&c)
		return c
	}

	equal := []struct {
		name string
		s    securityProfileSettings
	}{
		{"the same", same(func(*securityProfileSettings) {})},
		{"the same list id as another pointer", same(func(c *securityProfileSettings) { c.DoNotDecryptListId = idp(701) })},
		{"the ids in another order", same(func(c *securityProfileSettings) { c.BlockedFileTypeIds = []int64{18, 16} })},
		{"the ids with a duplicate", same(func(c *securityProfileSettings) { c.BlockedFileTypeIds = []int64{16, 16, 18} })},
	}
	for _, tt := range equal {
		if !sameSettings(base, tt.s) {
			t.Errorf("%s: sameSettings = false, want true", tt.name)
		}
	}

	different := []struct {
		name string
		s    securityProfileSettings
	}{
		{"Single Sign-On", same(func(c *securityProfileSettings) { c.SingleSignOn = false })},
		{"Decryption", same(func(c *securityProfileSettings) { c.Decryption = securityProfileDecryptionDisabled })},
		{"another list", same(func(c *securityProfileSettings) { c.DoNotDecryptListId = idp(702) })},
		{"no list", same(func(c *securityProfileSettings) { c.DoNotDecryptListId = nil })},
		{"SafeSearch", same(func(c *securityProfileSettings) { c.SafeSearch = false })},
		{"File Inspection", same(func(c *securityProfileSettings) { c.FileInspection = false })},
		{"Malware Analytics", same(func(c *securityProfileSettings) { c.MalwareAnalytics = false })},
		{"other file types", same(func(c *securityProfileSettings) { c.BlockedFileTypeIds = []int64{16, 22} })},
		{"fewer file types", same(func(c *securityProfileSettings) { c.BlockedFileTypeIds = []int64{16} })},
		{"no file types", same(func(c *securityProfileSettings) { c.BlockedFileTypeIds = nil })},
	}
	for _, tt := range different {
		if sameSettings(base, tt.s) {
			t.Errorf("%s: sameSettings = true, want false", tt.name)
		}
	}
}

// TestSecurityProfileStepCarriesListId checks which steps can trigger the restore of the options after a 403: only a step that sets a list id
// (above 0). The list 0 request is rejected on purpose, and a step without the list never is.
func TestSecurityProfileStepCarriesListId(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{"a list id", `{"settingGroupBypassInspectionGroupId":701}`, true},
		{"a list id with SSO", `{"saml":1,"settingGroupBypassInspectionGroupId":701}`, true},
		{"a list id with SafeSearch", `{"safeSearch":true,"settingGroupBypassInspectionGroupId":701}`, true},
		{"the list None", `{"settingGroupBypassInspectionGroupId":null}`, false},
		{"the list 0 that is rejected on purpose", `{"settingGroupBypassInspectionGroupId":0}`, false},
		{"the list 0 with SSO", `{"saml":1,"settingGroupBypassInspectionGroupId":0}`, false},
		{"no list", `{"swgDisplayBlockPage":1}`, false},
		{"an empty body", `{}`, false},
		{"a list id as a string", `{"settingGroupBypassInspectionGroupId":"701"}`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (securityProfileStep{Body: tt.body}).carriesListId(); got != tt.want {
				t.Errorf("carriesListId() of %s = %t, want %t", tt.body, got, tt.want)
			}
		})
	}
}
