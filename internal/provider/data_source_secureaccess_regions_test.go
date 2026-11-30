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
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The regions of an organization are not known in advance, so the test takes the name of one of them from the data source that
// reads all of them and reads that one region on its own.
func TestAccDataSourceSecureAccessRegions(t *testing.T) {
	const all, one = "data.secureaccess_regions.all", "data.secureaccess_regions.one"

	// every region in `items` has a region, a description and a continent
	complete := func(name string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			rs, ok := s.RootModule().Resources[name]
			if !ok {
				return fmt.Errorf("%s not found in the state", name)
			}
			keys := regexp.MustCompile(`^items\.(.+)\.region$`)
			found := 0
			for attribute := range rs.Primary.Attributes {
				match := keys.FindStringSubmatch(attribute)
				if match == nil {
					continue
				}
				found++
				for _, field := range []string{"region", "description", "continent"} {
					if value := rs.Primary.Attributes["items."+match[1]+"."+field]; value == "" {
						return fmt.Errorf("%s: items[%q].%s is empty", name, match[1], field)
					}
				}
			}
			if found == 0 {
				return fmt.Errorf("%s: no region in items", name)
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceSecureAccessRegionsConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(all, "items.%", func(value string) error {
						if n, err := strconv.Atoi(value); err != nil || n < 1 {
							return fmt.Errorf("expected at least one region, got %q", value)
						}
						return nil
					}),
					complete(all),
					resource.TestCheckResourceAttr(one, "items.%", "1"),
					complete(one),
				),
			},
		},
	})
}

func testAccDataSourceSecureAccessRegionsConfig() string {
	return `
		data "secureaccess_regions" "all" {
		}

		data "secureaccess_regions" "one" {
		  items = {
		    (keys(data.secureaccess_regions.all.items)[0]) = {}
		  }
		}
	`
}
