/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

package openapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// Operation is one operation of a published surface: FQN is the name a server
// serves it under, at POST /rpc/<FQN> with the Request message as its JSON body
// and the Response message as its answer, and Method is the contract method
// declaring it, whose google.api.http rule states its other routes; Method is
// nil for an operation no method with a rule declares.
type Operation struct {
	FQN      string
	Request  protoreflect.MessageDescriptor
	Response protoreflect.MessageDescriptor
	Method   protoreflect.MethodDescriptor
}

// Published returns the document of ops, as Document's indented JSON with sorted
// keys: each operation's /rpc route, and each route its Method's rule states,
// the rules it cannot state listed under x-orbtr-unstated and returned, as
// Document does. It refuses an operation with no FQN, Request or Response, two
// operations under one FQN, a Method whose input or output is not the
// operation's Request or Response, and two routes or operation ids that collide.
func Published(info Info, ops []Operation) ([]byte, []Unstated, error) {
	sorted := append([]Operation(nil), ops...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].FQN < sorted[j].FQN })
	s := newSchemas()
	paths := map[string]map[string]any{}
	seenRoute := map[string]string{}
	seenID := map[string]string{}
	var unstated []Unstated
	var problems []string
	add := func(owner, verb, path string, op map[string]any) {
		key := verb + " " + pathParam.ReplaceAllString(path, "{$1}")
		if prev, dup := seenRoute[key]; dup {
			problems = append(problems, fmt.Sprintf("%s and %s are both %s", prev, owner, key))
			return
		}
		seenRoute[key] = owner
		id := op["operationId"].(string)
		if prev, dup := seenID[id]; dup {
			problems = append(problems, fmt.Sprintf("%s and %s share the operation id %s", prev, owner, id))
			return
		}
		seenID[id] = owner
		openPath := pathParam.ReplaceAllString(path, "{$1}")
		if paths[openPath] == nil {
			paths[openPath] = map[string]any{}
		}
		paths[openPath][strings.ToLower(verb)] = op
	}
	for i, o := range sorted {
		switch {
		case o.FQN == "" || o.Request == nil || o.Response == nil:
			problems = append(problems, fmt.Sprintf("operation %q names no FQN, Request or Response", o.FQN))
			continue
		case i > 0 && sorted[i-1].FQN == o.FQN:
			problems = append(problems, fmt.Sprintf("%s is listed twice", o.FQN))
			continue
		case o.Method != nil && (o.Method.Input().FullName() != o.Request.FullName() || o.Method.Output().FullName() != o.Response.FullName()):
			problems = append(problems, fmt.Sprintf("%s: its method %s takes %s and answers %s, not %s and %s", o.FQN,
				o.Method.FullName(), o.Method.Input().FullName(), o.Method.Output().FullName(), o.Request.FullName(), o.Response.FullName()))
			continue
		}
		add(o.FQN, "POST", "/rpc/"+o.FQN, rpcOperation(s, o))
		if o.Method == nil {
			continue
		}
		rule := httpRule(o.Method)
		if rule == nil {
			continue
		}
		verb, path, err := pattern(rule)
		if err == nil {
			var op map[string]any
			if op, err = operation(s, route{verb: verb, path: path, method: o.Method, rule: rule}); err == nil {
				add(o.FQN, verb, path, op)
				continue
			}
		}
		unstated = append(unstated, Unstated{Method: string(o.Method.FullName()), Reason: err.Error()})
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return nil, nil, fmt.Errorf("openapi: %d operation(s) cannot be published:\n  %s", len(problems), strings.Join(problems, "\n  "))
	}
	sort.Slice(unstated, func(i, j int) bool { return unstated[i].Method < unstated[j].Method })
	doc := map[string]any{
		"openapi":    "3.1.0",
		"info":       map[string]any{"title": info.Title, "version": info.Version},
		"paths":      paths,
		"components": map[string]any{"schemas": s.defs},
	}
	if len(unstated) > 0 {
		doc["x-orbtr-unstated"] = unstated
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, nil, err
	}
	return buf.Bytes(), unstated, nil
}

// rpcOperation is the operation object of o's /rpc route: the Request message
// as the required JSON body and the Response message as the 200 answer, its id
// the FQN with each dot an underscore, tagged with the FQN's namespace and domain.
func rpcOperation(s *schemas, o Operation) map[string]any {
	tag := o.FQN
	if i := strings.LastIndexByte(o.FQN, '.'); i > 0 {
		tag = o.FQN[:i]
	}
	return map[string]any{
		"operationId": strings.ReplaceAll(o.FQN, ".", "_"),
		"tags":        []string{tag},
		"requestBody": map[string]any{
			"required": true,
			"content":  map[string]any{"application/json": map[string]any{"schema": s.ref(o.Request)}},
		},
		"responses": map[string]any{"200": map[string]any{
			"description": "OK",
			"content":     map[string]any{"application/json": map[string]any{"schema": s.ref(o.Response)}},
		}},
	}
}
