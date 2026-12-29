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
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The SD-WAN Manager model of ntgName only has a default option with the value "auto" and a
// variable option, a custom name is rejected (Invalid Format Attributes data.ntgName). So
// network_tunnel_group_name only accepts "auto" and a custom name is set with the variable.
func TestAccSdwanSSECiscoProfileParcelNetworkTunnelGroupName(t *testing.T) {
	if os.Getenv("SDWAN_2018") == "" {
		t.Skip("skipping test, set environment variable SDWAN_2018")
	}
	const res = "sdwan_sse_cisco_feature.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccSdwanSSECiscoPrerequisitesProfileParcelConfig + testAccSdwanSSECiscoProfileParcelConfig_networkTunnelGroupName(`network_tunnel_group_name = "my-ntg"`),
				ExpectError: regexp.MustCompile(`value must be one of`),
			},
			{
				Config: testAccSdwanSSECiscoPrerequisitesProfileParcelConfig + testAccSdwanSSECiscoProfileParcelConfig_networkTunnelGroupName(`network_tunnel_group_name = "auto"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "network_tunnel_group_name", "auto"),
					resource.TestCheckNoResourceAttr(res, "network_tunnel_group_name_variable"),
				),
			},
			{
				Config: testAccSdwanSSECiscoPrerequisitesProfileParcelConfig + testAccSdwanSSECiscoProfileParcelConfig_networkTunnelGroupName(`network_tunnel_group_name_variable = "{{ntg_name}}"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "network_tunnel_group_name_variable", "{{ntg_name}}"),
					resource.TestCheckNoResourceAttr(res, "network_tunnel_group_name"),
				),
			},
		},
	})
}

func testAccSdwanSSECiscoProfileParcelConfig_networkTunnelGroupName(ntg string) string {
	config := `resource "sdwan_sse_cisco_feature" "test" {` + "\n"
	config += ` name = "TF_TEST_NTG"` + "\n"
	config += ` description = "Terraform integration test"` + "\n"
	config += `	feature_profile_id = sdwan_sse_feature_profile.test.id` + "\n"
	config += `	interfaces = [{` + "\n"
	config += `	  interface_name = "ipsec1"` + "\n"
	config += `	  tunnel_source_interface = "GigabitEthernet8"` + "\n"
	config += `	  tunnel_dc_preference = "primary-dc"` + "\n"
	config += `	  mtu = 1400` + "\n"
	config += `	}]` + "\n"
	config += `	interface_pairs = [{` + "\n"
	config += `	  active_interface = "ipsec1"` + "\n"
	config += `	  active_interface_weight = 1` + "\n"
	config += `	  backup_interface = "None"` + "\n"
	config += `	  backup_interface_weight = 1` + "\n"
	config += `	}]` + "\n"
	config += `	region = "us-east-1"` + "\n"
	config += `	tracker_source_ip = "2.2.2.2"` + "\n"
	config += `	` + ntg + "\n"
	config += `}` + "\n"
	return config
}
