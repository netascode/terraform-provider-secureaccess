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
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-secureaccess"
	"github.com/netascode/terraform-provider-secureaccess/internal/provider/helpers"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type DoNotDecryptList struct {
	Id                         types.String                                 `tfsdk:"id"`
	Name                       types.String                                 `tfsdk:"name"`
	Destinations               []DoNotDecryptListDestinations               `tfsdk:"destinations"`
	Applications               types.Set                                    `tfsdk:"applications"`
	DecryptExceptionCategories []DoNotDecryptListDecryptExceptionCategories `tfsdk:"decrypt_exception_categories"`
	IsDefault                  types.Bool                                   `tfsdk:"is_default"`
	TotalDomains               types.Int64                                  `tfsdk:"total_domains"`
	TotalIps                   types.Int64                                  `tfsdk:"total_ips"`
	TotalApplications          types.Int64                                  `tfsdk:"total_applications"`
}

type DoNotDecryptListDestinations struct {
	Id          types.Int64  `tfsdk:"id"`
	Destination types.String `tfsdk:"destination"`
	Comment     types.String `tfsdk:"comment"`
}

type DoNotDecryptListDecryptExceptionCategories struct {
	CategoryId types.Int64  `tfsdk:"category_id"`
	Name       types.String `tfsdk:"name"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data DoNotDecryptList) getPath() string {
	return "/policies/v2/doNotDecryptLists"
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data DoNotDecryptList) toBody(ctx context.Context, state DoNotDecryptList) string {
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "id", data.Id.ValueString())
	}
	if !data.Name.IsNull() {
		body, _ = sjson.Set(body, "name", data.Name.ValueString())
	}
	if len(data.Destinations) > 0 {
		var destinationsBody strings.Builder
		destinationsBody.WriteString("[")
		for _, item := range data.Destinations {
			itemBody := ""
			if !item.Destination.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "destination", item.Destination.ValueString())
			}
			if !item.Comment.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "comment", item.Comment.ValueString())
			}
			if itemBody != "" {
				if destinationsBody.Len() > 1 {
					destinationsBody.WriteString(",")
				}
				destinationsBody.WriteString(itemBody)
			}
		}
		destinationsBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "destinations", destinationsBody.String())
	}
	if !data.Applications.IsNull() {
		var values []int64
		data.Applications.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "applications", values)
	}
	if len(data.DecryptExceptionCategories) > 0 {
		var decryptExceptionCategoriesBody strings.Builder
		decryptExceptionCategoriesBody.WriteString("[")
		for _, item := range data.DecryptExceptionCategories {
			itemBody := ""
			if !item.CategoryId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "categoryId", item.CategoryId.ValueInt64())
			}
			if itemBody != "" {
				if decryptExceptionCategoriesBody.Len() > 1 {
					decryptExceptionCategoriesBody.WriteString(",")
				}
				decryptExceptionCategoriesBody.WriteString(itemBody)
			}
		}
		decryptExceptionCategoriesBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "decryptExceptionCategories", decryptExceptionCategoriesBody.String())
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *DoNotDecryptList) fromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("destinations"); value.Exists() {
		data.Destinations = make([]DoNotDecryptListDestinations, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DoNotDecryptListDestinations{}
			if value := res.Get("id"); value.Exists() {
				data.Id = types.Int64Value(value.Int())
			} else {
				data.Id = types.Int64Null()
			}
			if value := res.Get("destination"); value.Exists() {
				data.Destination = types.StringValue(value.String())
			} else {
				data.Destination = types.StringNull()
			}
			if value := res.Get("comment"); value.Exists() {
				data.Comment = types.StringValue(value.String())
			} else {
				data.Comment = types.StringNull()
			}
			(*parent).Destinations = append((*parent).Destinations, data)
			return true
		})
	}
	if value := res.Get("decryptExceptionCategories"); value.Exists() {
		data.DecryptExceptionCategories = make([]DoNotDecryptListDecryptExceptionCategories, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DoNotDecryptListDecryptExceptionCategories{}
			if value := res.Get("categoryId"); value.Exists() {
				data.CategoryId = types.Int64Value(value.Int())
			} else {
				data.CategoryId = types.Int64Null()
			}
			if value := res.Get("name"); value.Exists() {
				data.Name = types.StringValue(value.String())
			} else {
				data.Name = types.StringNull()
			}
			(*parent).DecryptExceptionCategories = append((*parent).DecryptExceptionCategories, data)
			return true
		})
	}
	if value := res.Get("isDefault"); value.Exists() {
		data.IsDefault = types.BoolValue(value.Bool())
	} else {
		data.IsDefault = types.BoolNull()
	}
	if value := res.Get("totalDomains"); value.Exists() {
		data.TotalDomains = types.Int64Value(value.Int())
	} else {
		data.TotalDomains = types.Int64Null()
	}
	if value := res.Get("totalIps"); value.Exists() {
		data.TotalIps = types.Int64Value(value.Int())
	} else {
		data.TotalIps = types.Int64Null()
	}
	if value := res.Get("totalApplications"); value.Exists() {
		data.TotalApplications = types.Int64Value(value.Int())
	} else {
		data.TotalApplications = types.Int64Null()
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// fromBodyPartial reads values from a gjson.Result into a tfstate model. It ignores null attributes in order to
// uncouple the provider from the exact values that the backend API might summon to replace nulls. (Such behavior might
// easily change across versions of the backend API.) For List/Set/Map attributes, the func only updates the
// "managed" elements, instead of all elements.
func (data *DoNotDecryptList) fromBodyPartial(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	destinationsArray := res.Get("destinations")
	for i := 0; i < len(data.Destinations); i++ {
		keys := [...]string{"destination"}
		keyValues := [...]string{data.Destinations[i].Destination.ValueString()}

		parent := &data
		data := (*parent).Destinations[i]
		var res gjson.Result

		destinationsArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing Destinations[%d] = %+v",
				i,
				(*parent).Destinations[i],
			))
			(*parent).Destinations = slices.Delete((*parent).Destinations, i, i+1)
			i--

			continue
		}
		if value := res.Get("id"); value.Exists() {
			data.Id = types.Int64Value(value.Int())
		} else {
			data.Id = types.Int64Null()
		}
		if value := res.Get("destination"); value.Exists() && !data.Destination.IsNull() {
			data.Destination = types.StringValue(value.String())
		} else {
			data.Destination = types.StringNull()
		}
		if value := res.Get("comment"); value.Exists() && !data.Comment.IsNull() {
			data.Comment = types.StringValue(value.String())
		} else {
			data.Comment = types.StringNull()
		}
		(*parent).Destinations[i] = data
	}
	decryptExceptionCategoriesArray := res.Get("decryptExceptionCategories")
	for i := 0; i < len(data.DecryptExceptionCategories); i++ {
		keys := [...]string{"categoryId"}
		keyValues := [...]string{strconv.FormatInt(data.DecryptExceptionCategories[i].CategoryId.ValueInt64(), 10)}

		parent := &data
		data := (*parent).DecryptExceptionCategories[i]
		var res gjson.Result

		decryptExceptionCategoriesArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing DecryptExceptionCategories[%d] = %+v",
				i,
				(*parent).DecryptExceptionCategories[i],
			))
			(*parent).DecryptExceptionCategories = slices.Delete((*parent).DecryptExceptionCategories, i, i+1)
			i--

			continue
		}
		if value := res.Get("categoryId"); value.Exists() && !data.CategoryId.IsNull() {
			data.CategoryId = types.Int64Value(value.Int())
		} else {
			data.CategoryId = types.Int64Null()
		}
		if value := res.Get("name"); value.Exists() {
			data.Name = types.StringValue(value.String())
		} else {
			data.Name = types.StringNull()
		}
		(*parent).DecryptExceptionCategories[i] = data
	}
	if value := res.Get("isDefault"); value.Exists() && !data.IsDefault.IsNull() {
		data.IsDefault = types.BoolValue(value.Bool())
	} else {
		data.IsDefault = types.BoolNull()
	}
	if value := res.Get("totalDomains"); value.Exists() {
		data.TotalDomains = types.Int64Value(value.Int())
	} else {
		data.TotalDomains = types.Int64Null()
	}
	if value := res.Get("totalIps"); value.Exists() {
		data.TotalIps = types.Int64Value(value.Int())
	} else {
		data.TotalIps = types.Int64Null()
	}
	if value := res.Get("totalApplications"); value.Exists() {
		data.TotalApplications = types.Int64Value(value.Int())
	} else {
		data.TotalApplications = types.Int64Null()
	}
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *DoNotDecryptList) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
	destinationsArray := res.Get("destinations")
	for i := range data.Destinations {
		keys := [...]string{"destination"}
		keyValues := [...]string{data.Destinations[i].Destination.ValueString()}

		var r gjson.Result
		destinationsArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					r = v
					return false
				}
				return true
			},
		)
		if v := data.Destinations[i]; v.Id.IsUnknown() {
			if value := r.Get("id"); value.Exists() {
				v.Id = types.Int64Value(value.Int())
			} else {
				v.Id = types.Int64Null()
			}
			data.Destinations[i] = v
		}
	}
	decryptExceptionCategoriesArray := res.Get("decryptExceptionCategories")
	for i := range data.DecryptExceptionCategories {
		keys := [...]string{"categoryId"}
		keyValues := [...]string{strconv.FormatInt(data.DecryptExceptionCategories[i].CategoryId.ValueInt64(), 10)}

		var r gjson.Result
		decryptExceptionCategoriesArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if helpers.GetKeyValue(v.Get(keys[ik])) != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					r = v
					return false
				}
				return true
			},
		)
		if v := data.DecryptExceptionCategories[i]; v.Name.IsUnknown() {
			if value := r.Get("name"); value.Exists() {
				v.Name = types.StringValue(value.String())
			} else {
				v.Name = types.StringNull()
			}
			data.DecryptExceptionCategories[i] = v
		}
	}
	if data.IsDefault.IsUnknown() {
		if value := res.Get("isDefault"); value.Exists() {
			data.IsDefault = types.BoolValue(value.Bool())
		} else {
			data.IsDefault = types.BoolNull()
		}
	}
	if value := res.Get("totalDomains"); value.Exists() {
		data.TotalDomains = types.Int64Value(value.Int())
	} else {
		data.TotalDomains = types.Int64Null()
	}
	if value := res.Get("totalIps"); value.Exists() {
		data.TotalIps = types.Int64Value(value.Int())
	} else {
		data.TotalIps = types.Int64Null()
	}
	if value := res.Get("totalApplications"); value.Exists() {
		data.TotalApplications = types.Int64Value(value.Int())
	} else {
		data.TotalApplications = types.Int64Null()
	}
}

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPutDelete

// End of section. //template:end toBodyPutDelete

// adjustBody makes sure that `destinations` is part of the request, the API requires it also if there are none, and
// writes the content categories the way the API takes them: a list of ids, while the generated body has objects (the API
// returns objects, see `decrypt_exception_categories`).
func (data DoNotDecryptList) adjustBody(ctx context.Context, req string) string {
	if !gjson.Get(req, "destinations").Exists() {
		req, _ = sjson.SetRaw(req, "destinations", "[]")
	}
	req, _ = sjson.Delete(req, "decryptExceptionCategories")
	if ids := doNotDecryptListCategoryIds(data.DecryptExceptionCategories); len(ids) > 0 {
		req, _ = sjson.Set(req, "decryptExceptionCategories", ids)
	}
	return req
}

// doNotDecryptListCategoryIds returns the ids of the content categories, a category without a known id is left out.
func doNotDecryptListCategoryIds(categories []DoNotDecryptListDecryptExceptionCategories) []int64 {
	var ids []int64
	for _, category := range categories {
		if !category.CategoryId.IsNull() && !category.CategoryId.IsUnknown() {
			ids = append(ids, category.CategoryId.ValueInt64())
		}
	}
	return ids
}

// doNotDecryptListCategoryIdsOfSet returns the ids of the content categories of the set `decrypt_exception_categories`
// as the plan and the state hold it before they can be read into the model (ModifyPlan() has to cope with unknown values).
func doNotDecryptListCategoryIdsOfSet(set types.Set) []int64 {
	var ids []int64
	for _, element := range set.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		if id, ok := object.Attributes()["category_id"].(types.Int64); ok && !id.IsNull() && !id.IsUnknown() {
			ids = append(ids, id.ValueInt64())
		}
	}
	return ids
}

// doNotDecryptListCategoriesKnown reports whether the set `decrypt_exception_categories` is completely known: the set,
// all of its elements, and the `category_id` of each of them. During the plan an id can still be unknown, for instance one
// that comes from another resource.
func doNotDecryptListCategoriesKnown(set types.Set) bool {
	if set.IsUnknown() {
		return false
	}
	return !slices.ContainsFunc(set.Elements(), func(element attr.Value) bool {
		object, ok := element.(types.Object)
		if !ok || object.IsUnknown() {
			return true
		}
		if object.IsNull() {
			return false
		}
		id, ok := object.Attributes()["category_id"].(types.Int64)
		return !ok || id.IsUnknown()
	})
}

// doNotDecryptListCategoriesAdded returns the ids of the content categories of the plan that the state does not hold.
func doNotDecryptListCategoriesAdded(state, plan []DoNotDecryptListDecryptExceptionCategories) []int64 {
	return helpers.DifferenceInt64(doNotDecryptListCategoryIds(plan), doNotDecryptListCategoryIds(state))
}

// doNotDecryptListCategoriesRemoved returns the ids of the content categories of the state that the plan does not hold.
func doNotDecryptListCategoriesRemoved(state, plan []DoNotDecryptListDecryptExceptionCategories) []int64 {
	return helpers.DifferenceInt64(doNotDecryptListCategoryIds(state), doNotDecryptListCategoryIds(plan))
}

// doNotDecryptListAddCategories returns the content categories with the ones of the given ids added, those that it holds
// already are kept as they are. The name of an added category is not known, it is read at the next refresh. The result is
// nil (a null set) if there are none.
func doNotDecryptListAddCategories(categories []DoNotDecryptListDecryptExceptionCategories, add []int64) []DoNotDecryptListDecryptExceptionCategories {
	result := slices.Clone(categories)
	known := doNotDecryptListCategoryIds(categories)
	for _, id := range add {
		if !slices.Contains(known, id) {
			result = append(result, DoNotDecryptListDecryptExceptionCategories{CategoryId: types.Int64Value(id), Name: types.StringNull()})
			known = append(known, id)
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

// fromBodyImport reads the object after `terraform import`: all of it, the configuration does not select what is managed.
// A list without content categories is read as an empty set, while the configuration of such a list has none (null), which
// the next plan would show as a change.
func (data *DoNotDecryptList) fromBodyImport(ctx context.Context, res gjson.Result) {
	data.fromBody(ctx, res)
	if len(data.DecryptExceptionCategories) == 0 {
		data.DecryptExceptionCategories = nil
	}
}

// doNotDecryptListMaxItemsPerRequest is the maximum number of destinations the API accepts in a single request,
// for create as well as for the add and remove lists of an update.
const doNotDecryptListMaxItemsPerRequest = 500

// doNotDecryptListDestinationListId returns the id of the destination list behind a Do Not Decrypt List
// (`exceptiondomainlistId` of the object), the list that holds its domains, IP addresses and CIDR blocks. This is a list
// of the destination lists API (/policies/v2/destinationlists), see destinationListDestinationsPath, it is never the id
// of the Do Not Decrypt List itself. The Do Not Decrypt Lists API has no /destinations path.
func doNotDecryptListDestinationListId(object gjson.Result) (string, error) {
	listId := object.Get("exceptiondomainlistId").String()
	if listId == "" || listId == "0" {
		return "", fmt.Errorf("the object has no destination list (exceptiondomainlistId), got: %s", object.String())
	}
	return listId, nil
}

// doNotDecryptListWithDestinations returns the object with the destinations of the destination list behind it as
// `destinations`. The API returns only their totals with the object. This is how the destination list puts them into its
// body, so that fromBody() and fromBodyPartial() read them together with the rest.
// An object without a destination list is read as one without destinations if its totals say so, otherwise it is an error.
func doNotDecryptListWithDestinations(ctx context.Context, client *secureaccess.Client, object gjson.Result, reqMods ...func(*secureaccess.Req)) (gjson.Result, error) {
	listId, err := doNotDecryptListDestinationListId(object)
	if err != nil {
		return doNotDecryptListWithoutDestinationList(object, err)
	}
	destinations, err := destinationListReadDestinations(ctx, client, listId, reqMods...)
	if err != nil {
		return object, err
	}
	return doNotDecryptListAddDestinations(object, doNotDecryptListWithoutEmptyComments(destinations))
}

// doNotDecryptListWithoutDestinationList is what an object that has no destination list (`listErr` is the error of
// doNotDecryptListDestinationListId) is read as: one without destinations if its totals say that it has none, otherwise the
// error.
func doNotDecryptListWithoutDestinationList(object gjson.Result, listErr error) (gjson.Result, error) {
	domains, ips := object.Get("totalDomains"), object.Get("totalIps")
	if !domains.Exists() || !ips.Exists() || domains.Int()+ips.Int() != 0 {
		return object, listErr
	}
	return doNotDecryptListAddDestinations(object, "[]")
}

// doNotDecryptListAddDestinations puts the destinations (a JSON array) into the object as `destinations`.
func doNotDecryptListAddDestinations(object gjson.Result, destinations string) (gjson.Result, error) {
	body, err := sjson.SetRaw(object.Raw, "destinations", destinations)
	if err != nil {
		return object, fmt.Errorf("failed to add the destinations to the object: %w", err)
	}
	return gjson.Parse(body), nil
}

// doNotDecryptListIsComplete reports whether an object that was found in the answer of the list request can be used as it
// is: it exists and has a destination list. Otherwise it has to be retrieved by its id.
func doNotDecryptListIsComplete(object gjson.Result) bool {
	_, err := doNotDecryptListDestinationListId(object)
	return object.Exists() && err == nil
}

// toCreateRequest builds the POST body of a create and the PUT requests that add the destinations that the POST cannot
// take, the API accepts at most doNotDecryptListMaxItemsPerRequest destinations in one request. The plan is not changed.
func (data DoNotDecryptList) toCreateRequest(ctx context.Context) (body string, steps []doNotDecryptListStep) {
	createPlan := data
	var remaining []DoNotDecryptListDestinations
	if len(data.Destinations) > doNotDecryptListMaxItemsPerRequest {
		createPlan.Destinations = data.Destinations[:doNotDecryptListMaxItemsPerRequest]
		remaining = data.Destinations[doNotDecryptListMaxItemsPerRequest:]
	}
	body = createPlan.toBody(ctx, DoNotDecryptList{})
	body = createPlan.adjustBody(ctx, body)
	return body, doNotDecryptListChangeSteps(data.Name.ValueString(), true, remaining, nil, nil)
}

// fromReadBack fills the values that are unknown after Create() and Update() (the `id` of every destination and the totals)
// from the object that was read again (`readBack`, a JSON object with the destinations). If that read failed (`readErr`), the
// object is kept anyway: the answer of the last request is used (it has no destinations, so their ids stay empty and the next
// refresh reads them), and the returned diagnostics hold a warning.
func (data *DoNotDecryptList) fromReadBack(ctx context.Context, readBack string, readErr error, answer gjson.Result) diag.Diagnostics {
	var diags diag.Diagnostics
	if readErr != nil {
		diags.AddWarning("Destinations not read back", doNotDecryptListNotReadBack(readErr))
		readBack = answer.Raw
	}
	data.fromBodyUnknowns(ctx, gjson.Parse(readBack))
	return diags
}

// doNotDecryptListNotReadBack is the text of the warning for a read after Create() or Update() that failed. The object is
// configured already, only the ids of the destinations are missing: the answer of the last request has no destinations, so
// they stay empty and the next refresh reads them.
func doNotDecryptListNotReadBack(err error) string {
	return fmt.Sprintf("The object is configured, but its destinations could not be read to get their ids. The ids are read at the next refresh: %s", err)
}

// doNotDecryptListWithoutEmptyComments returns the destinations (a JSON array) without the `comment` of those whose
// comment is null or empty. The configuration cannot hold an empty comment (a comment has at least one character), and
// the generated fromBody() reads a null as an empty string, so such a destination would differ from the configuration
// after an import, and the next update would remove it and add it again. How the API returns a missing comment is not
// known, this makes no difference.
func doNotDecryptListWithoutEmptyComments(destinations gjson.Result) string {
	result := destinations.Raw
	destinations.ForEach(func(index, destination gjson.Result) bool {
		if comment := destination.Get("comment"); comment.Exists() && (comment.Type == gjson.Null || comment.String() == "") {
			result, _ = sjson.Delete(result, fmt.Sprintf("%d.comment", index.Int()))
		}
		return true
	})
	return result
}

// doNotDecryptListDestinationsBody builds a JSON array of destinations. Comments are left out if withComment is false,
// the API does not need them to remove a destination.
func doNotDecryptListDestinationsBody(items []DoNotDecryptListDestinations, withComment bool) string {
	body := "[]"
	for _, item := range items {
		itemBody := ""
		itemBody, _ = sjson.Set(itemBody, "destination", item.Destination.ValueString())
		if withComment && !item.Comment.IsNull() && !item.Comment.IsUnknown() {
			itemBody, _ = sjson.Set(itemBody, "comment", item.Comment.ValueString())
		}
		body, _ = sjson.SetRaw(body, "-1", itemBody)
	}
	return body
}

// doNotDecryptListFirstDuplicate returns the first destination that is listed more than once. The `string_patterns` reject
// uppercase letters, so an exact comparison is enough.
func doNotDecryptListFirstDuplicate(destinations []string) (string, bool) {
	seen := make(map[string]struct{}, len(destinations))
	for _, destination := range destinations {
		if _, ok := seen[destination]; ok {
			return destination, true
		}
		seen[destination] = struct{}{}
	}
	return "", false
}

// doNotDecryptListIsCIDR reports whether a destination is a CIDR block, as opposed to a domain name or an IP address.
func doNotDecryptListIsCIDR(destination string) bool {
	_, err := netip.ParsePrefix(destination)
	return err == nil
}

// doNotDecryptListDestinationChanges compares the destinations of the state and of the plan:
//   - upsert: new destinations, and destinations with a new comment (adding an existing destination updates its comment)
//   - gone: destinations that are not in the plan anymore
//   - cleared: destinations whose comment is removed. They are removed and added again, as adding a destination without a
//     comment leaves the existing comment in place
func doNotDecryptListDestinationChanges(state, plan []DoNotDecryptListDestinations) (upsert, gone, cleared []DoNotDecryptListDestinations) {
	stateComments := make(map[string]types.String, len(state))
	for _, item := range state {
		stateComments[item.Destination.ValueString()] = item.Comment
	}
	planned := make(map[string]struct{}, len(plan))
	for _, item := range plan {
		destination := item.Destination.ValueString()
		planned[destination] = struct{}{}
		old, exists := stateComments[destination]
		switch {
		case !exists:
			upsert = append(upsert, item)
		case item.Comment.Equal(old):
		case item.Comment.IsNull():
			cleared = append(cleared, item)
		default:
			upsert = append(upsert, item)
		}
	}
	for _, item := range state {
		if _, ok := planned[item.Destination.ValueString()]; !ok {
			gone = append(gone, item)
		}
	}
	return upsert, gone, cleared
}

// doNotDecryptListStep is one request of an update, together with the changes it makes. The changes are kept to be able
// to tell what is applied if a later request of the same update fails.
type doNotDecryptListStep struct {
	// body is the PUT payload.
	body                                string
	removeDestinations, addDestinations []DoNotDecryptListDestinations
	// Applications and categories can only be added, the API cannot remove them (see doNotDecryptListRemovalDiagnostics).
	addApplications, addCategories []int64
}

// doNotDecryptListChangeSteps builds the PUT requests that add (`add` is true) or remove destinations. Destinations are
// split into chunks. Applications and categories are added with the first chunk: the API rejects the fields that remove
// them ("is not an allowed field"), so they are ignored if `add` is false.
// Returns nothing if there is nothing to change.
func doNotDecryptListChangeSteps(name string, add bool, destinations []DoNotDecryptListDestinations, applications, categories []int64) []doNotDecryptListStep {
	if !add {
		applications, categories = nil, nil
	}
	if len(destinations) == 0 && len(applications) == 0 && len(categories) == 0 {
		return nil
	}
	verb := "remove"
	if add {
		verb = "add"
	}
	var steps []doNotDecryptListStep
	for first, i := true, 0; first || i < len(destinations); first, i = false, i+doNotDecryptListMaxItemsPerRequest {
		var step doNotDecryptListStep
		step.body, _ = sjson.Set("", "name", name)
		if first {
			if len(applications) > 0 {
				step.body, _ = sjson.Set(step.body, "addApplications", applications)
			}
			if len(categories) > 0 {
				step.body, _ = sjson.Set(step.body, "addDecryptExceptionCategories", categories)
			}
		}
		var chunk []DoNotDecryptListDestinations
		if end := min(i+doNotDecryptListMaxItemsPerRequest, len(destinations)); end > i {
			chunk = destinations[i:end]
			step.body, _ = sjson.SetRaw(step.body, verb+"Destinations", doNotDecryptListDestinationsBody(chunk, add))
		}
		if add {
			step.addDestinations = chunk
			if first {
				step.addApplications, step.addCategories = applications, categories
			}
		} else {
			step.removeDestinations = chunk
		}
		steps = append(steps, step)
	}
	return steps
}

// doNotDecryptListNotFound matches the error of the API for a destination that cannot be removed because it does not exist.
var doNotDecryptListNotFound = regexp.MustCompile(`destination '([^']+)' not found`)

