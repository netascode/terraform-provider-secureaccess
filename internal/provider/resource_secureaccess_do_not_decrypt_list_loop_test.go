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
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/netascode/go-secureaccess"
	"github.com/tidwall/gjson"
)

// putSkippingMissing with the two requests replaced by closures: no HTTP, no server.
func TestDoNotDecryptListPutSkippingMissingLoop(t *testing.T) {
	ctx := context.Background()
	// the destination is named in the body of the answer only, as the error text of the client has just the status
	named := func(destination string) (secureaccess.Res, error) {
		return secureaccess.Res{Result: gjson.Parse(`{"message":"destination '` + destination + `' not found"}`)}, errors.New("HTTP Request failed: StatusCode 400")
	}
	list := func(domains int, destinations ...string) func() (secureaccess.Res, []gjson.Result, error) {
		return func() (secureaccess.Res, []gjson.Result, error) {
			var out []gjson.Result
			for _, d := range destinations {
				out = append(out, gjson.Parse(`{"id":1,"destination":"`+d+`"}`))
			}
			return secureaccess.Res{Result: gjson.Parse(fmt.Sprintf(`{"totalDomains":%d,"totalIps":0}`, domains))}, out, nil
		}
	}
	removal := func(destinations ...string) doNotDecryptListStep {
		var items []DoNotDecryptListDestinations
		for _, d := range destinations {
			items = append(items, dndDestination(d, "x"))
		}
		return doNotDecryptListChangeSteps("n", false, items, nil, nil)[0]
	}
	// a put that refuses every body that still holds one of the given destinations, and stops the test if it is called too often
	refusing := func(t *testing.T, bodies *[]string, refused ...string) func(string) (secureaccess.Res, error) {
		return func(body string) (secureaccess.Res, error) {
			*bodies = append(*bodies, body)
			if len(*bodies) > 10 {
				t.Fatalf("endless loop: %d requests", len(*bodies))
			}
			for _, d := range refused {
				if strings.Contains(body, `"`+d+`"`) {
					return named(d)
				}
			}
			return secureaccess.Res{Result: gjson.Parse(`{"id":5}`)}, nil
		}
	}

	t.Run("a destination that is gone is left out and the request is repeated", func(t *testing.T) {
		var bodies []string
		_, skipped, err := putSkippingMissing(ctx, "/x", removal("a.com", "b.com"), refusing(t, &bodies, "b.com"), list(1, "a.com"))
		if err != nil || !slices.Equal(skipped, []string{"b.com"}) || len(bodies) != 2 || bodies[1] != `{"name":"n","removeDestinations":[{"destination":"a.com"}]}` {
			t.Errorf("err %v, skipped %v, bodies %v", err, skipped, bodies)
		}
	})
	t.Run("the API names the destination in the body of its answer only", func(t *testing.T) {
		var bodies []string
		if _, skipped, err := putSkippingMissing(ctx, "/x", removal("a.com", "b.com"), refusing(t, &bodies, "b.com"), list(1, "a.com")); err != nil || len(skipped) != 1 {
			t.Errorf("err %v, skipped %v", err, skipped)
		}
	})
	t.Run("a destination that is in the list cannot be removed, the answer of the API stays in the error", func(t *testing.T) {
		var bodies []string
		_, skipped, err := putSkippingMissing(ctx, "/x", removal("a.com", "b.com"), refusing(t, &bodies, "b.com"), list(2, "a.com", "b.com"))
		if err == nil || !strings.Contains(err.Error(), "b.com is in the list") || !strings.Contains(err.Error(), `{"message":"destination 'b.com' not found"}`) || skipped != nil || len(bodies) != 1 {
			t.Errorf("err %v, skipped %v, bodies %d", err, skipped, len(bodies))
		}
	})
	t.Run("what was left out stays reported if a later request fails", func(t *testing.T) {
		var bodies []string
		_, skipped, err := putSkippingMissing(ctx, "/x", removal("a.com", "b.com", "c.com"), refusing(t, &bodies, "b.com", "c.com"), list(2, "a.com", "c.com"))
		if err == nil || !strings.Contains(err.Error(), "c.com is in the list") || !slices.Equal(skipped, []string{"b.com"}) {
			t.Errorf("err %v, skipped %v", err, skipped)
		}
	})
	t.Run("a destination list that cannot be read is an error with the answer of the API", func(t *testing.T) {
		var bodies []string
		unreadable := func() (secureaccess.Res, []gjson.Result, error) { return secureaccess.Res{}, nil, errors.New("boom") }
		_, _, err := putSkippingMissing(ctx, "/x", removal("a.com", "b.com"), refusing(t, &bodies, "b.com"), unreadable)
		if err == nil || !strings.Contains(err.Error(), "checking whether b.com is gone failed: boom") || len(bodies) != 1 {
			t.Errorf("err %v, bodies %d", err, len(bodies))
		}
	})
	t.Run("an API that keeps refusing is asked doNotDecryptListMaxRepeats more times, not endlessly", func(t *testing.T) {
		var bodies []string
		always := func(body string) (secureaccess.Res, error) {
			bodies = append(bodies, body)
			if len(bodies) > 10 {
				t.Fatalf("endless loop: %d requests", len(bodies))
			}
			return named("b.com")
		}
		_, _, err := putSkippingMissing(ctx, "/x", removal("a.com", "b.com"), always, list(1, "a.com"))
		if err == nil || len(bodies) != doNotDecryptListMaxRepeats+1 {
			t.Errorf("err %v, %d requests, want %d", err, len(bodies), doNotDecryptListMaxRepeats+1)
		}
	})
	t.Run("another refusal than a missing destination is returned as it is", func(t *testing.T) {
		var bodies []string
		other := func(body string) (secureaccess.Res, error) {
			bodies = append(bodies, body)
			return secureaccess.Res{Result: gjson.Parse(`{"message":"nope"}`)}, errors.New("HTTP Request failed: StatusCode 400")
		}
		_, skipped, err := putSkippingMissing(ctx, "/x", removal("a.com"), other, list(1, "a.com"))
		if err == nil || !strings.Contains(err.Error(), "nope") || skipped != nil || len(bodies) != 1 {
			t.Errorf("err %v, skipped %v, bodies %d", err, skipped, len(bodies))
		}
	})
}

