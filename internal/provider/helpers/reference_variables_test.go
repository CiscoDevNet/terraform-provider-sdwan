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

package helpers

import (
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

const (
	rp1ID = "f4db4e1e-093e-4ca9-8faa-df32ec26b384"
	rp2ID = "03bf3407-6c54-47b6-b66c-6d4c4b81556a"
)

// OSPF payload with a feature level and a redistribute level reference variable, and an unrelated variable.
const ospfPayload = `{"name": "ospf1", "data": {
	"routerId": {"optionType": "variable", "value": "{{router_id}}"},
	"routePolicy": {"refId": {"optionType": "variable", "value": "{{rp_feature}}"}},
	"redistribute": [{"protocol": {"optionType": "global", "value": "static"},
		"routePolicy": {"refId": {"optionType": "variable", "value": "{{ rp_redistribute }}"}}}]}}`

// OSPFv3 payload: policyName under advanced, and a global reference that is not a variable.
const ospfv3Payload = `{"name": "ospf3", "data": {
	"advanced": {"policyName": {"refId": {"optionType": "variable", "value": "{{rp_v3}}"}}},
	"redistribute": [{"routePolicy": {"refId": {"optionType": "global", "value": "` + rp1ID + `"}}}]}}`

// BGP payload: neighbor in/out policies, IPv4 and IPv6 redistribute policies and the IPv4 table map.
const bgpPayload = `{"name": "bgp1", "data": {
	"neighbor": [{"address": {"optionType": "global", "value": "10.0.0.1"},
		"addressFamily": [{"familyType": {"optionType": "global", "value": "ipv4-unicast"},
			"inRoutePolicy": {"refId": {"optionType": "variable", "value": "{{rp_in}}"}},
			"outRoutePolicy": {"refId": {"optionType": "variable", "value": "{{rp_out}}"}}}]}],
	"addressFamily": {"name": {"refId": {"optionType": "variable", "value": "{{rp_table_map}}"}},
		"redistribute": [{"routePolicy": {"refId": {"optionType": "variable", "value": "{{rp_bgp_v4}}"}}}]},
	"ipv6AddressFamily": {"redistribute": [{"routePolicy": {"refId": {"optionType": "variable", "value": "{{rp_bgp_v6}}"}}}]}}}`

// EIGRP payload: redistribute policy and the table map.
const eigrpPayload = `{"name": "eigrp1", "data": {
	"addressFamily": {"redistribute": [{"protocol": {"optionType": "global", "value": "ospf"},
		"routePolicy": {"refId": {"optionType": "variable", "value": "{{rp_eigrp}}"}}}]},
	"tableMap": {"name": {"refId": {"optionType": "variable", "value": "{{rp_eigrp_table_map}}"}},
		"filter": {"optionType": "default", "value": false}}}}`

// LAN VPN payload: route leak between services with its redistribution policy.
const lanVpnPayload = `{"name": "vpn1", "data": {
	"routeLeakBetweenServices": [{"routePolicy": {"refId": {"optionType": "variable", "value": "{{rp_leak}}"}},
		"redistributeToProtocol": [{"protocol": {"optionType": "global", "value": "bgp"},
			"policy": {"refId": {"optionType": "variable", "value": "{{rp_leak_redistribute}}"}}}]}]}}`

const routePolicies = `{"data": [
	{"parcelId": "` + rp1ID + `", "payload": {"name": "RP1"}},
	{"parcelId": "` + rp2ID + `", "payload": {"name": "RP2"}}]}`

func TestFindReferenceVariables(t *testing.T) {
	keys := func(profileType, endpoint string) map[string]string {
		return ReferenceVariableSources[profileType][endpoint]
	}
	cases := []struct {
		name, payload string
		keys          map[string]string
		want          map[string]string
	}{
		{"ospf", ospfPayload, keys("service", "routing/ospf"), map[string]string{"rp_feature": "route-policy", "rp_redistribute": "route-policy"}},
		{"ospfv3", ospfv3Payload, keys("service", "routing/ospfv3/ipv4"), map[string]string{"rp_v3": "route-policy"}},
		{"transport ospf", ospfPayload, keys("transport", "routing/ospf"), map[string]string{"rp_feature": "route-policy", "rp_redistribute": "route-policy"}},
		{"transport ospfv3", ospfv3Payload, keys("transport", "routing/ospfv3/ipv6"), map[string]string{"rp_v3": "route-policy"}},
		{"bgp", bgpPayload, keys("service", "routing/bgp"), map[string]string{
			"rp_in": "route-policy", "rp_out": "route-policy", "rp_table_map": "route-policy", "rp_bgp_v4": "route-policy", "rp_bgp_v6": "route-policy"}},
		{"transport bgp", bgpPayload, keys("transport", "routing/bgp"), map[string]string{
			"rp_in": "route-policy", "rp_out": "route-policy", "rp_table_map": "route-policy", "rp_bgp_v4": "route-policy", "rp_bgp_v6": "route-policy"}},
		{"eigrp", eigrpPayload, keys("service", "routing/eigrp"), map[string]string{"rp_eigrp": "route-policy", "rp_eigrp_table_map": "route-policy"}},
		{"lan vpn", lanVpnPayload, keys("service", "lan/vpn"), map[string]string{"rp_leak": "route-policy", "rp_leak_redistribute": "route-policy"}},
		// "policy" and "name" are only registered where they hold a route policy: with the OSPF keys,
		// only routePolicy is found and the policy under redistributeToProtocol is not.
		{"key not registered for endpoint", lanVpnPayload, keys("service", "routing/ospf"), map[string]string{"rp_leak": "route-policy"}},
		{"name not registered for endpoint", bgpPayload, keys("service", "routing/ospf"), map[string]string{"rp_bgp_v4": "route-policy", "rp_bgp_v6": "route-policy"}},
		{"no route policy", `{"data": {"routePolicy": {"optionType": "default"}}}`, keys("service", "routing/ospf"), map[string]string{}},
	}
	for _, c := range cases {
		if got := FindReferenceVariables(gjson.Parse(c.payload), c.keys); !maps.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func newServiceResolver() *ReferenceResolver {
	r := NewReferenceResolver()
	var sources []ReferenceSource
	service := ReferenceVariableSources["service"]
	sources = append(sources, r.AddVariables("service", "sp1-id", "SP1", service["routing/ospf"], gjson.Parse(ospfPayload))...)
	sources = append(sources, r.AddVariables("service", "sp1-id", "SP1", service["routing/ospfv3/ipv4"], gjson.Parse(ospfv3Payload))...)
	sources = append(sources, r.AddVariables("service", "sp1-id", "SP1", service["routing/bgp"], gjson.Parse(bgpPayload))...)
	sources = append(sources, r.AddVariables("service", "sp1-id", "SP1", service["lan/vpn"], gjson.Parse(lanVpnPayload))...)
	for _, s := range sources {
		r.AddParcels(s, gjson.Parse(routePolicies))
	}
	return r
}

func TestReferenceResolverToID(t *testing.T) {
	r := newServiceResolver()
	cases := []struct {
		name, variable, value, want string
	}{
		{"feature level name", "rp_feature", "RP1", rp1ID},
		{"redistribute level name", "rp_redistribute", "RP2", rp2ID},
		{"ospfv3 name", "rp_v3", "RP2", rp2ID},
		{"bgp neighbor in policy", "rp_in", "RP1", rp1ID},
		{"bgp table map", "rp_table_map", "RP2", rp2ID},
		{"lan vpn route leak redistribution", "rp_leak_redistribute", "RP1", rp1ID},
		{"already an ID", "rp_feature", rp2ID, rp2ID},
		{"not a reference", "router_id", "1.1.1.1", "1.1.1.1"},
		{"unknown variable", "host_name", "RP1", "RP1"},
	}
	for _, c := range cases {
		got, err := r.ToID(c.variable, c.value)
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v, want %q", c.name, got, err, c.want)
		}
	}
}

func TestReferenceResolverToIDUnknownName(t *testing.T) {
	_, err := newServiceResolver().ToID("rp_feature", "MISSING")
	if err == nil || !strings.Contains(err.Error(), `"MISSING"`) || !strings.Contains(err.Error(), "available: RP1, RP2") {
		t.Errorf("got %v, want an error naming the value and the available route policies", err)
	}
}

func TestReferenceResolverToIDAmbiguous(t *testing.T) {
	r := NewReferenceResolver()
	for _, profile := range []string{"SP1", "SP2"} {
		for _, s := range r.AddVariables("service", profile+"-id", profile, ReferenceVariableSources["service"]["routing/ospf"], gjson.Parse(ospfPayload)) {
			r.AddParcels(s, gjson.Parse(routePolicies))
		}
	}
	if _, err := r.ToID("rp_feature", "RP1"); err == nil || !strings.Contains(err.Error(), "more than one place") {
		t.Errorf("got %v, want an ambiguity error", err)
	}
	if got := r.ToName("rp_feature", rp1ID); got != rp1ID {
		t.Errorf("ambiguous ToName: got %q, want the ID unchanged", got)
	}
}

// The same variable used for route policies in the service and the transport profile of a group.
func TestReferenceResolverToIDAmbiguousAcrossProfileTypes(t *testing.T) {
	r := NewReferenceResolver()
	sources := r.AddVariables("service", "sp1-id", "SP1", ReferenceVariableSources["service"]["routing/bgp"], gjson.Parse(bgpPayload))
	sources = append(sources, r.AddVariables("transport", "tp1-id", "TP1", ReferenceVariableSources["transport"]["routing/bgp"], gjson.Parse(bgpPayload))...)
	for _, s := range sources {
		r.AddParcels(s, gjson.Parse(routePolicies))
	}
	_, err := r.ToID("rp_in", "RP1")
	if err == nil || !strings.Contains(err.Error(), `service profile "SP1"`) || !strings.Contains(err.Error(), `transport profile "TP1"`) {
		t.Errorf("got %v, want an ambiguity error naming both profiles", err)
	}
}

func TestReferenceResolverToName(t *testing.T) {
	r := newServiceResolver()
	cases := []struct {
		name, variable, value, want string
	}{
		{"reference ID", "rp_redistribute", rp1ID, "RP1"},
		{"unknown ID", "rp_feature", "11111111-2222-3333-4444-555555555555", "11111111-2222-3333-4444-555555555555"},
		{"not a reference", "router_id", rp1ID, rp1ID},
	}
	for _, c := range cases {
		if got := r.ToName(c.variable, c.value); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	var nilResolver *ReferenceResolver
	if got := nilResolver.ToName("rp_feature", rp1ID); got != rp1ID {
		t.Errorf("nil resolver: got %q", got)
	}
}

func TestSupportsReferenceVariables(t *testing.T) {
	cases := map[string]bool{"20.15.4": false, "20.18.4": false, "20.18.5": true, "20.18.5.1": true, "26.1.1": true, "": true, "x": true}
	for v, want := range cases {
		if got := SupportsReferenceVariables(v); got != want {
			t.Errorf("%q: got %v, want %v", v, got, want)
		}
	}
}

func TestIsNotFound(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		// The wording of the go-sdwan client for a non-retried 4xx response.
		{fmt.Errorf("HTTP Request failed: StatusCode %v", 404), true},
		{fmt.Errorf("HTTP Request failed: StatusCode %v", 403), false},
		{fmt.Errorf("HTTP Request failed: StatusCode %v", 4040), false},
		{errors.New("timeout"), false},
		{nil, false},
	}
	for _, c := range cases {
		if got := IsNotFound(c.err); got != c.want {
			t.Errorf("%v: got %v, want %v", c.err, got, c.want)
		}
	}
}