// doNotDecryptListMissingDestination returns the destination that an error message of the API reports as not found.
func doNotDecryptListMissingDestination(message string) string {
	if match := doNotDecryptListNotFound.FindStringSubmatch(message); match != nil {
		return match[1]
	}
	return ""
}

// doNotDecryptListNotRemovableError is the error for a removal that the API refuses with "destination ... not found" while the
// destination is in the list. The API does that for some IP addresses (for example 10.10.10.10 and 8.8.4.4, five values were
// observed, always the same ones, with every request shape that was tried, see the YAML) and for every CIDR block, so such a
// destination cannot be removed from a list.
func doNotDecryptListNotRemovableError(failure error, destination string) error {
	return fmt.Errorf("%w (%s is in the list: the API cannot find some destinations that a list holds, it was observed for IP addresses and "+
		"for CIDR blocks, so it cannot remove them. Replace the list, for instance with `terraform apply -replace=<resource address>`, "+
		"which creates a new list with a new id)", failure, destination)
}

// doNotDecryptListMaxRepeats is how often a removal that the API refused with "destination ... not found" is sent again
// without the destinations that are gone.
const doNotDecryptListMaxRepeats = 3

// canRepeatWithout reports whether a removal that the API refused may be sent again without the destinations that are gone:
// the answer of the API names a destination (`missing` is not empty), the step removes it, and it was not repeated
// doNotDecryptListMaxRepeats times already (`attempt` counts the requests so far, from 0). The bound is the only guard against
// an endless loop of requests if the API keeps reporting a destination that is left out.
func (step doNotDecryptListStep) canRepeatWithout(missing string, attempt int) bool {
	return missing != "" && attempt < doNotDecryptListMaxRepeats && step.removes(missing)
}

