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
func TestAccDataSourceSdwanUserGroup(t *testing.T) {
	if os.Getenv("SDWAN_2015") == "" && os.Getenv("SDWAN_2018") == "" {
		t.Skip("skipping test, set environment variable SDWAN_2015 or SDWAN_2018")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_user_group.test", "name", "tf_user_group_1"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_user_group.test", "description", "My user group 1"))
	if os.Getenv("SDWAN_2018") != "" {
		checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_user_group.test", "max_user_sessions", "10"))
	}
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_user_group.test", "tasks.0.feature", "Alarms"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_user_group.test", "tasks.0.permission", "read"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceSdwanUserGroupConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

// End of section. //template:end testAccDataSource

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig
func testAccDataSourceSdwanUserGroupConfig() string {
	config := ""
	config += `resource "sdwan_user_group" "test" {` + "\n"
	config += `	name = "tf_user_group_1"` + "\n"
	config += `	description = "My user group 1"` + "\n"
	if os.Getenv("SDWAN_2018") != "" {
		config += `	max_user_sessions = 10` + "\n"
	}
	config += `	tasks = [{` + "\n"
	config += `	  feature = "Alarms"` + "\n"
	config += `	  permission = "read"` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"

	config += `
		data "sdwan_user_group" "test" {
			name = sdwan_user_group.test.name
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceConfig
