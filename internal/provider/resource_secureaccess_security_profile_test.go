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