// withoutGone is what is done after the API refused a removal because it did not find the destination `missing`
// (`failure` is the error of the request), with the object and the destinations that the destination list holds now:
//   - `missing` is in the list: the API cannot find a destination that it holds, the error says so (see
//     doNotDecryptListNotRemovableError). Nothing is left out.
//   - the list was read incompletely (it holds fewer destinations than the totals of the object say): a destination that is
//     not in it may still exist, so it cannot be treated as gone, which is an error.
//   - otherwise the destinations of the step that are not in the list are gone. They are returned as `skipped`, in the order of
//     the step and once each, together with the body of the step without them.
func (step doNotDecryptListStep) withoutGone(failure error, missing string, object gjson.Result, destinations []gjson.Result) (body string, skipped []string, err error) {
	present := make(map[string]struct{}, len(destinations))
	for _, destination := range destinations {
		present[destination.Get("destination").String()] = struct{}{}
	}
	if _, ok := present[missing]; ok {
		return "", nil, doNotDecryptListNotRemovableError(failure, missing)
	}
	if total := object.Get("totalDomains").Int() + object.Get("totalIps").Int(); int64(len(destinations)) < total {
		return "", nil, fmt.Errorf("%w (the destination list was read incompletely, %d of %d destinations, so %s cannot be treated as removed)", failure, len(destinations), total, missing)
	}
	dropped := map[string]struct{}{}
	for _, item := range step.removeDestinations {
		if destination := item.Destination.ValueString(); !slices.Contains(skipped, destination) {
			if _, ok := present[destination]; !ok {
				dropped[destination] = struct{}{}
				skipped = append(skipped, destination)
			}
		}
	}
	return step.bodyWithout(dropped), skipped, nil
}

