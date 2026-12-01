/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

package protobuf

import (
	"testing"

	options "github.com/bbmumford/contracts/options"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// TestAccessGrantServiceIsMeshOnlyAndDeclaresTheOneCheck pins what the serving host
// and the dialling gate hosts both read from the descriptor: AccessGrantService
// carries (contracts.options.v1.internal), which library endpoint's contract reader
// turns into a mesh-only handler, so no HTTP mount answers the check; and it
// declares exactly ResolveAccessGrant over the request and response messages
// below, because that reader finds a handler's method by its operation name among
// the methods taking its request.
func TestAccessGrantServiceIsMeshOnlyAndDeclaresTheOneCheck(t *testing.T) {
	s := File_contracts_accessgrant_v1_accessgrant_proto.Services().ByName("AccessGrantService")
	if s == nil {
		t.Fatal("AccessGrantService is not declared")
	}
	internal, _ := proto.GetExtension(s.Options(), options.E_Internal).(bool)
	if !internal {
		t.Error("AccessGrantService is not marked (contracts.options.v1.internal), so the contract reader leaves its handler reachable over HTTP")
	}
	if s.Methods().Len() != 1 {
		t.Fatalf("AccessGrantService declares %d methods, want the one check", s.Methods().Len())
	}
	m := s.Methods().Get(0)
	if m.Name() != "ResolveAccessGrant" {
		t.Errorf("the method is %s, want ResolveAccessGrant", m.Name())
	}
	if m.Input().FullName() != (&ResolveAccessGrantRequest{}).ProtoReflect().Descriptor().FullName() {
		t.Errorf("ResolveAccessGrant takes %s, want ResolveAccessGrantRequest", m.Input().FullName())
	}
	if m.Output().FullName() != (&ResolveAccessGrantResponse{}).ProtoReflect().Descriptor().FullName() {
		t.Errorf("ResolveAccessGrant answers %s, want ResolveAccessGrantResponse", m.Output().FullName())
	}
	if m.IsStreamingClient() || m.IsStreamingServer() {
		t.Error("ResolveAccessGrant streams; the gate asks one question and reads one answer")
	}
}

// TestTheAccessGrantMessagesCarryTheirFieldsUnstamped pins the wire fields by name,
// number and kind: partitionId 1 and surfaceKey 2 as strings, admitted 1 as a bool,
// so an unset answer is false and admits no one. partitionId carries no
// (contracts.options.v1.caller) stamp: the caller is a control-plane service, and a
// stamp would overwrite the partition asked about with the caller's own.
func TestTheAccessGrantMessagesCarryTheirFieldsUnstamped(t *testing.T) {
	want := []struct {
		msg    protoreflect.MessageDescriptor
		name   protoreflect.Name
		number protoreflect.FieldNumber
		kind   protoreflect.Kind
	}{
		{(&ResolveAccessGrantRequest{}).ProtoReflect().Descriptor(), "partitionId", 1, protoreflect.StringKind},
		{(&ResolveAccessGrantRequest{}).ProtoReflect().Descriptor(), "surfaceKey", 2, protoreflect.StringKind},
		{(&ResolveAccessGrantResponse{}).ProtoReflect().Descriptor(), "admitted", 1, protoreflect.BoolKind},
	}
	for _, w := range want {
		f := w.msg.Fields().ByName(w.name)
		if f == nil {
			t.Errorf("%s has no field %s", w.msg.Name(), w.name)
			continue
		}
		if f.Number() != w.number || f.Kind() != w.kind || f.Cardinality() != protoreflect.Optional {
			t.Errorf("%s.%s is %d %v %v, want %d %v singular", w.msg.Name(), w.name, f.Number(), f.Kind(), f.Cardinality(), w.number, w.kind)
		}
		if stamp, _ := proto.GetExtension(f.Options(), options.E_Caller).(options.CallerIdentity); stamp != options.CallerIdentity_CALLER_IDENTITY_UNSPECIFIED {
			t.Errorf("%s.%s carries the caller stamp %v", w.msg.Name(), w.name, stamp)
		}
	}
	if n := (&ResolveAccessGrantRequest{}).ProtoReflect().Descriptor().Fields().Len(); n != 2 {
		t.Errorf("ResolveAccessGrantRequest has %d fields, want partitionId and surfaceKey", n)
	}
	if n := (&ResolveAccessGrantResponse{}).ProtoReflect().Descriptor().Fields().Len(); n != 1 {
		t.Errorf("ResolveAccessGrantResponse has %d fields, want admitted", n)
	}
	if (&ResolveAccessGrantResponse{}).GetAdmitted() {
		t.Error("an unset answer admits")
	}
}
