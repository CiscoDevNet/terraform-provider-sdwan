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

//go:build ignore

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
	"unicode"

	"github.com/tidwall/gjson"
	"gopkg.in/yaml.v3"
)

const (
	featureTemplateDefinitionsPath = "./gen/definitions/feature_templates/"
	featureTemplateModelsPath      = "./gen/models/feature_templates/"
	profileParcelDefinitionsPath   = "./gen/definitions/profile_parcels/"
	profileParcelModelsPath        = "./gen/models/profile_parcels/"
	genericDefinitionsPath         = "./gen/definitions/generic/"
	providerTemplate               = "./gen/templates/provider.go"
	providerLocation               = "./internal/provider/provider.go"
	changelogTemplate              = "./gen/templates/changelog.md.tmpl"
	changelogLocation              = "./templates/guides/changelog.md.tmpl"
	changelogOriginal              = "./CHANGELOG.md"
)

type t struct {
	path   string
	prefix string
	suffix string
}

var featureTemplateTemplates = []t{
	{
		path:   "./gen/templates/feature_templates/model.go",
		prefix: "./internal/provider/model_sdwan_",
		suffix: "_feature_template.go",
	},
	{
		path:   "./gen/templates/feature_templates/data_source.go",
		prefix: "./internal/provider/data_source_sdwan_",
		suffix: "_feature_template.go",
	},
	{
		path:   "./gen/templates/feature_templates/data_source_test.go",
		prefix: "./internal/provider/data_source_sdwan_",
		suffix: "_feature_template_test.go",
	},
	{
		path:   "./gen/templates/feature_templates/resource.go",
		prefix: "./internal/provider/resource_sdwan_",
		suffix: "_feature_template.go",
	},
	{
		path:   "./gen/templates/feature_templates/resource_test.go",
		prefix: "./internal/provider/resource_sdwan_",
		suffix: "_feature_template_test.go",
	},
	{
		path:   "./gen/templates/feature_templates/data-source.tf",
		prefix: "./examples/data-sources/sdwan_",
		suffix: "_feature_template/data-source.tf",
	},
	{
		path:   "./gen/templates/feature_templates/resource.tf",
		prefix: "./examples/resources/sdwan_",
		suffix: "_feature_template/resource.tf",
	},
	{
		path:   "./gen/templates/feature_templates/import.sh",
		prefix: "./examples/resources/sdwan_",
		suffix: "_feature_template/import.sh",
	},
}

var profileParcelTemplates = []t{
	{
		path:   "./gen/templates/profile_parcels/model.go",
		prefix: "./internal/provider/model_sdwan_",
		suffix: "%s.go",
	},
	{
		path:   "./gen/templates/profile_parcels/data_source.go",
		prefix: "./internal/provider/data_source_sdwan_",
		suffix: "%s.go",
	},
	{
		path:   "./gen/templates/profile_parcels/data_source_test.go",
		prefix: "./internal/provider/data_source_sdwan_",
		suffix: "%s_test.go",
	},
	{
		path:   "./gen/templates/profile_parcels/resource.go",
		prefix: "./internal/provider/resource_sdwan_",
		suffix: "%s.go",
	},
	{
		path:   "./gen/templates/profile_parcels/resource_test.go",
		prefix: "./internal/provider/resource_sdwan_",
		suffix: "%s_test.go",
	},
	{
		path:   "./gen/templates/profile_parcels/data-source.tf",
		prefix: "./examples/data-sources/sdwan_",
		suffix: "%s/data-source.tf",
	},
	{
		path:   "./gen/templates/profile_parcels/resource.tf",
		prefix: "./examples/resources/sdwan_",
		suffix: "%s/resource.tf",
	},
	{
		path:   "./gen/templates/profile_parcels/import.sh",
		prefix: "./examples/resources/sdwan_",
		suffix: "%s/import.sh",
	},
}

var genericTemplates = []t{
	{
		path:   "./gen/templates/generic/model.go",
		prefix: "./internal/provider/model_sdwan_",
		suffix: ".go",
	},
	{
		path:   "./gen/templates/generic/data_source.go",
		prefix: "./internal/provider/data_source_sdwan_",
		suffix: ".go",
	},
	{
		path:   "./gen/templates/generic/data_source_test.go",
		prefix: "./internal/provider/data_source_sdwan_",
		suffix: "_test.go",
	},
	{
		path:   "./gen/templates/generic/resource.go",
		prefix: "./internal/provider/resource_sdwan_",
		suffix: ".go",
	},
	{
		path:   "./gen/templates/generic/resource_test.go",
		prefix: "./internal/provider/resource_sdwan_",
		suffix: "_test.go",
	},
	{
		path:   "./gen/templates/generic/data-source.tf",
		prefix: "./examples/data-sources/sdwan_",
		suffix: "/data-source.tf",
	},
	{
		path:   "./gen/templates/generic/resource.tf",
		prefix: "./examples/resources/sdwan_",
		suffix: "/resource.tf",
	},
	{
		path:   "./gen/templates/generic/import.sh",
		prefix: "./examples/resources/sdwan_",
		suffix: "/import.sh",
	},
}

type YamlConfig struct {
	Name                     string                `yaml:"name"`
	Model                    string                `yaml:"model"`
	RestEndpoint             string                `yaml:"rest_endpoint"`
	GetRestEndpoint          string                `yaml:"get_rest_endpoint"`
	PostRestEndpoint         string                `yaml:"post_rest_endpoint"`
	MinimumVersion           string                `yaml:"minimum_version"`
	DsDescription            string                `yaml:"ds_description"`
	ResDescription           string                `yaml:"res_description"`
	DocCategory              string                `yaml:"doc_category"`
	RootElement              string                `yaml:"root_element"`
	HasVersion               bool                  `yaml:"has_version"`
	IdAttribute              string                `yaml:"id_attribute"`
	IdFromQueryPath          string                `yaml:"id_from_query_path"`
	IdFromQueryPathAttribute string                `yaml:"id_from_query_path_attribute"`
	FeatureTemplateIsGlobal  bool                  `yaml:"feature_template_is_global"`
	SkipTemplates            []string              `yaml:"skip_templates"`
	Attributes               []YamlConfigAttribute `yaml:"attributes"`
	TestTags                 []string              `yaml:"test_tags"`
	SkipMinimumTest          bool                  `yaml:"skip_minimum_test"`
	TestPrerequisites        string                `yaml:"test_prerequisites"`
	RemoveId                 bool                  `yaml:"remove_id"`
	TypeValue                string                `yaml:"type_value"`
	NoImport                 bool                  `yaml:"no_import"`
	NoResource               bool                  `yaml:"no_resource"`
	NoDataSource             bool                  `yaml:"no_data_source"`
	NoDelete                 bool                  `yaml:"no_delete"`
	NoDataSourceNameQuery    bool                  `yaml:"no_data_source_name_query"`
	DataSourceNameQuery      bool                  `yaml:"data_source_name_query"`
	ListIdAttribute          string                `yaml:"list_id_attribute"`
	GetBeforeDelete          bool                  `yaml:"get_before_delete"`
	DeleteMutex              bool                  `yaml:"delete_mutex"`
	ParcelType               string                `yaml:"parcel_type"`
	FullUpdate               bool                  `yaml:"full_update"`
	CreateMutex              bool                  `yaml:"create_mutex"`
	GetFromList              bool                  `yaml:"get_from_list"`
	DataSourceFilters        []DataSourceFilter    `yaml:"data_source_filters"`
}

type DataSourceFilter struct {
	TfName        string `yaml:"tf_name"`
	ModelName     string `yaml:"model_name"`
	Description   string `yaml:"description"`
	ListAttribute string `yaml:"list_attribute"`
	// Type is "String" (default: the item attribute must equal the value) or "Set" (a set of strings:
	// the item attribute must be one of them; an empty set matches nothing).
	Type string `yaml:"type"`
	// ItemAttribute is the tf_name of the list item attribute compared; defaults to TfName.
	ItemAttribute string `yaml:"item_attribute"`
}

// IntRange represents a single integer range with min and max values
type IntRange struct {
	Min int64 `yaml:"min"`
	Max int64 `yaml:"max"`
}

