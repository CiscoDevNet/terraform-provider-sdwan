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
func TestAccDataSourceSdwanPolicyObjectPreferredColorGroupProfileParcel(t *testing.T) {
	if os.Getenv("SDWAN_2015") == "" && os.Getenv("SDWAN_2018") == "" {
		t.Skip("skipping test, set environment variable SDWAN_2015 or SDWAN_2018")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_policy_object_preferred_color_group.test", "entries.0.primary_color_preference.#", "1"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("data.sdwan_policy_object_preferred_color_group.test", "entries.0.primary_color_preference.*", "default"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_policy_object_preferred_color_group.test", "entries.0.primary_path_preference", "direct-path"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_policy_object_preferred_color_group.test", "entries.0.secondary_color_preference.#", "1"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("data.sdwan_policy_object_preferred_color_group.test", "entries.0.secondary_color_preference.*", "bronze"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_policy_object_preferred_color_group.test", "entries.0.secondary_path_preference", "all-paths"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_policy_object_preferred_color_group.test", "entries.0.tertiary_color_preference.#", "1"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("data.sdwan_policy_object_preferred_color_group.test", "entries.0.tertiary_color_preference.*", "blue"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_policy_object_preferred_color_group.test", "entries.0.tertiary_path_preference", "all-paths"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceSdwanPolicyObjectPreferredColorGroupPrerequisitesProfileParcelConfig + testAccDataSourceSdwanPolicyObjectPreferredColorGroupProfileParcelConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
			{
				Config: testAccDataSourceSdwanPolicyObjectPreferredColorGroupPrerequisitesProfileParcelConfig + testAccDataSourceSdwanPolicyObjectPreferredColorGroupProfileParcelByNameConfig(),
				Check: resource.ComposeTestCheckFunc(
					append(checks,
						resource.TestCheckResourceAttr("data.sdwan_policy_object_preferred_color_group.test", "name", "TF_TEST"),
						resource.TestCheckResourceAttrSet("data.sdwan_policy_object_preferred_color_group.test", "id"),
					)...),
			},
		},
	})
}

// End of section. //template:end testAccDataSource

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
const testAccDataSourceSdwanPolicyObjectPreferredColorGroupPrerequisitesProfileParcelConfig = `
resource "sdwan_policy_object_feature_profile" "test" {
  name = "POLICY_OBJECT_FP_1"
  description = "My policy object feature profile 1"
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig
func testAccDataSourceSdwanPolicyObjectPreferredColorGroupProfileParcelConfig() string {
	config := `resource "sdwan_policy_object_preferred_color_group" "test" {` + "\n"
	config += ` name = "TF_TEST"` + "\n"
	config += ` description = "Terraform integration test"` + "\n"
	config += `	feature_profile_id = sdwan_policy_object_feature_profile.test.id` + "\n"
	config += `	entries = [{` + "\n"
	config += `	  primary_color_preference = ["default"]` + "\n"
	config += `	  primary_path_preference = "direct-path"` + "\n"
	config += `	  secondary_color_preference = ["bronze"]` + "\n"
	config += `	  secondary_path_preference = "all-paths"` + "\n"
	config += `	  tertiary_color_preference = ["blue"]` + "\n"
	config += `	  tertiary_path_preference = "all-paths"` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"

	config += `
		data "sdwan_policy_object_preferred_color_group" "test" {
			id = sdwan_policy_object_preferred_color_group.test.id
			feature_profile_id = sdwan_policy_object_feature_profile.test.id
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceConfig

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceByNameConfig
func testAccDataSourceSdwanPolicyObjectPreferredColorGroupProfileParcelByNameConfig() string {
	config := `resource "sdwan_policy_object_preferred_color_group" "test" {` + "\n"
	config += ` name = "TF_TEST"` + "\n"
	config += ` description = "Terraform integration test"` + "\n"
	config += `	feature_profile_id = sdwan_policy_object_feature_profile.test.id` + "\n"
	config += `	entries = [{` + "\n"
	config += `	  primary_color_preference = ["default"]` + "\n"
	config += `	  primary_path_preference = "direct-path"` + "\n"
	config += `	  secondary_color_preference = ["bronze"]` + "\n"
	config += `	  secondary_path_preference = "all-paths"` + "\n"
	config += `	  tertiary_color_preference = ["blue"]` + "\n"
	config += `	  tertiary_path_preference = "all-paths"` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"

	config += `
		data "sdwan_policy_object_preferred_color_group" "test" {
			name = "TF_TEST"
			feature_profile_id = sdwan_policy_object_feature_profile.test.id
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceByNameConfig
