/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

package openapi

import (
	"github.com/bbmumford/contracts/options"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// schemas holds the component schemas a document defines, one per message and
// enum an operation reaches, keyed by full name.
type schemas struct {
	defs map[string]any
}

func newSchemas() *schemas { return &schemas{defs: map[string]any{}} }

// ref is the schema of a value of msg: a well-known type's protojson form inline,
// any other message by reference to its component, defined on first use.
func (s *schemas) ref(msg protoreflect.MessageDescriptor) map[string]any {
	if schema, ok := wellKnown(msg.FullName()); ok {
		return schema
	}
	name := string(msg.FullName())
	if _, defined := s.defs[name]; !defined {
		// Defined before its fields are walked, so a message reaching itself
		// takes the reference rather than recursing.
		s.defs[name] = map[string]any{}
		s.defs[name] = s.object(msg)
	}
	return map[string]any{"$ref": "#/components/schemas/" + name}
}

// object is msg's component: each field under its protojson name. A field the
// platform stamps from the proved caller carries x-orbtr-caller, the part it
// carries, so a client generated from the document knows a value it sends there
// is replaced.
func (s *schemas) object(msg protoreflect.MessageDescriptor) map[string]any {
	props := map[string]any{}
	fields := msg.Fields()
	for i := 0; i < fields.Len(); i++ {
		f := fields.Get(i)
		schema := s.field(f)
		if part := callerPart(f); part != options.CallerIdentity_CALLER_IDENTITY_UNSPECIFIED {
			// A $ref may carry siblings in OpenAPI 3.1, so a referenced field keeps
			// its reference beside the mark.
			marked := map[string]any{"x-orbtr-caller": part.String()}
			for k, v := range schema {
				marked[k] = v
			}
			schema = marked
		}
		props[f.JSONName()] = schema
	}
	out := map[string]any{"type": "object"}
	if len(props) > 0 {
		out["properties"] = props
	}
	return out
}

// field is f's schema with its cardinality: a map as an object of its values, a
// list as an array of its elements.
func (s *schemas) field(f protoreflect.FieldDescriptor) map[string]any {
	switch {
	case f.IsMap():
		return map[string]any{"type": "object", "additionalProperties": s.scalar(f.MapValue())}
	case f.IsList():
		return map[string]any{"type": "array", "items": s.scalar(f)}
	default:
		return s.scalar(f)
	}
}

// scalar is the schema of one value of f, whatever its cardinality.
func (s *schemas) scalar(f protoreflect.FieldDescriptor) map[string]any {
	switch f.Kind() {
	case protoreflect.MessageKind, protoreflect.GroupKind:
		return s.ref(f.Message())
	case protoreflect.EnumKind:
		return s.enum(f.Enum())
	default:
		return kindSchema(f.Kind())
	}
}

// enum references e's component, the value names protojson writes.
func (s *schemas) enum(e protoreflect.EnumDescriptor) map[string]any {
	if e.FullName() == "google.protobuf.NullValue" {
		return map[string]any{"type": "null"}
	}
	name := string(e.FullName())
	if _, defined := s.defs[name]; !defined {
		values := e.Values()
		names := make([]string, values.Len())
		for i := range names {
			names[i] = string(values.Get(i).Name())
		}
		s.defs[name] = map[string]any{"type": "string", "enum": names}
	}
	return map[string]any{"$ref": "#/components/schemas/" + name}
}

// kindSchema is a scalar kind's protojson form: 64-bit integers are strings,
// bytes are base64.
func kindSchema(k protoreflect.Kind) map[string]any {
	switch k {
	case protoreflect.BoolKind:
		return map[string]any{"type": "boolean"}
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		return map[string]any{"type": "integer", "format": "int32"}
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		return map[string]any{"type": "integer", "format": "uint32"}
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		return map[string]any{"type": "string", "format": "int64"}
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return map[string]any{"type": "string", "format": "uint64"}
	case protoreflect.FloatKind:
		return map[string]any{"type": "number", "format": "float"}
	case protoreflect.DoubleKind:
		return map[string]any{"type": "number", "format": "double"}
	case protoreflect.BytesKind:
		return map[string]any{"type": "string", "contentEncoding": "base64"}
	default:
		return map[string]any{"type": "string"}
	}
}

// scalarWellKnown reports whether a well-known message's protojson form is one
// scalar value, so a path or query parameter can carry it.
func scalarWellKnown(name protoreflect.FullName) bool {
	switch name {
	case "google.protobuf.Timestamp", "google.protobuf.Duration", "google.protobuf.FieldMask",
		"google.protobuf.StringValue", "google.protobuf.BoolValue", "google.protobuf.BytesValue",
		"google.protobuf.Int32Value", "google.protobuf.UInt32Value", "google.protobuf.Int64Value",
		"google.protobuf.UInt64Value", "google.protobuf.FloatValue", "google.protobuf.DoubleValue":
		return true
	}
	return false
}

// wellKnown is a well-known message's protojson form.
func wellKnown(name protoreflect.FullName) (map[string]any, bool) {
	nullable := func(t string, extra ...string) map[string]any {
		out := map[string]any{"type": []string{t, "null"}}
		if len(extra) == 2 {
			out[extra[0]] = extra[1]
		}
		return out
	}
	switch name {
	case "google.protobuf.Timestamp":
		return map[string]any{"type": "string", "format": "date-time"}, true
	case "google.protobuf.Duration":
		return map[string]any{"type": "string", "pattern": `^-?[0-9]+(\.[0-9]{1,9})?s$`}, true
	case "google.protobuf.FieldMask":
		return map[string]any{"type": "string"}, true
	case "google.protobuf.Empty":
		return map[string]any{"type": "object"}, true
	case "google.protobuf.Struct":
		return map[string]any{"type": "object", "additionalProperties": true}, true
	case "google.protobuf.Value":
		return map[string]any{}, true
	case "google.protobuf.ListValue":
		return map[string]any{"type": "array", "items": map[string]any{}}, true
	case "google.protobuf.Any":
		return map[string]any{
			"type":                 "object",
			"properties":           map[string]any{"@type": map[string]any{"type": "string"}},
			"required":             []string{"@type"},
			"additionalProperties": true,
		}, true
	case "google.protobuf.StringValue":
		return nullable("string"), true
	case "google.protobuf.BoolValue":
		return nullable("boolean"), true
	case "google.protobuf.BytesValue":
		return nullable("string", "contentEncoding", "base64"), true
	case "google.protobuf.Int32Value":
		return nullable("integer", "format", "int32"), true
	case "google.protobuf.UInt32Value":
		return nullable("integer", "format", "uint32"), true
	case "google.protobuf.Int64Value":
		return nullable("string", "format", "int64"), true
	case "google.protobuf.UInt64Value":
		return nullable("string", "format", "uint64"), true
	case "google.protobuf.FloatValue":
		return nullable("number", "format", "float"), true
	case "google.protobuf.DoubleValue":
		return nullable("number", "format", "double"), true
	}
	return nil, false
}
