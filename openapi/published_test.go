/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

package openapi

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// published is Published over ops, decoded.
func published(t *testing.T, ops ...Operation) map[string]any {
	t.Helper()
	b, _, err := Published(Info{Title: "surface", Version: "v1"}, ops)
	if err != nil {
		t.Fatalf("Published: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("the document is not JSON: %v", err)
	}
	return doc
}

// surfaceFixture is the item fixture with GetItem (GET /items/{itemId}) and
// PutItem (no rule).
func surfaceFixture(t *testing.T) (get, put protoreflect.MethodDescriptor) {
	t.Helper()
	_ = timestamppb.Now
	fd := fixture(t, itemMessages(),
		fixtureMethod{"GetItem", "Item", "Reply", &annotations.HttpRule{Pattern: &annotations.HttpRule_Get{Get: "/items/{itemId}"}}},
		fixtureMethod{"PutItem", "Item", "Reply", nil})
	methods := fd.Services().Get(0).Methods()
	return methods.ByName("GetItem"), methods.ByName("PutItem")
}

func opOf(fqn string, m protoreflect.MethodDescriptor) Operation {
	return Operation{FQN: fqn, Request: m.Input(), Response: m.Output(), Method: m}
}

func TestEveryPublishedOperationHasItsRPCRouteAndItsRulesRoute(t *testing.T) {
	get, put := surfaceFixture(t)
	doc := published(t, opOf("orbtr.items.Get", get), opOf("orbtr.items.Put", put))
	for fqn, id := range map[string]string{"orbtr.items.Get": "orbtr_items_Get", "orbtr.items.Put": "orbtr_items_Put"} {
		op := dig(t, doc, "paths", "/rpc/"+fqn, "post")
		if got := dig(t, op, "operationId"); got != id {
			t.Errorf("%s: operationId = %v, want %s", fqn, got, id)
		}
		if got := dig(t, op, "requestBody", "content", "application/json", "schema", "$ref"); got != "#/components/schemas/fixture.v1.Item" {
			t.Errorf("%s: request schema = %v", fqn, got)
		}
		if got := dig(t, op, "responses", "200", "content", "application/json", "schema", "$ref"); got != "#/components/schemas/fixture.v1.Reply" {
			t.Errorf("%s: response schema = %v", fqn, got)
		}
		if tags, _ := dig(t, op, "tags").([]any); len(tags) != 1 || tags[0] != "orbtr.items" {
			t.Errorf("%s: tags = %v, want [orbtr.items]", fqn, tags)
		}
	}
	if dig(t, doc, "paths", "/items/{itemId}", "get") == nil {
		t.Error("GetItem's rule route is not published")
	}
	if len(dig(t, doc, "paths").(map[string]any)) != 3 {
		t.Errorf("paths = %v, want the two /rpc routes and the rule's route", dig(t, doc, "paths"))
	}
}

func TestAnOperationNoMethodDeclaresHasItsRPCRouteAlone(t *testing.T) {
	get, _ := surfaceFixture(t)
	doc := published(t, Operation{FQN: "orbtr.items.Plain", Request: get.Input(), Response: get.Output()})
	if paths := dig(t, doc, "paths").(map[string]any); len(paths) != 1 || paths["/rpc/orbtr.items.Plain"] == nil {
		t.Errorf("paths = %v, want /rpc/orbtr.items.Plain alone", paths)
	}
}

func TestAnUnstatableRuleIsListedAndItsRPCRouteKept(t *testing.T) {
	_ = timestamppb.Now
	fd := fixture(t, itemMessages(), fixtureMethod{"GetItem", "Item", "Reply",
		&annotations.HttpRule{Pattern: &annotations.HttpRule_Get{Get: "/items/{nope}"}}})
	m := fd.Services().Get(0).Methods().ByName("GetItem")
	b, unstated, err := Published(Info{Title: "surface", Version: "v1"}, []Operation{opOf("orbtr.items.Get", m)})
	if err != nil {
		t.Fatalf("Published: %v", err)
	}
	if len(unstated) != 1 || unstated[0].Method != "fixture.v1.S.GetItem" || !bytes.Contains(b, []byte("x-orbtr-unstated")) {
		t.Errorf("unstated = %v, want GetItem listed in the document", unstated)
	}
	if !bytes.Contains(b, []byte(`"/rpc/orbtr.items.Get"`)) {
		t.Error("the operation's /rpc route was left out with its rule")
	}
}

func TestAnOperationThatCannotBePublishedIsRefused(t *testing.T) {
	get, put := surfaceFixture(t)
	cases := map[string][]Operation{
		"names no FQN":                      {{Request: get.Input(), Response: get.Output()}},
		"listed twice":                      {opOf("orbtr.items.Get", get), opOf("orbtr.items.Get", put)},
		"takes":                             {{FQN: "orbtr.items.Get", Request: get.Output(), Response: get.Output(), Method: get}},
		"share the operation id":            {opOf("orbtr.items.Get", get), opOf("orbtr_items.Get", put)},
		"are both GET /items/{itemId}":      {opOf("orbtr.items.Get", get), opOf("orbtr.items.Fetch", get)},
		"orbtr.items.Get is listed twice":   {opOf("orbtr.items.Get", get), opOf("orbtr.items.Put", put), opOf("orbtr.items.Get", get)},
		"names no FQN, Request or Response": {{FQN: "orbtr.items.NoRequest", Response: get.Output()}},
	}
	for why, ops := range cases {
		if _, _, err := Published(Info{}, ops); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: Published = %v, want it refused", why, err)
		}
	}
}

func TestPublishingIsDeterministic(t *testing.T) {
	get, put := surfaceFixture(t)
	a, _, errA := Published(Info{Title: "s", Version: "v1"}, []Operation{opOf("orbtr.items.Put", put), opOf("orbtr.items.Get", get)})
	b, _, errB := Published(Info{Title: "s", Version: "v1"}, []Operation{opOf("orbtr.items.Get", get), opOf("orbtr.items.Put", put)})
	if errA != nil || errB != nil || !bytes.Equal(a, b) {
		t.Errorf("the same operations in another order gave other bytes (%v, %v)", errA, errB)
	}
}