// removes reports whether the step removes the destination.
func (step doNotDecryptListStep) removes(destination string) bool {
	return slices.ContainsFunc(step.removeDestinations, func(item DoNotDecryptListDestinations) bool {
		return item.Destination.ValueString() == destination
	})
}

// bodyWithout returns the PUT body of a removal step without the given destinations.
func (step doNotDecryptListStep) bodyWithout(dropped map[string]struct{}) string {
	var remaining []DoNotDecryptListDestinations
	for _, item := range step.removeDestinations {
		if _, ok := dropped[item.Destination.ValueString()]; !ok {
			remaining = append(remaining, item)
		}
	}
	if len(remaining) == 0 {
		body, _ := sjson.Delete(step.body, "removeDestinations")
		return body
	}
	body, _ := sjson.SetRaw(step.body, "removeDestinations", doNotDecryptListDestinationsBody(remaining, false))
	return body
}

// doNotDecryptListCidrRemovals returns the CIDR blocks that a change would remove from an existing list: the ones that
// are not in the plan anymore (`removed`), and the ones whose comment is removed (`cleared`), which is done by removing and
// adding them again. The API cannot remove a CIDR block (see doNotDecryptListCidrDiagnostics).
func doNotDecryptListCidrRemovals(state, plan []DoNotDecryptListDestinations) (removed, cleared []string) {
	_, gone, clearedItems := doNotDecryptListDestinationChanges(state, plan)
	for _, item := range gone {
		if destination := item.Destination.ValueString(); doNotDecryptListIsCIDR(destination) {
			removed = append(removed, destination)
		}
	}
	for _, item := range clearedItems {
		if destination := item.Destination.ValueString(); doNotDecryptListIsCIDR(destination) {
			cleared = append(cleared, destination)
		}
	}
	return removed, cleared
}

