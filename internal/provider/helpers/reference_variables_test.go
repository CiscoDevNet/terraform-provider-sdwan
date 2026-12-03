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

const routePolicies = `{"data": [
	{"parcelId": "` + rp1ID + `", "payload": {"name": "RP1"}},
	{"parcelId": "` + rp2ID + `", "payload": {"name": "RP2"}}]}`

func TestFindReferenceVariables(t *testing.T) {
	cases := []struct {
		name, payload string
		want          map[string]string
	}{
		{"ospf", ospfPayload, map[string]string{"rp_feature": "route-policy", "rp_redistribute": "route-policy"}},
		{"ospfv3", ospfv3Payload, map[string]string{"rp_v3": "route-policy"}},
		{"no route policy", `{"data": {"routePolicy": {"optionType": "default"}}}`, map[string]string{}},
	}
	for _, c := range cases {
		if got := FindReferenceVariables(gjson.Parse(c.payload)); !maps.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func newServiceResolver() *ReferenceResolver {
	r := NewReferenceResolver()
	var sources []ReferenceSource
	sources = append(sources, r.AddVariables("service", "sp1-id", "SP1", gjson.Parse(ospfPayload))...)
	sources = append(sources, r.AddVariables("service", "sp1-id", "SP1", gjson.Parse(ospfv3Payload))...)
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
		for _, s := range r.AddVariables("service", profile+"-id", profile, gjson.Parse(ospfPayload)) {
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
