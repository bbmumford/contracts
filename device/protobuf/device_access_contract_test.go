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

func TestTheAccessRequestNamesDevicesTargetsTheOperationItsBodyItsSourceAndNoPartition(t *testing.T) {
	md := (&CheckDeviceAccessRequest{}).ProtoReflect().Descriptor()
	if md.FullName() != "orbtr.device.v1.CheckDeviceAccessRequest" {
		t.Fatalf("request is %s, want orbtr.device.v1.CheckDeviceAccessRequest", md.FullName())
	}
	if md.Fields().Len() != 5 {
		t.Fatalf("the request has %d fields, want deviceIds, operation, targetExpressions, body and source: the caller's seal is its partition", md.Fields().Len())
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
	ds := md.Fields().ByName("source")
	if ds == nil || ds.Number() != 5 || ds.Kind() != protoreflect.MessageKind || ds.Cardinality() == protoreflect.Repeated ||
		ds.Message().FullName() != "orbtr.device.v1.DispatchSource" {
		t.Fatalf("source = %v, want orbtr.device.v1.DispatchSource source = 5", ds)
	}
	if ds.JSONName() != "source" {
		t.Fatalf("source travels as %q in JSON, want its own name", ds.JSONName())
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
	if req.GetSource() != nil {
		t.Fatalf("GetSource = %v on a request naming none, want nil: the subject leg judges it", req.GetSource())
	}
	req.Source = &DispatchSource{Kind: DispatchSourceKind_DISPATCH_SOURCE_KIND_RUN, Id: "run_1"}
	if s := req.GetSource(); s.GetKind() != DispatchSourceKind_DISPATCH_SOURCE_KIND_RUN || s.GetId() != "run_1" {
		t.Fatalf("GetSource = %v, want the run named", s)
	}
}

// A source is a reference only: the serving endpoint reads the holder, the
// requester and the acting assistant from server rows, so a field beyond the
// kind, the id and a turn's own id would be a value the caller writes and the
// allowance leg would be asked to trust.
func TestADispatchSourceIsAKindAnIdAndATurnOnly(t *testing.T) {
	md := (&DispatchSource{}).ProtoReflect().Descriptor()
	if md.FullName() != "orbtr.device.v1.DispatchSource" || md.Fields().Len() != 3 {
		t.Fatalf("source is %s with %d fields, want orbtr.device.v1.DispatchSource with kind, id and turnId", md.FullName(), md.Fields().Len())
	}
	k := md.Fields().ByName("kind")
	if k == nil || k.Number() != 1 || k.Kind() != protoreflect.EnumKind || k.Enum().FullName() != "orbtr.device.v1.DispatchSourceKind" {
		t.Fatalf("kind = %v, want orbtr.device.v1.DispatchSourceKind kind = 1", k)
	}
	id := md.Fields().ByName("id")
	if id == nil || id.Number() != 2 || id.Kind() != protoreflect.StringKind || id.Cardinality() == protoreflect.Repeated {
		t.Fatalf("id = %v, want string id = 2", id)
	}
	turn := md.Fields().ByName("turnId")
	if turn == nil || turn.Number() != 3 || turn.Kind() != protoreflect.StringKind || turn.Cardinality() == protoreflect.Repeated || turn.JSONName() != "turnId" {
		t.Fatalf("turnId = %v, want string turnId = 3 under its own name", turn)
	}
	ev := k.Enum().Values()
	for n, want := range map[protoreflect.Name]protoreflect.EnumNumber{
		"DISPATCH_SOURCE_KIND_UNSPECIFIED": 0, "DISPATCH_SOURCE_KIND_TURN": 1, "DISPATCH_SOURCE_KIND_RUN": 2,
	} {
		if v := ev.ByName(n); v == nil || v.Number() != want {
			t.Errorf("%s = %v, want %d", n, v, want)
		}
	}
	if ev.Len() != 3 {
		t.Errorf("DispatchSourceKind has %d values, want unspecified, turn and run", ev.Len())
	}
}

// The caller records the job under the decision's authority and asks the
// consent it names, so the decision's fields are what the caller reads.
func TestTheAccessResponseCarriesOnlyTheAllowanceLegsDecision(t *testing.T) {
	md := (&CheckDeviceAccessResponse{}).ProtoReflect().Descriptor()
	if md.FullName() != "orbtr.device.v1.CheckDeviceAccessResponse" || md.Fields().Len() != 1 {
		t.Fatalf("response is %s with %d fields, want orbtr.device.v1.CheckDeviceAccessResponse with allowance alone", md.FullName(), md.Fields().Len())
	}
	a := md.Fields().ByName("allowance")
	if a == nil || a.Number() != 1 || a.Kind() != protoreflect.MessageKind || a.Cardinality() == protoreflect.Repeated ||
		a.Message().FullName() != "orbtr.device.v1.DeviceAllowanceDecision" {
		t.Fatalf("allowance = %v, want orbtr.device.v1.DeviceAllowanceDecision allowance = 1", a)
	}
	if a.JSONName() != "allowance" {
		t.Fatalf("allowance travels as %q in JSON, want its own name", a.JSONName())
	}
	if (&CheckDeviceAccessResponse{}).GetAllowance() != nil {
		t.Fatal("an empty response carries an allowance; the subject leg's admission answers none")
	}
	for _, m := range []struct {
		msg    protoreflect.MessageDescriptor
		fields []string
	}{
		{(&DeviceAllowanceDecision{}).ProtoReflect().Descriptor(), []string{
			"deviceId string", "rung int32", "authority message", "consent message"}},
		{(&DeviceAllowanceAuthority{}).ProtoReflect().Descriptor(), []string{
			"holderKind string", "holderId string", "revision int64", "actorSubject string",
			"consentingSubject string", "assistantId string", "approvalId string"}},
		{(&DeviceAllowanceConsent{}).ProtoReflect().Descriptor(), []string{
			"subject string", "perTask bool", "skill string", "computerUseLevel string", "rung int32", "approvalId string"}},
	} {
		if m.msg.Fields().Len() != len(m.fields) {
			t.Errorf("%s has %d fields, want %v", m.msg.FullName(), m.msg.Fields().Len(), m.fields)
		}
		for i, nk := range m.fields {
			name, kind, _ := strings.Cut(nk, " ")
			f := m.msg.Fields().ByName(protoreflect.Name(name))
			if f == nil || int(f.Number()) != i+1 || f.Kind().String() != kind || f.Cardinality() == protoreflect.Repeated || f.JSONName() != name {
				t.Errorf("%s.%s = %v, want the singular %s field %d under its own name", m.msg.FullName(), name, f, kind, i+1)
			}
		}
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
			"refuses the whole call", "an empty list refuses", "allowance leg alone",
			"never by what the caller holds itself", "cannot read refuses the call",
			"the subject leg admitted answers the empty response"}},
		{"", `^message CheckDeviceAccessRequest \{`, []string{"carries no partition"}},
		{"message CheckDeviceAccessRequest {", `^repeated string deviceIds = 1;`, []string{"sealed partition"}},
		{"message CheckDeviceAccessRequest {", `^string operation = 2;`, []string{"FQN", "declared effect", "never from its name"}},
		{"message CheckDeviceAccessRequest {", `^repeated string targetExpressions = 3;`, []string{"targetExpression", "job service", "as the caller"}},
		{"message CheckDeviceAccessRequest {", `^bytes body = 4;`, []string{"binary (protobuf) body", "request message"}},
		{"message CheckDeviceAccessRequest {", `^DispatchSource source = 5;`, []string{
			"turn's conversation", "flow run", "subject leg judges", "reference only", "server rows",
			"nothing the caller writes here decides who holds the allowance"}},
		{"", `^message DispatchSource \{`, []string{"kind and id"}},
		{"message DispatchSource {", `^string turnId = 3;`, []string{
			"acting assistant", "turn's own record", "A turn naming none, and a run naming one, refuses the call"}},
		{"", `^message CheckDeviceAccessResponse \{`, []string{
			"admits every device the request named", "refusal is the call's error", "allowance leg", "subject leg"}},
		{"", `^message DeviceAllowanceDecision \{`, []string{"records the job under authority", "asks the consent"}},
	} {
		got := commentAbove(t, src, c.open, c.decl)
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s %s: the comment does not state %q:\n%s", c.open, c.decl, w, got)
			}
		}
	}
}