// doNotDecryptListKnownDestinations reads the destinations of the state and of the plan as lists, to compare them before
// apply. It returns false if they cannot be compared yet: a set or one of its elements is unknown, or so is the value of a
// destination of the plan. A null set is an empty list.
func doNotDecryptListKnownDestinations(ctx context.Context, state, plan types.Set) (stateItems, planItems []DoNotDecryptListDestinations, ok bool) {
	if !doNotDecryptListIsKnown(state) || !doNotDecryptListIsKnown(plan) {
		return nil, nil, false
	}
	for _, read := range []struct {
		set  types.Set
		into *[]DoNotDecryptListDestinations
	}{{state, &stateItems}, {plan, &planItems}} {
		if read.set.IsNull() {
			continue
		}
		if diags := read.set.ElementsAs(ctx, read.into, false); diags.HasError() {
			return nil, nil, false
		}
	}
	if slices.ContainsFunc(planItems, func(item DoNotDecryptListDestinations) bool { return item.Destination.IsUnknown() }) {
		return nil, nil, false
	}
	return stateItems, planItems, true
}

// toUpdateSteps builds the requests for an update. The API does not take full lists on update, but lists of
// destinations to add and to remove, and of applications and categories to add. Those are calculated from the state and
// the plan. The API cannot remove applications, categories and CIDR blocks: a plan that would remove them is refused before
// any request is built (see doNotDecryptListRemovalDiagnostics and doNotDecryptListCidrDiagnostics), so applications and
// categories are only ever added here, and only domain names and IP addresses are removed.
// The requests are ordered so that a failure leaves as much as possible in place:
//  1. additions, which are idempotent (an existing destination only gets its comment updated)
//  2. removal of the destinations that are gone, and of the destinations whose comment is removed
//  3. adding the destinations whose comment is removed again, without a comment
//
// If nothing but the name changes, a single request with the name is returned.
func (data DoNotDecryptList) toUpdateSteps(ctx context.Context, state DoNotDecryptList) []doNotDecryptListStep {
	name := data.Name.ValueString()

	upsert, gone, cleared := doNotDecryptListDestinationChanges(state.Destinations, data.Destinations)

	steps := doNotDecryptListChangeSteps(name, true, upsert,
		doNotDecryptListAdded(ctx, state.Applications, data.Applications),
		doNotDecryptListCategoriesAdded(state.DecryptExceptionCategories, data.DecryptExceptionCategories))
	steps = append(steps, doNotDecryptListChangeSteps(name, false, slices.Concat(gone, cleared), nil, nil)...)
	steps = append(steps, doNotDecryptListChangeSteps(name, true, cleared, nil, nil)...)

	// The name is part of every PUT, so a name that changed is sent with the first request.
	if len(steps) == 0 {
		body, _ := sjson.Set("", "name", name)
		steps = append(steps, doNotDecryptListStep{body: body})
	}
	return steps
}

