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
func TestAccSdwanTopologyHubSpokeProfileParcel(t *testing.T) {
	if os.Getenv("SDWAN_2015") == "" {
		t.Skip("skipping test, set environment variable SDWAN_2015")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("sdwan_topology_hub_spoke_feature.test", "target_vpns.#", "1"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("sdwan_topology_hub_spoke_feature.test", "target_vpns.*", "service_lan_vpn1"))
	if os.Getenv("SDWAN_2015") != "" {
		checks = append(checks, resource.TestCheckResourceAttr("sdwan_topology_hub_spoke_feature.test", "selected_hubs.#", "1"))
		checks = append(checks, resource.TestCheckTypeSetElemAttr("sdwan_topology_hub_spoke_feature.test", "selected_hubs.*", "SITE_100"))
	}
	checks = append(checks, resource.TestCheckResourceAttr("sdwan_topology_hub_spoke_feature.test", "spokes.0.name", "spoke1"))
	if os.Getenv("SDWAN_2015") != "" {
		checks = append(checks, resource.TestCheckResourceAttr("sdwan_topology_hub_spoke_feature.test", "spokes.0.spoke_sites.#", "1"))
		checks = append(checks, resource.TestCheckTypeSetElemAttr("sdwan_topology_hub_spoke_feature.test", "spokes.0.spoke_sites.*", "SITE_200"))
	}
	if os.Getenv("SDWAN_2015") != "" {
		checks = append(checks, resource.TestCheckResourceAttr("sdwan_topology_hub_spoke_feature.test", "spokes.0.hub_sites.0.sites.#", "1"))
		checks = append(checks, resource.TestCheckTypeSetElemAttr("sdwan_topology_hub_spoke_feature.test", "spokes.0.hub_sites.0.sites.*", "SITE_100"))
	}
	checks = append(checks, resource.TestCheckResourceAttr("sdwan_topology_hub_spoke_feature.test", "spokes.0.hub_sites.0.preference", "1"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{

			{
				Config: testAccSdwanTopologyHubSpokePrerequisitesProfileParcelConfig + testAccSdwanTopologyHubSpokeProfileParcelConfig_all(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

// End of section. //template:end testAcc

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
const testAccSdwanTopologyHubSpokePrerequisitesProfileParcelConfig = `
resource "sdwan_topology_feature_profile" "test" {
  name        = "TF_TEST"
  description = "Terraform test"
}
resource "sdwan_network_hierarchy_node" "network_hierarchy_node_site_test" {
  parent_group    = "Global"
  name         = "TF_TEST_SITE"
  description  = "EMEA Region EMEA site update new"
  type         = "site"
  site_id      = 555
}

`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimum

// End of section. //template:end testAccConfigMinimum

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll
func testAccSdwanTopologyHubSpokeProfileParcelConfig_all() string {
	config := `resource "sdwan_topology_hub_spoke_feature" "test" {` + "\n"
	config += ` name = "TF_TEST_ALL"` + "\n"
	config += ` description = "Terraform integration test"` + "\n"
	config += `	feature_profile_id = sdwan_topology_feature_profile.test.id` + "\n"
	config += `	target_vpns = ["service_lan_vpn1"]` + "\n"
	if os.Getenv("SDWAN_2015") != "" {
		config += `	selected_hubs = ["SITE_100"]` + "\n"
	}
	if os.Getenv("SDWAN_2018") != "" {
		config += `	selected_hierarchy_hubs = [sdwan_network_hierarchy_node.network_hierarchy_node_site_test.id]` + "\n"
	}
	config += `	spokes = [{` + "\n"
	config += `	  name = "spoke1"` + "\n"
	if os.Getenv("SDWAN_2015") != "" {
		config += `	  spoke_sites = ["SITE_200"]` + "\n"
	}
	if os.Getenv("SDWAN_2018") != "" {
		config += `	  spoke_hierarchy_uuids = [sdwan_network_hierarchy_node.network_hierarchy_node_site_test.id]` + "\n"
	}
	config += `	  hub_sites = [{` + "\n"
	if os.Getenv("SDWAN_2015") != "" {
		config += `		sites = ["SITE_100"]` + "\n"
	}
	if os.Getenv("SDWAN_2018") != "" {
		config += `		hub_hierarchy_uuids = [sdwan_network_hierarchy_node.network_hierarchy_node_site_test.id]` + "\n"
	}
	config += `		preference = 1` + "\n"
	config += `	}]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll
