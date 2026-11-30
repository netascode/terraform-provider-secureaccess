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
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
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
	_ resource.Resource                = &DoNotDecryptListResource{}
	_ resource.ResourceWithImportState = &DoNotDecryptListResource{}
)

func NewDoNotDecryptListResource() resource.Resource {
	return &DoNotDecryptListResource{}
}

type DoNotDecryptListResource struct {
	client *secureaccess.Client
}

func (r *DoNotDecryptListResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_do_not_decrypt_list"
}

func (r *DoNotDecryptListResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource manages a Do Not Decrypt List. The destinations are read from the destination list behind it. Only the destinations and the content categories of the configuration are managed: one that is removed outside of Terraform is detected, one that is added outside of it is not. The Secure Access API does not return the applications of a list, therefore changes made to them outside of Terraform are not detected and they are not populated by `terraform import`. `terraform import` reads all content categories of the list, so the configuration of an imported list has to contain all of them, as they cannot be removed. Applications and content categories can be added to an existing list, but not removed: the API does not allow it, and it cannot remove CIDR blocks from a list either. A configuration that removes them is rejected on apply, replace the list instead (`terraform apply -replace=<resource address>`), which creates a new list with a new id. The API also fails to remove some IP addresses (it answers that the destination is not found, although the list holds it), the apply then fails and the list has to be replaced as well.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the Do Not Decrypt List.").String,
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(0, 1024),
				},
			},
			"destinations": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Destinations that are excluded from decryption, domain names (in lowercase), IPv4 addresses or CIDR blocks. URLs are not supported. Large lists are split into multiple requests automatically.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("Unique identifier for the destination.").String,
							Computed:            true,
						},
						"destination": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("The destination value, a domain name in lowercase, an IPv4 address or an IPv4 CIDR block. URLs, whitespace and a trailing dot are not allowed.").String,
							Required:            true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(regexp.MustCompile(`^[^\s\v\p{Z}\x{85}]+$`), ""),
								stringvalidator.RegexMatches(regexp.MustCompile(`^\P{Lu}+$`), ""),
								stringvalidator.RegexMatches(regexp.MustCompile(`^[^/]+$|^[0-9.]+/[0-9]{1,2}$`), ""),
								stringvalidator.RegexMatches(regexp.MustCompile(`[^.]$`), ""),
								stringvalidator.RegexMatches(regexp.MustCompile(`[^0-9./]|^(?:(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])\.){3}(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])(?:/(?:3[0-2]|[12]?[0-9]))?$`), ""),
							},
						},
						"comment": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Comment for the destination.").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 255),
							},
						},
					},
				},
			},
			"applications": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("IDs of the applications that are excluded from decryption. They can be added to an existing list, but not removed.").String,
				ElementType:         types.Int64Type,
				Optional:            true,
			},
			"decrypt_exception_categories": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Content categories that are excluded from decryption. They can be added to an existing list, but not removed.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"category_id": schema.Int64Attribute{
							MarkdownDescription: helpers.NewAttributeDescription("ID of the content category, the `categoryId` of the policies API. It is not the `id` that the `secureaccess_content_categories` data source returns (that one is the `legacyid` of a category in the reports API).").String,
							Required:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Name of the content category.").String,
							Computed:            true,
						},
					},
				},
			},
			"is_default": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Specifies whether this is the default Do Not Decrypt List.").String,
				Computed:            true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"total_domains": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Number of domains in the Do Not Decrypt List.").String,
				Computed:            true,
			},
			"total_ips": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Number of IP addresses in the Do Not Decrypt List.").String,
				Computed:            true,
			},
			"total_applications": schema.Int64Attribute{
				MarkdownDescription: helpers.NewAttributeDescription("Number of applications in the Do Not Decrypt List.").String,
				Computed:            true,
			},
		},
	}
}

func (r *DoNotDecryptListResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*SecureAccessProviderData).Client
}

// End of section. //template:end model

