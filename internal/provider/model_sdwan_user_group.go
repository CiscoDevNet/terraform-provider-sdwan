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
	"context"

	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types
type UserGroup struct {
	Id              types.String     `tfsdk:"id"`
	Name            types.String     `tfsdk:"name"`
	Description     types.String     `tfsdk:"description"`
	MaxUserSessions types.Int64      `tfsdk:"max_user_sessions"`
	Tasks           []UserGroupTasks `tfsdk:"tasks"`
}

type UserGroupTasks struct {
	Feature    types.String `tfsdk:"feature"`
	Permission types.String `tfsdk:"permission"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath
func (data UserGroup) getPath() string {
	return "/admin/usergroup/"
}

// End of section. //template:end getPath

// userGroupPermissionToFlags maps the Terraform "permission" value to the API task flags
// (enabled, read, write). Unknown values are treated as deny.
func userGroupPermissionToFlags(permission string) (bool, bool, bool) {
	switch permission {
	case "write":
		return true, true, true
	case "read":
		return true, true, false
	default:
		return false, false, false
	}
}

// userGroupFlagsToPermission maps the API task flags back to the Terraform "permission" value:
// write if write is set, else read if read is set, else deny.
func userGroupFlagsToPermission(task gjson.Result) string {
	if task.Get("write").Bool() {
		return "write"
	}
	if task.Get("read").Bool() {
		return "read"
	}
	return "deny"
}

// userGroupTaskBody renders a single API task object.
func userGroupTaskBody(feature, permission string) string {
	enabled, read, write := userGroupPermissionToFlags(permission)
	itemBody, _ := sjson.Set("", "feature", feature)
	itemBody, _ = sjson.Set(itemBody, "enabled", enabled)
	itemBody, _ = sjson.Set(itemBody, "read", read)
	itemBody, _ = sjson.Set(itemBody, "write", write)
	return itemBody
}

// toBody is hand-maintained (not generated) because "permission" is not an API field: the API
// models each task as three booleans (enabled/read/write), which the generator cannot derive
// from a single enum. groupMaxUserSessions is only sent when set and the Manager is >= 20.18
// (20.15 silently drops it). Used as-is for POST; Update builds its PUT body via
// toBodyWithCurrentTasks so that tasks removed from config are explicitly denied.
func (data UserGroup) toBody(ctx context.Context, ver *version.Version) string {
	body := ""
	if !data.Name.IsNull() {
		body, _ = sjson.Set(body, "groupName", data.Name.ValueString())
	}
	body, _ = sjson.Set(body, "groupDesc", data.Description.ValueString())
	if !data.MaxUserSessions.IsNull() && !data.MaxUserSessions.IsUnknown() && ver.GreaterThanOrEqual(version.Must(version.NewVersion("20.18.0"))) {
		body, _ = sjson.Set(body, "groupMaxUserSessions", data.MaxUserSessions.ValueInt64())
	}
	body, _ = sjson.Set(body, "tasks", []interface{}{})
	for _, item := range data.Tasks {
		body, _ = sjson.SetRaw(body, "tasks.-1", userGroupTaskBody(item.Feature.ValueString(), item.Permission.ValueString()))
	}
	return body
}

// toBodyWithCurrentTasks builds the PUT body for Update. The PUT endpoint only changes the tasks
// present in the body (omitted tasks keep their previous value), so to make the configured tasks
// authoritative every task the role currently has (from its own GET, the list differs per Manager
// version and per role, so it is never hardcoded) is first reset to deny and then the configured
// tasks are overlaid; configured features not yet present are appended. This mirrors the UI,
// which always sends the full task list.
func (data UserGroup) toBodyWithCurrentTasks(ctx context.Context, ver *version.Version, current gjson.Result) string {
	configured := make(map[string]string, len(data.Tasks))
	order := make([]string, 0, len(data.Tasks))
	for _, item := range data.Tasks {
		feature := item.Feature.ValueString()
		if _, ok := configured[feature]; !ok {
			order = append(order, feature)
		}
		configured[feature] = item.Permission.ValueString()
	}
	body := data.toBody(ctx, ver)
	body, _ = sjson.Set(body, "tasks", []interface{}{})
	seen := make(map[string]bool, len(order))
	current.Get("tasks").ForEach(func(_, v gjson.Result) bool {
		feature := v.Get("feature").String()
		if feature == "" || seen[feature] {
			return true
		}
		seen[feature] = true
		body, _ = sjson.SetRaw(body, "tasks.-1", userGroupTaskBody(feature, configured[feature]))
		return true
	})
	for _, feature := range order {
		if !seen[feature] {
			body, _ = sjson.SetRaw(body, "tasks.-1", userGroupTaskBody(feature, configured[feature]))
		}
	}
	return body
}

// fromBody is hand-maintained (not generated) for two reasons:
//   - "permission" is derived from the API task flags (see userGroupFlagsToPermission).
//   - The controller fills in every feature for every role (300+ entries, the exact list differs per
//     Manager version), almost all of them denied. Adopting those into state would cause a perpetual
//     diff. A task is therefore kept only if its feature is already known to Terraform (prior
//     state/plan, so that a configured "deny" or a drifted permission is still tracked) or if its
//     permission is not deny. With no prior tasks (import, data source) only non-deny tasks are kept.
//
// groupMaxUserSessions is absent in the response when unlimited, which maps to null. An empty
// description maps to null unless it was previously set (same pattern as sdwan_scope).
func (data *UserGroup) fromBody(ctx context.Context, res gjson.Result, ver *version.Version) {
	if value := res.Get("groupName"); value.Exists() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("groupDesc"); value.Exists() && (value.String() != "" || !data.Description.IsNull()) {
		data.Description = types.StringValue(value.String())
	} else {
		data.Description = types.StringNull()
	}
	if value := res.Get("groupMaxUserSessions"); value.Exists() && value.Type == gjson.Number && ver.GreaterThanOrEqual(version.Must(version.NewVersion("20.18.0"))) {
		data.MaxUserSessions = types.Int64Value(value.Int())
	} else {
		data.MaxUserSessions = types.Int64Null()
	}
	data.Tasks = userGroupFilterTasks(data.Tasks, res.Get("tasks"))
}

// userGroupFilterTasks converts the API task list into Terraform tasks, applying the filter
// described on fromBody. It returns nil (null) when no task is retained and none was known before,
// and an empty slice when tasks were known before but none is retained, so that the change is visible.
func userGroupFilterTasks(prior []UserGroupTasks, tasks gjson.Result) []UserGroupTasks {
	known := make(map[string]bool, len(prior))
	for _, t := range prior {
		known[t.Feature.ValueString()] = true
	}
	var result []UserGroupTasks
	seen := make(map[string]bool)
	tasks.ForEach(func(_, v gjson.Result) bool {
		feature := v.Get("feature").String()
		if feature == "" || seen[feature] {
			return true
		}
		permission := userGroupFlagsToPermission(v)
		if known[feature] || permission != "deny" {
			seen[feature] = true
			result = append(result, UserGroupTasks{
				Feature:    types.StringValue(feature),
				Permission: types.StringValue(permission),
			})
		}
		return true
	})
	if len(result) == 0 {
		if len(prior) > 0 {
			return []UserGroupTasks{}
		}
		return nil
	}
	return result
}

// hasChanges is hand-maintained (not generated) because the generated version compares the
// "tasks" set positionally and only by feature, so a permission-only change (e.g. read -> write)
// would be reported as "no changes" and never sent. Tasks are compared as a set of
// feature/permission pairs.
func (data *UserGroup) hasChanges(ctx context.Context, state *UserGroup) bool {
	if !data.Name.Equal(state.Name) || !data.Description.Equal(state.Description) || !data.MaxUserSessions.Equal(state.MaxUserSessions) {
		return true
	}
	if len(data.Tasks) != len(state.Tasks) {
		return true
	}
	stateTasks := make(map[string]string, len(state.Tasks))
	for _, t := range state.Tasks {
		stateTasks[t.Feature.ValueString()] = t.Permission.ValueString()
	}
	for _, t := range data.Tasks {
		if p, ok := stateTasks[t.Feature.ValueString()]; !ok || p != t.Permission.ValueString() {
			return true
		}
	}
	return false
}

// Section below is generated&owned by "gen/generator.go". //template:begin updateVersions

// End of section. //template:end updateVersions

// Section below is generated&owned by "gen/generator.go". //template:begin processImport
func (data *UserGroup) processImport(ctx context.Context) {
}

// End of section. //template:end processImport

// Section below is generated&owned by "gen/generator.go". //template:begin applyFilters
// End of section. //template:end applyFilters
