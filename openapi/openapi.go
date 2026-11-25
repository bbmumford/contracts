/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

// Package openapi writes the OpenAPI 3.1 document of every contract method a
// google.api.http rule maps to an HTTP route: one operation per rule, its path
// and verb as the rule states them, its parameters and bodies as the request and
// response messages' protojson form. cmd/openapi writes contracts.openapi.json
// from it, and the docs site and the SDK generators read that file.
//
// A rule the document cannot state truthfully is left out and listed, with its
// reason, under the document's x-orbtr-unstated: a path variable naming no field
// of the request or naming one the platform stamps from the proved caller
// ((contracts.options.v1.caller)), a query field no parameter can carry, and a
// rule form this package does not map (a verb OpenAPI has no operation for,
// additional bindings, a body or response body naming one field). Two methods on
// one verb and path, or two operations with one id, refuse the whole document,
// because which of them a route means is not the document's to choose.
package openapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/bbmumford/contracts/options"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// Info is the document's info object.
type Info struct {
	Title   string
	Version string
}

// pathParam matches one template variable, {field.path} or {field.path=pattern}.
var pathParam = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_.]*)(=[^}]*)?\}`)

type route struct {
	verb, path string
	method     protoreflect.MethodDescriptor
	rule       *annotations.HttpRule
}

// Unstated is one rule the document leaves out.
type Unstated struct {
	Method string `json:"method"`
	Reason string `json:"reason"`
}

// Document returns the document for every method of files' services carrying a
// google.api.http rule, as indented JSON with sorted keys and a final newline, so
// one set of files always gives the same bytes, and the rules it left out.
func Document(info Info, files []protoreflect.FileDescriptor) ([]byte, []Unstated, error) {
	var routes []route
	var unstated []Unstated
	leave := func(m protoreflect.MethodDescriptor, err error) {
		unstated = append(unstated, Unstated{Method: string(m.FullName()), Reason: err.Error()})
	}
	for _, fd := range files {
		services := fd.Services()
		for i := 0; i < services.Len(); i++ {
			methods := services.Get(i).Methods()
			for j := 0; j < methods.Len(); j++ {
				m := methods.Get(j)
				rule := httpRule(m)
				if rule == nil {
					continue
				}
				verb, path, err := pattern(rule)
				if err != nil {
					leave(m, err)
					continue
				}
				routes = append(routes, route{verb: verb, path: path, method: m, rule: rule})
			}
		}
	}

	s := newSchemas()
	paths := map[string]map[string]any{}
	seenRoute := map[string]protoreflect.FullName{}
	seenID := map[string]protoreflect.FullName{}
	var conflicts []string
	for _, r := range routes {
		op, err := operation(s, r)
		if err != nil {
			leave(r.method, err)
			continue
		}
		key := r.verb + " " + pathParam.ReplaceAllString(r.path, "{$1}")
		if prev, dup := seenRoute[key]; dup {
			conflicts = append(conflicts, fmt.Sprintf("%s and %s are both %s", prev, r.method.FullName(), key))
			continue
		}
		seenRoute[key] = r.method.FullName()
		id := op["operationId"].(string)
		if prev, dup := seenID[id]; dup {
			conflicts = append(conflicts, fmt.Sprintf("%s and %s share the operation id %s", prev, r.method.FullName(), id))
			continue
		}
		seenID[id] = r.method.FullName()
		openPath := pathParam.ReplaceAllString(r.path, "{$1}")
		if paths[openPath] == nil {
			paths[openPath] = map[string]any{}
		}
		paths[openPath][strings.ToLower(r.verb)] = op
	}
	if len(conflicts) > 0 {
		sort.Strings(conflicts)
		return nil, nil, fmt.Errorf("openapi: %d route(s) conflict:\n  %s", len(conflicts), strings.Join(conflicts, "\n  "))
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

// httpRule returns m's google.api.http rule, nil when it carries none
// (GetExtension answers a nil rule for an absent one).
func httpRule(m protoreflect.MethodDescriptor) *annotations.HttpRule {
	opts, ok := m.Options().(*descriptorpb.MethodOptions)
	if !ok || opts == nil {
		return nil
	}
	rule, _ := proto.GetExtension(opts, annotations.E_Http).(*annotations.HttpRule)
	return rule
}

// pattern returns the rule's verb and path template, refusing the forms Document
// does not map.
func pattern(rule *annotations.HttpRule) (verb, path string, err error) {
	if len(rule.GetAdditionalBindings()) > 0 {
		return "", "", fmt.Errorf("additional bindings are not mapped")
	}
	if rule.GetResponseBody() != "" {
		return "", "", fmt.Errorf("a response body naming one field is not mapped")
	}
	if b := rule.GetBody(); b != "" && b != "*" {
		return "", "", fmt.Errorf("a body naming one field (%q) is not mapped", b)
	}
	switch p := rule.GetPattern().(type) {
	case *annotations.HttpRule_Get:
		return "GET", p.Get, nil
	case *annotations.HttpRule_Post:
		return "POST", p.Post, nil
	case *annotations.HttpRule_Put:
		return "PUT", p.Put, nil
	case *annotations.HttpRule_Patch:
		return "PATCH", p.Patch, nil
	case *annotations.HttpRule_Delete:
		return "DELETE", p.Delete, nil
	case *annotations.HttpRule_Custom:
		switch kind := strings.ToUpper(p.Custom.GetKind()); kind {
		case "HEAD", "OPTIONS", "TRACE":
			return kind, p.Custom.GetPath(), nil
		default:
			return "", "", fmt.Errorf("the custom verb %q has no OpenAPI operation", p.Custom.GetKind())
		}
	default:
		return "", "", fmt.Errorf("the rule names no verb")
	}
}

// operation is the operation object of one route: the path parameters the
// template binds, the request's remaining fields as query parameters when the
// rule carries no body, the request message as the body when the rule's body is
// "*", and the response message as the 200 answer (with no content for HEAD).
func operation(s *schemas, r route) (map[string]any, error) {
	in := r.method.Input()
	bound := map[string]bool{}
	var params []any
	var missing []string
	for _, match := range pathParam.FindAllStringSubmatch(r.path, -1) {
		name := match[1]
		field, err := fieldPath(in, name)
		if err != nil {
			missing = append(missing, fmt.Sprintf("{%s} %v", name, err))
			continue
		}
		if part := callerPart(field); part != options.CallerIdentity_CALLER_IDENTITY_UNSPECIFIED {
			missing = append(missing, fmt.Sprintf("{%s} binds %s, which the platform stamps from the proved caller (%s)", name, field.Name(), part))
			continue
		}
		bound[strings.SplitN(name, ".", 2)[0]] = true
		params = append(params, map[string]any{
			"name": name, "in": "path", "required": true, "schema": s.scalar(field),
		})
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("the path %s cannot bind %s: %s", r.path, in.FullName(), strings.Join(missing, "; "))
	}

	answer := map[string]any{"description": "OK"}
	if r.verb != "HEAD" {
		answer["content"] = map[string]any{"application/json": map[string]any{"schema": s.ref(r.method.Output())}}
	}
	op := map[string]any{
		"operationId": string(r.method.Parent().Name()) + "_" + string(r.method.Name()),
		"tags":        []string{string(r.method.Parent().FullName())},
		"responses":   map[string]any{"200": answer},
	}
	if r.rule.GetBody() == "*" {
		op["requestBody"] = map[string]any{
			"required": true,
			"content":  map[string]any{"application/json": map[string]any{"schema": s.ref(in)}},
		}
	} else {
		query, err := queryParams(s, in, bound)
		if err != nil {
			return nil, err
		}
		params = append(params, query...)
	}
	if len(params) > 0 {
		op["parameters"] = params
	}
	return op, nil
}

// fieldPath resolves a dotted field path in msg by proto names, each segment but
// the last naming a singular message field and the last a scalar.
func fieldPath(msg protoreflect.MessageDescriptor, path string) (protoreflect.FieldDescriptor, error) {
	segments := strings.Split(path, ".")
	var field protoreflect.FieldDescriptor
	for i, seg := range segments {
		field = msg.Fields().ByName(protoreflect.Name(seg))
		if field == nil {
			return nil, fmt.Errorf("names no field (%s has no %s)", msg.FullName(), seg)
		}
		if i < len(segments)-1 {
			if field.Message() == nil || field.IsList() || field.IsMap() {
				return nil, fmt.Errorf("passes through %s, which is not a singular message", seg)
			}
			msg = field.Message()
		}
	}
	if field.IsList() || field.IsMap() || (field.Message() != nil && !scalarWellKnown(field.Message().FullName())) {
		return nil, fmt.Errorf("names %s, which is not a scalar", field.FullName())
	}
	return field, nil
}

// queryParams states each field of msg the path does not bind as a query
// parameter, a message field by the dotted names of its own fields. A field the
// platform stamps from the proved caller is no parameter: a value sent is
// replaced. A field no query parameter can carry (a map, a list of messages) is
// refused, because a document leaving it out describes a call that cannot send it.
func queryParams(s *schemas, msg protoreflect.MessageDescriptor, bound map[string]bool) ([]any, error) {
	var out []any
	var refused []string
	var walk func(m protoreflect.MessageDescriptor, prefix string, depth int)
	walk = func(m protoreflect.MessageDescriptor, prefix string, depth int) {
		fields := m.Fields()
		for i := 0; i < fields.Len(); i++ {
			f := fields.Get(i)
			name := prefix + string(f.Name())
			if (prefix == "" && bound[string(f.Name())]) || callerPart(f) != options.CallerIdentity_CALLER_IDENTITY_UNSPECIFIED {
				continue
			}
			switch {
			case f.IsMap():
				refused = append(refused, name+" (a map)")
			case f.Message() != nil && !scalarWellKnown(f.Message().FullName()):
				if f.IsList() || depth >= 3 {
					refused = append(refused, name+" (a message list or a message nested past three levels)")
					continue
				}
				walk(f.Message(), name+".", depth+1)
			case f.IsList():
				out = append(out, map[string]any{
					"name": name, "in": "query", "explode": true,
					"schema": map[string]any{"type": "array", "items": s.scalar(f)},
				})
			default:
				out = append(out, map[string]any{"name": name, "in": "query", "schema": s.scalar(f)})
			}
		}
	}
	walk(msg, "", 0)
	if len(refused) > 0 {
		return nil, fmt.Errorf("a rule with no body carries %s's fields as query parameters, and %s cannot be one",
			msg.FullName(), strings.Join(refused, ", "))
	}
	return out, nil
}

// callerPart is f's (contracts.options.v1.caller), UNSPECIFIED when it carries none.
func callerPart(f protoreflect.FieldDescriptor) options.CallerIdentity {
	opts, ok := f.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return options.CallerIdentity_CALLER_IDENTITY_UNSPECIFIED
	}
	part, _ := proto.GetExtension(opts, options.E_Caller).(options.CallerIdentity)
	return part
}