func (r *DoNotDecryptListResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DoNotDecryptList

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Id.ValueString()))

	// Create object, the API accepts at most 500 destinations here, the rest is added with updates afterwards
	createPlan := plan
	var remaining []DoNotDecryptListDestinations
	if len(plan.Destinations) > doNotDecryptListMaxItemsPerRequest {
		createPlan.Destinations = plan.Destinations[:doNotDecryptListMaxItemsPerRequest]
		remaining = plan.Destinations[doNotDecryptListMaxItemsPerRequest:]
	}
	body := createPlan.toBody(ctx, DoNotDecryptList{})
	body = createPlan.adjustBody(ctx, body)
	res, err := r.client.Post(ctx, plan.getPath(), body, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST), got error: %s, %s", err, res.String()))
		return
	}
	if res.Get("id").String() == "" {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST), the response has no id: %s", res.String()))
		return
	}
	plan.Id = types.StringValue(res.Get("id").String())

	for i, step := range doNotDecryptListChangeSteps(plan.Name.ValueString(), true, remaining, nil, nil) {
		res, err = r.client.Put(ctx, plan.getPath()+"/"+url.QueryEscape(plan.Id.ValueString()), step.body, reqMods...)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to add remaining destinations (PUT %d), got error: %s, %s", i+1, err, res.String()))
			// Persist the id so the object is tracked (and tainted) rather than orphaned
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), plan.Id)...)
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), plan.Name)...)
			return
		}
	}
	current, err := r.readBack(ctx, plan.getPath()+"/"+url.QueryEscape(plan.Id.ValueString()), reqMods...)
	if err != nil {
		resp.Diagnostics.AddWarning("Destinations not read back", doNotDecryptListNotReadBack(err))
		current = res.Result.Raw
	}
	plan.fromBodyUnknowns(ctx, gjson.Parse(current))

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