type YamlConfigAttribute struct {
	ModelName         string   `yaml:"model_name"`
	ResponseModelName string   `yaml:"response_model_name"`
	TfName            string   `yaml:"tf_name"`
	Type              string   `yaml:"type"`
	ElementType       string   `yaml:"element_type"`
	ObjectType        string   `yaml:"object_type"`
	ModelTypeString   bool     `yaml:"model_type_string"`
	BoolEmptyString   bool     `yaml:"bool_empty_string"`
	DataPath          []string `yaml:"data_path"`
	ResponseDataPath  []string `yaml:"response_data_path"`
	Keys              []string `yaml:"keys"`
	Id                bool     `yaml:"id"`
	Reference         bool     `yaml:"reference"`
	Variable          bool     `yaml:"variable"`
	Mandatory         bool     `yaml:"mandatory"`
	IgnoreMandatory   bool     `yaml:"ignore_mandatory"`
	Optional          bool     `yaml:"optional"`
	WriteOnly         bool     `yaml:"write_only"`
	Encrypted         bool     `yaml:"encrypted"`
	Sensitive         bool     `yaml:"sensitive"`
	WriteOnlyTF       bool     `yaml:"write_only_tf"`
	// Internal, set by rewriteWriteOnlyTF - not authored in YAML.
	WoVersion               bool                           `yaml:"-"` // marks a generated "<attr>_wo_version" rotation-trigger companion
	WoAttribute             bool                           `yaml:"-"` // marks the generated "<attr>_wo" write-only twin
	CoexistingSecret        bool                           `yaml:"-"` // marks the legacy state-storing twin of a "<attr>_wo" attribute
	WoBaseName              string                         `yaml:"-"` // on a "_wo" or "_wo_version" attribute, the tf_name of its legacy twin
	MutualExclusivityNote   string                         `yaml:"-"` // doc note carried by both halves of a write_only_tf pair
	CoexistenceNote         string                         `yaml:"-"` // doc note on the legacy twin recommending the "_wo" spelling
	TfOnly                  bool                           `yaml:"tf_only"`
	ExcludeTest             bool                           `yaml:"exclude_test"`
	ExcludeExample          bool                           `yaml:"exclude_example"`
	ExcludeIgnore           bool                           `yaml:"exclude_ignore"`
	ExcludeNull             bool                           `yaml:"exclude_null"`
	NodeOnlyContainer       bool                           `yaml:"node_only_container"`
	Description             string                         `yaml:"description"`
	Example                 string                         `yaml:"example"`
	EnumValues              []string                       `yaml:"enum_values"`
	IgnoreEnum              bool                           `yaml:"ignore_enum"`
	MinList                 int64                          `yaml:"min_list"`
	MaxList                 int64                          `yaml:"max_list"`
	MinInt                  int64                          `yaml:"min_int"`
	MaxInt                  int64                          `yaml:"max_int"`
	IntRanges               []IntRange                     `yaml:"int_ranges"` // For disjoint/non-contiguous integer ranges
	MinFloat                float64                        `yaml:"min_float"`
	MaxFloat                float64                        `yaml:"max_float"`
	StringPatterns          []string                       `yaml:"string_patterns"`
	StringMinLength         int64                          `yaml:"string_min_length"`
	StringMaxLength         int64                          `yaml:"string_max_length"`
	DefaultValue            string                         `yaml:"default_value"`
	DefaultValuePresent     bool                           `yaml:"default_value_present"`
	DefaultValueEmptyString bool                           `yaml:"default_value_empty_string"`
	Value                   string                         `yaml:"value"`
	ValueType               string                         `yaml:"value_type"`
	TestValue               string                         `yaml:"test_value"`
	SecondaryTestValue      string                         `yaml:"secondary_test_value"`
	MinimumTestValue        string                         `yaml:"minimum_test_value"`
	AlwaysInclude           bool                           `yaml:"always_include"`
	AlwaysIncludeParent     bool                           `yaml:"always_include_parent"`
	Attributes              []YamlConfigAttribute          `yaml:"attributes"`
	ConditionalAttribute    YamlConfigConditionalAttribute `yaml:"conditional_attribute"`
	VariableMinVersion      string                         `yaml:"variable_min_version"`
	ConditionalListLength   string                         `yaml:"conditional_list_length"`
	QueryParam              bool                           `yaml:"query_param"`
	NoAugmentConfig         bool                           `yaml:"no_augment_config"`
	TestTags                []string                       `yaml:"test_tags"`
	RequiresConstAndVar     bool                           `yaml:"requires_const_and_var"`
	RequiresReplace         bool                           `yaml:"requires_replace"`
	DynamicDefault          bool                           `yaml:"dynamic_default"`
	PriorityOrderAlways     bool                           `yaml:"priority_order_always"`
	IncludeDefaultOption    bool                           `yaml:"include_default_option"`
	DefaultOption           string                         `yaml:"default_option"`
	IncludeVariableCheck    bool                           `yaml:"include_variable_check"`
	ResetContainerIfIgnore  bool                           `yaml:"reset_container_if_ignore"`
	NoOptionType            bool                           `yaml:"no_option_type"`
	PositionalFallback      bool                           `yaml:"positional_fallback"`
	OptionalNullEmpty       bool                           `yaml:"optional_null_empty"`
	ForceInclude            bool                           `yaml:"force_include"`
	WriteAsDefault          bool                           `yaml:"write_as_default"`
	ElementOptionType       bool                           `yaml:"element_option_type"`
	VersionDefaults         []YamlConfigVersionDefault     `yaml:"version_defaults"`
}

// YamlConfigVersionDefault is the default value sent for an unset attribute from a Manager version
// onwards, for a default that changed between Manager versions. List them in ascending min_version order.
type YamlConfigVersionDefault struct {
	MinVersion string `yaml:"min_version"`
	Value      string `yaml:"value"`
}

type YamlConfigConditionalAttribute struct {
	Operator   string                `yaml:"operator"`
	Conditions []YamlConfigCondition `yaml:"conditions"`
}

type YamlConfigCondition struct {
	Name         string                `yaml:"name"`
	Value        string                `yaml:"value"`
	Type         string                `yaml:"type"`
	Negate       bool                  `yaml:"negate"`
	And          []YamlConfigCondition `yaml:"and"` // Optional nested conditions ANDed with this condition; enables OR-of-AND via operator 'or' + conditions each carrying 'and'
	TfOnly       bool                  // Populated during augmentation, true if the target attribute is tf_only
	DefaultValue string                // Populated during template execution, not from YAML
}

// Templating helper function to convert TF name to GO name
func ToGoName(s string) string {
	var g []string

	p := strings.Split(s, "_")

	for _, value := range p {
		g = append(g, strings.Title(value))
	}
	s = strings.Join(g, "")
	return s
}

func ToVersionName(s string) string {
	s = ToGoName(s)
	m := strings.ReplaceAll(s, "Versions", "Ids")
	m = strings.ReplaceAll(m, "Version", "Id")
	return m
}

// Templating helper function to convert string to camel case
func CamelCase(s string) string {
	var g []string

	s = strings.ReplaceAll(s, "-", " ")
	p := strings.Fields(s)

	for _, value := range p {
		g = append(g, strings.Title(value))
	}
	return strings.Join(g, "")
}

// Templating helper function to convert string to snake case
func SnakeCase(s string) string {
	var g []string

	if !strings.Contains(s, " ") && !strings.Contains(s, "-") {
		var words []string
		l := 0
		for w := s; w != ""; w = w[l:] {
			l = strings.IndexFunc(w[1:], unicode.IsUpper) + 1
			if l <= 0 {
				l = len(w)
			}
			words = append(words, strings.ToLower(w[:l]))
		}
		return strings.Join(words, "_")
	}

	s = strings.ReplaceAll(s, "-", " ")
	p := strings.Fields(s)

	for _, value := range p {
		g = append(g, strings.ToLower(value))
	}
	return strings.Join(g, "_")
}

// Templating helper function to build a SJSON path
func BuildPath(s []string) string {
	return strings.Join(s, ".")
}

// Templating helper function to return true if id included in attributes
func HasId(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.Id {
			return true
		}
	}
	return false
}

// Templating helper function to return true if name included in attributes
func HasName(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.TfName == "name" {
			return true
		}
	}
	return false
}

// Templating helper function to resolve the key holding the object name in a list endpoint response,
// which is the name attribute's response model name if set (e.g. "profileName"), otherwise its model name
func GetListNameAttribute(attributes []YamlConfigAttribute) string {
	for _, attr := range attributes {
		if attr.TfName == "name" {
			if attr.ResponseModelName != "" {
				return attr.ResponseModelName
			}
			return attr.ModelName
		}
	}
	return "name"
}

// Templating helper function to resolve the key holding the object ID in a list endpoint response,
// which differs from the POST response key for some endpoints (e.g. feature profiles return "profileId")
func GetListIdAttribute(config YamlConfig) string {
	if config.ListIdAttribute != "" {
		return config.ListIdAttribute
	}
	return "id"
}

// Templating helper function to determine if attributes list contains one or more version attributes
func HasVersionAttribute(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		switch attr.Type {
		case "Version", "Versions", "VersionString":
			return true
		case "List", "Set":
			if HasVersionAttribute(attr.Attributes) {
				return true
			}
		}
	}
	return false
}

// Templating helper function to return ResponseModelName if set, otherwise ModelName, including the path
func GetResponseModelPath(attribute YamlConfigAttribute) string {
	modelName := ""
	if attribute.ResponseModelName != "" {
		modelName = attribute.ResponseModelName
	} else {
		modelName = attribute.ModelName
	}
	if len(attribute.ResponseDataPath) > 0 {
		return strings.Join(attribute.ResponseDataPath, ".") + "." + modelName
	} else if len(attribute.DataPath) > 0 {
		return strings.Join(attribute.DataPath, ".") + "." + modelName
	}
	return modelName
}

// Templating helper function to return true if reference included in attributes
func HasReference(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.Reference {
			return true
		}
	}
	return false
}

// Templating helper function to return true if UX 2.0 related feature
func IsUx20Feature(config YamlConfig) bool {
	return !strings.HasPrefix(config.DocCategory, "(Classic)")
}

// Templating helper function to return number of reference included in attributes
func CountReferences(attributes []YamlConfigAttribute) int {
	count := 0
	for _, attr := range attributes {
		if attr.Reference {
			count++
		}
	}
	return count
}

// Templating helper function to add two integer values
func Add(x, y int) int {
	return x + y
}

// Templating helper function to check if conditional attribute has conditions
func HasConditional(attr YamlConfigConditionalAttribute) bool {
	return len(attr.Conditions) > 0
}

// HasTfOnlyConditional checks if the conditional attribute has any conditions
// (including nested And sub-conditions) whose target attribute is tf_only.
func HasTfOnlyConditional(attr YamlConfigConditionalAttribute) bool {
	for _, c := range attr.Conditions {
		if c.TfOnly {
			return true
		}
		for _, ac := range c.And {
			if ac.TfOnly {
				return true
			}
		}
	}
	return false
}

// FilterTfOnlyConditions returns only the conditions (including nested And sub-conditions)
// whose target attribute is tf_only.
func FilterTfOnlyConditions(conditions []YamlConfigCondition) []YamlConfigCondition {
	var filtered []YamlConfigCondition
	for _, c := range conditions {
		if c.TfOnly {
			filtered = append(filtered, c)
		}
		for _, ac := range c.And {
			if ac.TfOnly {
				filtered = append(filtered, ac)
			}
		}
	}
	return filtered
}

// resolveConditionTfOnly walks the attributes tree and sets TfOnly on each condition
// whose target attribute (matched by Name == TfName) has TfOnly set to true.
func resolveConditionTfOnly(attributes []YamlConfigAttribute) {
	// Build a map of tf_name -> tf_only for sibling lookup
	tfOnlyMap := make(map[string]bool)
	for _, a := range attributes {
		if a.TfOnly {
			tfOnlyMap[a.TfName] = true
		}
	}

	for i := range attributes {
		for j := range attributes[i].ConditionalAttribute.Conditions {
			if tfOnlyMap[attributes[i].ConditionalAttribute.Conditions[j].Name] {
				attributes[i].ConditionalAttribute.Conditions[j].TfOnly = true
			}
			for k := range attributes[i].ConditionalAttribute.Conditions[j].And {
				if tfOnlyMap[attributes[i].ConditionalAttribute.Conditions[j].And[k].Name] {
					attributes[i].ConditionalAttribute.Conditions[j].And[k].TfOnly = true
				}
			}
		}
		// Recurse into nested attributes
		if len(attributes[i].Attributes) > 0 {
			resolveConditionTfOnly(attributes[i].Attributes)
		}
	}
}

