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
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/hashicorp/go-version"
	"github.com/tidwall/gjson"
)

// Some feature parcels reference another parcel by its ID, and SD-WAN Manager lets that reference
// be a device variable, e.g. {"routePolicy": {"refId": {"optionType": "variable", "value": "{{rp}}"}}}.
// The value of such a variable must be the ID of the referenced parcel. The registry below lists
// where these references can be, so configuration group devices can take the referenced parcel's
// name as the variable value and send its ID.

// ReferenceVariableSources lists, per feature profile type, the parcel endpoints (relative to
// /v1/feature-profile/sdwan/{type}/{profileId}/) that can hold device variable references, and per
// endpoint the keys holding a refId, mapped to the endpoint of the referenced parcels in the same
// feature profile. Keys are per endpoint because some are generic ("name", "policy").
// Add an endpoint or key here to support references in another feature.
var ReferenceVariableSources = map[string]map[string]map[string]string{
	"service": {
		"routing/ospf":        {"routePolicy": "route-policy"},
		"routing/ospfv3/ipv4": {"routePolicy": "route-policy", "policyName": "route-policy"},
		"routing/ospfv3/ipv6": {"routePolicy": "route-policy", "policyName": "route-policy"},
		// in/out neighbor policies, redistribute policies and the table map (addressFamily.name)
		"routing/bgp": {"routePolicy": "route-policy", "inRoutePolicy": "route-policy", "outRoutePolicy": "route-policy", "name": "route-policy"},
		// redistribute policies and the table map (tableMap.name)
		"routing/eigrp": {"routePolicy": "route-policy", "name": "route-policy"},
		// OMP advertise and route leak policies, and route leak redistribution policies
		"lan/vpn": {"routePolicy": "route-policy", "policy": "route-policy"},
	},
	"transport": {
		"routing/ospf":        {"routePolicy": "route-policy"},
		"routing/ospfv3/ipv4": {"routePolicy": "route-policy", "policyName": "route-policy"},
		"routing/ospfv3/ipv6": {"routePolicy": "route-policy", "policyName": "route-policy"},
		"routing/bgp":         {"routePolicy": "route-policy", "inRoutePolicy": "route-policy", "outRoutePolicy": "route-policy", "name": "route-policy"},
	},
}

// SD-WAN Manager accepts a device variable in a refId only from this version.
var minReferenceVariableVersion = version.Must(version.NewVersion("20.18.5"))

// SupportsReferenceVariables reports whether the Manager can have device variables in parcel
// references, so they need resolving. An unknown version is treated as supporting them.
func SupportsReferenceVariables(managerVersion string) bool {
	v, err := version.NewVersion(managerVersion)
	if err != nil {
		return true
	}
	return v.GreaterThanOrEqual(minReferenceVariableVersion)
}

// IsNotFound reports whether err is the HTTP 404 error returned by the go-sdwan client
// ("HTTP Request failed: StatusCode 404").
func IsNotFound(err error) bool {
	return err != nil && strings.HasSuffix(err.Error(), "StatusCode 404")
}

var uuidRegex = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// IsUUID reports whether s is a UUID, the format of SD-WAN Manager parcel IDs.
func IsUUID(s string) bool {
	return uuidRegex.MatchString(s)
}

// FindReferenceVariables returns the device variables used as parcel references in payload, under
// the given keys (see ReferenceVariableSources), mapped to the endpoint of the referenced parcels.
func FindReferenceVariables(payload gjson.Result, keys map[string]string) map[string]string {
	found := make(map[string]string)
	var walk func(key string, v gjson.Result)
	walk = func(key string, v gjson.Result) {
		if v.IsArray() {
			for _, item := range v.Array() {
				walk("", item)
			}
			return
		}
		if !v.IsObject() {
			return
		}
		if target, ok := keys[key]; ok {
			ref := v.Get("refId")
			if ref.Get("optionType").String() == "variable" {
				if name := strings.TrimSpace(strings.Trim(ref.Get("value").String(), "{}")); name != "" {
					found[name] = target
				}
			}
		}
		v.ForEach(func(k, child gjson.Result) bool {
			walk(k.String(), child)
			return true
		})
	}
	walk("", payload)
	return found
}