// More cases of the loop of putSkippingMissing: what it returns, which request it reads the destination list for, what it
// reports when it stops, and that the totals of the object reach the guard against a list that was read incompletely.

func dndLoopNamed(destination string) (secureaccess.Res, error) {
	return secureaccess.Res{Result: gjson.Parse(`{"message":"destination '` + destination + `' not found"}`)}, errors.New("HTTP Request failed: StatusCode 400")
}

func dndLoopList(domains int, destinations ...string) func() (secureaccess.Res, []gjson.Result, error) {
	return func() (secureaccess.Res, []gjson.Result, error) {
		var out []gjson.Result
		for _, d := range destinations {
			out = append(out, gjson.Parse(`{"id":1,"destination":"`+d+`"}`))
		}
		return secureaccess.Res{Result: gjson.Parse(fmt.Sprintf(`{"totalDomains":%d,"totalIps":0}`, domains))}, out, nil
	}
}

func dndLoopRemoval(destinations ...string) doNotDecryptListStep {
	var items []DoNotDecryptListDestinations
	for _, d := range destinations {
		items = append(items, dndDestination(d, "x"))
	}
	return doNotDecryptListChangeSteps("n", false, items, nil, nil)[0]
}

// a put that refuses every body that still holds one of the given destinations
func dndLoopRefusing(t *testing.T, bodies *[]string, refused ...string) func(string) (secureaccess.Res, error) {
	return func(body string) (secureaccess.Res, error) {
		*bodies = append(*bodies, body)
		if len(*bodies) > 10 {
			t.Fatalf("endless loop: %d requests", len(*bodies))
		}
		for _, d := range refused {
			if strings.Contains(body, `"`+d+`"`) {
				return dndLoopNamed(d)
			}
		}
		return secureaccess.Res{Result: gjson.Parse(`{"id":5}`)}, nil
	}
}