// VariableConditional returns the condition guarding the "_variable" twin of an attribute:
// variable_min_version when set (a single MinVersion condition), otherwise the attribute own conditional_attribute.
func VariableConditional(attr YamlConfigAttribute) YamlConfigConditionalAttribute {
	if attr.VariableMinVersion != "" {
		return YamlConfigConditionalAttribute{Conditions: []YamlConfigCondition{{Type: "MinVersion", Value: attr.VariableMinVersion}}}
	}
	return attr.ConditionalAttribute
}

// HasMinVersionCondition recursively checks if any attribute in the list (or nested attributes)
// has a conditional_attribute with a condition of type "MinVersion", or version_defaults:
// both need the Manager version in toBody.
func HasMinVersionCondition(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if len(attr.VersionDefaults) > 0 {
			return true
		}
		if attr.VariableMinVersion != "" {
			return true
		}
		for _, cond := range attr.ConditionalAttribute.Conditions {
			if cond.Type == "MinVersion" {
				return true
			}
			for _, ac := range cond.And {
				if ac.Type == "MinVersion" {
					return true
				}
			}
		}
		if len(attr.Attributes) > 0 && HasMinVersionCondition(attr.Attributes) {
			return true
		}
	}
	return false
}

// DefaultValueExpr returns the Go expression toBody sends as the value of an unset attribute:
// the default literal, or with version_defaults a helpers.DefaultForVersion call that picks
// the default for the connected Manager version.
func DefaultValueExpr(attr YamlConfigAttribute) string {
	literal := func(v string) string {
		if attr.Type == "String" {
			return `"` + v + `"`
		}
		return v
	}
	if len(attr.VersionDefaults) == 0 {
		return literal(attr.DefaultValue)
	}
	expr := "helpers.DefaultForVersion(ver, " + literal(attr.DefaultValue)
	for _, d := range attr.VersionDefaults {
		expr += fmt.Sprintf(", helpers.VersionDefault{MinVersion: %q, Value: %s}", d.MinVersion, literal(d.Value))
	}
	return expr + ")"
}

// HasStringValidator recursively checks if any attribute needs the stringvalidator package.
func HasStringValidator(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if (len(attr.EnumValues) > 0 && !attr.IgnoreEnum) ||
			len(attr.StringPatterns) > 0 ||
			attr.StringMinLength != 0 ||
			attr.StringMaxLength != 0 {
			return true
		}
		if len(attr.Attributes) > 0 && HasStringValidator(attr.Attributes) {
			return true
		}
	}
	return false
}

// HasRegexpValidator recursively checks if any attribute needs the regexp package.
func HasRegexpValidator(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if len(attr.StringPatterns) > 0 {
			return true
		}
		if len(attr.Attributes) > 0 && HasRegexpValidator(attr.Attributes) {
			return true
		}
	}
	return false
}

// HasFloat64Validator recursively checks if any attribute needs the float64validator package.
func HasFloat64Validator(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.MinFloat != 0.0 || attr.MaxFloat != 0.0 {
			return true
		}
		if len(attr.Attributes) > 0 && HasFloat64Validator(attr.Attributes) {
			return true
		}
	}
	return false
}

// HasListSizeValidator recursively checks if any List attribute needs the listvalidator package.
func HasListSizeValidator(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.Value != "" {
			continue
		}
		if attr.Type == "List" && (attr.MinList != 0 || attr.MaxList != 0) {
			return true
		}
		if len(attr.Attributes) > 0 && HasListSizeValidator(attr.Attributes) {
			return true
		}
	}
	return false
}

// HasSetSizeValidator recursively checks if any Set attribute needs the setvalidator package.
func HasSetSizeValidator(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.Value != "" {
			continue
		}
		if attr.Type == "Set" && (attr.MinList != 0 || attr.MaxList != 0) {
			return true
		}
		if len(attr.Attributes) > 0 && HasSetSizeValidator(attr.Attributes) {
			return true
		}
	}
	return false
}

func HasInt64RangesValidator(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if len(attr.IntRanges) > 0 {
			return true
		}
		if len(attr.Attributes) > 0 && HasInt64RangesValidator(attr.Attributes) {
			return true
		}
	}
	return false
}

// Templating helper function to build conditional logic check for a single condition
func BuildConditionCheck(cond YamlConfigCondition, context string) string {
	var check string

	if cond.Type == "MinVersion" {
		// MinVersion: check if the connected manager version is >= cond.Value
		// ver is passed as a parameter to toBody when any MinVersion condition exists
		check = fmt.Sprintf("ver.GreaterThanOrEqual(version.Must(version.NewVersion(\"%s\")))", cond.Value)
	} else {
		varName := ToGoName(cond.Name)

		if cond.Value == "" {
			// Empty/null value means "check if attribute is null"
			// Use negate: true to check if attribute is NOT null
			check = fmt.Sprintf("%s.%s.IsNull()", context, varName)
		} else if cond.Type == "Bool" {
			check = fmt.Sprintf("%s.%s.ValueBool() == %s", context, varName, cond.Value)
		} else if cond.Type == "StringContains" {
			check = fmt.Sprintf("strings.Contains(%s.%s.ValueString(), \"%s\")", context, varName, cond.Value)
		} else {
			// For string conditions, also accept null if the attribute has a matching default value
			// This is stored in cond.DefaultValue field, populated during template execution
			if cond.DefaultValue != "" && cond.DefaultValue == cond.Value {
				check = fmt.Sprintf("(%s.%s.ValueString() == \"%s\" || %s.%s.IsNull())", context, varName, cond.Value, context, varName)
			} else {
				check = fmt.Sprintf("%s.%s.ValueString() == \"%s\"", context, varName, cond.Value)
			}
		}
	}

	if cond.Negate {
		check = "!(" + check + ")"
	}

	return check
}

// Templating helper function to build full conditional logic
func BuildConditionalLogic(attr YamlConfigConditionalAttribute, attributesOrContext interface{}, contextOrEmpty ...string) string {
	if !HasConditional(attr) {
		return ""
	}

	// Handle both old signature (attr, context) and new signature (attr, attributes, context)
	var context string
	var attributes []YamlConfigAttribute

	if len(contextOrEmpty) > 0 {
		// New signature: BuildConditionalLogic(attr, attributes, context)
		context = contextOrEmpty[0]
		if attrs, ok := attributesOrContext.([]YamlConfigAttribute); ok {
			attributes = attrs
		}
	} else {
		// Old signature: BuildConditionalLogic(attr, context)
		if ctx, ok := attributesOrContext.(string); ok {
			context = ctx
		}
	}

	// Build a map of attribute tf_name to default_value for quick lookup
	defaultValueMap := make(map[string]string)
	for _, a := range attributes {
		if a.DefaultValue != "" {
			defaultValueMap[a.TfName] = a.DefaultValue
		}
	}

	operator := attr.Operator
	if operator == "" {
		operator = "and"
	}

	var checks []string
	for _, cond := range attr.Conditions {
		// Populate the default value if it exists for this condition's attribute
		if defaultVal, exists := defaultValueMap[cond.Name]; exists {
			cond.DefaultValue = defaultVal
		}
		check := BuildConditionCheck(cond, context)

		// If the condition carries nested And sub-conditions, group them into
		// a parenthesized AND expression: (check && and1 && and2 ...)
		if len(cond.And) > 0 {
			var andChecks []string
			andChecks = append(andChecks, check)
			for _, andCond := range cond.And {
				if defaultVal, exists := defaultValueMap[andCond.Name]; exists {
					andCond.DefaultValue = defaultVal
				}
				andChecks = append(andChecks, BuildConditionCheck(andCond, context))
			}
			check = "(" + strings.Join(andChecks, " && ") + ")"
		}

		checks = append(checks, check)
	}

	if len(checks) == 0 {
		return ""
	}

	if len(checks) == 1 {
		return " && " + checks[0]
	}

	if operator == "or" {
		return " && (" + strings.Join(checks, " || ") + ")"
	}

	return " && " + strings.Join(checks, " && ")
}

// Templating helper function to build conditional description for documentation
func BuildConditionalDescription(attr YamlConfigConditionalAttribute) string {
	if !HasConditional(attr) {
		return ""
	}

	operator := attr.Operator
	if operator == "" {
		operator = "and"
	}

	var parts []string
	for _, cond := range attr.Conditions {
		part := buildConditionDescriptionPart(cond)

		// If the condition carries nested And sub-conditions, group them into
		// a parenthesized description: (part and andPart1 and andPart2 ...)
		if len(cond.And) > 0 {
			var andParts []string
			andParts = append(andParts, part)
			for _, andCond := range cond.And {
				andParts = append(andParts, buildConditionDescriptionPart(andCond))
			}
			part = "(" + strings.Join(andParts, " and ") + ")"
		}

		parts = append(parts, part)
	}

	if len(parts) == 0 {
		return ""
	}

	if len(parts) == 1 {
		return ", Attribute conditional on " + parts[0]
	}

	joiner := " and "
	if operator == "or" {
		joiner = " or "
	}

	return ", Attribute conditional on " + strings.Join(parts, joiner)
}

// buildConditionDescriptionPart returns the human-readable phrase for a single condition.
func buildConditionDescriptionPart(cond YamlConfigCondition) string {
	var part string
	if cond.Type == "MinVersion" {
		if cond.Negate {
			part = fmt.Sprintf("SD-WAN Manager version lower than `%s`", cond.Value)
		} else {
			part = fmt.Sprintf("SD-WAN Manager version `%s` or higher", cond.Value)
		}
	} else if cond.Type == "StringContains" {
		if cond.Negate {
			part = fmt.Sprintf("`%s` not containing `%s`", cond.Name, cond.Value)
		} else {
			part = fmt.Sprintf("`%s` containing `%s`", cond.Name, cond.Value)
		}
	} else if cond.Value == "" {
		// Special handling for empty string checks to make description more readable
		if cond.Negate {
			part = fmt.Sprintf("`%s` being set", cond.Name)
		} else {
			part = fmt.Sprintf("`%s` not being set", cond.Name)
		}
	} else {
		negation := ""
		if cond.Negate {
			negation = "not "
		}
		part = fmt.Sprintf("`%s` %sequal to `%s`", cond.Name, negation, cond.Value)
	}
	return part
}