// ReferenceSource is where a reference variable is used: the feature profile and the endpoint of
// the parcels it references there.
type ReferenceSource struct {
	ProfileType string
	ProfileId   string
	ProfileName string
	Target      string
}

func (s ReferenceSource) String() string {
	return fmt.Sprintf("%s profile %q (%s)", s.ProfileType, s.ProfileName, s.Target)
}

// ReferenceResolver converts the values of reference variables between parcel names and IDs.
type ReferenceResolver struct {
	variables map[string][]ReferenceSource
	names     map[ReferenceSource]map[string]string // name -> ID
	ids       map[ReferenceSource]map[string]string // ID -> name
}

// NewReferenceResolver returns an empty resolver; add usages with AddVariables and the parcels
// they can reference with AddParcels.
func NewReferenceResolver() *ReferenceResolver {
	return &ReferenceResolver{
		variables: make(map[string][]ReferenceSource),
		names:     make(map[ReferenceSource]map[string]string),
		ids:       make(map[ReferenceSource]map[string]string),
	}
}

// AddVariables records the reference variables found under keys in a parcel payload of the given
// profile and returns the sources they need parcels for.
func (r *ReferenceResolver) AddVariables(profileType, profileId, profileName string, keys map[string]string, payload gjson.Result) []ReferenceSource {
	var sources []ReferenceSource
	for name, target := range FindReferenceVariables(payload, keys) {
		source := ReferenceSource{ProfileType: profileType, ProfileId: profileId, ProfileName: profileName, Target: target}
		if !slices.Contains(r.variables[name], source) {
			r.variables[name] = append(r.variables[name], source)
		}
		if !slices.Contains(sources, source) {
			sources = append(sources, source)
		}
	}
	return sources
}

// AddParcels records the parcels of a source, from a list response {"data": [{"parcelId", "payload": {"name"}}]}.
func (r *ReferenceResolver) AddParcels(source ReferenceSource, list gjson.Result) {
	names, ids := make(map[string]string), make(map[string]string)
	list.Get("data").ForEach(func(_, parcel gjson.Result) bool {
		id, name := parcel.Get("parcelId").String(), parcel.Get("payload.name").String()
		if id != "" && name != "" {
			names[name] = id
			ids[id] = name
		}
		return true
	})
	r.names[source], r.ids[source] = names, ids
}

// IsReference reports whether variable is used as a parcel reference.
func (r *ReferenceResolver) IsReference(variable string) bool {
	return r != nil && len(r.variables[variable]) > 0
}

// ToID returns the value to send for variable: the ID of the parcel named value when variable is a
// reference, otherwise value unchanged. A value that is already an ID is sent unchanged.
func (r *ReferenceResolver) ToID(variable, value string) (string, error) {
	if !r.IsReference(variable) || IsUUID(value) {
		return value, nil
	}
	sources := r.variables[variable]
	if len(sources) > 1 {
		used := make([]string, 0, len(sources))
		for _, s := range sources {
			used = append(used, s.String())
		}
		sort.Strings(used)
		return "", fmt.Errorf("device variable %q references parcels in more than one place (%s); use a different variable name in each", variable, strings.Join(used, ", "))
	}
	if id, ok := r.names[sources[0]][value]; ok {
		return id, nil
	}
	available := make([]string, 0, len(r.names[sources[0]]))
	for name := range r.names[sources[0]] {
		available = append(available, name)
	}
	sort.Strings(available)
	return "", fmt.Errorf("device variable %q has value %q, which is not a %s in %s; available: %s", variable, value, sources[0].Target, sources[0].String(), strings.Join(available, ", "))
}

// ToName returns the name of the parcel with ID value when variable is a reference, otherwise (or
// when no parcel has that ID) value unchanged.
func (r *ReferenceResolver) ToName(variable, value string) string {
	if !r.IsReference(variable) || len(r.variables[variable]) != 1 {
		return value
	}
	if name, ok := r.ids[r.variables[variable][0]][value]; ok {
		return name
	}
	return value
}
