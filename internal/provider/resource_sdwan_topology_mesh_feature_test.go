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
func TestAccSdwanTopologyMeshProfileParcel(t *testing.T) {
	if os.Getenv("SDWAN_2015") == "" {
		t.Skip("skipping test, set environment variable SDWAN_2015")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("sdwan_topology_mesh_feature.test", "target_vpns.#", "1"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("sdwan_topology_mesh_feature.test", "target_vpns.*", "service_lan_vpn1"))
	if os.Getenv("SDWAN_2015") != "" {
		checks = append(checks, resource.TestCheckResourceAttr("sdwan_topology_mesh_feature.test", "sites.#", "1"))
		checks = append(checks, resource.TestCheckTypeSetElemAttr("sdwan_topology_mesh_feature.test", "sites.*", "SITE_100"))
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{

			{
				Config: testAccSdwanTopologyMeshPrerequisitesProfileParcelConfig + testAccSdwanTopologyMeshProfileParcelConfig_all(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

// End of section. //template:end testAcc

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
const testAccSdwanTopologyMeshPrerequisitesProfileParcelConfig = `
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
func testAccSdwanTopologyMeshProfileParcelConfig_all() string {
	config := `resource "sdwan_topology_mesh_feature" "test" {` + "\n"
	config += ` name = "TF_TEST_ALL"` + "\n"
	config += ` description = "Terraform integration test"` + "\n"
	config += `	feature_profile_id = sdwan_topology_feature_profile.test.id` + "\n"
	config += `	target_vpns = ["service_lan_vpn1"]` + "\n"
	if os.Getenv("SDWAN_2015") != "" {
		config += `	sites = ["SITE_100"]` + "\n"
	}
	if os.Getenv("SDWAN_2018") != "" {
		config += `	hierarchy_uuids = [sdwan_network_hierarchy_node.network_hierarchy_node_site_test.id]` + "\n"
	}
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll

func TestAccSdwanTopologyMeshProfileParcel_WithChecks(t *testing.T) {
	if os.Getenv("SDWAN_2015") == "" && os.Getenv("SDWAN_2018") == "" {
		t.Skip("skipping test, set environment variable SDWAN_2015 or SDWAN_2018")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("sdwan_topology_mesh_feature.test", "name", "TF_TEST_ALL"))
	checks = append(checks, resource.TestCheckResourceAttr("sdwan_topology_mesh_feature.test", "description", "Terraform integration test"))
	checks = append(checks, resource.TestCheckResourceAttr("sdwan_topology_mesh_feature.test", "target_vpns.#", "1"))
	// Manual override: mirrors the config builder's mutually-exclusive family choice above.
	if os.Getenv("SDWAN_2018") != "" {
		checks = append(checks, resource.TestCheckResourceAttr("sdwan_topology_mesh_feature.test", "hierarchy_uuids.#", "1"))
	} else if os.Getenv("SDWAN_2015") != "" {
		checks = append(checks, resource.TestCheckResourceAttr("sdwan_topology_mesh_feature.test", "sites.#", "1"))
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSdwanTopologyMeshPrerequisitesProfileParcelConfig + testAccSdwanTopologyMeshProfileParcelConfig_all(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}