// Templating helper function to return GJSON type
func GetGjsonType(t string) string {
	if t == "String" {
		return "String"
	} else if t == "Int64" {
		return "Int"
	} else if t == "Float64" {
		return "Float"
	} else if t == "Bool" {
		return "Bool"
	} else {
		return ""
	}
}

// Templating helper function to return the ID attribute
func GetId(attributes []YamlConfigAttribute) YamlConfigAttribute {
	for _, attr := range attributes {
		if attr.Id {
			return attr
		}
	}
	return YamlConfigAttribute{}
}

// Templating helper function to return true if type is a list or set without nested elements
func IsListSet(attribute YamlConfigAttribute) bool {
	if (attribute.Type == "List" || attribute.Type == "Set") && attribute.ElementType != "" {
		return true
	}
	return false
}

// Templating helper function to return true if type is a list without nested elements
func IsList(attribute YamlConfigAttribute) bool {
	if attribute.Type == "List" && attribute.ElementType != "" {
		return true
	}
	return false
}

// Templating helper function to return true if type is a set without nested elements
func IsSet(attribute YamlConfigAttribute) bool {
	if attribute.Type == "Set" && attribute.ElementType != "" {
		return true
	}
	return false
}

// Templating helper function to return true if type is a list or set of strings without nested elements
func IsStringListSet(attribute YamlConfigAttribute) bool {
	if (attribute.Type == "List" || attribute.Type == "Set") && attribute.ElementType == "String" {
		return true
	}
	return false
}

// Templating helper function to return true if type is a list or set of integers without nested elements
func IsInt64ListSet(attribute YamlConfigAttribute) bool {
	if (attribute.Type == "List" || attribute.Type == "Set") && attribute.ElementType == "Int64" {
		return true
	}
	return false
}

// Templating helper function to return true if type is StringInt64
func IsStringInt64(attribute YamlConfigAttribute) bool {
	if attribute.Type == "StringInt64" {
		return true
	}
	return false
}

// Templating helper function to return true if type is a list or set with nested elements
func IsNestedListSet(attribute YamlConfigAttribute) bool {
	if (attribute.Type == "List" || attribute.Type == "Set") && attribute.ElementType == "" {
		return true
	}
	return false
}

// Templating helper function to return true if type is a list with nested elements
func IsNestedList(attribute YamlConfigAttribute) bool {
	if attribute.Type == "List" && attribute.ElementType == "" {
		return true
	}
	return false
}

// Templating helper function: returns true if any of the given attributes is NOT a fixed
// `value:` literal - i.e. whether a per-item loop variable at this nesting level is actually
// referenced anywhere in the generated code. A list whose attributes are all fixed literals
// (nothing configurable) never touches its own loop variable, which would otherwise be an
// unused-variable compile error.
func HasConfigurableAttribute(attributes []YamlConfigAttribute) bool {
	for _, attr := range attributes {
		if attr.Value == "" {
			return true
		}
	}
	return false
}

// Templating helper function to return true if type is a set with nested elements
func IsNestedSet(attribute YamlConfigAttribute) bool {
	if attribute.Type == "Set" && attribute.ElementType == "" {
		return true
	}
	return false
}

// Templating helper function to return parent model name in case data_path is used
func GetParentModelName(attribute YamlConfigAttribute) string {
	if len(attribute.DataPath) > 0 {
		return attribute.DataPath[0]
	} else {
		return attribute.ModelName
	}
}

// Templating helper function to return the snake case profile parcel suffix
func GetProfileParcelSuffix(config YamlConfig) string {
	if config.ParcelType == "feature" {
		return "_feature"
	} else if config.ParcelType == "policy" {
		return "_policy"
	} else {
		return ""
	}
}

// Templating helper function to return the snake case profile parcel name
func GetProfileParcelName(config YamlConfig) string {
	return SnakeCase(config.Name) + GetProfileParcelSuffix(config)
}

func contains(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}
	return false
}

// Map of templating functions
var functions = template.FuncMap{
	"toGoName":                         ToGoName,
	"toVersionName":                    ToVersionName,
	"camelCase":                        CamelCase,
	"snakeCase":                        SnakeCase,
	"sprintf":                          fmt.Sprintf,
	"toLower":                          strings.ToLower,
	"path":                             BuildPath,
	"hasId":                            HasId,
	"hasConfigurableAttribute":         HasConfigurableAttribute,
	"hasName":                          HasName,
	"getListNameAttribute":             GetListNameAttribute,
	"getListIdAttribute":               GetListIdAttribute,
	"hasVersionAttribute":              HasVersionAttribute,
	"getResponseModelPath":             GetResponseModelPath,
	"hasReference":                     HasReference,
	"countReferences":                  CountReferences,
	"add":                              Add,
	"getGjsonType":                     GetGjsonType,
	"getId":                            GetId,
	"isUx20Feature":                    IsUx20Feature,
	"isListSet":                        IsListSet,
	"isList":                           IsList,
	"isSet":                            IsSet,
	"isStringListSet":                  IsStringListSet,
	"isInt64ListSet":                   IsInt64ListSet,
	"isStringInt64":                    IsStringInt64,
	"isNestedListSet":                  IsNestedListSet,
	"coexistingSecretAttributes":       CoexistingSecretAttributes,
	"sensitiveVariableAttributes":      SensitiveVariableAttributes,
	"needsValidateConfig":              NeedsValidateConfig,
	"writeOnlyTFAttributes":            WriteOnlyTFAttributes,
	"writeOnlyTFParentLists":           WriteOnlyTFParentLists,
	"writeOnlyTFGrandparentLists":      WriteOnlyTFGrandparentLists,
	"writeOnlyTFChildLists":            WriteOnlyTFChildLists,
	"coexistingSecretGrandparentLists": CoexistingSecretGrandparentLists,
	"coexistingSecretChildLists":       CoexistingSecretChildLists,
	"hasDeepWriteOnlyTF":               HasDeepWriteOnlyTF,
	"hasAnyWriteOnlyTF":                HasAnyWriteOnlyTF,
	"writeOnlyTFChildren":              WriteOnlyTFChildren,
	"coexistingSecretParentLists":      CoexistingSecretParentLists,
	"coexistingSecretChildren":         CoexistingSecretChildren,
	"hasNestedWriteOnlyTF":             HasNestedWriteOnlyTF,
	"hasWriteOnlyTF":                   HasWriteOnlyTF,
	"isNestedList":                     IsNestedList,
	"isNestedSet":                      IsNestedSet,
	"getParentModelName":               GetParentModelName,
	"getProfileParcelSuffix":           GetProfileParcelSuffix,
	"getProfileParcelName":             GetProfileParcelName,
	"contains":                         contains,
	"hasConditional":                   HasConditional,
	"hasTfOnlyConditional":             HasTfOnlyConditional,
	"filterTfOnlyConditions":           FilterTfOnlyConditions,
	"buildConditionalLogic":            BuildConditionalLogic,
	"buildConditionalDescription":      BuildConditionalDescription,
	"hasMinVersionCondition":           HasMinVersionCondition,
	"variableConditional": VariableConditional,
	"defaultValueExpr":                 DefaultValueExpr,
	"hasStringValidator":               HasStringValidator,
	"hasRegexpValidator":               HasRegexpValidator,
	"hasFloat64Validator":              HasFloat64Validator,
	"hasInt64RangesValidator":          HasInt64RangesValidator,
	"hasListSizeValidator":             HasListSizeValidator,
	"hasSetSizeValidator":              HasSetSizeValidator,
}

