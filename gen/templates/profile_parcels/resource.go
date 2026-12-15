//go:build ignore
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
	{{- if hasRegexpValidator .Attributes}}
	"regexp"
	{{- end}}
	"strings"
	"sync"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	{{- if hasFloat64Validator .Attributes}}
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	{{- end}}
	{{- if hasListSizeValidator .Attributes}}
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	{{- end}}
	{{- if hasSetSizeValidator .Attributes}}
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	{{- end}}
	{{- if hasStringValidator .Attributes}}
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	{{- end}}
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-sdwan"
	"github.com/CiscoDevNet/terraform-provider-sdwan/internal/provider/helpers"
	{{- if hasMinVersionCondition .Attributes}}
	"github.com/hashicorp/go-version"
	{{- end}}
)
// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure provider defined types fully satisfy framework interfaces
var _ resource.Resource = &{{camelCase .Name}}ProfileParcelResource{}
var _ resource.ResourceWithImportState = &{{camelCase .Name}}ProfileParcelResource{}

func New{{camelCase .Name}}ProfileParcelResource() resource.Resource {
	return &{{camelCase .Name}}ProfileParcelResource{}
}

type {{camelCase .Name}}ProfileParcelResource struct {
	client *sdwan.Client
	updateMutex *sync.Mutex
}

func (r *{{camelCase .Name}}ProfileParcelResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_{{getProfileParcelName .}}"
}

