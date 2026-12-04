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

// Manual test: the generator does not create tests for data sources without a resource (no_resource: true)

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The platform instances of an organization are not known in advance, so the test takes the key of one of them from the data source
// that reads all of them and reads that one platform instance on its own. It needs at least one platform instance in the organization.
func TestAccDataSourceSecureAccessPlatformInstances(t *testing.T) {
	const all, one = "data.secureaccess_platform_instances.all", "data.secureaccess_platform_instances.one"

	// every platform instance in `items` has an id, a platform and a name, and its key is `<platform>:<name>`
	complete := func(name string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			rs, ok := s.RootModule().Resources[name]
			if !ok {
				return fmt.Errorf("%s not found in the state", name)
			}
			keys := regexp.MustCompile(`^items\.(.+)\.id$`)
			found := 0
			for attribute := range rs.Primary.Attributes {
				match := keys.FindStringSubmatch(attribute)
				if match == nil {
					continue
				}
				found++
				item := func(field string) string { return rs.Primary.Attributes["items."+match[1]+"."+field] }
				for _, field := range []string{"id", "platform", "name"} {
					if item(field) == "" {
						return fmt.Errorf("%s: items[%q].%s is empty", name, match[1], field)
					}
				}
				if key := item("platform") + ":" + item("name"); key != match[1] {
					return fmt.Errorf("%s: items[%q] has key %q, expected %q", name, match[1], match[1], key)
				}
			}
			if found == 0 {
				return fmt.Errorf("%s: no platform instance in items", name)
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceSecureAccessPlatformInstancesConfig(),
				Check: resource.ComposeTestCheckFunc(
					complete(all),
					resource.TestCheckResourceAttr(one, "items.%", "1"),
					complete(one),
				),
			},
		},
	})
}

func testAccDataSourceSecureAccessPlatformInstancesConfig() string {
	return `
		data "secureaccess_platform_instances" "all" {
		}

		data "secureaccess_platform_instances" "one" {
		  items = {
		    (keys(data.secureaccess_platform_instances.all.items)[0]) = {}
		  }
		}
	`
}
