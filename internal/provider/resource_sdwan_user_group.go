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
	"fmt"
	"net/url"
	"strings"
	"sync"

	"strconv"

	"github.com/CiscoDevNet/terraform-provider-sdwan/internal/provider/helpers"
	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-sdwan"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure provider defined types fully satisfy framework interfaces
var _ resource.Resource = &UserGroupResource{}
var _ resource.ResourceWithImportState = &UserGroupResource{}

func NewUserGroupResource() resource.Resource {
	return &UserGroupResource{}
}

type UserGroupResource struct {
	client      *sdwan.Client
	updateMutex *sync.Mutex
	taskTimeout *int64
}

func (r *UserGroupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user_group"
}

func (r *UserGroupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource can manage a User Group (SD-WAN Manager Role). Built-in roles (basic, netadmin, network_operations, operator, security_operations) and system groups (all, global, tenantadmin) cannot be managed. At least one task with permission read or write is required.").AddMinimumVersionDescription("20.15.0").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the object",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("The name of the user group (role)").String,
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Description of the user group (role)").String,
				Optional:            true,
			},
			"max_user_sessions": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Maximum number of concurrent sessions per user of this role, `null` means unlimited, Attribute conditional on SD-WAN Manager version `20.18.0` or higher").AddIntegerRangeDescription(1, 255).String,
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 255),
				},
			},
			"tasks": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Per-feature permissions, at least one task with read or write is required and each feature may only be listed once. Features not listed are denied. On read only listed features and features with a non-deny permission are reported.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"feature": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Feature name as shown by SD-WAN Manager, the list of features differs per SD-WAN Manager version, e.g. `Alarms`, `Audit Log`, `Config Group > Device > Deploy`").String,
							Required:            true,
						},
						"permission": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Permission for the feature, mapped to the API `enabled`/`read`/`write` flags (`deny` = none, `read` = enabled+read, `write` = enabled+read+write)").AddStringEnumDescription("deny", "read", "write").String,
							Required:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("deny", "read", "write"),
							},
						},
					},
				},
			},
		},
	}
}

func (r *UserGroupResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*SdwanProviderData).Client
	r.updateMutex = req.ProviderData.(*SdwanProviderData).UpdateMutex
	r.taskTimeout = req.ProviderData.(*SdwanProviderData).TaskTimeout
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin create
func (r *UserGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan UserGroup

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Name.ValueString()))

	// Create object
	ver := version.Must(version.NewVersion(r.client.ManagerVersion))
	body := plan.toBody(ctx, ver)

	res, err := r.client.Post(plan.getPath(), body)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST), got error: %s, %s", err, res.String()))
		return
	}
	res, err = r.client.Get(plan.getPath())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, res.String()))
		return
	}
	plan.Id = types.StringValue(res.Get("data.#(groupName==\"" + plan.Name.ValueString() + "\").groupName").String())

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Name.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end create

// Section below is generated&owned by "gen/generator.go". //template:begin read
func (r *UserGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state UserGroup

	// Read state
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", state.Name.ValueString()))

	// The API has no single-object GET: read the list and select this object by ID.
	res, err := r.client.Get(state.getPath())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, res.String()))
		return
	}
	res = res.Get("data.#(groupName==" + strconv.Quote(state.Id.ValueString()) + ")")
	if !res.Exists() {
		resp.State.RemoveResource(ctx)
		return
	}

	ver := version.Must(version.NewVersion(r.client.ManagerVersion))

	state.fromBody(ctx, res, ver)

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", state.Name.ValueString()))

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end read

// Update is hand-maintained (not generated) because the PUT endpoint only changes the tasks present
// in the body - tasks omitted from the body keep their previous permission. Sending only the
// configured tasks would therefore never revoke a task removed from the configuration. The role's
// current task list is read first (there is no single-object GET, so from the list endpoint) and
// sent back in full with everything not configured reset to deny (see toBodyWithCurrentTasks).
// A PUT without groupMaxUserSessions resets it to unlimited, which matches a null max_user_sessions.
func (r *UserGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state UserGroup

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Read state
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Update", plan.Name.ValueString()))

	if plan.hasChanges(ctx, &state) {
		ver := version.Must(version.NewVersion(r.client.ManagerVersion))
		res, err := r.client.Get(plan.getPath())
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, res.String()))
			return
		}
		current := res.Get("data.#(groupName==" + strconv.Quote(plan.Id.ValueString()) + ")")
		if !current.Exists() {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("User group %q not found", plan.Id.ValueString()))
			return
		}
		body := plan.toBodyWithCurrentTasks(ctx, ver, current)
		r.updateMutex.Lock()
		res, err = r.client.Put(plan.getPath()+url.QueryEscape(plan.Id.ValueString()), body)
		r.updateMutex.Unlock()
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (PUT), got error: %s, %s", err, res.String()))
			return
		}
	} else {
		tflog.Debug(ctx, fmt.Sprintf("%s: No changes detected", plan.Name.ValueString()))
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Name.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// Section below is generated&owned by "gen/generator.go". //template:begin delete
func (r *UserGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state UserGroup

	// Read state
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Delete", state.Name.ValueString()))

	res, err := r.client.Delete(state.getPath() + url.QueryEscape(state.Id.ValueString()))
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to delete object (DELETE), got error: %s, %s", err, res.String()))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Delete finished successfully", state.Name.ValueString()))

	resp.State.RemoveResource(ctx)
}

