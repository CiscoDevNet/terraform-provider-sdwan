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

// TestAccSdwanUserGroup is hand-maintained (not generated): the generator can only render a single
// "tasks" entry and checks set elements by index. This test uses two tasks (one read, one write),
// checks them as set elements, and adds an update step that changes a permission and removes a task
// to exercise the full-task-list PUT in Update.
func TestAccSdwanUserGroup(t *testing.T) {
	if os.Getenv("SDWAN_2015") == "" && os.Getenv("SDWAN_2018") == "" {
		t.Skip("skipping test, set environment variable SDWAN_2015 or SDWAN_2018")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("sdwan_user_group.test", "name", "tf_user_group_1"))
	checks = append(checks, resource.TestCheckResourceAttr("sdwan_user_group.test", "description", "My user group 1"))
	if os.Getenv("SDWAN_2018") != "" {
		checks = append(checks, resource.TestCheckResourceAttr("sdwan_user_group.test", "max_user_sessions", "10"))
	}
	checks = append(checks, resource.TestCheckResourceAttr("sdwan_user_group.test", "tasks.#", "2"))
	checks = append(checks, resource.TestCheckTypeSetElemNestedAttrs("sdwan_user_group.test", "tasks.*", map[string]string{"feature": "Alarms", "permission": "read"}))
	checks = append(checks, resource.TestCheckTypeSetElemNestedAttrs("sdwan_user_group.test", "tasks.*", map[string]string{"feature": "Audit Log", "permission": "write"}))
	var updateChecks []resource.TestCheckFunc
	updateChecks = append(updateChecks, resource.TestCheckResourceAttr("sdwan_user_group.test", "tasks.#", "1"))
	updateChecks = append(updateChecks, resource.TestCheckTypeSetElemNestedAttrs("sdwan_user_group.test", "tasks.*", map[string]string{"feature": "Alarms", "permission": "write"}))
	updateChecks = append(updateChecks, resource.TestCheckNoResourceAttr("sdwan_user_group.test", "max_user_sessions"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSdwanUserGroupConfig_all(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
			{
				Config: testAccSdwanUserGroupConfig_update(),
				Check:  resource.ComposeTestCheckFunc(updateChecks...),
			},
			{
				ResourceName:      "sdwan_user_group.test",
				ImportState:       true,
				ImportStateId:     "tf_user_group_1",
				ImportStateVerify: true,
			},
		},
	})
}

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
// End of section. //template:end testPrerequisites

// testAccSdwanUserGroupConfig_all and testAccSdwanUserGroupConfig_update are hand-maintained (not
// generated), see TestAccSdwanUserGroup.
func testAccSdwanUserGroupConfig_all() string {
	config := `resource "sdwan_user_group" "test" {` + "\n"
	config += `	name = "tf_user_group_1"` + "\n"
	config += `	description = "My user group 1"` + "\n"
	if os.Getenv("SDWAN_2018") != "" {
		config += `	max_user_sessions = 10` + "\n"
	}
	config += `	tasks = [` + "\n"
	config += `	  {` + "\n"
	config += `	    feature = "Alarms"` + "\n"
	config += `	    permission = "read"` + "\n"
	config += `	  },` + "\n"
	config += `	  {` + "\n"
	config += `	    feature = "Audit Log"` + "\n"
	config += `	    permission = "write"` + "\n"
	config += `	  },` + "\n"
	config += `	]` + "\n"
	config += `}` + "\n"
	return config
}

func testAccSdwanUserGroupConfig_update() string {
	config := `resource "sdwan_user_group" "test" {` + "\n"
	config += `	name = "tf_user_group_1"` + "\n"
	config += `	description = "My user group 1"` + "\n"
	config += `	tasks = [` + "\n"
	config += `	  {` + "\n"
	config += `	    feature = "Alarms"` + "\n"
	config += `	    permission = "write"` + "\n"
	config += `	  },` + "\n"
	config += `	]` + "\n"
	config += `}` + "\n"
	return config
}
