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

// Section below is generated&owned by "gen/generator.go". //template:begin imports
import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc

func TestAccSecureAccessSecurityProfile(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_security_profile.test", "name", "my_security_profile"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_security_profile.test", "safe_search", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("secureaccess_security_profile.test", "file_inspection", "true"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccSecureAccessSecurityProfilePrerequisitesConfig + testAccSecureAccessSecurityProfileConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccSecureAccessSecurityProfilePrerequisitesConfig + testAccSecureAccessSecurityProfileConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName: "secureaccess_security_profile.test",
		ImportState:  true,
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// End of section. //template:end testAcc

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites

const testAccSecureAccessSecurityProfilePrerequisitesConfig = `
data "secureaccess_threat_category" "test" {
  name = "Default Web Settings"
}

data "secureaccess_notification_page" "test" {
  name = "Default Settings"
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal

func testAccSecureAccessSecurityProfileConfig_minimum() string {
	config := `resource "secureaccess_security_profile" "test" {` + "\n"
	config += `	name = "my_security_profile"` + "\n"
	config += `	type = "internet"` + "\n"
	config += `	threat_category_id = data.secureaccess_threat_category.test.id` + "\n"
	config += `	notification_page_id = data.secureaccess_notification_page.test.id` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccSecureAccessSecurityProfileConfig_all() string {
	config := `resource "secureaccess_security_profile" "test" {` + "\n"
	config += `	name = "my_security_profile"` + "\n"
	config += `	type = "internet"` + "\n"
	config += `	threat_category_id = data.secureaccess_threat_category.test.id` + "\n"
	config += `	notification_page_id = data.secureaccess_notification_page.test.id` + "\n"
	config += `	single_sign_on = false` + "\n"
	config += `	decryption = "end_user_notification_only"` + "\n"
	config += `	safe_search = true` + "\n"
	config += `	file_inspection = true` + "\n"
	config += `	blocked_file_type_ids = [16, 18]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

// Manual tests: change the options of a Security Profile step by step through the Decryption modes, Single Sign-On, SafeSearch, File Inspection,
// Malware Analytics and File Type Blocking, not covered by the generated tests. The API stores the options in several places and some changes
// need more than one request, so every step checks the options, and the plan after each apply must be empty.

// testAccSecureAccessSecurityProfileOptions is the configuration of one step. An empty field is the value of a new Security Profile: Disable
// Decryption, everything off, no file types and no Do Not Decrypt list.
type testAccSecureAccessSecurityProfileOptions struct {
	decryption       string
	singleSignOn     string
	safeSearch       string
	fileInspection   string
	malwareAnalytics string
	fileTypes        string // list of IDs, for example [16, 18]
	fileTypeCount    string // number of IDs in fileTypes
	list             string // expression of the Do Not Decrypt list, empty for none
	listId           string // value of the expression, to check
}

func (o testAccSecureAccessSecurityProfileOptions) orDefault(value, def string) string {
	if value == "" {
		return def
	}
	return value
}

func (o testAccSecureAccessSecurityProfileOptions) config(prerequisites string) string {
	config := `resource "secureaccess_security_profile" "test" {` + "\n"
	config += `  name = "my_security_profile_seq"` + "\n"
	config += `  type = "internet"` + "\n"
	config += `  threat_category_id = data.secureaccess_threat_category.test.id` + "\n"
	config += `  notification_page_id = data.secureaccess_notification_page.test.id` + "\n"
	config += `  decryption = "` + o.orDefault(o.decryption, "disabled") + `"` + "\n"
	config += `  single_sign_on = ` + o.orDefault(o.singleSignOn, "false") + "\n"
	config += `  safe_search = ` + o.orDefault(o.safeSearch, "false") + "\n"
	config += `  file_inspection = ` + o.orDefault(o.fileInspection, "false") + "\n"
	config += `  malware_analytics = ` + o.orDefault(o.malwareAnalytics, "false") + "\n"
	config += `  blocked_file_type_ids = ` + o.orDefault(o.fileTypes, "[]") + "\n"
	if o.list != "" {
		config += `  do_not_decrypt_list_id = ` + o.list + "\n"
	}
	config += `}` + "\n"
	return testAccSecureAccessSecurityProfilePrerequisitesConfig + prerequisites + config
}

func (o testAccSecureAccessSecurityProfileOptions) checks(extra ...resource.TestCheckFunc) resource.TestCheckFunc {
	const name = "secureaccess_security_profile.test"
	checks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(name, "type", "internet"),
		resource.TestCheckResourceAttr(name, "decryption", o.orDefault(o.decryption, "disabled")),
		resource.TestCheckResourceAttr(name, "single_sign_on", o.orDefault(o.singleSignOn, "false")),
		resource.TestCheckResourceAttr(name, "safe_search", o.orDefault(o.safeSearch, "false")),
		resource.TestCheckResourceAttr(name, "file_inspection", o.orDefault(o.fileInspection, "false")),
		resource.TestCheckResourceAttr(name, "malware_analytics", o.orDefault(o.malwareAnalytics, "false")),
		resource.TestCheckResourceAttr(name, "blocked_file_type_ids.#", o.orDefault(o.fileTypeCount, "0")),
	}
	if o.listId == "" {
		checks = append(checks, resource.TestCheckNoResourceAttr(name, "do_not_decrypt_list_id"))
	} else {
		checks = append(checks, resource.TestCheckResourceAttr(name, "do_not_decrypt_list_id", o.listId))
	}
	return resource.ComposeTestCheckFunc(append(checks, extra...)...)
}

func TestAccSecureAccessSecurityProfile_Sequential(t *testing.T) {
	step := func(o testAccSecureAccessSecurityProfileOptions, extra ...resource.TestCheckFunc) resource.TestStep {
		return resource.TestStep{Config: o.config(""), Check: o.checks(extra...)}
	}
	const name = "secureaccess_security_profile.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// step 1: a new Security Profile, everything off
			step(testAccSecureAccessSecurityProfileOptions{}),
			// step 2: Enable Decryption with the list None, Single Sign-On and SafeSearch go in the same request
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", singleSignOn: "true", safeSearch: "true"}),
			// step 3: End-User Notification Only, Single Sign-On off
			step(testAccSecureAccessSecurityProfileOptions{decryption: "end_user_notification_only", safeSearch: "true"}),
			// step 4: Disable Decryption
			step(testAccSecureAccessSecurityProfileOptions{safeSearch: "true"}),
			// step 5: Enable Decryption with the list None again, SafeSearch off
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled"}),
			// step 6: Single Sign-On on, Enable Decryption stays
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", singleSignOn: "true"}),
			// step 7: Single Sign-On off and Disable Decryption from Enable Decryption, which takes more than one request
			step(testAccSecureAccessSecurityProfileOptions{}),
			// step 8: File Inspection, Malware Analytics and File Type Blocking on
			step(testAccSecureAccessSecurityProfileOptions{fileInspection: "true", malwareAnalytics: "true", fileTypes: "[16, 18]", fileTypeCount: "2"},
				resource.TestCheckTypeSetElemAttr(name, "blocked_file_type_ids.*", "16"),
				resource.TestCheckTypeSetElemAttr(name, "blocked_file_type_ids.*", "18")),
			// step 9: Malware Analytics off and one file type less, File Inspection stays
			step(testAccSecureAccessSecurityProfileOptions{fileInspection: "true", fileTypes: "[16]", fileTypeCount: "1"},
				resource.TestCheckTypeSetElemAttr(name, "blocked_file_type_ids.*", "16")),
			// step 10: File Inspection off, no file types
			step(testAccSecureAccessSecurityProfileOptions{}),
		},
	})
}