// Read reads the object and the destinations of the destination list behind it, which the API does not return with the
// object, the same way as the destination list does: they are put into the body as `destinations` before the generated
// fromBody() and fromBodyPartial() read it. This function is not generated (it has no template markers).
func (r *DoNotDecryptListResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DoNotDecryptList

	// Read state
	diags := req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request modifiers
	reqMods := [](func(*secureaccess.Req)){}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", state.Id.String()))

	urlPath := state.getPath() + "/" + url.QueryEscape(state.Id.ValueString())
	res, err := r.client.Get(ctx, urlPath, reqMods...)
	if err != nil && strings.Contains(err.Error(), "StatusCode 404") {
		resp.State.RemoveResource(ctx)
		return
	} else if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, res.String()))
		return
	}

	body, err := doNotDecryptListWithDestinations(ctx, r.client, res.Result, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	imp, diags := helpers.IsFlagImporting(ctx, req)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// After `terraform import` we switch to a full read.
	if imp {
		state.fromBodyImport(ctx, body)
	} else {
		state.fromBodyPartial(ctx, body)
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", state.Id.ValueString()))

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

func (r *DoNotDecryptListResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state DoNotDecryptList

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

	// The API cannot remove applications, content categories and CIDR blocks. Refuse before anything is sent, so that nothing
	// of the update is applied. ModifyPlan() has already warned, but values that were unknown during the plan are only
	// checked here.
	removals := doNotDecryptListRemovalDiagnostics(
		doNotDecryptListRemoved(ctx, state.Applications, plan.Applications),
		doNotDecryptListCategoriesRemoved(state.DecryptExceptionCategories, plan.DecryptExceptionCategories),
		false)
	cidrRemoved, cidrCleared := doNotDecryptListCidrRemovals(state.Destinations, plan.Destinations)
	removals.Append(doNotDecryptListCidrDiagnostics(cidrRemoved, cidrCleared, false)...)
	if resp.Diagnostics.Append(removals...); removals.HasError() {
		return
	}

	// The API takes lists of items to add and to remove instead of the full lists, which can require multiple requests.
	// If one of them fails after others were accepted, the state is set to what the API holds by then. The next refresh
	// corrects the destinations and the categories, but the applications are not read back, so the state has to track them.
	steps := plan.toUpdateSteps(ctx, state)
	interim := state
	objectPath := plan.getPath() + "/" + url.QueryEscape(plan.Id.ValueString())
	var res secureaccess.Res
	var skipped []string
	warnSkipped := func() {
		if len(skipped) > 0 {
			resp.Diagnostics.AddWarning("Destinations not found",
				"These destinations were not in the list anymore. As they are meant to be removed, they are treated as removed: "+strings.Join(skipped, ", "))
		}
	}
	for i, step := range steps {
		var err error
		var stepSkipped []string
		res, stepSkipped, err = r.putSkippingMissing(ctx, objectPath, step, reqMods...)
		skipped = append(skipped, stepSkipped...)
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (request %d of %d), got error: %s", i+1, len(steps), err))
			warnSkipped()
			if i > 0 {
				resp.Diagnostics.Append(resp.State.Set(ctx, &interim)...)
			}
			return
		}
		interim.applyStep(ctx, plan.Name, step)
		interim.fromBodyUnknowns(ctx, res.Result)
	}
	warnSkipped()
	current, err := r.readBack(ctx, objectPath, reqMods...)
	if err != nil {
		resp.Diagnostics.AddWarning("Destinations not read back", doNotDecryptListNotReadBack(err))
		current = res.Result.Raw
	}
	plan.fromBodyUnknowns(ctx, gjson.Parse(current))

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// Section below is generated&owned by "gen/generator.go". //template:begin delete

func (r *DoNotDecryptListResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DoNotDecryptList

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
func (r *DoNotDecryptListResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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

var (
	_ resource.ResourceWithValidateConfig = &DoNotDecryptListResource{}
	_ resource.ResourceWithModifyPlan     = &DoNotDecryptListResource{}
)

// readDestinationList reads the object and the destinations of the destination list behind it (exceptiondomainlistId).
// The API does not return them with the object.
func (r *DoNotDecryptListResource) readDestinationList(ctx context.Context, objectPath string, reqMods ...func(*secureaccess.Req)) (secureaccess.Res, string, []gjson.Result, error) {
	object, err := r.client.Get(ctx, objectPath, reqMods...)
	if err != nil {
		return object, "", nil, fmt.Errorf("failed to retrieve object (GET): %w, %s", err, object.String())
	}
	listId, err := doNotDecryptListDestinationListId(object.Result)
	if err != nil {
		return object, "", nil, err
	}
	destinations, err := destinationListReadDestinations(ctx, r.client, listId, reqMods...)
	if err != nil {
		return object, listId, nil, err
	}
	return object, listId, destinations.Array(), nil
}

// readBack reads the object and the destinations of the destination list behind it again, like Read() does, to fill the values
// that are unknown after Create() and Update(): the `id` of every destination, which neither the POST nor the PUT answer has,
// and the totals. It returns the object with the destinations as JSON.
func (r *DoNotDecryptListResource) readBack(ctx context.Context, objectPath string, reqMods ...func(*secureaccess.Req)) (string, error) {
	object, err := r.client.Get(ctx, objectPath, reqMods...)
	if err != nil {
		return "", fmt.Errorf("failed to retrieve object (GET): %w, %s", err, object.String())
	}
	body, err := doNotDecryptListWithDestinations(ctx, r.client, object.Result, reqMods...)
	if err != nil {
		return "", err
	}
	return body.Raw, nil
}

// putSkippingMissing sends the PUT request of a step. If the API refuses it because a destination that is to be removed
// does not exist (any more), for instance because it was removed in the portal, or by a request that was repeated after
// its response got lost, the destination list is read to see which of the destinations are gone. They are left out and
// the request is sent again: they are gone, which is what the plan asks for. The destinations that were left out are
// returned. If the destination that the API reports is in the list, or any other error occurs, the error is returned
// with the response of the API.
func (r *DoNotDecryptListResource) putSkippingMissing(ctx context.Context, objectPath string, step doNotDecryptListStep, reqMods ...func(*secureaccess.Req)) (secureaccess.Res, []string, error) {
	body := step.body
	var skipped []string
	for attempt := 0; ; attempt++ {
		res, err := r.client.Put(ctx, objectPath, body, reqMods...)
		if err == nil {
			return res, skipped, nil
		}
		failure := fmt.Errorf("%w, %s", err, res.String())
		missing := doNotDecryptListMissingDestination(err.Error() + " " + res.String())
		if missing == "" || attempt >= 3 || !step.removes(missing) {
			return res, skipped, failure
		}

		_, _, destinations, readErr := r.readDestinationList(ctx, objectPath, reqMods...)
		if readErr != nil {
			return res, skipped, fmt.Errorf("%w (checking whether %s is gone failed: %s)", failure, missing, readErr)
		}
		present := make(map[string]struct{}, len(destinations))
		for _, destination := range destinations {
			present[destination.Get("destination").String()] = struct{}{}
		}
		if _, ok := present[missing]; ok {
			return res, skipped, doNotDecryptListNotRemovableError(failure, missing)
		}
		dropped := map[string]struct{}{}
		skipped = nil
		for _, item := range step.removeDestinations {
			if destination := item.Destination.ValueString(); !slices.Contains(skipped, destination) {
				if _, ok := present[destination]; !ok {
					dropped[destination] = struct{}{}
					skipped = append(skipped, destination)
				}
			}
		}
		tflog.Warn(ctx, fmt.Sprintf("%s: %s are not in the list anymore, removing the others", objectPath, strings.Join(skipped, ", ")))
		body = step.bodyWithout(dropped)
	}
}

// ValidateConfig rejects a destination that is listed more than once. A set only removes elements that are identical, so
// the same destination with two different comments would pass, and destinations are removed by their value without the
// comment: the two entries could not be managed independently. The values of the destinations are checked by the
// `string_patterns` of the YAML definition.
func (r *DoNotDecryptListResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var destinations types.Set
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("destinations"), &destinations)...)
	if resp.Diagnostics.HasError() || destinations.IsNull() || destinations.IsUnknown() {
		return
	}
	var values []string
	for _, element := range destinations.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		destination, ok := object.Attributes()["destination"].(types.String)
		if !ok || destination.IsNull() || destination.IsUnknown() {
			continue
		}
		values = append(values, destination.ValueString())
	}
	if duplicate, found := doNotDecryptListFirstDuplicate(values); found {
		resp.Diagnostics.AddAttributeError(path.Root("destinations"), "Duplicate destination",
			fmt.Sprintf("The destination %q is listed more than once. A destination can only be listed once, with a single comment.", duplicate))
	}
}

// ModifyPlan warns about a plan that removes applications, content categories or CIDR blocks from an existing list: the
// API cannot do that, so applying the plan as an update fails (see Update()). It is a warning and not an error, as an error
// would also block `terraform apply -replace`, which is how they can be removed. Nothing is checked on create and on
// destroy, and a set that is not completely known yet (it, one of its elements, or the id of one of its content categories
// or the value of one of its destinations is unknown) is checked by Update().
func (r *DoNotDecryptListResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var applicationsState, applicationsPlan, categoriesState, categoriesPlan, destinationsState, destinationsPlan types.Set
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("applications"), &applicationsState)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("applications"), &applicationsPlan)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("decrypt_exception_categories"), &categoriesState)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("decrypt_exception_categories"), &categoriesPlan)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("destinations"), &destinationsState)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("destinations"), &destinationsPlan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var cidrRemoved, cidrCleared []string
	if stateItems, planItems, ok := doNotDecryptListKnownDestinations(ctx, destinationsState, destinationsPlan); ok {
		cidrRemoved, cidrCleared = doNotDecryptListCidrRemovals(stateItems, planItems)
	}
	resp.Diagnostics.Append(doNotDecryptListCidrDiagnostics(cidrRemoved, cidrCleared, true)...)
	var applications, categories []int64
	if doNotDecryptListIsKnown(applicationsPlan) {
		applications = doNotDecryptListRemoved(ctx, applicationsState, applicationsPlan)
	}
	if doNotDecryptListCategoriesKnown(categoriesPlan) {
		categories = helpers.DifferenceInt64(doNotDecryptListCategoryIdsOfSet(categoriesState), doNotDecryptListCategoryIdsOfSet(categoriesPlan))
	}
	resp.Diagnostics.Append(doNotDecryptListRemovalDiagnostics(applications, categories, true)...)
}