// doNotDecryptListAdded returns the values of an Int64 set of the plan that the state does not hold.
func doNotDecryptListAdded(ctx context.Context, state, plan types.Set) []int64 {
	return helpers.DifferenceInt64(helpers.Int64SetElements(ctx, plan), helpers.Int64SetElements(ctx, state))
}

// doNotDecryptListRemoved returns the values of an Int64 set of the state that the plan does not hold.
// A set that is not completely known (see doNotDecryptListIsKnown) yields no elements or only the known ones, so a
// caller that runs before apply must skip it, or every value would look removed.
func doNotDecryptListRemoved(ctx context.Context, state, plan types.Set) []int64 {
	return helpers.DifferenceInt64(helpers.Int64SetElements(ctx, state), helpers.Int64SetElements(ctx, plan))
}

// doNotDecryptListIsKnown reports whether a set and all of its elements are known. During the plan an element can still
// be unknown, for instance an id that comes from another resource.
func doNotDecryptListIsKnown(set types.Set) bool {
	return !set.IsUnknown() && !slices.ContainsFunc(set.Elements(), func(element attr.Value) bool { return element.IsUnknown() })
}

// doNotDecryptListRemovalDiagnostics reports applications and content categories that a change would remove from an
// existing list. The API cannot do that: the update request rejects removeApplications and
// removeDecryptExceptionCategories with 400 "is not an allowed field", also together with other changes, PATCH is not
// routed, and the application list behind the object is not reachable through the application lists API. They can only
// be added, to get rid of them the list has to be replaced, which gives it a new id. This was observed on the int
// environment of the API and is assumed to hold for production.
//
// The plan only gets warnings (`asWarning`), as an error would also block `terraform apply -replace`, which is the way
// out. Update() refuses with errors before it sends anything.
func doNotDecryptListRemovalDiagnostics(applications, categories []int64, asWarning bool) diag.Diagnostics {
	var diags diag.Diagnostics
	report := func(attribute, what string, ids []int64) {
		if len(ids) == 0 {
			return
		}
		values := make([]string, len(ids))
		for i, id := range ids {
			values[i] = strconv.FormatInt(id, 10)
		}
		summary := "Removing " + what + " is not supported"
		detail := "The Secure Access API cannot remove " + what + " from an existing Do Not Decrypt List, they can only be added. " +
			"The configuration would remove: " + strings.Join(values, ", ") + ". "
		advice := "Add them back to the configuration, or replace the list, for instance with `terraform apply -replace=<resource address>`. " +
			"Replacing creates a new list with a new id."
		if asWarning {
			diags.AddAttributeWarning(path.Root(attribute), summary, detail+"If the list is not replaced, applying this plan fails. "+advice)
		} else {
			diags.AddAttributeError(path.Root(attribute), summary, detail+advice+" Nothing was changed.")
		}
	}
	report("applications", "applications", applications)
	report("decrypt_exception_categories", "content categories", categories)
	return diags
}