func parseFeatureTemplateAttribute(attr *YamlConfigAttribute, model gjson.Result) {
	if attr.NoAugmentConfig {
		return
	}
	var r gjson.Result
	if model.Get("fields").Exists() {
		r = model.Get("fields.#(key==\"" + attr.ModelName + "\")#")
	} else {
		r = model.Get("children.#(key==\"" + attr.ModelName + "\")#")
	}
	if len(r.Array()) > 1 {
		found := false
		for _, item := range r.Array() {
			if len(item.Get("dataPath").Array()) == 0 {
				fmt.Printf("WARNING: Non-unique key without data_path: %s\n", attr.ModelName)
			}
			match := true
			for _, dp := range item.Get("dataPath").Array() {
				if !contains(attr.DataPath, dp.String()) {
					match = false
					break
				}
			}
			if match {
				r = item
				found = true
				break
			}
		}
		if !found {
			panic(fmt.Sprintf("Could not find element in schema: %v\n%v\n\n", attr.ModelName, model))
		}
	} else if len(r.Array()) == 1 {
		r = r.Array()[0]
	} else {
		panic(fmt.Sprintf("Could not find element in schema: %v\n%v\n\n", attr.ModelName, model))
	}

	if attr.Description == "" && r.Get("details").String() != "" {
		attr.Description = r.Get("details").String()
	}
	if attr.TfName == "" {
		attr.TfName = SnakeCase(attr.ModelName)
	}
	if len(attr.DataPath) == 0 && len(r.Get("dataPath").Array()) > 0 {
		paths := make([]string, len(r.Get("dataPath").Array()))
		for i, v := range r.Get("dataPath").Array() {
			paths[i] = v.String()
		}
		attr.DataPath = paths
	}
	if len(attr.Keys) == 0 && len(r.Get("primaryKeys").Array()) > 0 {
		keys := make([]string, len(r.Get("primaryKeys").Array()))
		for i, v := range r.Get("primaryKeys").Array() {
			keys[i] = v.String()
		}
		attr.Keys = keys
	}
	attr.ObjectType = r.Get("objectType").String()
	if r.Get("objectType").String() == "object" || r.Get("objectType").String() == "node-only" {
		t := r.Get("dataType.type").String()
		if r.Get("dataType").String() == "string" {
			t = "string"
		}
		if attr.Type != "" {
		} else if contains([]string{"string", "stringList", "passphrase", "restrictedPassphrase", "datetimelocal", "ip", "ipv4", "ipv6", "ipv4-prefix", "ipv6-prefix", "dnsHostName", "interfaceList", "tlocExtension", "xConnect", "mac", "remoteAS", "ike"}, t) {
			attr.Type = "String"
			if t != "passphrase" && t != "restrictedPassphrase" {
				if r.Get("dataType.minLength").Exists() && attr.StringMinLength == 0 {
					attr.StringMinLength = r.Get("dataType.minLength").Int()
				}
				if r.Get("dataType.maxLength").Exists() && attr.StringMaxLength == 0 {
					attr.StringMaxLength = r.Get("dataType.maxLength").Int()
				}
			}
		} else if t == "enum" {
			attr.Type = "String"
			for _, v := range r.Get("dataType.values").Array() {
				attr.EnumValues = append(attr.EnumValues, v.Get("key").String())
			}
		} else if t == "enumList" {
			if attr.Type == "" {
				attr.Type = "Set"
			}
			attr.ElementType = "String"
		} else if t == "radioButtonList" {
			attr.Type = "String"
			for _, v := range r.Get("dataType.values").Array() {
				attr.EnumValues = append(attr.EnumValues, v.Get("value").String())
			}
		} else if contains([]string{"number", "numberFixedInterval", "holdTime", "bandwidth"}, t) {
			attr.Type = "Int64"
			if r.Get("dataType.min").Exists() && attr.MinInt == 0 {
				attr.MinInt = r.Get("dataType.min").Int()
			}
			if r.Get("dataType.max").Exists() && attr.MaxInt == 0 {
				attr.MaxInt = r.Get("dataType.max").Int()
			}
		} else if t == "float" {
			attr.Type = "Float64"
			if r.Get("dataType.min").Exists() && attr.MinFloat == 0 {
				attr.MinFloat = r.Get("dataType.min").Float()
			}
			if r.Get("dataType.max").Exists() && attr.MaxFloat == 0 {
				attr.MaxFloat = r.Get("dataType.max").Float()
			}
		} else if t == "boolean" {
			attr.Type = "Bool"
		}
	} else if r.Get("objectType").String() == "list" {
		if attr.Type == "" {
			attr.Type = "Set"
		}
		if r.Get("dataType.type").String() == "number" {
			attr.ElementType = "Int64"

		} else {
			attr.ElementType = "String"
		}
	}
	if r.Get("dataType.default").Exists() {
		attr.DefaultValue = r.Get("dataType.default").String()
	}
	if r.Get("defaultOption").Exists() {
		attr.DefaultOption = r.Get("defaultOption").String()
	}
	types := r.Get("optionType").Array()
	ignore := false
	variable := false
	for t := range types {
		if types[t].String() == "ignore" {
			ignore = true
		} else if types[t].String() == "variable" {
			variable = true
		}
	}
	if !ignore && r.Get("objectType").String() != "tree" && !attr.ExcludeIgnore {
		attr.Mandatory = true
	}
	if variable && r.Get("objectType").String() != "tree" && !attr.NodeOnlyContainer {
		attr.Variable = true
	}
	if r.Get("objectType").String() == "tree" && len(attr.Attributes) > 0 {
		attr.Type = "List"
		for a := range attr.Attributes {
			parseFeatureTemplateAttribute(&attr.Attributes[a], r)
		}
	}
}

func augmentFeatureTemplateConfig(config *YamlConfig) {
	if config.Model == "" {
		config.Model = SnakeCase(config.Name)
	}
	modelPath := featureTemplateModelsPath + config.Model + ".json"

	modelBytes, err := os.ReadFile(modelPath)
	if err != nil {
		log.Fatalf("Error reading model '%s': %v", modelPath, err)
	}

	model := gjson.ParseBytes(modelBytes)

	for ia := range config.Attributes {
		parseFeatureTemplateAttribute(&config.Attributes[ia], model)
	}

	if config.DsDescription == "" {
		config.DsDescription = fmt.Sprintf("This data source can read the %s feature template.", config.Name)
	}
	if config.ResDescription == "" {
		config.ResDescription = fmt.Sprintf("This resource can manage a %s feature template.", config.Name)
	}
}

// A single schema branch can list several option types, eg. `"enum": ["default", "global"]`.
func optionTypeEnumContains(r gjson.Result, optionType string) bool {
	found := false
	r.Get("properties.optionType.enum").ForEach(func(k, v gjson.Result) bool {
		if v.String() == optionType {
			found = true
			return false
		}
		return true
	})
	return found
}