func (r *{{camelCase .Name}}ProfileParcelResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("{{.ResDescription}}").AddMinimumVersionDescription("{{.MinimumVersion}}").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the {{camelCase .ParcelType}}",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"version": schema.Int64Attribute{
				MarkdownDescription: "The version of the {{camelCase .ParcelType}}",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the {{camelCase .ParcelType}}",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The description of the {{camelCase .ParcelType}}",
				Optional:            true,
			},
			{{- range  .Attributes}}
			{{- if not .Value}}
			"{{.TfName}}": schema.{{if isNestedListSet .}}{{.Type}}Nested{{else if isList .}}List{{else if isSet .}}Set{{else if isStringInt64 .}}String{{else}}{{.Type}}{{end}}Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("{{.Description}}{{buildConditionalDescription .ConditionalAttribute}}")
					{{- if and (len .EnumValues) (not .IgnoreEnum) -}}
					.AddStringEnumDescription({{range .EnumValues}}"{{.}}", {{end}})
					{{- end -}}
					{{- if len .IntRanges -}}
					.AddIntegerRangesDescription([]helpers.IntRange{ {{- range .IntRanges}}{Min: {{.Min}}, Max: {{.Max}}}, {{end -}} })
					{{- else if and (ne .MinInt 0) (ne .MaxInt 0) -}}
					.AddIntegerRangeDescription({{.MinInt}}, {{.MaxInt}})
					{{- else if and (ne .MinInt 0) (eq .MaxInt 0) -}}
					.AddIntegerAtLeastDescription({{.MinInt}})
					{{- else if and (eq .MinInt 0) (ne .MaxInt 0) -}}
					.AddIntegerRangeDescription({{.MinInt}}, {{.MaxInt}})
					{{- end -}}
					{{- if and (ne .MinFloat 0.0) (ne .MaxFloat 0.0) -}}
					.AddFloatRangeDescription({{.MinFloat}}, {{.MaxFloat}})
					{{- end -}}
					{{- if .DefaultValue -}}
					.AddDefaultValueDescription("{{.DefaultValue}}"){{range .VersionDefaults}}.AddVersionDefaultValueDescription("{{.MinVersion}}", "{{.Value}}"){{end}}
					{{- end -}}
					{{- if len .MutualExclusivityNote -}}
					.AddNote("{{.MutualExclusivityNote}}")
					{{- end -}}
					{{- if len .CoexistenceNote -}}
					.AddNote("{{.CoexistenceNote}}")
					{{- end -}}
					.String,
				{{- if isListSet .}}
				ElementType:         types.{{.ElementType}}Type,
				{{- end}}
				{{- if .Sensitive}}
				Sensitive:           true,
				{{- end}}
				{{- if .WoAttribute}}
				WriteOnly:           true,
				{{- end}}
				{{- if and .Mandatory (not .Optional)}}
				Required:            true,
				{{- else}}
				Optional:            true,
				{{- end}}
				{{- if and (or (eq .Type "List") (eq .Type "Set")) (or (ne .MinList 0) (ne .MaxList 0))}}
				Validators: []validator.{{.Type}}{
					{{- if ne .MinList 0}}
					{{if eq .Type "Set"}}setvalidator{{else}}listvalidator{{end}}.SizeAtLeast({{.MinList}}),
					{{- end}}
					{{- if ne .MaxList 0}}
					{{if eq .Type "Set"}}setvalidator{{else}}listvalidator{{end}}.SizeAtMost({{.MaxList}}),
					{{- end}}
				},
				{{- else if and (len .EnumValues) (not .IgnoreEnum)}}
				Validators: []validator.String{
					stringvalidator.OneOf({{range .EnumValues}}"{{.}}", {{end}}),
				},
				{{- else if or (len .StringPatterns) (ne .StringMinLength 0) (ne .StringMaxLength 0) }}
				Validators: []validator.String{
					{{- if and (ne .StringMinLength 0) (ne .StringMaxLength 0)}}
					stringvalidator.LengthBetween({{.StringMinLength}}, {{.StringMaxLength}}),
					{{- else if and (ne .StringMinLength 0) (eq .StringMaxLength 0)}}
					stringvalidator.LengthAtLeast({{.StringMinLength}}),
					{{- else if and (eq .StringMinLength 0) (ne .StringMaxLength 0)}}
					stringvalidator.LengthAtMost({{.StringMaxLength}}),
					{{- end}}
					{{- range .StringPatterns}}
					stringvalidator.RegexMatches(regexp.MustCompile(`{{.}}`), ""),
					{{- end}}
				},
				{{- else if len .IntRanges}}
				Validators: []validator.Int64{
					int64validator.Any(
						{{- range .IntRanges}}
						int64validator.Between({{.Min}}, {{.Max}}),
						{{- end}}
					),
				},
				{{- else if or (ne .MinInt 0) (ne .MaxInt 0)}}
				Validators: []validator.Int64{
					{{- if and (ne .MinInt 0) (ne .MaxInt 0)}}
					int64validator.Between({{.MinInt}}, {{.MaxInt}}),
					{{- else if and (ne .MinInt 0) (eq .MaxInt 0)}}
					int64validator.AtLeast({{.MinInt}}),
					{{- else if and (eq .MinInt 0) (ne .MaxInt 0)}}
					int64validator.AtMost({{.MaxInt}}),
					{{- end}}
				},
				{{- else if and (ne .MinFloat 0.0) (ne .MaxFloat 0.0)}}
				Validators: []validator.Float64{
					{{- if and (ne .MinFloat 0.0) (ne .MaxFloat 0.0)}}
					float64validator.Between({{.MinFloat}}, {{.MaxFloat}}),
					{{- else if and (ne .MinFloat 0.0) (eq .MaxFloat 0.0)}}
					float64validator.AtLeast({{.MinFloat}}),
					{{- else if and (eq .MinFloat 0.0) (ne .MaxFloat 0.0)}}
					float64validator.AtMost({{.MaxFloat}}),
					{{- end}}
				},
				{{- end}}
				{{- if isNestedListSet .}}
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						{{- range  .Attributes}}
						{{- if not .Value}}
						"{{.TfName}}": schema.{{if isNestedListSet .}}{{.Type}}Nested{{else if isList .}}List{{else if isSet .}}Set{{else if isStringInt64 .}}String{{else}}{{.Type}}{{end}}Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("{{.Description}}{{buildConditionalDescription .ConditionalAttribute}}")
								{{- if and (len .EnumValues) (not .IgnoreEnum) -}}
								.AddStringEnumDescription({{range .EnumValues}}"{{.}}", {{end}})
								{{- end -}}
								{{- if len .IntRanges -}}
								.AddIntegerRangesDescription([]helpers.IntRange{ {{- range .IntRanges}}{Min: {{.Min}}, Max: {{.Max}}}, {{end -}} })
								{{- else if and (ne .MinInt 0) (ne .MaxInt 0) -}}
								.AddIntegerRangeDescription({{.MinInt}}, {{.MaxInt}})
								{{- else if and (ne .MinInt 0) (eq .MaxInt 0) -}}
								.AddIntegerAtLeastDescription({{.MinInt}})
								{{- else if and (eq .MinInt 0) (ne .MaxInt 0) -}}
								.AddIntegerRangeDescription({{.MinInt}}, {{.MaxInt}})
								{{- end -}}
								{{- if and (ne .MinFloat 0.0) (ne .MaxFloat 0.0) -}}
								.AddFloatRangeDescription({{.MinFloat}}, {{.MaxFloat}})
								{{- end -}}
								{{- if .DefaultValue -}}
								.AddDefaultValueDescription("{{.DefaultValue}}"){{range .VersionDefaults}}.AddVersionDefaultValueDescription("{{.MinVersion}}", "{{.Value}}"){{end}}
								{{- end -}}
								{{- if len .MutualExclusivityNote -}}
								.AddNote("{{.MutualExclusivityNote}}")
								{{- end -}}
								{{- if len .CoexistenceNote -}}
								.AddNote("{{.CoexistenceNote}}")
								{{- end -}}
								.String,
							{{- if isListSet .}}
							ElementType:         types.{{.ElementType}}Type,
							{{- end}}
							{{- if .Sensitive}}
							Sensitive:           true,
							{{- end}}
							{{- if .WoAttribute}}
							WriteOnly:           true,
							{{- end}}
							Optional:            true,
							{{- if and (or (eq .Type "List") (eq .Type "Set")) (or (ne .MinList 0) (ne .MaxList 0))}}
							Validators: []validator.{{.Type}}{
								{{- if ne .MinList 0}}
								{{if eq .Type "Set"}}setvalidator{{else}}listvalidator{{end}}.SizeAtLeast({{.MinList}}),
								{{- end}}
								{{- if ne .MaxList 0}}
								{{if eq .Type "Set"}}setvalidator{{else}}listvalidator{{end}}.SizeAtMost({{.MaxList}}),
								{{- end}}
							},
							{{- else if and (len .EnumValues) (not .IgnoreEnum)}}
							Validators: []validator.String{
								stringvalidator.OneOf({{range .EnumValues}}"{{.}}", {{end}}),
							},
							{{- else if or (len .StringPatterns) (ne .StringMinLength 0) (ne .StringMaxLength 0) }}
							Validators: []validator.String{
								{{- if and (ne .StringMinLength 0) (ne .StringMaxLength 0)}}
								stringvalidator.LengthBetween({{.StringMinLength}}, {{.StringMaxLength}}),
								{{- else if and (ne .StringMinLength 0) (eq .StringMaxLength 0)}}
								stringvalidator.LengthAtLeast({{.StringMinLength}}),
								{{- else if and (eq .StringMinLength 0) (ne .StringMaxLength 0)}}
								stringvalidator.LengthAtMost({{.StringMaxLength}}),
								{{- end}}
								{{- range .StringPatterns}}
								stringvalidator.RegexMatches(regexp.MustCompile(`{{.}}`), ""),
								{{- end}}
							},
							{{- else if len .IntRanges}}
							Validators: []validator.Int64{
								int64validator.Any(
									{{- range .IntRanges}}
									int64validator.Between({{.Min}}, {{.Max}}),
									{{- end}}
								),
							},
							{{- else if or (ne .MinInt 0) (ne .MaxInt 0)}}
							Validators: []validator.Int64{
								{{- if and (ne .MinInt 0) (ne .MaxInt 0)}}
								int64validator.Between({{.MinInt}}, {{.MaxInt}}),
								{{- else if and (ne .MinInt 0) (eq .MaxInt 0)}}
								int64validator.AtLeast({{.MinInt}}),
								{{- else if and (eq .MinInt 0) (ne .MaxInt 0)}}
								int64validator.AtMost({{.MaxInt}}),
								{{- end}}
							},
							{{- else if and (ne .MinFloat 0.0) (ne .MaxFloat 0.0)}}
							Validators: []validator.Float64{
								{{- if and (ne .MinFloat 0.0) (ne .MaxFloat 0.0)}}
								float64validator.Between({{.MinFloat}}, {{.MaxFloat}}),
								{{- else if and (ne .MinFloat 0.0) (eq .MaxFloat 0.0)}}
								float64validator.AtLeast({{.MinFloat}}),
								{{- else if and (eq .MinFloat 0.0) (ne .MaxFloat 0.0)}}
								float64validator.AtMost({{.MaxFloat}}),
								{{- end}}
							},
							{{- end}}
							{{- if isNestedListSet .}}
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									{{- range  .Attributes}}
									{{- if not .Value}}
									"{{.TfName}}": schema.{{if isNestedListSet .}}{{.Type}}Nested{{else if isList .}}List{{else if isSet .}}Set{{else if isStringInt64 .}}String{{else}}{{.Type}}{{end}}Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("{{.Description}}{{buildConditionalDescription .ConditionalAttribute}}")
											{{- if and (len .EnumValues) (not .IgnoreEnum) -}}
											.AddStringEnumDescription({{range .EnumValues}}"{{.}}", {{end}})
											{{- end -}}
											{{- if len .IntRanges -}}
											.AddIntegerRangesDescription([]helpers.IntRange{ {{- range .IntRanges}}{Min: {{.Min}}, Max: {{.Max}}}, {{end -}} })
											{{- else if and (ne .MinInt 0) (ne .MaxInt 0) -}}
											.AddIntegerRangeDescription({{.MinInt}}, {{.MaxInt}})
											{{- else if and (ne .MinInt 0) (eq .MaxInt 0) -}}
											.AddIntegerAtLeastDescription({{.MinInt}})
											{{- else if and (eq .MinInt 0) (ne .MaxInt 0) -}}
											.AddIntegerRangeDescription({{.MinInt}}, {{.MaxInt}})
											{{- end -}}
											{{- if and (ne .MinFloat 0.0) (ne .MaxFloat 0.0) -}}
											.AddFloatRangeDescription({{.MinFloat}}, {{.MaxFloat}})
											{{- end -}}
											{{- if .DefaultValue -}}
											.AddDefaultValueDescription("{{.DefaultValue}}"){{range .VersionDefaults}}.AddVersionDefaultValueDescription("{{.MinVersion}}", "{{.Value}}"){{end}}
											{{- end -}}
											{{- if len .MutualExclusivityNote -}}
											.AddNote("{{.MutualExclusivityNote}}")
											{{- end -}}
											{{- if len .CoexistenceNote -}}
											.AddNote("{{.CoexistenceNote}}")
											{{- end -}}
											.String,
										{{- if isListSet .}}
										ElementType:         types.{{.ElementType}}Type,
										{{- end}}
										{{- if .Sensitive}}
										Sensitive:           true,
										{{- end}}
										{{- if .WoAttribute}}
										WriteOnly:           true,
										{{- end}}
										Optional:            true,
										{{- if and (or (eq .Type "List") (eq .Type "Set")) (or (ne .MinList 0) (ne .MaxList 0))}}
										Validators: []validator.{{.Type}}{
											{{- if ne .MinList 0}}
											{{if eq .Type "Set"}}setvalidator{{else}}listvalidator{{end}}.SizeAtLeast({{.MinList}}),
											{{- end}}
											{{- if ne .MaxList 0}}
											{{if eq .Type "Set"}}setvalidator{{else}}listvalidator{{end}}.SizeAtMost({{.MaxList}}),
											{{- end}}
										},
										{{- else if and (len .EnumValues) (not .IgnoreEnum)}}
										Validators: []validator.String{
											stringvalidator.OneOf({{range .EnumValues}}"{{.}}", {{end}}),
										},
										{{- else if or (len .StringPatterns) (ne .StringMinLength 0) (ne .StringMaxLength 0) }}
										Validators: []validator.String{
											{{- if and (ne .StringMinLength 0) (ne .StringMaxLength 0)}}
											stringvalidator.LengthBetween({{.StringMinLength}}, {{.StringMaxLength}}),
											{{- else if and (ne .StringMinLength 0) (eq .StringMaxLength 0)}}
											stringvalidator.LengthAtLeast({{.StringMinLength}}),
											{{- else if and (eq .StringMinLength 0) (ne .StringMaxLength 0)}}
											stringvalidator.LengthAtMost({{.StringMaxLength}}),
											{{- end}}
											{{- range .StringPatterns}}
											stringvalidator.RegexMatches(regexp.MustCompile(`{{.}}`), ""),
											{{- end}}
										},
										{{- else if len .IntRanges}}
										Validators: []validator.Int64{
											int64validator.Any(
												{{- range .IntRanges}}
												int64validator.Between({{.Min}}, {{.Max}}),
												{{- end}}
											),
										},
										{{- else if or (ne .MinInt 0) (ne .MaxInt 0)}}
										Validators: []validator.Int64{
											{{- if and (ne .MinInt 0) (ne .MaxInt 0)}}
											int64validator.Between({{.MinInt}}, {{.MaxInt}}),
											{{- else if and (ne .MinInt 0) (eq .MaxInt 0)}}
											int64validator.AtLeast({{.MinInt}}),
											{{- else if and (eq .MinInt 0) (ne .MaxInt 0)}}
											int64validator.AtMost({{.MaxInt}}),
											{{- end}}
										},
										{{- else if and (ne .MinFloat 0.0) (ne .MaxFloat 0.0)}}
										Validators: []validator.Float64{
											{{- if and (ne .MinFloat 0.0) (ne .MaxFloat 0.0)}}
											float64validator.Between({{.MinFloat}}, {{.MaxFloat}}),
											{{- else if and (ne .MinFloat 0.0) (eq .MaxFloat 0.0)}}
											float64validator.AtLeast({{.MinFloat}}),
											{{- else if and (eq .MinFloat 0.0) (ne .MaxFloat 0.0)}}
											float64validator.AtMost({{.MaxFloat}}),
											{{- end}}
										},
										{{- end}}
										{{- if isNestedListSet .}}
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												{{- range  .Attributes}}
												{{- if not .Value}}
												"{{.TfName}}": schema.{{if isList .}}List{{else if isSet .}}Set{{else if isStringInt64 .}}String{{else}}{{.Type}}{{end}}Attribute{
													MarkdownDescription: helpers.NewAttributeDescription("{{.Description}}{{buildConditionalDescription .ConditionalAttribute}}")
														{{- if and (len .EnumValues) (not .IgnoreEnum) -}}
														.AddStringEnumDescription({{range .EnumValues}}"{{.}}", {{end}})
														{{- end -}}
														{{- if len .IntRanges -}}
														.AddIntegerRangesDescription([]helpers.IntRange{ {{- range .IntRanges}}{Min: {{.Min}}, Max: {{.Max}}}, {{end -}} })
														{{- else if and (ne .MinInt 0) (ne .MaxInt 0) -}}
														.AddIntegerRangeDescription({{.MinInt}}, {{.MaxInt}})
														{{- else if and (ne .MinInt 0) (eq .MaxInt 0) -}}
														.AddIntegerAtLeastDescription({{.MinInt}})
														{{- else if and (eq .MinInt 0) (ne .MaxInt 0) -}}
														.AddIntegerRangeDescription({{.MinInt}}, {{.MaxInt}})
														{{- end -}}
														{{- if and (ne .MinFloat 0.0) (ne .MaxFloat 0.0) -}}
														.AddFloatRangeDescription({{.MinFloat}}, {{.MaxFloat}})
														{{- end -}}
														{{- if .DefaultValue -}}
														.AddDefaultValueDescription("{{.DefaultValue}}"){{range .VersionDefaults}}.AddVersionDefaultValueDescription("{{.MinVersion}}", "{{.Value}}"){{end}}
														{{- end -}}
														{{- if len .MutualExclusivityNote -}}
														.AddNote("{{.MutualExclusivityNote}}")
														{{- end -}}
														{{- if len .CoexistenceNote -}}
														.AddNote("{{.CoexistenceNote}}")
														{{- end -}}
														.String,
													{{- if isListSet .}}
													ElementType:         types.{{.ElementType}}Type,
													{{- end}}
													{{- if .Sensitive}}
													Sensitive:           true,
													{{- end}}
													{{- if .WoAttribute}}
													WriteOnly:           true,
													{{- end}}
													Optional:            true,
													{{- if and (or (eq .Type "List") (eq .Type "Set")) (or (ne .MinList 0) (ne .MaxList 0))}}
													Validators: []validator.{{.Type}}{
														{{- if ne .MinList 0}}
														{{if eq .Type "Set"}}setvalidator{{else}}listvalidator{{end}}.SizeAtLeast({{.MinList}}),
														{{- end}}
														{{- if ne .MaxList 0}}
														{{if eq .Type "Set"}}setvalidator{{else}}listvalidator{{end}}.SizeAtMost({{.MaxList}}),
														{{- end}}
													},
													{{- else if and (len .EnumValues) (not .IgnoreEnum)}}
													Validators: []validator.String{
														stringvalidator.OneOf({{range .EnumValues}}"{{.}}", {{end}}),
													},
													{{- else if or (len .StringPatterns) (ne .StringMinLength 0) (ne .StringMaxLength 0) }}
													Validators: []validator.String{
														{{- if and (ne .StringMinLength 0) (ne .StringMaxLength 0)}}
														stringvalidator.LengthBetween({{.StringMinLength}}, {{.StringMaxLength}}),
														{{- else if and (ne .StringMinLength 0) (eq .StringMaxLength 0)}}
														stringvalidator.LengthAtLeast({{.StringMinLength}}),
														{{- else if and (eq .StringMinLength 0) (ne .StringMaxLength 0)}}
														stringvalidator.LengthAtMost({{.StringMaxLength}}),
														{{- end}}
														{{- range .StringPatterns}}
														stringvalidator.RegexMatches(regexp.MustCompile(`{{.}}`), ""),
														{{- end}}
													},
													{{- else if len .IntRanges}}
													Validators: []validator.Int64{
														int64validator.Any(
															{{- range .IntRanges}}
															int64validator.Between({{.Min}}, {{.Max}}),
															{{- end}}
														),
													},
													{{- else if or (ne .MinInt 0) (ne .MaxInt 0)}}
													Validators: []validator.Int64{
														{{- if and (ne .MinInt 0) (ne .MaxInt 0)}}
														int64validator.Between({{.MinInt}}, {{.MaxInt}}),
														{{- else if and (ne .MinInt 0) (eq .MaxInt 0)}}
														int64validator.AtLeast({{.MinInt}}),
														{{- else if and (eq .MinInt 0) (ne .MaxInt 0)}}
														int64validator.AtMost({{.MaxInt}}),
														{{- end}}
													},
													{{- else if and (ne .MinFloat 0.0) (ne .MaxFloat 0.0)}}
													Validators: []validator.Float64{
														{{- if and (ne .MinFloat 0.0) (ne .MaxFloat 0.0)}}
														float64validator.Between({{.MinFloat}}, {{.MaxFloat}}),
														{{- else if and (ne .MinFloat 0.0) (eq .MaxFloat 0.0)}}
														float64validator.AtLeast({{.MinFloat}}),
														{{- else if and (eq .MinFloat 0.0) (ne .MaxFloat 0.0)}}
														float64validator.AtMost({{.MaxFloat}}),
														{{- end}}
													},
													{{- end}}
												},
												{{- if .Variable}}
												"{{.TfName}}_variable": schema.StringAttribute{
													MarkdownDescription: helpers.NewAttributeDescription("Variable name{{buildConditionalDescription (variableConditional .)}}").String,
													Optional:            true,
												},
												{{- end}}
												{{- end}}
												{{- end}}
											},
										},
										{{- end}}
									},
									{{- if .Variable}}
									"{{.TfName}}_variable": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Variable name{{buildConditionalDescription (variableConditional .)}}").String,
										Optional:            true,
									},
									{{- end}}
									{{- end}}
									{{- end}}
								},
							},
							{{- end}}
						},
						{{- if .Variable}}
						"{{.TfName}}_variable": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Variable name{{buildConditionalDescription (variableConditional .)}}").String,
							Optional:            true,
						},
						{{- end}}
						{{- end}}
						{{- end}}
					},
				},
				{{- end}}
			},
			{{- if .Variable}}
			"{{.TfName}}_variable": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Variable name{{buildConditionalDescription (variableConditional .)}}").String,
				Optional:            true,
			},
			{{- end}}
			{{- end}}
			{{- end}}
		},
	}
}

