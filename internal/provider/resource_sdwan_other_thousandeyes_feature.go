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
	"regexp"
	"strings"
	"sync"

	"github.com/CiscoDevNet/terraform-provider-sdwan/internal/provider/helpers"
	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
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
var _ resource.Resource = &OtherThousandEyesProfileParcelResource{}
var _ resource.ResourceWithImportState = &OtherThousandEyesProfileParcelResource{}

func NewOtherThousandEyesProfileParcelResource() resource.Resource {
	return &OtherThousandEyesProfileParcelResource{}
}

type OtherThousandEyesProfileParcelResource struct {
	client      *sdwan.Client
	updateMutex *sync.Mutex
}

func (r *OtherThousandEyesProfileParcelResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_other_thousandeyes_feature"
}

func (r *OtherThousandEyesProfileParcelResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource can manage a Other ThousandEyes Feature.").AddMinimumVersionDescription("20.15.0").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the Feature",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"version": schema.Int64Attribute{
				MarkdownDescription: "The version of the Feature",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the Feature",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The description of the Feature",
				Optional:            true,
			},
			"feature_profile_id": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Feature Profile ID").String,
				Required:            true,
			},
			"virtual_application": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Virtual application Instance").String,
				Optional:            true,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"account_group_token": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the Account Group Token").AddNote("Only one of `account_group_token`, `account_group_token_variable` and `account_group_token_wo` can be set.").AddNote("This attribute stores the secret in Terraform state. Prefer `account_group_token_wo` together with `account_group_token_wo_version`, which keeps it out of state.").String,
							Sensitive:           true,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 210),
							},
						},
						"account_group_token_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"account_group_token_wo": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the Account Group Token").AddNote("Only one of `account_group_token`, `account_group_token_variable` and `account_group_token_wo` can be set.").String,
							Sensitive:           true,
							WriteOnly:           true,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 210),
							},
						},
						"account_group_token_wo_version": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Rotation trigger for `account_group_token_wo`. Increment this integer whenever the write-only value changes so that Terraform sends the new secret. The value is stored in state; the secret is not.").String,
							Optional:            true,
						},
						"vpn": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("VPN number").AddIntegerRangeDescription(0, 65530).String,
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.AtMost(65530),
							},
						},
						"vpn_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"management_ip": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the Agent IP Address").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`(?:(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?))|^AUTO$`), ""),
							},
						},
						"management_ip_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"management_subnet_mask": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the Agent SubnetMask").AddStringEnumDescription("255.255.255.255", "255.255.255.254", "255.255.255.252", "255.255.255.248", "255.255.255.240", "255.255.255.224", "255.255.255.192", "255.255.255.128", "255.255.255.0", "255.255.254.0", "255.255.252.0", "255.255.248.0", "255.255.240.0", "255.255.224.0", "255.255.192.0", "255.255.128.0", "255.255.0.0", "255.254.0.0", "255.252.0.0", "255.248.0.0", "255.240.0.0", "255.224.0.0", "255.192.0.0", "255.128.0.0", "255.0.0.0", "254.0.0.0", "252.0.0.0", "248.0.0.0", "240.0.0.0", "224.0.0.0", "192.0.0.0", "128.0.0.0", "0.0.0.0", "AUTO").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("255.255.255.255", "255.255.255.254", "255.255.255.252", "255.255.255.248", "255.255.255.240", "255.255.255.224", "255.255.255.192", "255.255.255.128", "255.255.255.0", "255.255.254.0", "255.255.252.0", "255.255.248.0", "255.255.240.0", "255.255.224.0", "255.255.192.0", "255.255.128.0", "255.255.0.0", "255.254.0.0", "255.252.0.0", "255.248.0.0", "255.240.0.0", "255.224.0.0", "255.192.0.0", "255.128.0.0", "255.0.0.0", "254.0.0.0", "252.0.0.0", "248.0.0.0", "240.0.0.0", "224.0.0.0", "192.0.0.0", "128.0.0.0", "0.0.0.0", "AUTO"),
							},
						},
						"management_subnet_mask_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"agent_default_gateway": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the Agent default gateway").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`(?:(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?))|^AUTO$`), ""),
							},
						},
						"agent_default_gateway_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"name_server_ip": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the name server").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`(^((25[0-5]|(2[0-4]|1\d|[1-9]|)\d)\.){3}(25[0-5]|(2[0-4]|1\d|[1-9]|)\d)$)|^AUTO$`), ""),
							},
						},
						"name_server_ip_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"secondary_name_server_ip": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the secondary name server, Attribute conditional on SD-WAN Manager version `20.18.5` or higher").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`(^((25[0-5]|(2[0-4]|1\d|[1-9]|)\d)\.){3}(25[0-5]|(2[0-4]|1\d|[1-9]|)\d)$)|^AUTO$`), ""),
							},
						},
						"secondary_name_server_ip_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name, Attribute conditional on SD-WAN Manager version `20.18.5` or higher").String,
							Optional:            true,
						},
						"hostname": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the host name").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 235),
							},
						},
						"hostname_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"proxy_type": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Select Web Proxy Type").String,
							Optional:            true,
						},
						"proxy_host": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the Proxy Host").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 174),
								stringvalidator.RegexMatches(regexp.MustCompile(`^[^\s\"]*$`), ""),
							},
						},
						"proxy_host_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"proxy_port": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the Proxy Port").AddIntegerRangeDescription(1, 65535).String,
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.Between(1, 65535),
							},
						},
						"proxy_port_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
						"pac_url": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Set the proxy PAC url").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 183),
								stringvalidator.RegexMatches(regexp.MustCompile(`^[^\s\"]*$`), ""),
							},
						},
						"pac_url_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name").String,
							Optional:            true,
						},
					},
				},
			},
		},
	}
}

func (r *OtherThousandEyesProfileParcelResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*SdwanProviderData).Client
	r.updateMutex = req.ProviderData.(*SdwanProviderData).UpdateMutex
}

var _ resource.ResourceWithValidateConfig = &OtherThousandEyesProfileParcelResource{}

// ValidateConfig enforces the rules between a secret attribute, its "_variable"
// sibling and its write-only twin.
//
// All diagnostics here are resource-scoped (AddError/AddWarning, never
// AddAttributeError) and the schema deliberately carries no
// ConflictsWith/ExactlyOneOf/AlsoRequires validators. Terraform renders an
// attribute-scoped diagnostic together with the offending raw configuration line,
// which would print the secret into plan output and CI logs. Sensitive: true does
// not suppress that.
func (r *OtherThousandEyesProfileParcelResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {

	{
		// Secrets nested in "virtual_application" are validated per element. A list that cannot be
		// read as a whole - because it is still unknown at validate time - is skipped rather
		// than reported, since there is nothing to check yet.
		var cfgVirtualApplication []OtherThousandEyesVirtualApplication
		if diags := req.Config.GetAttribute(ctx, path.Root("virtual_application"), &cfgVirtualApplication); !diags.HasError() {
			for i := range cfgVirtualApplication {
				el := cfgVirtualApplication[i]

				// An unknown value is one that is not resolved yet at validate time, for example an
				// ephemeral resource attribute or a random_password reference. Treat it as "not
				// decided" rather than "set", otherwise every such configuration trips a false error.
				if !el.AccountGroupToken.IsUnknown() && !el.AccountGroupTokenWo.IsUnknown() && !el.AccountGroupToken.IsNull() && !el.AccountGroupTokenWo.IsNull() {
					resp.Diagnostics.AddError(
						"Invalid Attribute Combination",
						fmt.Sprintf("Only one of `account_group_token` and `account_group_token_wo` can be set in `virtual_application` element %d.", i),
					)
				}
				if !el.AccountGroupTokenVariable.IsUnknown() && !el.AccountGroupTokenWo.IsUnknown() && !el.AccountGroupTokenVariable.IsNull() && !el.AccountGroupTokenWo.IsNull() {
					resp.Diagnostics.AddError(
						"Invalid Attribute Combination",
						fmt.Sprintf("`account_group_token_variable` and `account_group_token_wo` cannot both be set in `virtual_application` element %d. `account_group_token_variable` defers the value to a device variable, so the write-only value would never be sent.", i),
					)
				}
				if !el.AccountGroupToken.IsUnknown() && !el.AccountGroupTokenVariable.IsUnknown() && !el.AccountGroupToken.IsNull() && !el.AccountGroupTokenVariable.IsNull() {
					resp.Diagnostics.AddWarning(
						"Conflicting Attribute Combination",
						fmt.Sprintf("Both `account_group_token` and `account_group_token_variable` are set in `virtual_application` element %d. `account_group_token_variable` takes precedence, so the value of `account_group_token` is not sent to the device - but it is still stored in Terraform state. Set only one of them.", i),
					)
				}
				if !el.AccountGroupTokenWo.IsUnknown() && !el.AccountGroupTokenWoVersion.IsUnknown() && !el.AccountGroupTokenWo.IsNull() && el.AccountGroupTokenWoVersion.IsNull() {
					resp.Diagnostics.AddError(
						"Missing Required Attribute",
						fmt.Sprintf("`account_group_token_wo_version` must be set when `account_group_token_wo` is used in `virtual_application` element %d. The write-only value is not stored in state, so Terraform can only detect a change to it through the version.", i),
					)
				}
				if !el.AccountGroupTokenWoVersion.IsUnknown() && !el.AccountGroupTokenWo.IsUnknown() && !el.AccountGroupTokenWoVersion.IsNull() && el.AccountGroupTokenWo.IsNull() {
					resp.Diagnostics.AddError(
						"Missing Required Attribute",
						fmt.Sprintf("`account_group_token_wo` must be set when `account_group_token_wo_version` is used in `virtual_application` element %d.", i),
					)
				}
			}
		}
	}
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin create
func (r *OtherThousandEyesProfileParcelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan OtherThousandEyes

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Write-only values in list "virtual_application" are not stored in plan or state; read the
	// parent list from the configuration and copy them into the plan element by element.
	// The positional join is sound because the parent is an ordered List - write_only_tf
	// is rejected at generate time anywhere under a Set.
	{
		var cfgVirtualApplication []OtherThousandEyesVirtualApplication
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("virtual_application"), &cfgVirtualApplication)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.VirtualApplication {
			if i < len(cfgVirtualApplication) {
				plan.VirtualApplication[i].AccountGroupTokenWo = cfgVirtualApplication[i].AccountGroupTokenWo
			}
		}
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

	plan.Id = types.StringValue(res.Get("parcelId").String())
	plan.Version = types.Int64Value(0)

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Name.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end create

// Section below is generated&owned by "gen/generator.go". //template:begin read
func (r *OtherThousandEyesProfileParcelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state OtherThousandEyes

	// Read state
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", state.Name.String()))

	res, err := r.client.Get(state.getPath() + "/" + url.QueryEscape(state.Id.ValueString()))
	if res.Get("error.message").String() == "Invalid feature Id" {
		resp.State.RemoveResource(ctx)
		return
	} else if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, res.String()))
		return
	}

	// If every attribute is set to null we are dealing with an import operation and therefore reading all attributes
	imp, diags := helpers.IsFlagImporting(ctx, req)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	state.fromBody(ctx, res, imp)
	if state.Version.IsNull() {
		state.Version = types.Int64Value(0)
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", state.Name.ValueString()))

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end read

// Section below is generated&owned by "gen/generator.go". //template:begin update
func (r *OtherThousandEyesProfileParcelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state OtherThousandEyes

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Write-only values in list "virtual_application" are not stored in plan or state; read the
	// parent list from the configuration and copy them into the plan element by element.
	// The positional join is sound because the parent is an ordered List - write_only_tf
	// is rejected at generate time anywhere under a Set.
	{
		var cfgVirtualApplication []OtherThousandEyesVirtualApplication
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("virtual_application"), &cfgVirtualApplication)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.VirtualApplication {
			if i < len(cfgVirtualApplication) {
				plan.VirtualApplication[i].AccountGroupTokenWo = cfgVirtualApplication[i].AccountGroupTokenWo
			}
		}
	}
	// Read state
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Update", plan.Name.ValueString()))

	ver := version.Must(version.NewVersion(r.client.ManagerVersion))
	body := plan.toBody(ctx, ver)

	// Opting a secret into its write-only twin moves the same value from "x" to
	// "x_wo". Both spellings serialise to the same payload path, so the body built
	// from the plan equals the body built from state and there is nothing to send.
	// PUTting anyway would bump the parcel version, which in Network as Code bumps
	// the configuration group and redeploys every device attached to it - for a
	// payload the Manager already has.
	//
	// Only this migration case can produce equal bodies. Rotating the secret, or
	// changing any other attribute, yields a different body and still PUTs.
	if helpers.JSONEqual(body, state.toBody(ctx, ver)) {
		plan.Version = state.Version
		tflog.Debug(ctx, fmt.Sprintf("%s: Update is a no-op, skipping PUT to avoid a version bump", plan.Name.ValueString()))
		diags = resp.State.Set(ctx, &plan)
		resp.Diagnostics.Append(diags...)
		return
	}
	res, err := r.client.Put(plan.getPath()+"/"+url.QueryEscape(plan.Id.ValueString()), body)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (PUT), got error: %s, %s", err, res.String()))
		return
	}

	plan.Version = types.Int64Value(state.Version.ValueInt64() + 1)

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Name.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end update

// Section below is generated&owned by "gen/generator.go". //template:begin delete
func (r *OtherThousandEyesProfileParcelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state OtherThousandEyes

	// Read state
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Delete", state.Name.ValueString()))

	res, err := r.client.Delete(state.getPath() + "/" + url.QueryEscape(state.Id.ValueString()))
	if err != nil && res.Get("error.message").String() != "Invalid Template Id" {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to delete object (DELETE), got error: %s, %s", err, res.String()))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Delete finished successfully", state.Name.ValueString()))

	resp.State.RemoveResource(ctx)
}

// End of section. //template:end delete

// Section below is generated&owned by "gen/generator.go". //template:begin import
func (r *OtherThousandEyesProfileParcelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	count := 1
	parts := strings.SplitN(req.ID, ",", (count + 1))

	pattern := "other_thousandeyes_feature_id" + ",feature_profile_id"
	if len(parts) != (count + 1) {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier", fmt.Sprintf("Expected import identifier with the format: %s. Got: %q", pattern, req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("feature_profile_id"), parts[1])...)

	helpers.SetFlagImporting(ctx, true, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end import