func parseProfileParcelAttribute(attr *YamlConfigAttribute, model gjson.Result, isOneOfAttribute bool) {
	if attr.ModelName == "" || attr.NoAugmentConfig {
		return
	}
	path := ""
	prefix := "properties."
	// Branches of the oneOf that is the attribute's *immediate* parent, if any.
	// Reset on every DataPath iteration so only the innermost level survives; this
	// keeps sibling-branch enum aggregation from reaching across nesting levels.
	var siblingOneOfBranches gjson.Result

	// Check before loop for cases where DataPath is empty
	// Only treat it as wrapped oneOf if properties don't exist at same level
	if model.Get("oneOf").Exists() && !model.Get("properties").Exists() {
		prefix = "oneOf."
	}

	for i, e := range attr.DataPath {
		siblingOneOfBranches = gjson.Result{}

		next := ""
		if i+1 < len(attr.DataPath) {
			next = attr.DataPath[i+1]
		} else {
			next = attr.ModelName
		}

		if path == "" && prefix == "oneOf." {
			index := 0
			model.Get("oneOf").ForEach(func(k, v gjson.Result) bool {
				if v.Get(fmt.Sprintf("properties.%v.properties.%v", e, next)).Exists() {
					path += fmt.Sprintf("%v.properties.%v.properties.", index, e)
					return false // stop iterating
				}
				index += 1
				return true // keep iterating
			})
		} else if model.Get(prefix + path + e + ".oneOf").Exists() {
			index := 0
			branches := model.Get("properties." + path + e + ".oneOf")
			branches.ForEach(func(k, v gjson.Result) bool {
				if v.Get("properties." + next).Exists() {
					path += fmt.Sprintf("%s.oneOf.%v.properties.", e, index)
					isOneOfAttribute = true
					siblingOneOfBranches = branches
					return false // stop iterating
				}
				index += 1
				return true // keep iterating
			})

		} else if model.Get(prefix + path + e + ".items.oneOf").Exists() {
			index := 0
			model.Get(prefix + path + e + ".items.oneOf").ForEach(func(k, v gjson.Result) bool {
				if v.Get("properties." + next).Exists() {
					path += fmt.Sprintf("%s.items.oneOf.%v.properties.", e, index)
					isOneOfAttribute = true
					return false // stop iterating
				}
				index += 1
				return true // keep iterating
			})

		} else if model.Get(prefix + path + e + ".items").Exists() {
			path += fmt.Sprintf("%s.items.properties.", e)

		} else {
			path += e + ".properties."
		}
	}

	// If DataPath is empty and model has oneOf at root (without properties), search through oneOf options
	if len(attr.DataPath) == 0 && prefix == "oneOf." && !model.Get("properties").Exists() {
		index := 0
		model.Get("oneOf").ForEach(func(k, v gjson.Result) bool {
			if v.Get("properties." + attr.ModelName).Exists() {
				path = fmt.Sprintf("%v.properties.", index)
				isOneOfAttribute = true
				return false // stop iterating
			}
			index += 1
			return true // keep iterating
		})
	}

	path += attr.ModelName

	r := model.Get(prefix + path)

	if !r.Exists() {
		panic(fmt.Sprintf("Could not find element in schema: %v\n%v\n\n", attr.ModelName, model))
	}

	// The description from the model schema takes precedence, the one from the definition is used as a fallback
	if d := r.Get("description").String(); d != "" {
		attr.Description = d
	}
	if attr.TfName == "" {
		attr.TfName = SnakeCase(attr.ModelName)
	}

	for i := range attr.ConditionalAttribute.Conditions {
		if attr.ConditionalAttribute.Conditions[i].Name != "" {
			attr.ConditionalAttribute.Conditions[i].Name = SnakeCase(attr.ConditionalAttribute.Conditions[i].Name)
		}
	}

	if r.Get("oneOf.0.type").String() == "array" && len(attr.Attributes) > 0 {
		if attr.Type != "Set" {
			attr.Type = "List"
		}
		if r.Get("minItems").Exists() {
			attr.MinList = r.Get("minItems").Int()
		}
		if r.Get("maxItems").Exists() {
			attr.MaxList = r.Get("maxItems").Int()
		}
		for a := range attr.Attributes {
			r.Get("oneOf").ForEach(func(k, v gjson.Result) bool {
				items := v.Get("items")
				if items.Get("properties." + attr.Attributes[a].ModelName).Exists() {
					parseProfileParcelAttribute(&attr.Attributes[a], items, true)
					return false
				}
				return true
			})
		}
		return
	}
	if attr.Value == "" && (r.Get("type").String() == "object" || !r.Get("type").Exists()) {
		noGlobal := false

		t := r.Get("oneOf.#(properties.optionType.enum.#(==\"global\"))")
		if optionTypeEnumContains(r, "global") {
			t = r
		}

		if t.Exists() {
			if attr.Type == "String" || attr.Type == "StringInt64" || t.Get("properties.value.type").String() == "string" || t.Get("properties.value.anyOf.0.type").String() == "string" || t.Get("properties.value.oneOf.0.type").String() == "string" {
				if attr.Type != "StringInt64" {
					attr.Type = "String"
				}
				if value := t.Get("properties.value.minLength"); value.Exists() {
					attr.StringMinLength = value.Int()
				}
				if value := t.Get("properties.value.maxLength"); value.Exists() {
					attr.StringMaxLength = value.Int()
				}
				if value := t.Get("properties.value.pattern"); value.Exists() {
					attr.StringPatterns = append(attr.StringPatterns, value.String())
				}
				if value := t.Get("properties.value.enum"); value.Exists() {
					for _, v := range value.Array() {
						attr.EnumValues = append(attr.EnumValues, v.String())
					}
				}
				// When the attribute is discriminated across sibling oneOf branches, each
				// branch may pin a single legal value (e.g. securityType: enterprise |
				// personal | open). Aggregate them so the validator accepts the full set
				// instead of only the first matching branch. Order follows the schema's
				// branch order, which is stable across regenerations.
				//
				// Only aggregate when *every* contributing branch restricts the value to
				// an enum. If any branch accepts a free-form value (e.g. a plain string
				// with maxLength), the union of the remaining enums would be narrower
				// than the schema allows and the generated OneOf validator would reject
				// values that branch legitimately accepts, so skip the merge entirely.
				if siblingOneOfBranches.Exists() {
					allEnum := true
					var siblingEnums []string
					siblingOneOfBranches.ForEach(func(k, branch gjson.Result) bool {
						sibling := branch.Get("properties." + attr.ModelName)
						if !sibling.Exists() {
							return true
						}
						g := sibling.Get("oneOf.#(properties.optionType.enum.0=\"global\")")
						if sibling.Get("properties.optionType.enum.0").String() == "global" {
							g = sibling
						}
						enum := g.Get("properties.value.enum")
						if !enum.Exists() {
							allEnum = false
							return false
						}
						for _, ev := range enum.Array() {
							siblingEnums = append(siblingEnums, ev.String())
						}
						return true
					})
					if allEnum {
						enumSet := make(map[string]bool, len(attr.EnumValues))
						for _, ev := range attr.EnumValues {
							enumSet[ev] = true
						}
						for _, ev := range siblingEnums {
							if !enumSet[ev] {
								attr.EnumValues = append(attr.EnumValues, ev)
								enumSet[ev] = true
							}
						}
					}
				}
			} else if attr.Type == "Bool" || t.Get("properties.value.type").String() == "boolean" || t.Get("properties.value.oneOf.0.properties.value.type").String() == "boolean" {
				attr.Type = "Bool"
			} else if attr.Type == "Int64" || t.Get("properties.value.type").String() == "integer" || t.Get("properties.value.type").String() == "number" || t.Get("properties.value.oneOf.0.type").String() == "integer" || t.Get("properties.value.oneOf.0.type").String() == "number" || t.Get("properties.value.anyOf.0.type").String() == "integer" || t.Get("properties.value.anyOf.0.type").String() == "number" {

				if value := t.Get("properties.value.multipleOf"); value.Exists() {
					attr.Type = "Float64"
					if value := t.Get("properties.value.minimum"); value.Exists() {
						attr.MinFloat = value.Float()
					}
					if value := t.Get("properties.value.maximum"); value.Exists() {
						attr.MaxFloat = value.Float()
					}
				} else {
					attr.Type = "Int64"
					anyOfRanges := t.Get("properties.value.anyOf")
					if anyOfRanges.Exists() && len(anyOfRanges.Array()) > 1 {
						for _, rangeItem := range anyOfRanges.Array() {
							if rangeItem.Get("type").String() == "integer" || rangeItem.Get("type").String() == "number" {
								intRange := IntRange{}
								if rangeItem.Get("minimum").Exists() {
									intRange.Min = rangeItem.Get("minimum").Int()
								}
								if rangeItem.Get("maximum").Exists() {
									intRange.Max = rangeItem.Get("maximum").Int()
								}
								attr.IntRanges = append(attr.IntRanges, intRange)
							}
						}
					} else {
						if value := t.Get("properties.value.minimum"); value.Exists() {
							attr.MinInt = value.Int()
						}
						if value := t.Get("properties.value.maximum"); value.Exists() {
							attr.MaxInt = value.Int()
						}
					}
				}
			} else if attr.Type == "List" && attr.ElementType != "" {
				// Remove unsupported type error and enable model overrides
			} else if attr.Type == "Set" && attr.ElementType == "String" || t.Get("properties.value.type").String() == "array" && t.Get("properties.value.items.type").String() == "string" || t.Get("properties.value.type").String() == "array" && t.Get("properties.value.items.oneOf.0.type").String() == "string" {
				attr.Type = "Set"
				attr.ElementType = "String"
				if value := t.Get("properties.value.minItems"); value.Exists() && attr.MinList == 0 {
					attr.MinList = value.Int()
				}
				if value := t.Get("properties.value.maxItems"); value.Exists() && attr.MaxList == 0 {
					attr.MaxList = value.Int()
				}
			} else if attr.Type == "Set" && attr.ElementType == "Int64" || t.Get("properties.value.type").String() == "array" && t.Get("properties.value.items.type").String() == "integer" {
				attr.Type = "Set"
				attr.ElementType = "Int64"
				if value := t.Get("properties.value.minItems"); value.Exists() && attr.MinList == 0 {
					attr.MinList = value.Int()
				}
				if value := t.Get("properties.value.maxItems"); value.Exists() && attr.MaxList == 0 {
					attr.MaxList = value.Int()
				}
				// if value := t.Get("properties.value.items.minimum"); value.Exists() {
				//  attr.MinInt = value.Int()
				// }
				// if value := t.Get("properties.value.items.maximum"); value.Exists() {
				//  attr.MaxInt = value.Int()
				// }
			} else if t.Get("properties.value.const").String() == "true" || t.Get("properties.value.const").String() == "false" {
				attr.Type = "Bool"
			} else if t.Get("properties.value.const").String() == "off" || t.Get("properties.value.const").String() == "on" || t.Get("properties.value.const").Exists() {
				attr.Type = "String"
			} else {
				fmt.Printf("WARNING: Unsupported type: %s\n", t.Get("properties.value.type").String())
			}
		} else {
			noGlobal = true
		}
		if r.Get("oneOf.#(properties.optionType.enum.0=\"variable\")").Exists() {
			attr.Variable = true
		}

		d := r.Get("oneOf.#(properties.optionType.enum.#(==\"default\"))")
		if optionTypeEnumContains(r, "default") {
			d = r
		}
		if d.Exists() && (!isOneOfAttribute || attr.DefaultValuePresent == true) {
			attr.DefaultValuePresent = true
			if value := d.Get("properties.value.default"); value.Exists() {
				if value.String() == "" {
					attr.DefaultValueEmptyString = true
				} else {
					if noGlobal && !attr.WriteAsDefault {
						attr.Value = value.String()
					} else {
						attr.DefaultValue = value.String()
					}
				}
			} else if value := d.Get("properties.value.enum.0"); value.Exists() {
				if value.String() == "" {
					attr.DefaultValueEmptyString = true
				} else {
					if noGlobal && !attr.WriteAsDefault {
						attr.Value = value.String()
					} else {
						attr.DefaultValue = value.String()
					}
				}
			} else if value := d.Get("properties.value.minimum"); value.Exists() {
				if noGlobal && !attr.WriteAsDefault {
					attr.Value = value.String()
				} else {
					attr.DefaultValue = value.String()
				}
			}
		} else if isOneOfAttribute {
			attr.ExcludeNull = true
		} else {
			if !attr.Variable && !attr.IgnoreMandatory {
				attr.Mandatory = true
			}
		}
	} else if r.Get("type").String() == "array" && r.Get("items.type").String() == "object" || r.Get("items.oneOf.0.type").String() == "object" && len(attr.Attributes) > 0 {
		if attr.Type != "Set" {
			attr.Type = "List"
		}
		if r.Get("minItems").Exists() {
			attr.MinList = r.Get("minItems").Int()
		}
		if r.Get("maxItems").Exists() {
			attr.MaxList = r.Get("maxItems").Int()
		}
		if isOneOfAttribute {
			attr.ExcludeNull = true
		}
		for a := range attr.Attributes {
			parseProfileParcelAttribute(&attr.Attributes[a], r.Get("items"), isOneOfAttribute)
		}
	}
}

// rewriteWriteOnlyTF expands every attribute flagged `write_only_tf` into three
// coexisting attributes:
//
//	<tf_name>              the original, kept as-is and still stored in state. No longer
//	                       Mandatory: neither half can carry the schema's Required flag
//	                       (setting it on either makes that spelling the only usable one),
//	                       so the requirement moves to ValidateConfig.
//	<tf_name>_wo           Terraform write-only. Never present in plan or state.
//	<tf_name>_wo_version   Int64 rotation trigger. Stored in state; the secret is not.
//
// Both twins keep the same model_name and data_path, so toBody needs no special
// handling: each emits a null-guarded write to the same payload path, and
// ValidateConfig guarantees at most one of them is set.
//
// inSet reports whether any ancestor is a Set. terraform-plugin-framework forbids
// write-only attributes anywhere beneath a set, and the Create/Update positional
// plan[i] <-> config[i] join is only sound for ordered lists.
func rewriteWriteOnlyTF(attrs []YamlConfigAttribute, inSet bool) []YamlConfigAttribute {
	out := make([]YamlConfigAttribute, 0, len(attrs))
	for _, attr := range attrs {
		if len(attr.Attributes) > 0 {
			attr.Attributes = rewriteWriteOnlyTF(attr.Attributes, inSet || IsNestedSet(attr) || IsSet(attr))
		}
		// Secrets are not reliably echoed by the API, so they must never be list identity keys.
		if attr.Id && (attr.Sensitive || attr.Encrypted || attr.WriteOnlyTF) {
			panic(fmt.Sprintf("attribute %q is marked id: true but is a secret (sensitive/encrypted/write_only_tf); secrets cannot be used as list identity keys", attr.TfName))
		}
		if !attr.WriteOnlyTF {
			out = append(out, attr)
			continue
		}

		// Fail at generate time rather than emitting code that will not compile,
		// or worse, that compiles and silently mishandles a credential.
		if attr.Type != "" && attr.Type != "String" {
			panic(fmt.Sprintf("write_only_tf is only supported on String attributes, but %q has type %q", attr.TfName, attr.Type))
		}
		if !attr.Sensitive {
			panic(fmt.Sprintf("write_only_tf requires sensitive to be set as well, but %q sets only write_only_tf", attr.TfName))
		}
		if inSet {
			panic(fmt.Sprintf("write_only_tf is not permitted under a Set: %q. terraform-plugin-framework forbids write-only attributes inside sets, and the positional config-to-plan copy is only sound for ordered lists", attr.TfName))
		}

		base := attr.TfName
		exclusivity := fmt.Sprintf("Only one of `%s`, `%s_variable` and `%s_wo` can be set.", base, base, base)
		if !attr.Variable {
			exclusivity = fmt.Sprintf("Only one of `%s` and `%s_wo` can be set.", base, base)
		}

		// 1. Legacy twin: still stored in state, kept working, no deprecation warning.
		// A schema DeprecationMessage would make Terraform render the offending
		// configuration line - which is the secret itself - into plan output.
		legacy := attr
		legacy.WriteOnlyTF = false
		legacy.CoexistingSecret = true
		legacy.Mandatory = false
		legacy.MutualExclusivityNote = exclusivity
		legacy.CoexistenceNote = fmt.Sprintf("This attribute stores the secret in Terraform state. Prefer `%s_wo` together with `%s_wo_version`, which keeps it out of state.", base, base)
		out = append(out, legacy)

		// 2. The write-only twin. Same model_name/data_path as the legacy twin.
		// WriteOnly reuses the existing "skip in fromBody" machinery: the value is
		// still emitted by toBody, but never read back into state. The framework
		// nulls write-only values on every RPC regardless.
		wo := attr
		wo.TfName = base + "_wo"
		wo.WoAttribute = true
		wo.WoBaseName = base
		wo.WriteOnly = true
		wo.Id = false
		wo.Encrypted = false // read-side restore is meaningless for a value never read
		wo.Mandatory = false
		wo.Variable = false // a variable NAME is not a secret; the legacy twin keeps _variable
		wo.ExcludeTest = true
		wo.ExcludeExample = true
		wo.MinimumTestValue = ""
		wo.MutualExclusivityNote = exclusivity

		// INVARIANT: a null "_wo" twin must emit NOTHING.
		//
		// Both twins write to the same payload path. toBody runs the legacy twin
		// first and the "_wo" twin second, so if the "_wo" twin emits anything on
		// its null branch it overwrites whatever the legacy twin just wrote. A user
		// who has not opted in has "_wo" == null, which is everybody immediately
		// after upgrading - their existing secret would be replaced by an empty
		// default and the Manager rejects the payload (SCHVALID0001).
		wo.DefaultValuePresent = false // null -> optionType "default"
		wo.DefaultValue = ""           // value written alongside that default
		wo.DefaultValueEmptyString = false
		wo.DynamicDefault = false      // widens the default branch to a value match
		wo.AlwaysIncludeParent = false // null -> optionType "default" on the parent
		wo.AlwaysInclude = false       // null -> optionType "default" (nested levels)
		wo.ForceInclude = false        // null -> optionType "global" with an empty value
		out = append(out, wo)

		// 3. Rotation trigger. Excluded from the payload and from read-back, but
		// stored in state so that changing it produces a diff and drives an Update.
		out = append(out, YamlConfigAttribute{
			TfName:      base + "_wo_version",
			Type:        "Int64",
			WoVersion:   true,
			WoBaseName:  base,
			TfOnly:      true,
			ExcludeTest: true,
			Description: fmt.Sprintf("Rotation trigger for `%s_wo`. Increment this integer whenever the write-only value changes so that Terraform sends the new secret. The value is stored in state; the secret is not.", base),
			Example:     "1",
		})
	}
	return out
}