func (r *{{camelCase .Name}}ProfileParcelResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*SdwanProviderData).Client
	r.updateMutex = req.ProviderData.(*SdwanProviderData).UpdateMutex
}
{{- if needsValidateConfig .}}

var _ resource.ResourceWithValidateConfig = &{{camelCase .Name}}ProfileParcelResource{}

// ValidateConfig enforces the rules between a secret attribute, its "_variable"
// sibling and its write-only twin.
//
// All diagnostics here are resource-scoped (AddError/AddWarning, never
// AddAttributeError) and the schema deliberately carries no
// ConflictsWith/ExactlyOneOf/AlsoRequires validators. Terraform renders an
// attribute-scoped diagnostic together with the offending raw configuration line,
// which would print the secret into plan output and CI logs. Sensitive: true does
// not suppress that.
func (r *{{camelCase .Name}}ProfileParcelResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	{{- range coexistingSecretAttributes .}}

	var v{{toGoName .TfName}} types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("{{.TfName}}"), &v{{toGoName .TfName}})...)
	{{- if .Variable}}
	var v{{toGoName .TfName}}Variable types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("{{.TfName}}_variable"), &v{{toGoName .TfName}}Variable)...)
	{{- end}}
	var v{{toGoName .TfName}}Wo types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("{{.TfName}}_wo"), &v{{toGoName .TfName}}Wo)...)
	var v{{toGoName .TfName}}WoVersion types.Int64
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("{{.TfName}}_wo_version"), &v{{toGoName .TfName}}WoVersion)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// An unknown value is one that is not resolved yet at validate time, for example an
	// ephemeral resource attribute or a random_password reference. Treat it as "not
	// decided" rather than "set", otherwise every such configuration trips a false error.
	if !v{{toGoName .TfName}}.IsUnknown() && !v{{toGoName .TfName}}Wo.IsUnknown() && !v{{toGoName .TfName}}.IsNull() && !v{{toGoName .TfName}}Wo.IsNull() {
		resp.Diagnostics.AddError(
			"Invalid Attribute Combination",
			"Only one of `{{.TfName}}` and `{{.TfName}}_wo` can be set.",
		)
	}
	{{- if .Variable}}
	if !v{{toGoName .TfName}}Variable.IsUnknown() && !v{{toGoName .TfName}}Wo.IsUnknown() && !v{{toGoName .TfName}}Variable.IsNull() && !v{{toGoName .TfName}}Wo.IsNull() {
		resp.Diagnostics.AddError(
			"Invalid Attribute Combination",
			"`{{.TfName}}_variable` and `{{.TfName}}_wo` cannot both be set. `{{.TfName}}_variable` defers the value to a device variable, so the write-only value would never be sent.",
		)
	}
	if !v{{toGoName .TfName}}.IsUnknown() && !v{{toGoName .TfName}}Variable.IsUnknown() && !v{{toGoName .TfName}}.IsNull() && !v{{toGoName .TfName}}Variable.IsNull() {
		resp.Diagnostics.AddWarning(
			"Conflicting Attribute Combination",
			"Both `{{.TfName}}` and `{{.TfName}}_variable` are set. `{{.TfName}}_variable` takes precedence, so the value of `{{.TfName}}` is not sent to the device - but it is still stored in Terraform state. Set only one of them.",
		)
	}
	{{- end}}
	if !v{{toGoName .TfName}}Wo.IsUnknown() && !v{{toGoName .TfName}}WoVersion.IsUnknown() && !v{{toGoName .TfName}}Wo.IsNull() && v{{toGoName .TfName}}WoVersion.IsNull() {
		resp.Diagnostics.AddError(
			"Missing Required Attribute",
			"`{{.TfName}}_wo_version` must be set when `{{.TfName}}_wo` is used. The write-only value is not stored in state, so Terraform can only detect a change to it through the version.",
		)
	}
	if !v{{toGoName .TfName}}WoVersion.IsUnknown() && !v{{toGoName .TfName}}Wo.IsUnknown() && !v{{toGoName .TfName}}WoVersion.IsNull() && v{{toGoName .TfName}}Wo.IsNull() {
		resp.Diagnostics.AddError(
			"Missing Required Attribute",
			"`{{.TfName}}_wo` must be set when `{{.TfName}}_wo_version` is used.",
		)
	}
	{{- end}}
	{{- range sensitiveVariableAttributes .}}

	var v{{toGoName .TfName}} types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("{{.TfName}}"), &v{{toGoName .TfName}})...)
	var v{{toGoName .TfName}}Variable types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("{{.TfName}}_variable"), &v{{toGoName .TfName}}Variable)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !v{{toGoName .TfName}}.IsUnknown() && !v{{toGoName .TfName}}Variable.IsUnknown() && !v{{toGoName .TfName}}.IsNull() && !v{{toGoName .TfName}}Variable.IsNull() {
		resp.Diagnostics.AddWarning(
			"Conflicting Attribute Combination",
			"Both `{{.TfName}}` and `{{.TfName}}_variable` are set. `{{.TfName}}_variable` takes precedence, so the value of `{{.TfName}}` is not sent to the device - but it is still stored in Terraform state. Set only one of them.",
		)
	}
	{{- end}}
	{{- range coexistingSecretParentLists .}}
	{{- $parentTf := .TfName}}{{- $parentGo := toGoName .TfName}}

	{
		// Secrets nested in "{{$parentTf}}" are validated per element. A list that cannot be
		// read as a whole - because it is still unknown at validate time - is skipped rather
		// than reported, since there is nothing to check yet.
		var cfg{{$parentGo}} []{{camelCase $.Name}}{{$parentGo}}
		if diags := req.Config.GetAttribute(ctx, path.Root("{{$parentTf}}"), &cfg{{$parentGo}}); !diags.HasError() {
			for i := range cfg{{$parentGo}} {
				el := cfg{{$parentGo}}[i]
				{{- range coexistingSecretChildren .}}

				// An unknown value is one that is not resolved yet at validate time, for example an
				// ephemeral resource attribute or a random_password reference. Treat it as "not
				// decided" rather than "set", otherwise every such configuration trips a false error.
				if !el.{{toGoName .TfName}}.IsUnknown() && !el.{{toGoName .TfName}}Wo.IsUnknown() && !el.{{toGoName .TfName}}.IsNull() && !el.{{toGoName .TfName}}Wo.IsNull() {
					resp.Diagnostics.AddError(
						"Invalid Attribute Combination",
						fmt.Sprintf("Only one of `{{.TfName}}` and `{{.TfName}}_wo` can be set in `{{$parentTf}}` element %d.", i),
					)
				}
				{{- if .Variable}}
				if !el.{{toGoName .TfName}}Variable.IsUnknown() && !el.{{toGoName .TfName}}Wo.IsUnknown() && !el.{{toGoName .TfName}}Variable.IsNull() && !el.{{toGoName .TfName}}Wo.IsNull() {
					resp.Diagnostics.AddError(
						"Invalid Attribute Combination",
						fmt.Sprintf("`{{.TfName}}_variable` and `{{.TfName}}_wo` cannot both be set in `{{$parentTf}}` element %d. `{{.TfName}}_variable` defers the value to a device variable, so the write-only value would never be sent.", i),
					)
				}
				if !el.{{toGoName .TfName}}.IsUnknown() && !el.{{toGoName .TfName}}Variable.IsUnknown() && !el.{{toGoName .TfName}}.IsNull() && !el.{{toGoName .TfName}}Variable.IsNull() {
					resp.Diagnostics.AddWarning(
						"Conflicting Attribute Combination",
						fmt.Sprintf("Both `{{.TfName}}` and `{{.TfName}}_variable` are set in `{{$parentTf}}` element %d. `{{.TfName}}_variable` takes precedence, so the value of `{{.TfName}}` is not sent to the device - but it is still stored in Terraform state. Set only one of them.", i),
					)
				}
				{{- end}}
				if !el.{{toGoName .TfName}}Wo.IsUnknown() && !el.{{toGoName .TfName}}WoVersion.IsUnknown() && !el.{{toGoName .TfName}}Wo.IsNull() && el.{{toGoName .TfName}}WoVersion.IsNull() {
					resp.Diagnostics.AddError(
						"Missing Required Attribute",
						fmt.Sprintf("`{{.TfName}}_wo_version` must be set when `{{.TfName}}_wo` is used in `{{$parentTf}}` element %d. The write-only value is not stored in state, so Terraform can only detect a change to it through the version.", i),
					)
				}
				if !el.{{toGoName .TfName}}WoVersion.IsUnknown() && !el.{{toGoName .TfName}}Wo.IsUnknown() && !el.{{toGoName .TfName}}WoVersion.IsNull() && el.{{toGoName .TfName}}Wo.IsNull() {
					resp.Diagnostics.AddError(
						"Missing Required Attribute",
						fmt.Sprintf("`{{.TfName}}_wo` must be set when `{{.TfName}}_wo_version` is used in `{{$parentTf}}` element %d.", i),
					)
				}
				{{- end}}
			}
		}
	}
	{{- end}}
	{{- range coexistingSecretGrandparentLists .}}
	{{- $gpTf := .TfName}}{{- $gpGo := toGoName .TfName}}

	{
		// Secrets nested two list levels under "{{$gpTf}}" are validated per element pair.
		// A list that cannot be read as a whole - because it is still unknown at validate
		// time - is skipped rather than reported, since there is nothing to check yet.
		var cfg{{$gpGo}} []{{camelCase $.Name}}{{$gpGo}}
		if diags := req.Config.GetAttribute(ctx, path.Root("{{$gpTf}}"), &cfg{{$gpGo}}); !diags.HasError() {
			for i := range cfg{{$gpGo}} {
				{{- range coexistingSecretChildLists .}}
				{{- $pTf := .TfName}}{{- $pGo := toGoName .TfName}}
				for j := range cfg{{$gpGo}}[i].{{$pGo}} {
					el := cfg{{$gpGo}}[i].{{$pGo}}[j]
					{{- range coexistingSecretChildren .}}

					// An unknown value is one that is not resolved yet at validate time, for example an
					// ephemeral resource attribute or a random_password reference. Treat it as "not
					// decided" rather than "set", otherwise every such configuration trips a false error.
					if !el.{{toGoName .TfName}}.IsUnknown() && !el.{{toGoName .TfName}}Wo.IsUnknown() && !el.{{toGoName .TfName}}.IsNull() && !el.{{toGoName .TfName}}Wo.IsNull() {
						resp.Diagnostics.AddError(
							"Invalid Attribute Combination",
							fmt.Sprintf("Only one of `{{.TfName}}` and `{{.TfName}}_wo` can be set in `{{$gpTf}}` element %d, `{{$pTf}}` element %d.", i, j),
						)
					}
					{{- if .Variable}}
					if !el.{{toGoName .TfName}}Variable.IsUnknown() && !el.{{toGoName .TfName}}Wo.IsUnknown() && !el.{{toGoName .TfName}}Variable.IsNull() && !el.{{toGoName .TfName}}Wo.IsNull() {
						resp.Diagnostics.AddError(
							"Invalid Attribute Combination",
							fmt.Sprintf("`{{.TfName}}_variable` and `{{.TfName}}_wo` cannot both be set in `{{$gpTf}}` element %d, `{{$pTf}}` element %d. `{{.TfName}}_variable` defers the value to a device variable, so the write-only value would never be sent.", i, j),
						)
					}
					if !el.{{toGoName .TfName}}.IsUnknown() && !el.{{toGoName .TfName}}Variable.IsUnknown() && !el.{{toGoName .TfName}}.IsNull() && !el.{{toGoName .TfName}}Variable.IsNull() {
						resp.Diagnostics.AddWarning(
							"Conflicting Attribute Combination",
							fmt.Sprintf("Both `{{.TfName}}` and `{{.TfName}}_variable` are set in `{{$gpTf}}` element %d, `{{$pTf}}` element %d. `{{.TfName}}_variable` takes precedence, so the value of `{{.TfName}}` is not sent to the device - but it is still stored in Terraform state. Set only one of them.", i, j),
						)
					}
					{{- end}}
					if !el.{{toGoName .TfName}}Wo.IsUnknown() && !el.{{toGoName .TfName}}WoVersion.IsUnknown() && !el.{{toGoName .TfName}}Wo.IsNull() && el.{{toGoName .TfName}}WoVersion.IsNull() {
						resp.Diagnostics.AddError(
							"Missing Required Attribute",
							fmt.Sprintf("`{{.TfName}}_wo_version` must be set when `{{.TfName}}_wo` is used in `{{$gpTf}}` element %d, `{{$pTf}}` element %d. The write-only value is not stored in state, so Terraform can only detect a change to it through the version.", i, j),
						)
					}
					if !el.{{toGoName .TfName}}WoVersion.IsUnknown() && !el.{{toGoName .TfName}}Wo.IsUnknown() && !el.{{toGoName .TfName}}WoVersion.IsNull() && el.{{toGoName .TfName}}Wo.IsNull() {
						resp.Diagnostics.AddError(
							"Missing Required Attribute",
							fmt.Sprintf("`{{.TfName}}_wo` must be set when `{{.TfName}}_wo_version` is used in `{{$gpTf}}` element %d, `{{$pTf}}` element %d.", i, j),
						)
					}
					{{- end}}
				}
				{{- end}}
			}
		}
	}
	{{- end}}
}
{{- end}}
// End of section. //template:end model


