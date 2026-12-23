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

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSource
func TestAccDataSourceSdwanPolicyObjectSecurityObjectGroupProfileParcel(t *testing.T) {
	if os.Getenv("SDWAN_2018") == "" {
		t.Skip("skipping test, set environment variable SDWAN_2018")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_policy_object_security_object_group.test", "sequence_ip_type", "ipv4"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_policy_object_security_object_group.test", "entries.0.data_ipv4_prefixes.#", "1"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("data.sdwan_policy_object_security_object_group.test", "entries.0.data_ipv4_prefixes.*", "10.1.1.0/24"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_policy_object_security_object_group.test", "entries.0.fqdns.#", "1"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("data.sdwan_policy_object_security_object_group.test", "entries.0.fqdns.*", "cisco.com"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_policy_object_security_object_group.test", "entries.0.geo_locations.#", "1"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("data.sdwan_policy_object_security_object_group.test", "entries.0.geo_locations.*", "EU"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceSdwanPolicyObjectSecurityObjectGroupPrerequisitesProfileParcelConfig + testAccDataSourceSdwanPolicyObjectSecurityObjectGroupProfileParcelConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
			{
				Config: testAccDataSourceSdwanPolicyObjectSecurityObjectGroupPrerequisitesProfileParcelConfig + testAccDataSourceSdwanPolicyObjectSecurityObjectGroupProfileParcelByNameConfig(),
				Check: resource.ComposeTestCheckFunc(
					append(checks,
						resource.TestCheckResourceAttr("data.sdwan_policy_object_security_object_group.test", "name", "TF_TEST"),
						resource.TestCheckResourceAttrSet("data.sdwan_policy_object_security_object_group.test", "id"),
					)...),
			},
		},
	})
}

// End of section. //template:end testAccDataSource

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
const testAccDataSourceSdwanPolicyObjectSecurityObjectGroupPrerequisitesProfileParcelConfig = `
resource "sdwan_policy_object_feature_profile" "test" {
  name = "POLICY_OBJECT_FP_1"
  description = "My policy object feature profile 1"
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig
func testAccDataSourceSdwanPolicyObjectSecurityObjectGroupProfileParcelConfig() string {
	config := `resource "sdwan_policy_object_security_object_group" "test" {` + "\n"
	config += ` name = "TF_TEST"` + "\n"
	config += ` description = "Terraform integration test"` + "\n"
	config += `	feature_profile_id = sdwan_policy_object_feature_profile.test.id` + "\n"
	config += `	sequence_ip_type = "ipv4"` + "\n"
	config += `	entries = [{` + "\n"
	config += `	  data_ipv4_prefixes = ["10.1.1.0/24"]` + "\n"
	config += `	  fqdns = ["cisco.com"]` + "\n"
	config += `	  geo_locations = ["EU"]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"

	config += `
		data "sdwan_policy_object_security_object_group" "test" {
			id = sdwan_policy_object_security_object_group.test.id
			feature_profile_id = sdwan_policy_object_feature_profile.test.id
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceConfig

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceByNameConfig
func testAccDataSourceSdwanPolicyObjectSecurityObjectGroupProfileParcelByNameConfig() string {
	config := `resource "sdwan_policy_object_security_object_group" "test" {` + "\n"
	config += ` name = "TF_TEST"` + "\n"
	config += ` description = "Terraform integration test"` + "\n"
	config += `	feature_profile_id = sdwan_policy_object_feature_profile.test.id` + "\n"
	config += `	sequence_ip_type = "ipv4"` + "\n"
	config += `	entries = [{` + "\n"
	config += `	  data_ipv4_prefixes = ["10.1.1.0/24"]` + "\n"
	config += `	  fqdns = ["cisco.com"]` + "\n"
	config += `	  geo_locations = ["EU"]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"

	config += `
		data "sdwan_policy_object_security_object_group" "test" {
			name = "TF_TEST"
			feature_profile_id = sdwan_policy_object_feature_profile.test.id
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceByNameConfig
