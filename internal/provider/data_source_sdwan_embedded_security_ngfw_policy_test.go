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
func TestAccDataSourceSdwanEmbeddedSecurityNGFWProfileParcel(t *testing.T) {
	if os.Getenv("SDWAN_2015") == "" && os.Getenv("SDWAN_2018") == "" {
		t.Skip("skipping test, set environment variable SDWAN_2015 or SDWAN_2018")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_embedded_security_ngfw_policy.test", "default_action", "pass"))
	if os.Getenv("SDWAN_2018") != "" {
		checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_embedded_security_ngfw_policy.test", "sequences.0.is_rule_set", "false"))
	}
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_embedded_security_ngfw_policy.test", "sequences.0.sequence_id", "1"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_embedded_security_ngfw_policy.test", "sequences.0.sequence_name", "security"))
	if os.Getenv("SDWAN_2018") != "" {
		checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_embedded_security_ngfw_policy.test", "sequences.0.sequence_comment", "comment1"))
	}
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_embedded_security_ngfw_policy.test", "sequences.0.base_action", "drop"))
	if os.Getenv("SDWAN_2018") != "" {
		checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_embedded_security_ngfw_policy.test", "sequences.0.sequence_ip_type", "ipv4"))
	}
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_embedded_security_ngfw_policy.test", "sequences.0.sequence_type", "ngfirewall"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_embedded_security_ngfw_policy.test", "sequences.0.disable_sequence", "false"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_embedded_security_ngfw_policy.test", "sequences.0.match_entries.0.source_ports.#", "1"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("data.sdwan_embedded_security_ngfw_policy.test", "sequences.0.match_entries.0.source_ports.*", "123"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_embedded_security_ngfw_policy.test", "sequences.0.actions.0.type", "log"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_embedded_security_ngfw_policy.test", "sequences.0.actions.0.parameter", "true"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceSdwanEmbeddedSecurityNGFWPrerequisitesProfileParcelConfig + testAccDataSourceSdwanEmbeddedSecurityNGFWProfileParcelConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
			{
				Config: testAccDataSourceSdwanEmbeddedSecurityNGFWPrerequisitesProfileParcelConfig + testAccDataSourceSdwanEmbeddedSecurityNGFWProfileParcelByNameConfig(),
				Check: resource.ComposeTestCheckFunc(
					append(checks,
						resource.TestCheckResourceAttr("data.sdwan_embedded_security_ngfw_policy.test", "name", "TF_TEST"),
						resource.TestCheckResourceAttrSet("data.sdwan_embedded_security_ngfw_policy.test", "id"),
					)...),
			},
		},
	})
}

// End of section. //template:end testAccDataSource

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
const testAccDataSourceSdwanEmbeddedSecurityNGFWPrerequisitesProfileParcelConfig = `
resource "sdwan_embedded_security_feature_profile" "test" {
  name = "TF_TEST"
  description = "Terraform test"
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig
func testAccDataSourceSdwanEmbeddedSecurityNGFWProfileParcelConfig() string {
	config := `resource "sdwan_embedded_security_ngfw_policy" "test" {` + "\n"
	config += ` name = "TF_TEST"` + "\n"
	config += ` description = "Terraform integration test"` + "\n"
	config += `	feature_profile_id = sdwan_embedded_security_feature_profile.test.id` + "\n"
	config += `	default_action = "pass"` + "\n"
	config += `	sequences = [{` + "\n"
	if os.Getenv("SDWAN_2018") != "" {
		config += `	  is_rule_set = false` + "\n"
	}
	config += `	  sequence_id = "1"` + "\n"
	config += `	  sequence_name = "security"` + "\n"
	if os.Getenv("SDWAN_2018") != "" {
		config += `	  sequence_comment = "comment1"` + "\n"
	}
	config += `	  base_action = "drop"` + "\n"
	if os.Getenv("SDWAN_2018") != "" {
		config += `	  sequence_ip_type = "ipv4"` + "\n"
	}
	config += `	  sequence_type = "ngfirewall"` + "\n"
	config += `	  disable_sequence = false` + "\n"
	config += `	  match_entries = [{` + "\n"
	config += `		source_ports = ["123"]` + "\n"
	config += `	}]` + "\n"
	config += `	  actions = [{` + "\n"
	config += `		type = "log"` + "\n"
	config += `		parameter = "true"` + "\n"
	config += `	}]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"

	config += `
		data "sdwan_embedded_security_ngfw_policy" "test" {
			id = sdwan_embedded_security_ngfw_policy.test.id
			feature_profile_id = sdwan_embedded_security_feature_profile.test.id
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceConfig

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceByNameConfig
func testAccDataSourceSdwanEmbeddedSecurityNGFWProfileParcelByNameConfig() string {
	config := `resource "sdwan_embedded_security_ngfw_policy" "test" {` + "\n"
	config += ` name = "TF_TEST"` + "\n"
	config += ` description = "Terraform integration test"` + "\n"
	config += `	feature_profile_id = sdwan_embedded_security_feature_profile.test.id` + "\n"
	config += `	default_action = "pass"` + "\n"
	config += `	sequences = [{` + "\n"
	if os.Getenv("SDWAN_2018") != "" {
		config += `	  is_rule_set = false` + "\n"
	}
	config += `	  sequence_id = "1"` + "\n"
	config += `	  sequence_name = "security"` + "\n"
	if os.Getenv("SDWAN_2018") != "" {
		config += `	  sequence_comment = "comment1"` + "\n"
	}
	config += `	  base_action = "drop"` + "\n"
	if os.Getenv("SDWAN_2018") != "" {
		config += `	  sequence_ip_type = "ipv4"` + "\n"
	}
	config += `	  sequence_type = "ngfirewall"` + "\n"
	config += `	  disable_sequence = false` + "\n"
	config += `	  match_entries = [{` + "\n"
	config += `		source_ports = ["123"]` + "\n"
	config += `	}]` + "\n"
	config += `	  actions = [{` + "\n"
	config += `		type = "log"` + "\n"
	config += `		parameter = "true"` + "\n"
	config += `	}]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"

	config += `
		data "sdwan_embedded_security_ngfw_policy" "test" {
			name = "TF_TEST"
			feature_profile_id = sdwan_embedded_security_feature_profile.test.id
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceByNameConfig
