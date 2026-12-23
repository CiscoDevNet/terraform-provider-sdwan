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
func TestAccDataSourceSdwanSystemPerformanceMonitoringProfileParcel(t *testing.T) {
	if os.Getenv("SDWAN_2015") == "" {
		t.Skip("skipping test, set environment variable SDWAN_2015")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_system_performance_monitoring_feature.test", "app_perf_monitor_enabled", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_system_performance_monitoring_feature.test", "app_perf_monitor_app_group.#", "1"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("data.sdwan_system_performance_monitoring_feature.test", "app_perf_monitor_app_group.*", "amazon-group"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_system_performance_monitoring_feature.test", "monitoring_config_enabled", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_system_performance_monitoring_feature.test", "monitoring_config_interval", "30"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_system_performance_monitoring_feature.test", "event_driven_config_enabled", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("data.sdwan_system_performance_monitoring_feature.test", "event_driven_events.#", "1"))
	checks = append(checks, resource.TestCheckTypeSetElemAttr("data.sdwan_system_performance_monitoring_feature.test", "event_driven_events.*", "SLA_CHANGE"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceSdwanSystemPerformanceMonitoringPrerequisitesProfileParcelConfig + testAccDataSourceSdwanSystemPerformanceMonitoringProfileParcelConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
			{
				Config: testAccDataSourceSdwanSystemPerformanceMonitoringPrerequisitesProfileParcelConfig + testAccDataSourceSdwanSystemPerformanceMonitoringProfileParcelByNameConfig(),
				Check: resource.ComposeTestCheckFunc(
					append(checks,
						resource.TestCheckResourceAttr("data.sdwan_system_performance_monitoring_feature.test", "name", "TF_TEST"),
						resource.TestCheckResourceAttrSet("data.sdwan_system_performance_monitoring_feature.test", "id"),
					)...),
			},
		},
	})
}

// End of section. //template:end testAccDataSource

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
const testAccDataSourceSdwanSystemPerformanceMonitoringPrerequisitesProfileParcelConfig = `
resource "sdwan_system_feature_profile" "test" {
  name = "TF_TEST"
  description = "Terraform test"
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig
func testAccDataSourceSdwanSystemPerformanceMonitoringProfileParcelConfig() string {
	config := `resource "sdwan_system_performance_monitoring_feature" "test" {` + "\n"
	config += ` name = "TF_TEST"` + "\n"
	config += ` description = "Terraform integration test"` + "\n"
	config += `	feature_profile_id = sdwan_system_feature_profile.test.id` + "\n"
	config += `	app_perf_monitor_enabled = true` + "\n"
	config += `	app_perf_monitor_app_group = ["amazon-group"]` + "\n"
	config += `	monitoring_config_enabled = true` + "\n"
	config += `	monitoring_config_interval = "30"` + "\n"
	config += `	event_driven_config_enabled = true` + "\n"
	config += `	event_driven_events = ["SLA_CHANGE"]` + "\n"
	config += `}` + "\n"

	config += `
		data "sdwan_system_performance_monitoring_feature" "test" {
			id = sdwan_system_performance_monitoring_feature.test.id
			feature_profile_id = sdwan_system_feature_profile.test.id
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceConfig

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceByNameConfig
func testAccDataSourceSdwanSystemPerformanceMonitoringProfileParcelByNameConfig() string {
	config := `resource "sdwan_system_performance_monitoring_feature" "test" {` + "\n"
	config += ` name = "TF_TEST"` + "\n"
	config += ` description = "Terraform integration test"` + "\n"
	config += `	feature_profile_id = sdwan_system_feature_profile.test.id` + "\n"
	config += `	app_perf_monitor_enabled = true` + "\n"
	config += `	app_perf_monitor_app_group = ["amazon-group"]` + "\n"
	config += `	monitoring_config_enabled = true` + "\n"
	config += `	monitoring_config_interval = "30"` + "\n"
	config += `	event_driven_config_enabled = true` + "\n"
	config += `	event_driven_events = ["SLA_CHANGE"]` + "\n"
	config += `}` + "\n"

	config += `
		data "sdwan_system_performance_monitoring_feature" "test" {
			name = "TF_TEST"
			feature_profile_id = sdwan_system_feature_profile.test.id
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceByNameConfig
