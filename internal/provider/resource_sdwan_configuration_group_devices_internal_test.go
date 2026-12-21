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
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

const (
	refRP1  = "f4db4e1e-093e-4ca9-8faa-df32ec26b384"
	refRP2  = "03bf3407-6c54-47b6-b66c-6d4c4b81556a"
	refTRP1 = "6a1b0a1e-6b7e-4f4c-9d0e-2f1c0a9b8c7d"
	refACL1 = "a1c00000-0000-4000-8000-000000000001"
	refSP   = "266c2fcf-0000-4000-8000-000000000001"
	refTP   = "266c2fcf-0000-4000-8000-000000000002"
)

var (
	spRoutePolicies = referenceTarget{"service", refSP, "SP1", "route-policy"}
	tpRoutePolicies = referenceTarget{"transport", refTP, "TP1", "route-policy"}
	spAcls          = referenceTarget{"service", refSP, "SP1", "ipv4-acl"}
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

func referenceRefs() map[string][]referenceTarget {
	_, refs := deviceVariableTypes(gjson.Parse(referenceSchema))
	return refs
}

// referenceList is the response of a parcel list: pairs of parcel ID and name.
func referenceList(parcels ...string) string {
	items := make([]string, 0, len(parcels)/2)
	for i := 0; i < len(parcels); i += 2 {
		items = append(items, `{"parcelId": "`+parcels[i]+`", "payload": {"name": "`+parcels[i+1]+`"}}`)
	}
	return `{"data": [` + strings.Join(items, ", ") + `]}`
}

// referenceParcelsOf lists the parcels of a target from lists; a target without a list fails as a
// Manager read failure.
func referenceParcelsOf(lists map[referenceTarget]string) func(referenceTarget) ([]gjson.Result, error) {
	return func(target referenceTarget) ([]gjson.Result, error) {
		list, ok := lists[target]
		if !ok {
			return nil, referenceLookupError{fmt.Errorf("failed to retrieve %s", target)}
		}
		return gjson.Parse(list).Get("data").Array(), nil
	}
}

// noParcels fails the test when a parcel list is read.
func noParcels(t *testing.T) func(referenceTarget) ([]gjson.Result, error) {
	return func(target referenceTarget) ([]gjson.Result, error) {
		t.Errorf("unexpected list of %s", target)
		return nil, nil
	}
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

func TestDeviceVariableReferences(t *testing.T) {
	varTypes, refs := deviceVariableTypes(gjson.Parse(referenceSchema))
	if varTypes["host_name"] != "string" || varTypes["site_id"] != "integer" {
		t.Errorf("types: got %v", varTypes)
	}
	want := map[string][]referenceTarget{
		"rp_ospf": {spRoutePolicies},
		"rp_bgp":  {spRoutePolicies},
		"rp_tr":   {tpRoutePolicies},
		"acl":     {spAcls},
	}
	if !maps.EqualFunc(refs, want, func(a, b []referenceTarget) bool { return len(a) == len(b) && a[0] == b[0] }) {
		t.Errorf("references: got %v, want %v", refs, want)
	}
}

func TestReferenceVariablesToIDs(t *testing.T) {
	parcels := referenceParcelsOf(map[referenceTarget]string{
		spRoutePolicies: referenceList(refRP1, "RP1", refRP2, "RP2"),
		tpRoutePolicies: referenceList(refTRP1, "TRP1"),
		spAcls:          referenceList(refACL1, "ACL1"),
	})
	out, err := withReferenceIDs(referenceDevices(map[string]string{
		"host_name": "router1", "rp_ospf": "RP1", "rp_bgp": "RP2", "rp_tr": "TRP1", "acl": "ACL1"}), referenceRefs(), parcels)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"host_name": "router1", "rp_ospf": refRP1, "rp_bgp": refRP2, "rp_tr": refTRP1, "acl": refACL1}
	if got := referenceValues(out); !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	// IDs and variables that are not references are sent unchanged, without listing anything.
	out, err = withReferenceIDs(referenceDevices(map[string]string{"host_name": "RP1", "rp_ospf": refRP2}), referenceRefs(), noParcels(t))
	if got := referenceValues(out); err != nil || got["host_name"] != "RP1" || got["rp_ospf"] != refRP2 {
		t.Errorf("got %v, %v; want the values unchanged", got, err)
	}
}

func TestReferenceVariablesToIDsErrors(t *testing.T) {
	cases := []struct {
		name, list, value, want string
		lookup                  bool
	}{
		{"unknown name", referenceList(refRP1, "RP1", refRP2, "RP2"), "NOPE", `device variable "rp_ospf" has value "NOPE", which is not the name of a route-policy in service profile "SP1"; available: RP1, RP2`, false},
		{"duplicate name", referenceList(refRP1, "RP1", refRP2, "RP1"), "RP1", `which is the name of 2 parcels`, false},
		{"list fails", "", "RP1", "failed to retrieve route-policy in service profile", true},
	}
	for _, c := range cases {
		lists := map[referenceTarget]string{}
		if c.list != "" {
			lists[spRoutePolicies] = c.list
		}
		_, err := withReferenceIDs(referenceDevices(map[string]string{"rp_ospf": c.value}), referenceRefs(), referenceParcelsOf(lists))
		var lookup referenceLookupError
		if err == nil || !strings.Contains(err.Error(), c.want) || errors.As(err, &lookup) != c.lookup {
			t.Errorf("%s: got %v, want an error containing %q (lookup error: %v)", c.name, err, c.want, c.lookup)
		}
	}
}

func TestReferenceVariablesToNames(t *testing.T) {
	parcels := referenceParcelsOf(map[referenceTarget]string{spRoutePolicies: referenceList(refRP1, "RP1", refRP2, "RP2")})
	read := func() ConfigurationGroupDevices {
		return referenceDevices(map[string]string{"host_name": "router1", "rp_ospf": refRP1, "rp_bgp": refRP2})
	}

	// The state holds names: the IDs read from the Manager become names again.
	data := read()
	original := &ConfigurationGroupDevices{Devices: referenceDevices(map[string]string{"rp_ospf": "RP1", "rp_bgp": "RP2"}).Devices}
	if !needsReferenceNames(&data, original, false) {
		t.Fatal("needsReferenceNames = false, want true")
	}
	if err := replaceReferenceNames(&data, original, false, referenceRefs(), parcels); err != nil {
		t.Fatal(err)
	}
	if got := referenceValues(data); got["rp_ospf"] != "RP1" || got["rp_bgp"] != "RP2" || got["host_name"] != "router1" {
		t.Errorf("got %v, want the route policy names", got)
	}

	// The state holds IDs or nothing: nothing to replace, so the schema and the parcels are not read.
	for _, original := range []*ConfigurationGroupDevices{nil, {}, {Devices: referenceDevices(map[string]string{"rp_ospf": refRP1}).Devices}} {
		data := read()
		if needsReferenceNames(&data, original, false) {
			t.Errorf("original %v: needsReferenceNames = true, want false", original)
		}
	}
}

func TestReferenceVariablesToNamesOnImport(t *testing.T) {
	// On import there is no state: every reference ID becomes a name, other values are kept.
	parcels := referenceParcelsOf(map[referenceTarget]string{spRoutePolicies: referenceList(refRP1, "RP1", refRP2, "RP2")})
	data := referenceDevices(map[string]string{"host_name": refRP1, "rp_ospf": refRP1, "rp_bgp": refRP2})
	if !needsReferenceNames(&data, &ConfigurationGroupDevices{}, true) {
		t.Fatal("needsReferenceNames = false, want true")
	}
	if err := replaceReferenceNames(&data, &ConfigurationGroupDevices{}, true, referenceRefs(), parcels); err != nil {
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
	parcels := referenceParcelsOf(map[referenceTarget]string{spRoutePolicies: referenceList(refRP1, "RP1", refRP2, "RP2")})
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
		plan, err := withReferenceIDs(referenceDevices(map[string]string{"host_name": "router1", "rp_ospf": c.plan}), referenceRefs(), parcels)
		if err != nil {
			t.Fatal(err)
		}
		state, _ := withReferenceIDs(referenceDevices(map[string]string{"host_name": "router1", "rp_ospf": c.state}), referenceRefs(), parcels)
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