// Manual test with a Do Not Decrypt list: it needs the ID of an existing list, set the environment variable TF_VAR_do_not_decrypt_list_id.
func TestAccSecureAccessSecurityProfile_DoNotDecryptListSequential(t *testing.T) {
	listId := os.Getenv("TF_VAR_do_not_decrypt_list_id")
	if listId == "" {
		t.Skip("skipping test, set environment variable TF_VAR_do_not_decrypt_list_id")
	}
	const prerequisites = `
variable "do_not_decrypt_list_id" { type = number } // tests will set $TF_VAR_do_not_decrypt_list_id
`
	list := "var.do_not_decrypt_list_id"
	step := func(o testAccSecureAccessSecurityProfileOptions) resource.TestStep {
		return resource.TestStep{Config: o.config(prerequisites), Check: o.checks()}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// step 1: a new Security Profile with Enable Decryption and the list
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", list: list, listId: listId}),
			// step 2: Single Sign-On on, the list stays
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", singleSignOn: "true", list: list, listId: listId}),
			// step 3: the list is removed, Enable Decryption stays
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", singleSignOn: "true"}),
			// step 4: the list and SafeSearch go in the same request
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", singleSignOn: "true", safeSearch: "true", list: list, listId: listId}),
			// step 5: End-User Notification Only, the API clears the list
			step(testAccSecureAccessSecurityProfileOptions{decryption: "end_user_notification_only", safeSearch: "true"}),
			// step 6: Enable Decryption with the list, from End-User Notification Only
			step(testAccSecureAccessSecurityProfileOptions{decryption: "enabled", safeSearch: "true", list: list, listId: listId}),
			// step 7: Disable Decryption, the list is gone
			step(testAccSecureAccessSecurityProfileOptions{}),
		},
	})
}