func TestDoNotDecryptListPutSkippingMissingLoopDetails(t *testing.T) {
	ctx := context.Background()

	t.Run("the answer of the request that was accepted is returned", func(t *testing.T) {
		var bodies []string
		res, _, err := putSkippingMissing(ctx, "/x", dndLoopRemoval("a.com", "b.com"), dndLoopRefusing(t, &bodies, "b.com"), dndLoopList(1, "a.com"))
		if err != nil || res.Get("id").Int() != 5 {
			t.Errorf("err %v, answer %s", err, res.Raw)
		}
	})
	t.Run("the error wraps the error of the request", func(t *testing.T) {
		sentinel := errors.New("HTTP Request failed: StatusCode 500")
		put := func(string) (secureaccess.Res, error) { return secureaccess.Res{}, sentinel }
		if _, _, err := putSkippingMissing(ctx, "/x", dndLoopRemoval("a.com"), put, dndLoopList(1, "a.com")); !errors.Is(err, sentinel) {
			t.Errorf("err %v does not wrap %v", err, sentinel)
		}
	})
	t.Run("the destination is named in the error text of the client only", func(t *testing.T) {
		put := func(body string) (secureaccess.Res, error) {
			if strings.Contains(body, `"b.com"`) {
				return secureaccess.Res{}, errors.New("HTTP Request failed: StatusCode 400, destination 'b.com' not found")
			}
			return secureaccess.Res{Result: gjson.Parse(`{"id":5}`)}, nil
		}
		_, skipped, err := putSkippingMissing(ctx, "/x", dndLoopRemoval("a.com", "b.com"), put, dndLoopList(1, "a.com"))
		if err != nil || !slices.Equal(skipped, []string{"b.com"}) {
			t.Errorf("err %v, skipped %v", err, skipped)
		}
	})
	t.Run("what was left out is reported when the bound is reached", func(t *testing.T) {
		always := func(string) (secureaccess.Res, error) { return dndLoopNamed("b.com") }
		_, skipped, err := putSkippingMissing(ctx, "/x", dndLoopRemoval("a.com", "b.com"), always, dndLoopList(1, "a.com"))
		if err == nil || !slices.Equal(skipped, []string{"b.com"}) {
			t.Errorf("err %v, skipped %v", err, skipped)
		}
	})
	t.Run("the destination list is read only for a refusal that is repeated", func(t *testing.T) {
		reads := 0
		readList := func() (secureaccess.Res, []gjson.Result, error) {
			reads++
			return dndLoopList(1, "a.com")()
		}
		ok := func(string) (secureaccess.Res, error) { return secureaccess.Res{Result: gjson.Parse(`{"id":5}`)}, nil }
		if _, _, err := putSkippingMissing(ctx, "/x", dndLoopRemoval("a.com"), ok, readList); err != nil || reads != 0 {
			t.Errorf("an accepted request: err %v, %d reads", err, reads)
		}
		other := func(string) (secureaccess.Res, error) {
			return secureaccess.Res{Result: gjson.Parse(`{"message":"nope"}`)}, errors.New("HTTP Request failed: StatusCode 400")
		}
		if _, _, err := putSkippingMissing(ctx, "/x", dndLoopRemoval("a.com"), other, readList); err == nil || reads != 0 {
			t.Errorf("another refusal: err %v, %d reads", err, reads)
		}
		var bodies []string
		if _, _, err := putSkippingMissing(ctx, "/x", dndLoopRemoval("a.com", "b.com"), dndLoopRefusing(t, &bodies, "b.com"), readList); err != nil || reads != 1 {
			t.Errorf("a destination that is gone: err %v, %d reads", err, reads)
		}
	})
	t.Run("what was left out is reported when the list cannot be read in a later round", func(t *testing.T) {
		var bodies []string
		reads := 0
		readList := func() (secureaccess.Res, []gjson.Result, error) {
			reads++
			if reads > 1 {
				return secureaccess.Res{}, nil, errors.New("boom")
			}
			return dndLoopList(2, "a.com", "c.com")()
		}
		_, skipped, err := putSkippingMissing(ctx, "/x", dndLoopRemoval("a.com", "b.com", "c.com"), dndLoopRefusing(t, &bodies, "b.com", "c.com"), readList)
		if err == nil || !strings.Contains(err.Error(), "boom") || !slices.Equal(skipped, []string{"b.com"}) {
			t.Errorf("err %v, skipped %v", err, skipped)
		}
	})
	t.Run("a list that was read incompletely is not trusted", func(t *testing.T) {
		var bodies []string
		_, skipped, err := putSkippingMissing(ctx, "/x", dndLoopRemoval("a.com", "b.com"), dndLoopRefusing(t, &bodies, "b.com"), dndLoopList(3, "a.com"))
		if err == nil || !strings.Contains(err.Error(), "incompletely, 1 of 3") || skipped != nil || len(bodies) != 1 {
			t.Errorf("err %v, skipped %v, %d requests", err, skipped, len(bodies))
		}
	})
	t.Run("what was left out is the result of the last round, not the sum of the rounds", func(t *testing.T) {
		var bodies []string
		reads := 0
		readList := func() (secureaccess.Res, []gjson.Result, error) {
			reads++
			if reads == 1 {
				return dndLoopList(2, "a.com", "c.com")() // c.com is still there, b.com is gone
			}
			return dndLoopList(1, "a.com")() // now c.com is gone as well
		}
		_, skipped, err := putSkippingMissing(ctx, "/x", dndLoopRemoval("a.com", "b.com", "c.com"), dndLoopRefusing(t, &bodies, "b.com", "c.com"), readList)
		if err != nil || !slices.Equal(skipped, []string{"b.com", "c.com"}) || len(bodies) != 3 {
			t.Errorf("err %v, skipped %v, %d requests", err, skipped, len(bodies))
		}
	})
}

func TestDoNotDecryptListMissingDestinationFirstOfTwo(t *testing.T) {
	if got := doNotDecryptListMissingDestination("destination 'a.com' not found, destination 'b.com' not found"); got != "a.com" {
		t.Errorf("got %q, want the first destination", got)
	}
}