// Section below is generated&owned by "gen/generator.go". //template:begin create
func (r *{{camelCase .Name}}ProfileParcelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan {{camelCase .Name}}

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	{{- range writeOnlyTFAttributes .}}

	// Write-only value "{{.TfName}}" is not stored in plan or state; read it from the
	// configuration so it can be sent to the API. Read unconditionally on every
	// Update, because a parcel PUT replaces the whole object.
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("{{.TfName}}"), &plan.{{toGoName .TfName}})...)
	if resp.Diagnostics.HasError() {
		return
	}
	{{- end}}
	{{- range writeOnlyTFParentLists .}}
	{{- $parentTf := .TfName}}{{- $parentGo := toGoName .TfName}}

	// Write-only values in list "{{$parentTf}}" are not stored in plan or state; read the
	// parent list from the configuration and copy them into the plan element by element.
	// The positional join is sound because the parent is an ordered List - write_only_tf
	// is rejected at generate time anywhere under a Set.
	{
		var cfg{{$parentGo}} []{{camelCase $.Name}}{{$parentGo}}
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("{{$parentTf}}"), &cfg{{$parentGo}})...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.{{$parentGo}} {
			if i < len(cfg{{$parentGo}}) {
				{{- range writeOnlyTFChildren .}}
				plan.{{$parentGo}}[i].{{toGoName .TfName}} = cfg{{$parentGo}}[i].{{toGoName .TfName}}
				{{- end}}
			}
		}
	}
	{{- end}}
	{{- range writeOnlyTFGrandparentLists .}}
	{{- $gpTf := .TfName}}{{- $gpGo := toGoName .TfName}}

	// Write-only values nested two list levels under "{{$gpTf}}" are not stored in plan
	// or state; read the list from the configuration and copy them in element by element.
	// Both joins are positional, which is sound only for ordered Lists - write_only_tf is
	// rejected at generate time anywhere under a Set.
	{
		var cfg{{$gpGo}} []{{camelCase $.Name}}{{$gpGo}}
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("{{$gpTf}}"), &cfg{{$gpGo}})...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.{{$gpGo}} {
			if i < len(cfg{{$gpGo}}) {
				{{- range writeOnlyTFChildLists .}}
				{{- $pGo := toGoName .TfName}}
				for j := range plan.{{$gpGo}}[i].{{$pGo}} {
					if j < len(cfg{{$gpGo}}[i].{{$pGo}}) {
						{{- range writeOnlyTFChildren .}}
						plan.{{$gpGo}}[i].{{$pGo}}[j].{{toGoName .TfName}} = cfg{{$gpGo}}[i].{{$pGo}}[j].{{toGoName .TfName}}
						{{- end}}
					}
				}
				{{- end}}
			}
		}
	}
	{{- end}}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Name.ValueString()))

	// Create object
	{{- if hasMinVersionCondition .Attributes}}

	ver := version.Must(version.NewVersion(r.client.ManagerVersion))
	body := plan.toBody(ctx, ver)
	{{- else}}
	body := plan.toBody(ctx)
	{{- end}}

	res, err := r.client.Post(plan.getPath(), body)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST), got error: %s, %s", err, res.String()))
		return
	}

	plan.Id = types.StringValue(res.Get({{if .IdAttribute}}"{{.IdAttribute}}"{{else}}"parcelId"{{end}}).String())
	plan.Version = types.Int64Value(0)

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Name.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}
// End of section. //template:end create

