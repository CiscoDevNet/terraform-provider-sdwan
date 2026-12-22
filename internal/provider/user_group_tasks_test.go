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

	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

const userGroupTestResponse = `{
	"groupName": "tf_user_group_1",
	"groupDesc": "",
	"type": "Custom",
	"tasks": [
		{"feature": "Alarms", "enabled": true, "read": true, "write": false},
		{"feature": "Audit Log", "enabled": true, "read": true, "write": true},
		{"feature": "Interface", "enabled": false, "read": false, "write": false},
		{"feature": "Policy", "enabled": false, "read": false, "write": false}
	]
}`

func userGroupTaskMap(tasks []UserGroupTasks) map[string]string {
	m := make(map[string]string, len(tasks))
	for _, t := range tasks {
		m[t.Feature.ValueString()] = t.Permission.ValueString()
	}
	return m
}

func TestUserGroupPermissionMapping(t *testing.T) {
	for _, p := range []string{"deny", "read", "write"} {
		e, r, w := userGroupPermissionToFlags(p)
		body := userGroupTaskBody("X", p)
		task := gjson.Parse(body)
		if task.Get("enabled").Bool() != e || task.Get("read").Bool() != r || task.Get("write").Bool() != w {
			t.Fatalf("%s: unexpected body %s", p, body)
		}
		if got := userGroupFlagsToPermission(task); got != p {
			t.Fatalf("round trip %s -> %s", p, got)
		}
	}
}

func TestUserGroupFromBodyNoPrior(t *testing.T) {
	var data UserGroup
	data.fromBody(context.Background(), gjson.Parse(userGroupTestResponse), version.Must(version.NewVersion("20.18.4")))
	got := userGroupTaskMap(data.Tasks)
	if len(got) != 2 || got["Alarms"] != "read" || got["Audit Log"] != "write" {
		t.Fatalf("unexpected tasks %v", got)
	}
	if !data.Description.IsNull() || !data.MaxUserSessions.IsNull() {
		t.Fatalf("expected null description and max_user_sessions")
	}
}

func TestUserGroupFromBodyWithPrior(t *testing.T) {
	data := UserGroup{Tasks: []UserGroupTasks{
		{Feature: types.StringValue("Interface"), Permission: types.StringValue("deny")},
		{Feature: types.StringValue("Alarms"), Permission: types.StringValue("write")},
	}}
	data.fromBody(context.Background(), gjson.Parse(userGroupTestResponse), version.Must(version.NewVersion("20.15.4")))
	got := userGroupTaskMap(data.Tasks)
	if len(got) != 3 || got["Interface"] != "deny" || got["Alarms"] != "read" || got["Audit Log"] != "write" {
		t.Fatalf("unexpected tasks %v", got)
	}
}

func TestUserGroupUpdateBody(t *testing.T) {
	data := UserGroup{
		Name:            types.StringValue("tf_user_group_1"),
		Description:     types.StringNull(),
		MaxUserSessions: types.Int64Null(),
		Tasks: []UserGroupTasks{
			{Feature: types.StringValue("Policy"), Permission: types.StringValue("write")},
			{Feature: types.StringValue("New Feature"), Permission: types.StringValue("read")},
		},
	}
	body := gjson.Parse(data.toBodyWithCurrentTasks(context.Background(), version.Must(version.NewVersion("20.18.4")), gjson.Parse(userGroupTestResponse)))
	if body.Get("groupMaxUserSessions").Exists() {
		t.Fatalf("groupMaxUserSessions must be omitted when null")
	}
	tasks := body.Get("tasks").Array()
	if len(tasks) != 5 {
		t.Fatalf("expected 5 tasks, got %d: %s", len(tasks), body.Raw)
	}
	want := map[string]string{"Alarms": "deny", "Audit Log": "deny", "Interface": "deny", "Policy": "write", "New Feature": "read"}
	for _, task := range tasks {
		if p := userGroupFlagsToPermission(task); p != want[task.Get("feature").String()] {
			t.Fatalf("%s: got %s", task.Get("feature").String(), p)
		}
	}
}

func TestUserGroupHasChangesPermissionOnly(t *testing.T) {
	a := UserGroup{Tasks: []UserGroupTasks{{Feature: types.StringValue("Alarms"), Permission: types.StringValue("read")}}}
	b := UserGroup{Tasks: []UserGroupTasks{{Feature: types.StringValue("Alarms"), Permission: types.StringValue("write")}}}
	if !a.hasChanges(context.Background(), &b) {
		t.Fatalf("permission change not detected")
	}
	if a.hasChanges(context.Background(), &a) {
		t.Fatalf("unexpected change")
	}
}

func TestUserGroupValidationHelpers(t *testing.T) {
	task := func(f, p types.String) UserGroupTasks { return UserGroupTasks{Feature: f, Permission: p} }
	s := types.StringValue
	if userGroupHasEnabledTask(nil) {
		t.Fatalf("no tasks must not be enabled")
	}
	if userGroupHasEnabledTask([]UserGroupTasks{task(s("Alarms"), s("deny"))}) {
		t.Fatalf("deny only must not be enabled")
	}
	if !userGroupHasEnabledTask([]UserGroupTasks{task(s("Alarms"), s("deny")), task(s("Audit Log"), s("read"))}) {
		t.Fatalf("read must be enabled")
	}
	if !userGroupHasEnabledTask([]UserGroupTasks{task(s("Alarms"), types.StringUnknown())}) {
		t.Fatalf("unknown permission must skip the check")
	}
	dups := userGroupDuplicateFeatures([]UserGroupTasks{
		task(s("Alarms"), s("read")), task(s("Alarms"), s("write")), task(s("Alarms"), s("deny")),
		task(types.StringUnknown(), s("read")), task(types.StringUnknown(), s("read")), task(s("Audit Log"), s("read")),
	})
	if len(dups) != 1 || dups[0] != "Alarms" {
		t.Fatalf("unexpected duplicates %v", dups)
	}
}
