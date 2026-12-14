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
	"context"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/netascode/go-sdwan"
	"github.com/tidwall/gjson"
)

func TestAccSdwanConfigurationGroupDevices(t *testing.T) {
	if os.Getenv("SDWAN_2015") == "" && os.Getenv("SDWAN_2018") == "" {
		t.Skip("skipping test, set environment variable SDWAN_2015 or SDWAN_2018")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("sdwan_configuration_group_devices.test", "solution", "sdwan"))
	checks = append(checks, resource.TestCheckResourceAttr("sdwan_configuration_group_devices.test", "devices.%", "1"))
	checks = append(checks, resource.TestCheckResourceAttr("sdwan_configuration_group_devices.test", "devices.C8K-40C0CCFD-9EA8-2B2E-E73B-32C5924EC79B.deploy", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("sdwan_configuration_group_devices.test", "devices.C8K-40C0CCFD-9EA8-2B2E-E73B-32C5924EC79B.variables.host_name.value", "edge1"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSdwanConfigurationGroupDevicesPrerequisitesConfig + testAccSdwanConfigurationGroupDevicesConfig_all(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

const testAccSdwanConfigurationGroupDevicesPrerequisitesConfig = `
resource "sdwan_system_feature_profile" "test" {
  name = "SYSTEM_TF"
  description = "Terraform test"
}

resource "sdwan_system_basic_feature" "test" {
  name = "BASIC_TF"
  feature_profile_id = sdwan_system_feature_profile.test.id
}

resource "sdwan_system_aaa_feature" "test" {
  name               = "AAA_TF"
  feature_profile_id = sdwan_system_feature_profile.test.id
  server_auth_order  = ["local"]
  users = [{
    name     = "admin"
    password = "admin"
  }]
}

resource "sdwan_system_bfd_feature" "test" {
  name               = "BFD_TF"
  feature_profile_id = sdwan_system_feature_profile.test.id
}

resource "sdwan_system_global_feature" "test" {
  name               = "GLOBAL_TF"
  feature_profile_id = sdwan_system_feature_profile.test.id
}

resource "sdwan_system_logging_feature" "test" {
  name               = "LOGGING_TF"
  feature_profile_id = sdwan_system_feature_profile.test.id
}

resource "sdwan_system_omp_feature" "test" {
  name               = "OMP_TF"
  feature_profile_id = sdwan_system_feature_profile.test.id
} 

resource "sdwan_transport_feature_profile" "test" {
  name        = "TRANSPORT_TF"
  description = "My transport feature profile 1"
}

resource "sdwan_transport_wan_vpn_feature" "test" {
  name               = "WAN_VPN_TF"
  feature_profile_id = sdwan_transport_feature_profile.test.id
  vpn                = 0
}

resource "sdwan_transport_wan_vpn_interface_ethernet_feature" "test" {
  name                         = "WAN_VPN_INT_TF"
  feature_profile_id           = sdwan_transport_feature_profile.test.id
  transport_wan_vpn_feature_id = sdwan_transport_wan_vpn_feature.test.id
  interface_name               = "GigabitEthernet1"
  shutdown                     = false
  ipv4_address_type            = "dynamic"
  ipv4_dhcp_distance           = 1
  tunnel_interface             = true
  tunnel_interface_encapsulations = [
    {
      encapsulation = "ipsec"
    }
  ]
}

# Service VPN 1 (VRF 1) is included here so the device actually has a
# routing instance for VRF 1 - without it, leftover/stale device config
# referencing VRF 1 (e.g. MSDP) can fail to reconcile during deployment
resource "sdwan_service_feature_profile" "test" {
  name        = "SERVICE_TF"
  description = "Terraform test"
}

resource "sdwan_service_lan_vpn_feature" "test" {
  name                = "SERVICE_VPN_TF"
  feature_profile_id  = sdwan_service_feature_profile.test.id
  vpn                 = 1
}

resource "sdwan_configuration_group" "test" {
  name = "CG_1"
  description = "My config group 1"
  solution = "sdwan"
  feature_profile_ids = [
    sdwan_system_feature_profile.test.id,
    sdwan_transport_feature_profile.test.id,
    sdwan_service_feature_profile.test.id,
  ]
  feature_versions = [
    sdwan_system_basic_feature.test.version,
    sdwan_system_aaa_feature.test.version,
    sdwan_system_bfd_feature.test.version,
    sdwan_system_global_feature.test.version,
    sdwan_system_logging_feature.test.version,
    sdwan_system_omp_feature.test.version,
    sdwan_transport_wan_vpn_interface_ethernet_feature.test.version,
    sdwan_service_lan_vpn_feature.test.version,
  ]
}

`

func testAccSdwanConfigurationGroupDevicesConfig_all() string {
	config := `resource "sdwan_configuration_group_devices" "test" {` + "\n"
	config += `	configuration_group_id = sdwan_configuration_group.test.id` + "\n"
	config += `	solution = "sdwan"` + "\n"
	config += `	devices = {` + "\n"
	config += `	  "C8K-40C0CCFD-9EA8-2B2E-E73B-32C5924EC79B" = {` + "\n"
	config += `	  deploy = true` + "\n"
	config += `	  variables = {` + "\n"
	config += `	    host_name           = { value = "edge1" }` + "\n"
	config += `	    pseudo_commit_timer = { value = 0 }` + "\n"
	config += `	    site_id             = { value = 1 }` + "\n"
	config += `	    system_ip           = { value = "10.1.1.1" }` + "\n"
	config += `	    ipv6_strict_control = { value = "false" }` + "\n"
	config += `	  }` + "\n"
	config += `	  }` + "\n"
	config += `	}` + "\n"
	config += `}` + "\n"
	return config
}

const (
	refRP1  = "f4db4e1e-093e-4ca9-8faa-df32ec26b384"
	refRP2  = "03bf3407-6c54-47b6-b66c-6d4c4b81556a"
	refTRP1 = "6a1b0a1e-6b7e-4f4c-9d0e-2f1c0a9b8c7d"
	refSP   = "266c2fcf-0000-4000-8000-000000000001"
	refTP   = "266c2fcf-0000-4000-8000-000000000002"
)

// Variable schema as returned by SD-WAN Manager 20.18.5 (trimmed): rp_ospf and rp_bgp reference
// route policies of the service profile, rp_tr one of the transport profile, acl an IPv4 ACL, and
// host_name and not_marked are not references. "metadata" is not a variable.
const referenceSchema = `[{"variables": [{"schema": {"properties": {
	"metadata": {"type": "object"},
	"host_name": {"properties": {"value": {"type": "string"}, "metadata": {"paths": [{"isParcelReference": false,
		"profile_type": "system", "profile_name": "SYS1", "parcel_type": "basic", "path": "host_name"}]}}},
	"not_marked": {"properties": {"value": {"type": "string"}, "metadata": {"paths": [{"isParcelReference": false,
		"parcelReferenceType": ["route-policy"], "profile_type": "service", "profile_name": "SP1", "profileId": "` + refSP + `"}]}}},
	"site_id": {"properties": {"value": {"type": "integer"}}},
	"rp_ospf": {"properties": {"value": {"type": "string"}, "metadata": {"paths": [{"isParcelReference": true,
		"parcelReferenceType": ["route-policy"], "profile_type": "service", "profile_name": "SP1", "profileId": "` + refSP + `",
		"parcel_type": "routing/ospf", "path": "redistribute.routePolicy"}]}}},
	"rp_bgp": {"properties": {"value": {"type": "string"}, "metadata": {"paths": [{"isParcelReference": true,
		"parcelReferenceType": ["route-policy"], "profile_type": "service", "profile_name": "SP1", "profileId": "` + refSP + `",
		"parcel_type": "routing/bgp", "path": "addressFamily.name"}]}}},
	"rp_tr": {"properties": {"value": {"type": "string"}, "metadata": {"paths": [{"isParcelReference": true,
		"parcelReferenceType": ["route-policy"], "profile_type": "transport", "profile_name": "TP1", "profileId": "` + refTP + `",
		"parcel_type": "routing/ospf", "path": "routePolicy"}]}}},
	"acl": {"properties": {"value": {"type": "string"}, "metadata": {"paths": [{"isParcelReference": true,
		"parcelReferenceType": ["ipv4-acl"], "profile_type": "service", "profile_name": "SP1", "profileId": "` + refSP + `",
		"parcel_type": "lan/vpn/interface/ethernet", "path": "aclQos.ipv4AclEgress"}]}}}}}}]}]`

// referenceServer serves the variable schema and the parcel lists, and counts the requests per path.
func referenceServer(t *testing.T, lists map[string]string) (*ConfigurationGroupDevicesResource, map[string]int) {
	var mu sync.Mutex
	requests := make(map[string]int)
	responses := map[string]string{"/dataservice/v1/config-group/cg-id/device/variables/schema": referenceSchema}
	for path, list := range lists {
		responses["/dataservice/v1/feature-profile/sdwan/"+path] = list
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		requests[req.URL.Path]++
		mu.Unlock()
		body, ok := responses[req.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	client := &sdwan.Client{HttpClient: server.Client(), Url: server.URL, Token: "token", ManagerVersion: "20.18.5", AuthenticationMutex: &sync.Mutex{}}
	return &ConfigurationGroupDevicesResource{client: client}, requests
}

func referenceList(parcels ...string) string {
	items := make([]string, 0, len(parcels)/2)
	for i := 0; i < len(parcels); i += 2 {
		items = append(items, `{"parcelId": "`+parcels[i]+`", "payload": {"name": "`+parcels[i+1]+`"}}`)
	}
	return `{"data": [` + strings.Join(items, ", ") + `]}`
}

func referenceDevices(variables map[string]string) ConfigurationGroupDevices {
	data := ConfigurationGroupDevices{ConfigurationGroupId: types.StringValue("cg-id")}
	device := ConfigurationGroupDevicesDevices{Id: types.StringValue("C8K-1")}
	for _, name := range []string{"host_name", "rp_ospf", "rp_bgp", "rp_tr", "acl"} {
		if value, ok := variables[name]; ok {
			device.Variables = append(device.Variables, ConfigurationGroupDevicesDevicesVariables{Name: types.StringValue(name), Value: types.StringValue(value)})
		}
	}
	data.Devices = []ConfigurationGroupDevicesDevices{device}
	return data
}

func referenceValues(data ConfigurationGroupDevices) map[string]string {
	values := make(map[string]string)
	for _, variable := range data.Devices[0].Variables {
		values[variable.Name.ValueString()] = variable.Value.ValueString()
	}
	return values
}

const (
	spRoutePolicies = "service/" + refSP + "/route-policy"
	tpRoutePolicies = "transport/" + refTP + "/route-policy"
	spAcls          = "service/" + refSP + "/ipv4-acl"
)

func TestDeviceVariableReferences(t *testing.T) {
	r, _ := referenceServer(t, nil)
	varTypes, refs := r.getDeviceVariableTypes(context.Background(), "cg-id")
	if varTypes["host_name"] != "string" || varTypes["site_id"] != "integer" {
		t.Errorf("types: got %v", varTypes)
	}
	want := map[string][]referenceTarget{
		"rp_ospf": {{"service", refSP, "SP1", "route-policy"}},
		"rp_bgp":  {{"service", refSP, "SP1", "route-policy"}},
		"rp_tr":   {{"transport", refTP, "TP1", "route-policy"}},
		"acl":     {{"service", refSP, "SP1", "ipv4-acl"}},
	}
	if !maps.EqualFunc(refs, want, func(a, b []referenceTarget) bool { return len(a) == len(b) && a[0] == b[0] }) {
		t.Errorf("references: got %v, want %v", refs, want)
	}
}

func TestReferenceVariablesToIDs(t *testing.T) {
	lists := map[string]string{
		spRoutePolicies: referenceList(refRP1, "RP1", refRP2, "RP2"),
		tpRoutePolicies: referenceList(refTRP1, "TRP1"),
		spAcls:          referenceList("a1c00000-0000-4000-8000-000000000001", "ACL1"),
	}
	r, requests := referenceServer(t, lists)
	_, refs := r.getDeviceVariableTypes(context.Background(), "cg-id")

	out, err := withReferenceIDs(referenceDevices(map[string]string{
		"host_name": "router1", "rp_ospf": "RP1", "rp_bgp": "RP2", "rp_tr": "TRP1", "acl": "ACL1"}), refs, r.referenceParcels())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"host_name": "router1", "rp_ospf": refRP1, "rp_bgp": refRP2, "rp_tr": refTRP1, "acl": "a1c00000-0000-4000-8000-000000000001"}
	if got := referenceValues(out); !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	// Two variables reference the service route policies; they are listed once.
	if requests["/dataservice/v1/feature-profile/sdwan/"+spRoutePolicies] != 1 {
		t.Errorf("service route policies listed %d times, want 1", requests["/dataservice/v1/feature-profile/sdwan/"+spRoutePolicies])
	}

	// IDs and variables that are not references are sent unchanged, without listing anything.
	r, requests = referenceServer(t, lists)
	out, err = withReferenceIDs(referenceDevices(map[string]string{"host_name": "RP1", "rp_ospf": refRP2}), refs, r.referenceParcels())
	if got := referenceValues(out); err != nil || got["host_name"] != "RP1" || got["rp_ospf"] != refRP2 || len(requests) != 0 {
		t.Errorf("got %v, %v and %d requests; want the values unchanged and no request", got, err, len(requests))
	}
}

func TestReferenceVariablesToIDsErrors(t *testing.T) {
	cases := []struct {
		name, list, value, want string
		lookup                  bool
	}{
		{"unknown name", referenceList(refRP1, "RP1", refRP2, "RP2"), "NOPE", `device variable "rp_ospf" has value "NOPE", which is not the name of a route-policy in service profile "SP1"; available: RP1, RP2`, false},
		{"duplicate name", referenceList(refRP1, "RP1", refRP2, "RP1"), "RP1", `which is the name of 2 parcels`, false},
		{"list fails", "", "RP1", "failed to retrieve /v1/feature-profile/sdwan/" + spRoutePolicies, true},
	}
	for _, c := range cases {
		lists := map[string]string{}
		if c.list != "" {
			lists[spRoutePolicies] = c.list
		}
		r, _ := referenceServer(t, lists)
		_, refs := r.getDeviceVariableTypes(context.Background(), "cg-id")
		_, err := withReferenceIDs(referenceDevices(map[string]string{"rp_ospf": c.value}), refs, r.referenceParcels())
		var lookup referenceLookupError
		if err == nil || !strings.Contains(err.Error(), c.want) || errors.As(err, &lookup) != c.lookup {
			t.Errorf("%s: got %v, want an error containing %q (lookup error: %v)", c.name, err, c.want, c.lookup)
		}
	}
}

func TestReferenceVariablesToNames(t *testing.T) {
	lists := map[string]string{spRoutePolicies: referenceList(refRP1, "RP1", refRP2, "RP2")}
	read := func() ConfigurationGroupDevices {
		return referenceDevices(map[string]string{"host_name": "router1", "rp_ospf": refRP1, "rp_bgp": refRP2})
	}

	// The state holds names: the IDs read from the Manager become names again.
	r, _ := referenceServer(t, lists)
	data := read()
	if err := r.withReferenceNames(context.Background(), &data, &ConfigurationGroupDevices{Devices: referenceDevices(map[string]string{"rp_ospf": "RP1", "rp_bgp": "RP2"}).Devices}, false); err != nil {
		t.Fatal(err)
	}
	if got := referenceValues(data); got["rp_ospf"] != "RP1" || got["rp_bgp"] != "RP2" || got["host_name"] != "router1" {
		t.Errorf("got %v, want the route policy names", got)
	}

	// The state holds IDs or nothing: the IDs are kept and nothing is read.
	for _, original := range []*ConfigurationGroupDevices{nil, {}, {Devices: referenceDevices(map[string]string{"rp_ospf": refRP1}).Devices}} {
		r, requests := referenceServer(t, lists)
		data := read()
		if err := r.withReferenceNames(context.Background(), &data, original, false); err != nil || referenceValues(data)["rp_ospf"] != refRP1 || len(requests) != 0 {
			t.Errorf("original %v: got %v, %v and %d requests; want the ID kept and no request", original, referenceValues(data), err, len(requests))
		}
	}
}

func TestReferenceVariablesToNamesOnImport(t *testing.T) {
	// On import there is no state: every reference ID becomes a name, other values are kept.
	r, _ := referenceServer(t, map[string]string{spRoutePolicies: referenceList(refRP1, "RP1", refRP2, "RP2")})
	data := referenceDevices(map[string]string{"host_name": refRP1, "rp_ospf": refRP1, "rp_bgp": refRP2})
	if err := r.withReferenceNames(context.Background(), &data, &ConfigurationGroupDevices{}, true); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"host_name": refRP1, "rp_ospf": "RP1", "rp_bgp": "RP2"}
	if got := referenceValues(data); !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestReferenceVariablesDeployCompare(t *testing.T) {
	// Update compares IDs for the deploy, so a name and its ID are the same value, and another
	// policy, or a name that no longer resolves, is a change.
	r, _ := referenceServer(t, map[string]string{spRoutePolicies: referenceList(refRP1, "RP1", refRP2, "RP2")})
	_, refs := r.getDeviceVariableTypes(context.Background(), "cg-id")
	cases := []struct {
		name, plan, state string
		deploy            bool
	}{
		{"name in plan, ID in state", "RP1", refRP1, false},
		{"ID in plan, name in state", refRP1, "RP1", false},
		{"other policy", "RP2", refRP1, true},
		{"state name no longer resolves", "RP1", "GONE", true},
	}
	for _, c := range cases {
		parcels := r.referenceParcels()
		plan, err := withReferenceIDs(referenceDevices(map[string]string{"host_name": "router1", "rp_ospf": c.plan}), refs, parcels)
		if err != nil {
			t.Fatal(err)
		}
		state, _ := withReferenceIDs(referenceDevices(map[string]string{"host_name": "router1", "rp_ospf": c.state}), refs, parcels)
		if got := len(plan.getUpdatedDevices(context.Background(), &state)) > 0; got != c.deploy {
			t.Errorf("%s: deploy %v, want %v", c.name, got, c.deploy)
		}
	}
}

func TestConfigGroupDeviceVariablesEmptyValue(t *testing.T) {
	res := gjson.Parse(`{"devices": [{"device-id": "C8K-1", "variables": [
		{"name": "host_name", "value": "router1"},
		{"name": "rp_eigrp", "value": "", "description": ""},
		{"name": "rp_ospf"}]}]}`)
	for _, c := range []struct {
		name       string
		configured bool
		want       []string
	}{{"not configured", false, []string{"host_name"}}, {"configured empty", true, []string{"host_name", "rp_eigrp"}}} {
		original := referenceDevices(map[string]string{"host_name": "router1"})
		if c.configured {
			original.Devices[0].Variables = append(original.Devices[0].Variables, ConfigurationGroupDevicesDevicesVariables{Name: types.StringValue("rp_eigrp"), Value: types.StringValue("")})
		}
		data := referenceDevices(map[string]string{"host_name": "router1"})
		data.fromBodyConfigGroupDeviceVariables(context.Background(), res, &original)
		var got []string
		for _, variable := range data.Devices[0].Variables {
			got = append(got, variable.Name.ValueString())
		}
		if strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