// End of section. //template:end delete

// userGroupReservedNames are the built-in roles (type "Default") and system user groups that
// cannot be managed by this resource.
var userGroupReservedNames = []string{"basic", "netadmin", "network_operations", "operator", "security_operations", "all", "global", "tenantadmin"}

var _ resource.ResourceWithValidateConfig = &UserGroupResource{}

// ValidateConfig is hand-maintained (not generated). It catches at plan time configurations that
// SD-WAN Manager would reject or handle inconsistently:
//   - names of built-in roles and system user groups, because creating/updating/deleting those
//     through this resource would modify (or fail on) roles owned by SD-WAN Manager;
//   - tasks without any read/write permission, because POST fails with USERGR0003
//     ("No task enabled for usergroup");
//   - duplicate features in tasks, because the API applies one of them nondeterministically,
//     resulting in a perpetual diff.
func (r *UserGroupResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !name.IsNull() && !name.IsUnknown() {
		for _, reserved := range userGroupReservedNames {
			if name.ValueString() == reserved {
				resp.Diagnostics.AddAttributeError(path.Root("name"), "Reserved user group name",
					fmt.Sprintf("%q is a built-in SD-WAN Manager role or system user group and cannot be managed by sdwan_user_group. Reserved names: %s. Use the sdwan_user_group data source to read built-in roles.", reserved, strings.Join(userGroupReservedNames, ", ")))
				break
			}
		}
	}

	var tasksSet types.Set
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("tasks"), &tasksSet)...)
	if resp.Diagnostics.HasError() || tasksSet.IsUnknown() {
		return
	}
	var tasks []UserGroupTasks
	if !tasksSet.IsNull() {
		resp.Diagnostics.Append(tasksSet.ElementsAs(ctx, &tasks, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	for _, feature := range userGroupDuplicateFeatures(tasks) {
		resp.Diagnostics.AddAttributeError(path.Root("tasks"), "Duplicate feature in tasks",
			fmt.Sprintf("Duplicate feature %q in tasks: each feature may only be listed once.", feature))
	}
	if !userGroupHasEnabledTask(tasks) {
		resp.Diagnostics.AddAttributeError(path.Root("tasks"), "No enabled task",
			"sdwan_user_group requires at least one task with permission read or write (SD-WAN Manager rejects roles without any enabled task).")
	}
}

// userGroupDuplicateFeatures returns the known feature names listed more than once (in order of
// first duplicate). Unknown or null features are skipped.
func userGroupDuplicateFeatures(tasks []UserGroupTasks) []string {
	seen := make(map[string]int, len(tasks))
	var dups []string
	for _, t := range tasks {
		if t.Feature.IsUnknown() || t.Feature.IsNull() {
			continue
		}
		f := t.Feature.ValueString()
		seen[f]++
		if seen[f] == 2 {
			dups = append(dups, f)
		}
	}
	return dups
}

// userGroupHasEnabledTask reports whether at least one task has permission read or write. It also
// returns true (i.e. "cannot tell, do not fail") if any permission or feature is unknown at plan time.
func userGroupHasEnabledTask(tasks []UserGroupTasks) bool {
	for _, t := range tasks {
		if t.Permission.IsUnknown() || t.Feature.IsUnknown() {
			return true
		}
		if p := t.Permission.ValueString(); p == "read" || p == "write" {
			return true
		}
	}
	return false
}

// ImportState is hand-maintained (not generated) because built-in roles (type "Default") must not
// be imported: managing them would let Terraform overwrite or delete roles owned by SD-WAN Manager.
// The role is looked up in the list endpoint (there is no single-object GET) and the import fails
// with a clear error if it does not exist or is a built-in role. The data source can still read them.
func (r *UserGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	res, err := r.client.Get(UserGroup{}.getPath())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, res.String()))
		return
	}
	group := res.Get("data.#(groupName==" + strconv.Quote(req.ID) + ")")
	if !group.Exists() {
		resp.Diagnostics.AddError("Import Error", fmt.Sprintf("User group %q not found", req.ID))
		return
	}
	if strings.EqualFold(group.Get("type").String(), "Default") {
		resp.Diagnostics.AddError("Import Error", fmt.Sprintf("User group %q is a built-in SD-WAN Manager role (type Default) and cannot be managed by sdwan_user_group. Use the sdwan_user_group data source to read it.", req.ID))
		return
	}

	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)

	helpers.SetFlagImporting(ctx, true, resp.Private, &resp.Diagnostics)
}