// CoexistingSecretAttributes returns the top-level legacy twins of write_only_tf
// pairs. Used to generate the resource-level ValidateConfig checks.
func CoexistingSecretAttributes(config YamlConfig) []YamlConfigAttribute {
	var r []YamlConfigAttribute
	for _, a := range config.Attributes {
		if a.CoexistingSecret {
			r = append(r, a)
		}
	}
	return r
}

// WriteOnlyTFAttributes returns the top-level "_wo" attributes. Their values exist
// only in the configuration, so Create and Update must read them from req.Config
// rather than from the plan.
func WriteOnlyTFAttributes(config YamlConfig) []YamlConfigAttribute {
	var r []YamlConfigAttribute
	for _, a := range config.Attributes {
		if a.WoAttribute {
			r = append(r, a)
		}
	}
	return r
}

// HasWriteOnlyTF reports whether the resource has any write-only attribute, and
// therefore needs a ValidateConfig implementation and a Terraform version gate.
func HasWriteOnlyTF(config YamlConfig) bool {
	return len(WriteOnlyTFAttributes(config)) > 0
}

// SensitiveVariableAttributes returns the top-level secret attributes that also
// have a "_variable" sibling and are NOT part of a write_only_tf pair. Setting both
// a secret and its "_variable" sibling is a pre-existing correctness hole: toBody
// emits the variable branch and silently drops the literal secret, yet the secret is
// still written to Terraform state. The resource warns about it.
//
// Legacy write_only_tf twins are excluded because they already have their config
// values read in the write-only block; emitting them here too would redeclare the
// same Go variables. They get the same warning inline in that block instead.
//
// Scoped to secrets deliberately. The same precedence applies to every
// variable-capable attribute (over 3000 of them), but for a non-secret the
// consequence is a visible misconfiguration, whereas for a credential it is a
// value that never reaches the device while still being persisted.
func SensitiveVariableAttributes(config YamlConfig) []YamlConfigAttribute {
	var r []YamlConfigAttribute
	for _, a := range config.Attributes {
		if a.Sensitive && a.Variable && !a.WoAttribute && !a.WoVersion && !a.CoexistingSecret {
			r = append(r, a)
		}
	}
	return r
}

// NeedsValidateConfig reports whether the resource requires a ValidateConfig
// implementation, for either write-only pairing rules or the secret/variable warning.
// Nested write-only pairs count too: a definition may carry write_only_tf only inside
// a list, in which case there is no top-level attribute to key off but the per-element
// pairing rules still have to be enforced.
//
// EVERY nesting depth must be listed here. A resource whose secrets live only at a
// depth that is missing from this disjunction generates no ValidateConfig at all -
// silently, with no compile error and no validation.
func NeedsValidateConfig(config YamlConfig) bool {
	return HasWriteOnlyTF(config) ||
		HasNestedWriteOnlyTF(config) ||
		HasDeepWriteOnlyTF(config) ||
		len(SensitiveVariableAttributes(config)) > 0
}

// WriteOnlyTFParentLists returns the top-level nested list attributes that directly
// contain one or more "_wo" children. Create and Update must read the whole parent
// list from the configuration and copy the write-only values into the plan
// element-by-element, because write-only values exist only in the configuration.
//
// The positional plan[i] <-> config[i] join this enables is sound only because the
// parent is an ordered List. rewriteWriteOnlyTF panics if write_only_tf appears
// anywhere under a Set, which is what keeps that invariant true.
func WriteOnlyTFParentLists(config YamlConfig) []YamlConfigAttribute {
	var r []YamlConfigAttribute
	for _, a := range config.Attributes {
		if IsNestedListSet(a) && len(WriteOnlyTFChildren(a)) > 0 {
			r = append(r, a)
		}
	}
	return r
}

// WriteOnlyTFChildren returns the "_wo" children of a nested list attribute.
func WriteOnlyTFChildren(attr YamlConfigAttribute) []YamlConfigAttribute {
	var r []YamlConfigAttribute
	for _, a := range attr.Attributes {
		if a.WoAttribute {
			r = append(r, a)
		}
	}
	return r
}

// CoexistingSecretParentLists returns the top-level nested list attributes that
// directly contain the legacy twin of a write_only_tf pair. Used to generate the
// per-element ValidateConfig checks.
func CoexistingSecretParentLists(config YamlConfig) []YamlConfigAttribute {
	var r []YamlConfigAttribute
	for _, a := range config.Attributes {
		if IsNestedListSet(a) && len(CoexistingSecretChildren(a)) > 0 {
			r = append(r, a)
		}
	}
	return r
}

// CoexistingSecretChildren returns the legacy secret twins of a nested list attribute.
func CoexistingSecretChildren(attr YamlConfigAttribute) []YamlConfigAttribute {
	var r []YamlConfigAttribute
	for _, a := range attr.Attributes {
		if a.CoexistingSecret {
			r = append(r, a)
		}
	}
	return r
}

// HasNestedWriteOnlyTF reports whether any nested list carries write-only children.
func HasNestedWriteOnlyTF(config YamlConfig) bool {
	return len(WriteOnlyTFParentLists(config)) > 0
}

// WriteOnlyTFGrandparentLists returns the top-level nested lists that do NOT have
// "_wo" children directly, but contain a child list that does. These need a
// two-level positional copy: read the top-level list once from the configuration
// (which brings the whole subtree), then walk grandparent[i].parent[j].
//
// A list is reported here only when it has no direct "_wo" children of its own,
// so a list carrying secrets at both depths is never emitted twice.
func WriteOnlyTFGrandparentLists(config YamlConfig) []YamlConfigAttribute {
	var r []YamlConfigAttribute
	for _, a := range config.Attributes {
		if !IsNestedListSet(a) || len(WriteOnlyTFChildren(a)) > 0 {
			continue
		}
		if len(WriteOnlyTFChildLists(a)) > 0 {
			r = append(r, a)
		}
	}
	return r
}

// WriteOnlyTFChildLists returns the nested lists inside attr that carry "_wo" children.
func WriteOnlyTFChildLists(attr YamlConfigAttribute) []YamlConfigAttribute {
	var r []YamlConfigAttribute
	for _, a := range attr.Attributes {
		if IsNestedListSet(a) && len(WriteOnlyTFChildren(a)) > 0 {
			r = append(r, a)
		}
	}
	return r
}

// CoexistingSecretGrandparentLists mirrors WriteOnlyTFGrandparentLists for the
// legacy twins, used to generate the two-level ValidateConfig checks.
func CoexistingSecretGrandparentLists(config YamlConfig) []YamlConfigAttribute {
	var r []YamlConfigAttribute
	for _, a := range config.Attributes {
		if !IsNestedListSet(a) || len(CoexistingSecretChildren(a)) > 0 {
			continue
		}
		if len(CoexistingSecretChildLists(a)) > 0 {
			r = append(r, a)
		}
	}
	return r
}

// CoexistingSecretChildLists returns the nested lists inside attr that carry legacy twins.
func CoexistingSecretChildLists(attr YamlConfigAttribute) []YamlConfigAttribute {
	var r []YamlConfigAttribute
	for _, a := range attr.Attributes {
		if IsNestedListSet(a) && len(CoexistingSecretChildren(a)) > 0 {
			r = append(r, a)
		}
	}
	return r
}

// HasDeepWriteOnlyTF reports whether any secret sits two list levels down.
func HasDeepWriteOnlyTF(config YamlConfig) bool {
	return len(WriteOnlyTFGrandparentLists(config)) > 0
}

// HasAnyWriteOnlyTF reports whether the resource carries a write-only secret at any nesting depth.
func HasAnyWriteOnlyTF(config YamlConfig) bool {
	return HasWriteOnlyTF(config) || HasNestedWriteOnlyTF(config) || HasDeepWriteOnlyTF(config)
}