// doNotDecryptListCidrDiagnostics reports CIDR blocks that a change would remove from an existing list, or whose comment
// it would remove (which removes and adds the block again). The API cannot remove a CIDR block: the update request answers
// "destination ... not found" for every one of them (observed for /16, /24 and /25 blocks), while it removes domain names
// and IP addresses. The destination list behind the object cannot be used instead, it answers 400 "Update linked lists
// through HTTPS Bypass or Do Not Decrypt." (that worked on 2026-11-09 and answered 400 on 2026-11-30). To get rid of a block the list has to be replaced,
// which gives it a new id. This was observed on the int environment of the API and is assumed to hold for production.
//
// The plan only gets a warning (`asWarning`), as an error would also block `terraform apply -replace`, which is the way
// out. Update() refuses with an error before it sends anything.
func doNotDecryptListCidrDiagnostics(removed, cleared []string, asWarning bool) diag.Diagnostics {
	var diags diag.Diagnostics
	if len(removed) == 0 && len(cleared) == 0 {
		return diags
	}
	detail := "The Secure Access API cannot remove CIDR blocks from an existing Do Not Decrypt List, it answers that the destination is not found. "
	if len(removed) > 0 {
		detail += "The configuration would remove: " + strings.Join(removed, ", ") + ". "
	}
	if len(cleared) > 0 {
		detail += "The configuration would remove the comment of: " + strings.Join(cleared, ", ") + ", which removes and adds the destination again. "
	}
	advice := "Add them back to the configuration, or replace the list, for instance with `terraform apply -replace=<resource address>`. " +
		"Replacing creates a new list with a new id."
	if asWarning {
		diags.AddAttributeWarning(path.Root("destinations"), "Removing CIDR blocks is not supported", detail+"If the list is not replaced, applying this plan fails. "+advice)
	} else {
		diags.AddAttributeError(path.Root("destinations"), "Removing CIDR blocks is not supported", detail+advice+" Nothing was changed.")
	}
	return diags
}

