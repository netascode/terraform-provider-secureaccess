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

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
	"github.com/netascode/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/tidwall/gjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure provider defined types fully satisfy framework interfaces
var (
	_ resource.Resource                = &SecurityProfileResource{}
	_ resource.ResourceWithImportState = &SecurityProfileResource{}
)

func NewSecurityProfileResource() resource.Resource {
	return &SecurityProfileResource{}
}

type SecurityProfileResource struct {
	client *secureaccess.Client
}

func (r *SecurityProfileResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_security_profile"
}

func (r *SecurityProfileResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource manages an Internet Security Profile.\n The Threat Category, the Notification Page and the Do Not Decrypt list are referenced by their IDs, see the data sources `secureaccess_threat_category` and `secureaccess_notification_page`.\n The options follow the Web UI. Like in the Web UI, Single Sign-On (SSO) needs `decryption` `enabled`, and the Do Not Decrypt list only exists with `decryption` `enabled`.\n The sandbox region of Cisco Secure Malware Analytics is not managed here, it is set in the Web UI.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the Security Profile (Web UI Profile name). A change of the name replaces the Security Profile, the old one is deleted first unless `create_before_destroy` is set.").String,
				Required:            true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^.+$`), ""),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"threat_category_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the Threat Category of the Security Profile (Web UI Security and Acceptable Use Controls, Threat Categories), see the `secureaccess_threat_category` data source.").String,
				Required:            true,
			},
			"notification_page_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the Notification Page of the Security Profile (Web UI End-User Notifications, Notification page), see the `secureaccess_notification_page` data source. The default is the system-provided Notification Page, which the data source does not return.").AddDefaultValueDescription("4").String,
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(4),
			},
			"single_sign_on": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether Single Sign-On (SSO) is enabled (Web UI SSO Authentication, Single Sign-On (SSO)). Decryption must be enabled for SSO enforcement, so `decryption` must be `enabled`, like in the Web UI, which does not offer End-User Notification Only and Disable Decryption while SSO is checked.").AddDefaultValueDescription("false").String,
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"decryption": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Decryption of the Security Profile (Web UI Decryption): `enabled` is Enable Decryption, `end_user_notification_only` is End-User Notification Only and `disabled` is Disable Decryption. With `enabled`, the Do Not Decrypt list is `do_not_decrypt_list_id`, or None if it is not set.").AddStringEnumDescription("enabled", "end_user_notification_only", "disabled").AddDefaultValueDescription("disabled").String,
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("enabled", "end_user_notification_only", "disabled"),
				},
				Default: stringdefault.StaticString("disabled"),
			},
			"do_not_decrypt_list_id": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("ID of the Do Not Decrypt list of the Security Profile (Web UI Decryption, Enable Decryption, Do Not Decrypt list), the ID of a Do Not Decrypt list. It can only be set if `decryption` is `enabled`, like in the Web UI, where the list is only offered with Enable Decryption. If it is not set, the Do Not Decrypt list is None.").String,
				Optional:            true,
			},
			"safe_search": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether SafeSearch is enabled (Web UI Security and Acceptable Use Controls, SafeSearch).").AddDefaultValueDescription("false").String,
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"file_inspection": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether File Inspection is enabled (Web UI Security and Acceptable Use Controls, File Inspection).").AddDefaultValueDescription("false").String,
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"malware_analytics": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether Cisco Secure Malware Analytics is enabled (Web UI Security and Acceptable Use Controls, File Inspection, Cisco Secure Malware Analytics). It requires `file_inspection`. The Sandbox Region is set in the Web UI, this resource does not read or set it.").AddDefaultValueDescription("false").String,
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"blocked_file_type_ids": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("IDs of the file types that are blocked (Web UI Security and Acceptable Use Controls, File Type Blocking, Select file types). File Type Blocking is on with at least one ID, and off without any. The API rejects an ID that it does not know.").String,
				ElementType:         types.Int64Type,
				Optional:            true,
			},
			"ai_semantic_inspection": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether AI Semantic Inspection is enabled (Web UI Security and Acceptable Use Controls, AI Semantic Inspection). It is read only, the API does not accept a change of it, so it can only be changed in the Web UI.").String,
				Computed:            true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *SecurityProfileResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

var _ resource.ResourceWithValidateConfig = &SecurityProfileResource{}

// ValidateConfig makes the combinations of options that the Web UI locks an error: Single Sign-On needs Enable Decryption (the other
// two Decryption options are disabled while it is checked), the Do Not Decrypt list is only offered under Enable Decryption and Malware
// Analytics needs File Inspection. A value that is not known yet (the value of another resource) is replaced by one that cannot break a
// rule, so the rules are checked on the values that are known. Create and Update check the combinations again before the first request.
func (r *SecurityProfileResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config SecurityProfile
	diags := req.Config.Get(ctx, &config)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}
	// An option that is not in the configuration has its default, like in the plan
	for _, problem := range securityProfileSettingsProblems(config.settingsToValidate()) {
		resp.Diagnostics.AddAttributeError(path.Root(problem.Attribute), "Invalid combination of options", problem.Message)
	}
}

// getSecurityProfile reads a Security Profile with the embedded policy setting and file inspection setting, which is where the options
// are, and returns what the API stores for them. The response must have the policy setting, the options cannot be read without it.
func (r *SecurityProfileResource) getSecurityProfile(ctx context.Context, id string, reqMods ...func(*secureaccess.Req)) (secureaccess.Res, securityProfileState, error) {
	urlPath := SecurityProfile{}.getPath() + "/" + url.QueryEscape(id) + "?optionalFields=" + url.QueryEscape(securityProfileOptionalFields)
	res, err := r.client.Get(ctx, urlPath, reqMods...)
	if err != nil {
		return res, securityProfileState{}, err
	}
	st, ok := securityProfileStateFromBody(res.Result)
	if !ok {
		return res, securityProfileState{}, fmt.Errorf("the response has no policySetting and fileInspectionSetting with all the keys of the options (saml, intelligentProxyHttps, swgDisplayBlockPage, safeSearch, fileEngines, tgSandbox, fileTypeControlStatus)")
	}
	return res, st, nil
}

// putSecurityProfile sends one PUT.
func (r *SecurityProfileResource) putSecurityProfile(ctx context.Context, id, body string, reqMods ...func(*secureaccess.Req)) error {
	res, err := r.client.Put(ctx, SecurityProfile{}.getPath()+"/"+url.QueryEscape(id), body, reqMods...)
	if err != nil {
		return fmt.Errorf("%s, %s", err, res.String())
	}
	return nil
}

// runSecurityProfileSteps sends the PUTs of a plan one after the other and stops at the first error. It returns the number of steps that
// were sent without an error and, with an error, the step that failed. A step that is marked ExpectRejected may answer 403: the API has
// applied the body although it rejects the list id 0, so the 403 is not an error, the result is checked by the caller. No other error
// proves that nothing was changed either.
func (r *SecurityProfileResource) runSecurityProfileSteps(ctx context.Context, id string, steps []securityProfileStep, reqMods ...func(*secureaccess.Req)) (int, *securityProfileStep, error) {
	for i, step := range steps {
		tflog.Debug(ctx, fmt.Sprintf("%s: PUT %d of %d: %s", id, i+1, len(steps), step.Body))
		if err := r.putSecurityProfile(ctx, id, step.Body, reqMods...); err != nil {
			if step.ExpectRejected && strings.Contains(err.Error(), "StatusCode 403") {
				tflog.Debug(ctx, fmt.Sprintf("%s: PUT %d of %d was answered with 403 as expected, the result is checked with a GET", id, i+1, len(steps)))
				continue
			}
			return i, &steps[i], fmt.Errorf("Failed to configure object (PUT %d of %d, %s), got error: %s", i+1, len(steps), step.Body, err)
		}
	}
	return len(steps), nil, nil
}

// carriesListId is true for a step that sets a Do Not Decrypt list: the API answers 403 for an id that is not a list of the organization, but
// it has applied the policy part of the body first (Decryption on, the block page off), so the profile has changed although the PUT failed.
func (step securityProfileStep) carriesListId() bool {
	list := gjson.Get(step.Body, securityProfileKeyList)
	return list.Type == gjson.Number && list.Int() > 0
}

// setOptionsFromGet reads the Security Profile and puts what the API stores for the options into data (Single Sign-On, Decryption, the Do
// Not Decrypt list, SafeSearch, File Inspection, Malware Analytics and File Type Blocking). data keeps the values of the plan for everything
// else, so that a name that the API normalizes does not make the result differ from the plan. It returns what the API stores.
func (r *SecurityProfileResource) setOptionsFromGet(ctx context.Context, data *SecurityProfile, reqMods ...func(*secureaccess.Req)) (securityProfileState, error) {
	res, st, err := r.getSecurityProfile(ctx, data.Id.ValueString(), reqMods...)
	if err != nil {
		return st, fmt.Errorf("Failed to retrieve object (GET), got error: %s, %s", err, res.String())
	}
	data.setSettings(st.options())
	// AI Semantic Inspection is read only and can change in the Web UI at any time: a value that the plan already has stays, or the result of the
	// apply would differ from the plan. The next refresh reads the current one.
	if data.AiSemanticInspection.IsUnknown() || data.AiSemanticInspection.IsNull() {
		data.AiSemanticInspection = types.BoolValue(res.Get("policySetting.mcpSemanticInspection").Bool())
	}
	return st, nil
}

// securityProfileMismatchError is the error for options that the API did not apply. A Security Profile that was just created is tainted by the
// error, one that was updated keeps the values of the API in the state, so the next plan shows the difference.
func securityProfileMismatchError(mismatches []string, created bool) string {
	text := "The API did not apply every option, it returned a different value after the write: " + strings.Join(mismatches, "; ") + ". "
	if created {
		return text + "The Security Profile was created and is tainted, so the next apply replaces it."
	}
	return text + "The state has the values of the API, so the next plan shows the difference."
}

// restoreSecurityProfileOptions puts the options of a Security Profile back to the given ones after a request that the API has partly applied.
// It returns the sentence for the error message.
func (r *SecurityProfileResource) restoreSecurityProfileOptions(ctx context.Context, id string, options securityProfileSettings, reqMods ...func(*secureaccess.Req)) string {
	_, cur, err := r.getSecurityProfile(ctx, id, reqMods...)
	if err != nil {
		return fmt.Sprintf("The previous options could not be restored, the profile could not be read: %s.", err)
	}
	steps, err := planSecurityProfileSettings(cur, options)
	if err != nil {
		return fmt.Sprintf("The previous options could not be restored: %s.", err)
	}
	if _, _, err := r.runSecurityProfileSteps(ctx, id, steps, reqMods...); err != nil {
		return fmt.Sprintf("The previous options could not be restored: %s.", err)
	}
	return "The previous options were restored."
}

func (r *SecurityProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SecurityProfile

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Id.ValueString()))

	// Values that were not known at plan time are known now: check the combinations of options before anything is created
	want, _ := plan.settings()
	if problems := securityProfileSettingsProblems(want); len(problems) > 0 {
		resp.Diagnostics.AddAttributeError(path.Root(problems[0].Attribute), "Invalid combination of options", problems[0].Message)
		return
	}

	// Create object
	body := plan.toBody(ctx, SecurityProfile{})
	body = plan.adjustBody(ctx, body)
	res, err := r.client.Post(ctx, plan.getPath(), body, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST), got error: %s, %s", err, res.String()))
		return
	}
	plan.Id = types.StringValue(res.Get("id").String())
	plan.fromBodyUnknowns(ctx, res.Result)

	// The POST does not accept the options. Read what the API gave the new Security Profile and write the options that differ, so that the
	// plan does not depend on the defaults that were assumed. A failure from here on leaves the Security Profile in the state, tainted.
	fail := func(msg string) {
		resp.Diagnostics.AddError("Client Error", msg)
		if _, err := r.setOptionsFromGet(ctx, &plan, reqMods...); err != nil {
			tflog.Debug(ctx, fmt.Sprintf("%s: the options could not be read after the failure: %s", plan.Id.ValueString(), err))
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
	_, cur, err := r.getSecurityProfile(ctx, plan.Id.ValueString(), reqMods...)
	if err != nil {
		fail(fmt.Sprintf("The Security Profile was created, but its options could not be read: %s. It is tainted and will be replaced.", err))
		return
	}
	steps, err := planSecurityProfileSettings(cur, want)
	if err != nil {
		fail(fmt.Sprintf("%s. The Security Profile was created, it is tainted and will be replaced.", err))
		return
	}
	if done, _, err := r.runSecurityProfileSteps(ctx, plan.Id.ValueString(), steps, reqMods...); err != nil {
		fail(fmt.Sprintf("%s. The Security Profile was created and %d of %d requests for its options were applied, it is tainted and will be replaced.", err, done, len(steps)))
		return
	}

	// Read the result, whether or not there was anything to write
	st, err := r.setOptionsFromGet(ctx, &plan, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}
	if mismatches := securityProfileStateMismatches(want, st); len(mismatches) > 0 {
		resp.Diagnostics.AddError("Client Error", securityProfileMismatchError(mismatches, true))
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

func (r *SecurityProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SecurityProfile

	// Read state
	diags := req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", state.Id.String()))

	res, _, err := r.getSecurityProfile(ctx, state.Id.ValueString(), reqMods...)
	if err != nil && strings.Contains(err.Error(), "StatusCode 404") {
		resp.State.RemoveResource(ctx)
		return
	} else if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, res.String()))
		return
	}

	imp, diags := helpers.IsFlagImporting(ctx, req)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// After `terraform import` we switch to a full read.
	if imp {
		// This resource manages Internet Security Profiles: the next apply would write Internet options to a profile of another type
		if bundle := res.Get("bundleTypeId").Int(); bundle != 2 {
			resp.Diagnostics.AddError("Import error", fmt.Sprintf("The Security Profile has the bundle type %d, this resource only manages Internet Security Profiles (bundle type 2).", bundle))
			return
		}
		state.fromBody(ctx, res.Result)
	} else {
		state.fromBodyPartial(ctx, res.Result)
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", state.Id.ValueString()))

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

func (r *SecurityProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state SecurityProfile

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Read state
	diags = req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Update", plan.Id.ValueString()))

	want, _ := plan.settings()
	if problems := securityProfileSettingsProblems(want); len(problems) > 0 {
		resp.Diagnostics.AddAttributeError(path.Root(problems[0].Attribute), "Invalid combination of options", problems[0].Message)
		return
	}
	id := plan.Id.ValueString()
	wrote := false

	// The Threat Category and the Notification Page go in a request of their own: the API was never given them together with options
	if body := plan.adjustBody(ctx, plan.toBody(ctx, state)); gjson.Parse(body).IsObject() && len(gjson.Parse(body).Map()) > 0 {
		if err := r.putSecurityProfile(ctx, id, body, reqMods...); err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (PUT), got error: %s", err))
			return
		}
		wrote = true
	}

	// The options are planned from what the API stores now, not from the state: the profile can have changed since the refresh, and the
	// Web UI options hide combinations that the API holds
	stateOptions, _ := state.settings()
	if !sameSettings(want, stateOptions) {
		_, cur, err := r.getSecurityProfile(ctx, id, reqMods...)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s", err))
			return
		}
		steps, err := planSecurityProfileSettings(cur, want)
		if err != nil {
			resp.Diagnostics.AddError("Cannot change the options of the Security Profile", err.Error())
			return
		}
		done, failed, err := r.runSecurityProfileSteps(ctx, id, steps, reqMods...)
		wrote = wrote || done > 0 || len(steps) > 0
		if err != nil {
			msg := fmt.Sprintf("%s. %d of %d requests for the options were applied, apply again to do the rest.", err, done, len(steps))
			// A request with a list id that is not a Do Not Decrypt list is answered with 403 after the API has switched Decryption on, so the
			// profile is not where it was. Put the options back to what the state has, and say so.
			if failed != nil && failed.carriesListId() && strings.Contains(err.Error(), "StatusCode 403") {
				msg = fmt.Sprintf("%s. The API rejected the Do Not Decrypt list, but it has applied the rest of the request before. ", err) + r.restoreSecurityProfileOptions(ctx, id, stateOptions, reqMods...)
			}
			resp.Diagnostics.AddError("Client Error", msg)
			// A failed request does not prove that nothing changed: keep what the API stores in the state
			if _, getErr := r.setOptionsFromGet(ctx, &plan, reqMods...); getErr == nil {
				resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
			}
			return
		}
	}

	if wrote {
		st, err := r.setOptionsFromGet(ctx, &plan, reqMods...)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", err.Error())
			return
		}
		if mismatches := securityProfileStateMismatches(want, st); len(mismatches) > 0 {
			resp.Diagnostics.AddError("Client Error", securityProfileMismatchError(mismatches, false))
		}
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// Section below is generated&owned by "gen/generator.go". //template:begin delete

func (r *SecurityProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SecurityProfile

	// Read state
	diags := req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Delete", state.Id.ValueString()))
	res, err := r.client.Delete(ctx, state.getPath()+"/"+url.QueryEscape(state.Id.ValueString()), reqMods...)
	if err != nil && !strings.Contains(err.Error(), "StatusCode 404") {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to delete object (DELETE), got error: %s, %s", err, res.String()))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Delete finished successfully", state.Id.ValueString()))

	resp.State.RemoveResource(ctx)
}

// End of section. //template:end delete

// Section below is generated&owned by "gen/generator.go". //template:begin import
func (r *SecurityProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Parse import ID
	var inputPattern = regexp.MustCompile(`^(?P<id>[^\s,]+?)$`)
	match := inputPattern.FindStringSubmatch(req.ID)
	if match == nil {
		errMsg := "Failed to parse import parameters.\nPlease provide import string in the following format: <id>\n" + fmt.Sprintf("Got: %q", req.ID)
		resp.Diagnostics.AddError("Import error", errMsg)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), match[inputPattern.SubexpIndex("id")])...)

	helpers.SetFlagImporting(ctx, true, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end import
