/*
 * Copyright (c) 2026 Brandon Miller-Mumford. Licensed under the MIT License; see LICENSE.
 */

package protobuf

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// The contract of orbtr.device.CheckDeviceAccess, held to what its two sides
// rely on: the serving device domain registers the request and response types
// this package generates on its per-partition registry, and the tool router's
// composition dials the operation with them under the caller's own seal.

func TestTheAccessRequestNamesDevicesTargetsTheOperationItsBodyAndNoPartition(t *testing.T) {
	md := (&CheckDeviceAccessRequest{}).ProtoReflect().Descriptor()
	if md.FullName() != "orbtr.device.v1.CheckDeviceAccessRequest" {
		t.Fatalf("request is %s, want orbtr.device.v1.CheckDeviceAccessRequest", md.FullName())
	}
	if md.Fields().Len() != 4 {
		t.Fatalf("the request has %d fields, want deviceIds, operation, targetExpressions and body: the caller's seal is its partition", md.Fields().Len())
	}
	f := md.Fields().ByName("deviceIds")
	if f == nil || f.Number() != 1 || f.Kind() != protoreflect.StringKind || f.Cardinality() != protoreflect.Repeated {
		t.Fatalf("deviceIds = %v, want repeated string deviceIds = 1", f)
	}
	if f.JSONName() != "deviceIds" {
		t.Fatalf("deviceIds travels as %q in JSON, want its own name", f.JSONName())
	}
	op := md.Fields().ByName("operation")
	if op == nil || op.Number() != 2 || op.Kind() != protoreflect.StringKind || op.Cardinality() == protoreflect.Repeated {
		t.Fatalf("operation = %v, want string operation = 2", op)
	}
	if op.JSONName() != "operation" {
		t.Fatalf("operation travels as %q in JSON, want its own name", op.JSONName())
	}
	te := md.Fields().ByName("targetExpressions")
	if te == nil || te.Number() != 3 || te.Kind() != protoreflect.StringKind || te.Cardinality() != protoreflect.Repeated {
		t.Fatalf("targetExpressions = %v, want repeated string targetExpressions = 3", te)
	}
	if te.JSONName() != "targetExpressions" {
		t.Fatalf("targetExpressions travels as %q in JSON, want its own name", te.JSONName())
	}
	b := md.Fields().ByName("body")
	if b == nil || b.Number() != 4 || b.Kind() != protoreflect.BytesKind || b.Cardinality() == protoreflect.Repeated {
		t.Fatalf("body = %v, want bytes body = 4", b)
	}
	for i := 0; i < md.Fields().Len(); i++ {
		if name := string(md.Fields().Get(i).Name()); axisField.MatchString(name) || strings.Contains(strings.ToLower(name), "partition") {
			t.Fatalf("the request carries %s, an axis the caller's seal already answers", name)
		}
	}
	req := &CheckDeviceAccessRequest{DeviceIds: []string{"dev_a", "dev_b"}, Operation: "orbtr.device.GetDevice"}
	got := req.GetDeviceIds()
	if len(got) != 2 || got[0] != "dev_a" || got[1] != "dev_b" {
		t.Fatalf("GetDeviceIds = %v, want the ids in order", got)
	}
	if req.GetOperation() != "orbtr.device.GetDevice" {
		t.Fatalf("GetOperation = %q, want the operation the call carries out", req.GetOperation())
	}
	req.TargetExpressions = []string{"group:designers", "dev_c"}
	if te := req.GetTargetExpressions(); len(te) != 2 || te[0] != "group:designers" || te[1] != "dev_c" {
		t.Fatalf("GetTargetExpressions = %v, want the expressions in order", te)
	}
	req.Body = []byte{0x0a, 0x01, 'x'}
	if got := req.GetBody(); len(got) != 3 || got[2] != 'x' {
		t.Fatalf("GetBody = %v, want the body as sent", got)
	}
}

func TestTheAccessResponseIsEmpty(t *testing.T) {
	md := (&CheckDeviceAccessResponse{}).ProtoReflect().Descriptor()
	if md.FullName() != "orbtr.device.v1.CheckDeviceAccessResponse" || md.Fields().Len() != 0 {
		t.Fatalf("response is %s with %d fields, want the empty orbtr.device.v1.CheckDeviceAccessResponse", md.FullName(), md.Fields().Len())
	}
}

func TestCheckDeviceAccessIsAUnaryOperationOfTheDeviceService(t *testing.T) {
	s := File_contracts_device_v1_device_proto.Services().ByName("DeviceService")
	if s == nil {
		t.Fatal("DeviceService is not declared")
	}
	md := s.Methods().ByName("CheckDeviceAccess")
	if md == nil {
		t.Fatal("DeviceService.CheckDeviceAccess is not declared")
	}
	if md.Input().FullName() != "orbtr.device.v1.CheckDeviceAccessRequest" ||
		md.Output().FullName() != "orbtr.device.v1.CheckDeviceAccessResponse" {
		t.Errorf("CheckDeviceAccess takes %s and answers %s, want its own request and response",
			md.Input().FullName(), md.Output().FullName())
	}
	if md.IsStreamingClient() || md.IsStreamingServer() {
		t.Errorf("CheckDeviceAccess streams (client %v, server %v); a tool call asks once before it dispatches",
			md.IsStreamingClient(), md.IsStreamingServer())
	}
}

func TestTheAccessCommentsStateWhoAsksAndWhatIsHeld(t *testing.T) {
	src := readSource(t, deviceProto)
	for _, c := range []struct {
		open, decl string
		want       []string
	}{
		{"", `^service DeviceService \{`, []string{
			"caller's own partition", "per-partition registry", "sealed partition and subject"}},
		{"service DeviceService {", `^rpc CheckDeviceAccess\(`, []string{
			"composes the tool router", "before a tool call", "sealed principal", "orbtr:device.read",
			"the capability the named operation needs", "declared read-only", "orbtr:device.write",
			"does not declare", "orbtr.job.ResolveTargets", "resolves to no device",
			"decoded by the request message", "does not decode", "device group scope",
			"refuses the whole call", "an empty list refuses"}},
		{"", `^message CheckDeviceAccessRequest \{`, []string{"carries no partition"}},
		{"message CheckDeviceAccessRequest {", `^repeated string deviceIds = 1;`, []string{"sealed partition"}},
		{"message CheckDeviceAccessRequest {", `^string operation = 2;`, []string{"FQN", "declared effect", "never from its name"}},
		{"message CheckDeviceAccessRequest {", `^repeated string targetExpressions = 3;`, []string{"targetExpression", "job service", "as the caller"}},
		{"message CheckDeviceAccessRequest {", `^bytes body = 4;`, []string{"binary (protobuf) body", "request message"}},
		{"", `^message CheckDeviceAccessResponse \{\}`, []string{"empty", "refusal is the call's error"}},
	} {
		got := commentAbove(t, src, c.open, c.decl)
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s %s: the comment does not state %q:\n%s", c.open, c.decl, w, got)
			}
		}
	}
}