// doNotDecryptListAddInt64 adds values to an Int64 set, the result is null if the set stays empty.
func doNotDecryptListAddInt64(ctx context.Context, set types.Set, add []int64) types.Set {
	values := helpers.Int64SetElements(ctx, set)
	var result []attr.Value
	for _, v := range values {
		result = append(result, types.Int64Value(v))
	}
	for _, v := range add {
		if !slices.Contains(values, v) {
			result = append(result, types.Int64Value(v))
		}
	}
	if len(result) == 0 {
		return types.SetNull(types.Int64Type)
	}
	return types.SetValueMust(types.Int64Type, result)
}

// applyStep applies the changes of a request that the API accepted to the model. It is used to keep track of what the
// API holds if a later request of the same update fails. The next refresh would correct the destinations (they are read
// from the destination list) and the names of the categories, but not the applications, which are not read back.
func (data *DoNotDecryptList) applyStep(ctx context.Context, name types.String, step doNotDecryptListStep) {
	data.Name = name
	touched := make(map[string]struct{}, len(step.removeDestinations)+len(step.addDestinations))
	for _, item := range step.removeDestinations {
		touched[item.Destination.ValueString()] = struct{}{}
	}
	for _, item := range step.addDestinations {
		touched[item.Destination.ValueString()] = struct{}{}
	}
	var destinations []DoNotDecryptListDestinations
	for _, item := range data.Destinations {
		if _, ok := touched[item.Destination.ValueString()]; !ok {
			destinations = append(destinations, item)
		}
	}
	data.Destinations = append(destinations, step.addDestinations...)
	data.Applications = doNotDecryptListAddInt64(ctx, data.Applications, step.addApplications)
	data.DecryptExceptionCategories = doNotDecryptListAddCategories(data.DecryptExceptionCategories, step.addCategories)
}