// Section below is generated&owned by "gen/generator.go". //template:begin read
func (r *{{camelCase .Name}}ProfileParcelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state {{camelCase .Name}}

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
	{{- if not .FullUpdate}}
	imp, diags := helpers.IsFlagImporting(ctx, req)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	state.fromBody(ctx, res, imp)
	{{- else}}
	state.fromBody(ctx, res, true)
	{{- end}}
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
func (r *{{camelCase .Name}}ProfileParcelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state {{camelCase .Name}}

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	{{- range writeOnlyTFAttributes .}}

	// Write-only value "{{.TfName}}" is not stored in plan or state; read it from the
	// configuration so it can be sent to the API. Read unconditionally on every
	// Update, because a parcel PUT replaces the whole object.
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("{{.TfName}}"), &plan.{{toGoName .TfName}})...)
	if resp.Diagnostics.HasError() {
		return
	}
	{{- end}}
	{{- range writeOnlyTFParentLists .}}
	{{- $parentTf := .TfName}}{{- $parentGo := toGoName .TfName}}

	// Write-only values in list "{{$parentTf}}" are not stored in plan or state; read the
	// parent list from the configuration and copy them into the plan element by element.
	// The positional join is sound because the parent is an ordered List - write_only_tf
	// is rejected at generate time anywhere under a Set.
	{
		var cfg{{$parentGo}} []{{camelCase $.Name}}{{$parentGo}}
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("{{$parentTf}}"), &cfg{{$parentGo}})...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.{{$parentGo}} {
			if i < len(cfg{{$parentGo}}) {
				{{- range writeOnlyTFChildren .}}
				plan.{{$parentGo}}[i].{{toGoName .TfName}} = cfg{{$parentGo}}[i].{{toGoName .TfName}}
				{{- end}}
			}
		}
	}
	{{- end}}
	{{- range writeOnlyTFGrandparentLists .}}
	{{- $gpTf := .TfName}}{{- $gpGo := toGoName .TfName}}

	// Write-only values nested two list levels under "{{$gpTf}}" are not stored in plan
	// or state; read the list from the configuration and copy them in element by element.
	// Both joins are positional, which is sound only for ordered Lists - write_only_tf is
	// rejected at generate time anywhere under a Set.
	{
		var cfg{{$gpGo}} []{{camelCase $.Name}}{{$gpGo}}
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("{{$gpTf}}"), &cfg{{$gpGo}})...)
		if resp.Diagnostics.HasError() {
			return
		}
		for i := range plan.{{$gpGo}} {
			if i < len(cfg{{$gpGo}}) {
				{{- range writeOnlyTFChildLists .}}
				{{- $pGo := toGoName .TfName}}
				for j := range plan.{{$gpGo}}[i].{{$pGo}} {
					if j < len(cfg{{$gpGo}}[i].{{$pGo}}) {
						{{- range writeOnlyTFChildren .}}
						plan.{{$gpGo}}[i].{{$pGo}}[j].{{toGoName .TfName}} = cfg{{$gpGo}}[i].{{$pGo}}[j].{{toGoName .TfName}}
						{{- end}}
					}
				}
				{{- end}}
			}
		}
	}
	{{- end}}
	// Read state
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Update", plan.Name.ValueString()))
	{{- if hasMinVersionCondition .Attributes}}

	ver := version.Must(version.NewVersion(r.client.ManagerVersion))
	body := plan.toBody(ctx, ver)
	{{- else}}

	body := plan.toBody(ctx)
	{{- end}}
	{{- if hasAnyWriteOnlyTF .}}

	// Opting a secret into its write-only twin moves the same value from "x" to
	// "x_wo". Both spellings serialise to the same payload path, so the body built
	// from the plan equals the body built from state and there is nothing to send.
	// PUTting anyway would bump the parcel version, which in Network as Code bumps
	// the configuration group and redeploys every device attached to it - for a
	// payload the Manager already has.
	//
	// Only this migration case can produce equal bodies. Rotating the secret, or
	// changing any other attribute, yields a different body and still PUTs.
	if helpers.JSONEqual(body, state.toBody(ctx{{if hasMinVersionCondition .Attributes}}, ver{{end}})) {
		plan.Version = state.Version
		tflog.Debug(ctx, fmt.Sprintf("%s: Update is a no-op, skipping PUT to avoid a version bump", plan.Name.ValueString()))
		diags = resp.State.Set(ctx, &plan)
		resp.Diagnostics.Append(diags...)
		return
	}
	{{- end}}
	res, err := r.client.Put(plan.getPath() + "/" + url.QueryEscape(plan.Id.ValueString()), body)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (PUT), got error: %s, %s", err, res.String()))
		return
	}

	plan.Version = types.Int64Value(state.Version.ValueInt64()+1)

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Name.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}
// End of section. //template:end update

// Section below is generated&owned by "gen/generator.go". //template:begin delete
func (r *{{camelCase .Name}}ProfileParcelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state {{camelCase .Name}}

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
func (r *{{camelCase .Name}}ProfileParcelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	{{- if hasReference .Attributes}}
	count := {{ countReferences .Attributes}}
	parts := strings.SplitN(req.ID, ",", (count + 1))

	pattern := "{{getProfileParcelName .}}_id"{{range .Attributes}}{{if .Reference}} + ",{{.TfName}}"{{end}}{{end}}
	if len(parts) != (count + 1) {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier", fmt.Sprintf("Expected import identifier with the format: %s. Got: %q", pattern, req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[0])...)
	{{- $count := 0}}
	{{- range .Attributes}}{{- if .Reference}}{{$count = add $count 1}}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("{{.TfName}}"), parts[{{$count}}])...)
	{{- end}}{{- end}}
	{{- else}}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	{{- end}}
	
	helpers.SetFlagImporting(ctx, true, resp.Private, &resp.Diagnostics)
}
// End of section. //template:end import
