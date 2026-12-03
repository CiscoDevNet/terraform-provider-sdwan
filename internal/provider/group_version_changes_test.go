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
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func versionList(values ...attr.Value) types.List {
	return types.ListValueMust(types.StringType, values)
}

// The three groups track the versions of what they contain in a list that can hold nulls: a CLI
// config or associate resource has no version until it is updated, for example after an import.
// A change next to a null entry must still count as a change.
func TestGroupVersionChanged(t *testing.T) {
	s := types.StringValue
	null := types.StringNull()
	unknown := types.StringUnknown()

	// The same cases run through every group.
	groups := map[string]func(plan, state types.List) bool{
		"configuration group": func(plan, state types.List) bool {
			st := ConfigurationGroup{FeatureVersions: state}
			return ConfigurationGroup{FeatureVersions: plan}.hasFeatureVersionChanges(context.Background(), &st)
		},
		"policy group": func(plan, state types.List) bool {
			st := PolicyGroup{PolicyVersions: state}
			return PolicyGroup{PolicyVersions: plan}.hasPolicyVersionChanges(context.Background(), &st)
		},
		"activate topology group": func(plan, state types.List) bool {
			st := ActivateTopologyGroup{FeatureVersions: state}
			return ActivateTopologyGroup{FeatureVersions: plan}.hasFeatureVersionChanges(context.Background(), &st)
		},
	}

	cases := []struct {
		name        string
		plan, state types.List
		want        bool
	}{
		{"same list", versionList(s("0"), s("1")), versionList(s("0"), s("1")), false},
		{"value changed", versionList(s("0"), s("2")), versionList(s("0"), s("1")), true},
		{"longer plan", versionList(s("0"), s("1"), s("0")), versionList(s("0"), s("1")), true},
		{"shorter plan", versionList(s("0")), versionList(s("0"), s("1")), true},
		{"both null lists", types.ListNull(types.StringType), types.ListNull(types.StringType), false},
		{"null and empty list", types.ListNull(types.StringType), versionList(), false},
		{"both empty", versionList(), versionList(), false},
		{"plan list, state null (import)", versionList(s("0")), types.ListNull(types.StringType), true},
		{"same nulls at the same positions", versionList(null, s("0"), null, s("1")), versionList(null, s("0"), null, s("1")), false},
		{"value changed next to nulls", versionList(null, s("0"), null, s("2")), versionList(null, s("0"), null, s("1")), true},
		{"null becomes a version", versionList(s("1"), s("0")), versionList(null, s("0")), true},
		{"version becomes null", versionList(null, s("0")), versionList(s("1"), s("0")), true},
		{"nulls at different positions", versionList(null, s("0"), s("1")), versionList(s("0"), null, s("1")), true},
		{"unknown element against a version", versionList(unknown, s("0")), versionList(s("1"), s("0")), true},
		{"unknown list", types.ListUnknown(types.StringType), versionList(s("0")), true},
	}

	for group, changed := range groups {
		for _, tc := range cases {
			t.Run(group+"/"+tc.name, func(t *testing.T) {
				if got := changed(tc.plan, tc.state); got != tc.want {
					t.Errorf("changed = %v, want %v", got, tc.want)
				}
			})
		}
	}
}