func augmentProfileParcelConfig(config *YamlConfig) {
	if config.Model == "" {
		config.Model = SnakeCase(config.Name)
	}
	modelPath := profileParcelModelsPath + config.Model + ".json"

	modelBytes, err := os.ReadFile(modelPath)
	if err != nil {
		log.Fatalf("Error reading model '%s': %v", modelPath, err)
	}

	model := gjson.ParseBytes(modelBytes)

	for ia := range config.Attributes {
		if model.Get("request.properties.data.oneOf").Exists() {
			parseProfileParcelAttribute(&config.Attributes[ia], model.Get("request.properties.data.oneOf.0"), false)
		} else {
			parseProfileParcelAttribute(&config.Attributes[ia], model.Get("request.properties.data"), false)
		}
	}
	resolveConditionTfOnly(config.Attributes)
	// Must run after parseProfileParcelAttribute has populated TfName, so the
	// "_wo" / "_wo_version" names are derived from the final Terraform name.
	config.Attributes = rewriteWriteOnlyTF(config.Attributes, false)
	if config.DsDescription == "" {
		config.DsDescription = fmt.Sprintf("This data source can read the %s %s.", config.Name, CamelCase(config.ParcelType))
	}
	if config.ResDescription == "" {
		config.ResDescription = fmt.Sprintf("This resource can manage a %s %s.", config.Name, CamelCase(config.ParcelType))
	}
}

func augmentGenericAttribute(attr *YamlConfigAttribute) {
	if attr.TfName == "" {
		attr.TfName = SnakeCase(attr.ModelName)
	}
	if (attr.Type == "List" || attr.Type == "Set") && attr.ElementType == "" {
		for a := range attr.Attributes {
			augmentGenericAttribute(&attr.Attributes[a])
		}
	}
}

func augmentGenericConfig(config *YamlConfig, type_ string) {
	for ia := range config.Attributes {
		augmentGenericAttribute(&config.Attributes[ia])
	}
	// Must run after augmentGenericAttribute has populated TfName, so the
	// "_wo" / "_wo_version" names are derived from the final Terraform name.
	config.Attributes = rewriteWriteOnlyTF(config.Attributes, false)
	if config.DsDescription == "" {
		config.DsDescription = fmt.Sprintf("This data source can read the %s %s.", config.Name, type_)
	}
	if config.ResDescription == "" {
		config.ResDescription = fmt.Sprintf("This resource can manage a %s %s.", config.Name, type_)
	}
}

func getTemplateSection(content, name string) string {
	scanner := bufio.NewScanner(strings.NewReader(content))
	result := ""
	foundSection := false
	beginRegex := regexp.MustCompile(`\/\/template:begin\s` + name + `$`)
	endRegex := regexp.MustCompile(`\/\/template:end\s` + name + `$`)
	for scanner.Scan() {
		line := scanner.Text()
		if !foundSection {
			match := beginRegex.MatchString(line)
			if match {
				foundSection = true
				result += line + "\n"
			}
		} else {
			result += line + "\n"
			match := endRegex.MatchString(line)
			if match {
				foundSection = false
			}
		}
	}
	return result
}

func renderTemplate(templatePath, outputPath string, config interface{}) {
	if c, ok := config.(YamlConfig); ok {
		for _, s := range c.SkipTemplates {
			if strings.Contains(templatePath, s) {
				return
			}
		}
	}

	file, err := os.Open(templatePath)
	if err != nil {
		log.Fatalf("Error opening template: %v", err)
	}
	defer file.Close()

	// skip first line with 'build-ignore' directive for go files
	scanner := bufio.NewScanner(file)
	if strings.HasSuffix(templatePath, ".go") {
		scanner.Scan()
	}
	var temp string
	for scanner.Scan() {
		temp = temp + scanner.Text() + "\n"
	}

	template, err := template.New(path.Base(templatePath)).Funcs(functions).Parse(temp)
	if err != nil {
		log.Fatalf("Error parsing template: %v", err)
	}

	output := new(bytes.Buffer)
	err = template.Execute(output, config)
	if err != nil {
		log.Fatalf("Error executing template: %v", err)
	}

	outputFile := filepath.Join(outputPath)
	existingFile, err := os.Open(outputPath)
	if err != nil {
		os.MkdirAll(filepath.Dir(outputFile), 0755)
	} else if strings.HasSuffix(templatePath, ".go") {
		existingScanner := bufio.NewScanner(existingFile)
		var newContent string
		currentSectionName := ""
		beginRegex := regexp.MustCompile(`\/\/template:begin\s(.*?)$`)
		endRegex := regexp.MustCompile(`\/\/template:end\s(.*?)$`)
		for existingScanner.Scan() {
			line := existingScanner.Text()
			if currentSectionName == "" {
				matches := beginRegex.FindStringSubmatch(line)
				if len(matches) > 1 && matches[1] != "" {
					currentSectionName = matches[1]
				} else {
					newContent += line + "\n"
				}
			} else {
				matches := endRegex.FindStringSubmatch(line)
				if len(matches) > 1 && matches[1] == currentSectionName {
					currentSectionName = ""
					newSection := getTemplateSection(string(output.Bytes()), matches[1])
					newContent += newSection
				}
			}
		}
		output = bytes.NewBufferString(newContent)
	}
	// write to output file
	f, err := os.Create(outputFile)
	if err != nil {
		log.Fatalf("Error creating output file: %v", err)
	}
	f.Write(output.Bytes())
}

func main() {
	resourceName := ""
	if len(os.Args) == 2 {
		resourceName = os.Args[1]
	}

	featureTemplateFiles, _ := os.ReadDir(featureTemplateDefinitionsPath)
	featureTemplateConfigs := make([]YamlConfig, len(featureTemplateFiles))
	configs := make(map[string][]YamlConfig)

	// Load feature template configs
	for i, filename := range featureTemplateFiles {
		yamlFile, err := os.ReadFile(filepath.Join(featureTemplateDefinitionsPath, filename.Name()))
		if err != nil {
			log.Fatalf("Error reading file: %v", err)
		}

		config := YamlConfig{}
		err = yaml.Unmarshal(yamlFile, &config)
		if err != nil {
			log.Fatalf("Error parsing yaml: %v", err)
		}
		featureTemplateConfigs[i] = config
	}

	for i := range featureTemplateConfigs {
		// Augment feature template config by model data
		augmentFeatureTemplateConfig(&featureTemplateConfigs[i])

		if resourceName != "" && featureTemplateConfigs[i].Name != resourceName {
			continue
		}

		// Iterate over templates and render files
		for _, t := range featureTemplateTemplates {
			renderTemplate(t.path, t.prefix+SnakeCase(featureTemplateConfigs[i].Name)+t.suffix, featureTemplateConfigs[i])
		}
	}
	configs["FeatureTemplates"] = featureTemplateConfigs

	profileParcelFiles, _ := os.ReadDir(profileParcelDefinitionsPath)
	profileParcelConfigs := make([]YamlConfig, len(profileParcelFiles))

	// Load profile parcel configs
	for i, filename := range profileParcelFiles {
		yamlFile, err := os.ReadFile(filepath.Join(profileParcelDefinitionsPath, filename.Name()))
		if err != nil {
			log.Fatalf("Error reading file: %v", err)
		}

		config := YamlConfig{}
		err = yaml.Unmarshal(yamlFile, &config)
		if err != nil {
			log.Fatalf("Error parsing yaml: %v", err)
		}
		profileParcelConfigs[i] = config
	}

	for i := range profileParcelConfigs {
		// Augment profile parcel config by model data
		augmentProfileParcelConfig(&profileParcelConfigs[i])

		if resourceName != "" && profileParcelConfigs[i].Name != resourceName {
			continue
		}

		// Iterate over templates and render files
		for _, t := range profileParcelTemplates {
			parcelSuffix := GetProfileParcelSuffix(profileParcelConfigs[i])
			suffix := fmt.Sprintf(t.suffix, parcelSuffix)
			renderTemplate(t.path, t.prefix+SnakeCase(profileParcelConfigs[i].Name)+suffix, profileParcelConfigs[i])
		}
	}
	configs["ProfileParcels"] = profileParcelConfigs

	genericFiles, _ := os.ReadDir(genericDefinitionsPath)
	genericConfigs := make([]YamlConfig, len(genericFiles))

	// Load generic configs
	for i, filename := range genericFiles {
		yamlFile, err := os.ReadFile(filepath.Join(genericDefinitionsPath, filename.Name()))
		if err != nil {
			log.Fatalf("Error reading file: %v", err)
		}

		config := YamlConfig{}
		err = yaml.Unmarshal(yamlFile, &config)
		if err != nil {
			log.Fatalf("Error parsing yaml: %v", err)
		}
		genericConfigs[i] = config
	}

	for i := range genericConfigs {
		// Augment generic config
		augmentGenericConfig(&genericConfigs[i], "")

		if resourceName != "" && genericConfigs[i].Name != resourceName {
			continue
		}

		// Iterate over templates and render files
		for _, t := range genericTemplates {
			if (genericConfigs[i].NoImport && t.path == "./gen/templates/generic/import.sh") ||
				(genericConfigs[i].NoDataSource && t.path == "./gen/templates/generic/data_source.go") ||
				(genericConfigs[i].NoDataSource && t.path == "./gen/templates/generic/data_source_test.go") ||
				(genericConfigs[i].NoDataSource && t.path == "./gen/templates/generic/data-source.tf") ||
				(genericConfigs[i].NoResource && t.path == "./gen/templates/generic/resource.go") ||
				(genericConfigs[i].NoResource && t.path == "./gen/templates/generic/resource_test.go") ||
				(genericConfigs[i].NoResource && t.path == "./gen/templates/generic/resource.tf") ||
				(genericConfigs[i].NoResource && t.path == "./gen/templates/generic/import.sh") {
				continue
			}
			renderTemplate(t.path, t.prefix+SnakeCase(genericConfigs[i].Name)+t.suffix, genericConfigs[i])
		}
	}
	configs["Generic"] = genericConfigs

	// render provider.go
	renderTemplate(providerTemplate, providerLocation, configs)

	changelog, err := os.ReadFile(changelogOriginal)
	if err != nil {
		log.Fatalf("Error reading changelog: %v", err)
	}
	renderTemplate(changelogTemplate, changelogLocation, string(changelog))
}
