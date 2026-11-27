package openapi

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bbmumford/contracts/options"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TestTheCommittedDocumentIsWhatGenerationGives holds contracts.openapi.json to
// what cmd/openapi writes from the contracts this module compiles, so a contract
// change that moves a route or a message lands with its document.
func TestTheCommittedDocumentIsWhatGenerationGives(t *testing.T) {
	committed, err := os.ReadFile("contracts.openapi.json")
	if err != nil {
		t.Fatalf("reading the committed document: %v", err)
	}
	generated, _, err := Document(ContractsInfo, Contracts())
	if err != nil {
		t.Fatalf("generating: %v", err)
	}
	if !bytes.Equal(committed, generated) {
		t.Fatal("contracts.openapi.json is not what generation gives: run go run ./cmd/openapi from the module root")
	}
}

// TestEveryContractProtoIsLinked refuses a proto under protobuf/ whose Go
// package contracts.go does not import, which Contracts would leave out.
func TestEveryContractProtoIsLinked(t *testing.T) {
	root := filepath.Join("..", "protobuf")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".proto") {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if _, err := protoregistry.GlobalFiles.FindFileByPath(filepath.ToSlash(rel)); err != nil {
			t.Errorf("%s is linked by no import in contracts.go", filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// fixture builds one proto file, package fixture.v1, holding messages and a
// service S whose methods carry the given rules.
type fixtureMethod struct {
	name, in, out string
	rule          *annotations.HttpRule
}

func fixture(t *testing.T, msgs []*descriptorpb.DescriptorProto, methods ...fixtureMethod) protoreflect.FileDescriptor {
	t.Helper()
	svc := &descriptorpb.ServiceDescriptorProto{Name: proto.String("S")}
	for _, m := range methods {
		opts := &descriptorpb.MethodOptions{}
		if m.rule != nil {
			proto.SetExtension(opts, annotations.E_Http, m.rule)
		} else {
			// A method with options but no rule, as a rate-limited RPC with no
			// route is.
			opts.Deprecated = proto.Bool(true)
		}
		svc.Method = append(svc.Method, &descriptorpb.MethodDescriptorProto{
			Name: proto.String(m.name), InputType: proto.String(".fixture.v1." + m.in),
			OutputType: proto.String(".fixture.v1." + m.out), Options: opts,
		})
	}
	fd, err := protodesc.NewFile(&descriptorpb.FileDescriptorProto{
		Name:        proto.String("fixture/v1/fixture.proto"),
		Package:     proto.String("fixture.v1"),
		Syntax:      proto.String("proto3"),
		Dependency:  []string{"google/protobuf/timestamp.proto"},
		MessageType: msgs,
		EnumType: []*descriptorpb.EnumDescriptorProto{{
			Name:  proto.String("Colour"),
			Value: []*descriptorpb.EnumValueDescriptorProto{{Name: proto.String("COLOUR_UNSPECIFIED"), Number: proto.Int32(0)}, {Name: proto.String("COLOUR_RED"), Number: proto.Int32(1)}},
		}},
		Service: []*descriptorpb.ServiceDescriptorProto{svc},
	}, protoregistry.GlobalFiles)
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	return fd
}

func field(name string, num int32, typ descriptorpb.FieldDescriptorProto_Type, typeName string, repeated bool) *descriptorpb.FieldDescriptorProto {
	label := descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL
	if repeated {
		label = descriptorpb.FieldDescriptorProto_LABEL_REPEATED
	}
	f := &descriptorpb.FieldDescriptorProto{Name: proto.String(name), JsonName: proto.String(name), Number: proto.Int32(num), Type: typ.Enum(), Label: label.Enum()}
	if typeName != "" {
		f.TypeName = proto.String(typeName)
	}
	return f
}

var (
	tString  = descriptorpb.FieldDescriptorProto_TYPE_STRING
	tInt64   = descriptorpb.FieldDescriptorProto_TYPE_INT64
	tEnum    = descriptorpb.FieldDescriptorProto_TYPE_ENUM
	tMessage = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE
)

// item is a request with an id, a count, a colour, labels and a creation time,
// and a reply of the same shape.
func itemMessages() []*descriptorpb.DescriptorProto {
	fields := []*descriptorpb.FieldDescriptorProto{
		field("itemId", 1, tString, "", false),
		field("count", 2, tInt64, "", false),
		field("colour", 3, tEnum, ".fixture.v1.Colour", false),
		field("labels", 4, tString, "", true),
		field("createdAt", 5, tMessage, ".google.protobuf.Timestamp", false),
	}
	return []*descriptorpb.DescriptorProto{
		{Name: proto.String("Item"), Field: fields},
		{Name: proto.String("Reply"), Field: []*descriptorpb.FieldDescriptorProto{field("item", 1, tMessage, ".fixture.v1.Item", false)}},
	}
}

func generate(t *testing.T, fd protoreflect.FileDescriptor) map[string]any {
	t.Helper()
	b, _, err := Document(Info{Title: "fixture", Version: "v1"}, []protoreflect.FileDescriptor{fd})
	if err != nil {
		t.Fatalf("Document: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("the document is not JSON: %v", err)
	}
	return doc
}

func dig(t *testing.T, v any, path ...string) any {
	t.Helper()
	for _, p := range path {
		m, ok := v.(map[string]any)
		if !ok {
			t.Fatalf("at %q: not an object in %v", p, path)
		}
		v = m[p]
	}
	return v
}

func paramNames(t *testing.T, op any, in string) []string {
	var out []string
	list, _ := dig(t, op, "parameters").([]any)
	for _, p := range list {
		pm := p.(map[string]any)
		if pm["in"] == in {
			out = append(out, pm["name"].(string))
		}
	}
	return out
}

func TestAGetBindsItsPathAndCarriesTheRestAsQuery(t *testing.T) {
	_ = timestamppb.Now // links google/protobuf/timestamp.proto into the registry the fixture resolves against
	fd := fixture(t, itemMessages(), fixtureMethod{"GetItem", "Item", "Reply",
		&annotations.HttpRule{Pattern: &annotations.HttpRule_Get{Get: "/items/{itemId}"}}})
	op := dig(t, generate(t, fd), "paths", "/items/{itemId}", "get")
	if got := paramNames(t, op, "path"); len(got) != 1 || got[0] != "itemId" {
		t.Errorf("path parameters = %v, want [itemId]", got)
	}
	if got := strings.Join(paramNames(t, op, "query"), ","); got != "count,colour,labels,createdAt" {
		t.Errorf("query parameters = %s, want the request's unbound fields", got)
	}
	if dig(t, op, "requestBody") != nil {
		t.Error("a rule with no body has a request body")
	}
	if got := dig(t, op, "operationId"); got != "S_GetItem" {
		t.Errorf("operationId = %v", got)
	}
}

func TestABodyStarPostsTheRequestMessage(t *testing.T) {
	fd := fixture(t, itemMessages(), fixtureMethod{"PutItem", "Item", "Reply",
		&annotations.HttpRule{Pattern: &annotations.HttpRule_Post{Post: "/items"}, Body: "*"}})
	doc := generate(t, fd)
	op := dig(t, doc, "paths", "/items", "post")
	ref := dig(t, op, "requestBody", "content", "application/json", "schema", "$ref")
	if ref != "#/components/schemas/fixture.v1.Item" {
		t.Errorf("request body schema = %v, want the Item component", ref)
	}
	if got := paramNames(t, op, "query"); len(got) != 0 {
		t.Errorf("a body rule carries query parameters %v", got)
	}
	reply := dig(t, op, "responses", "200", "content", "application/json", "schema", "$ref")
	if reply != "#/components/schemas/fixture.v1.Reply" {
		t.Errorf("200 schema = %v", reply)
	}
}

func TestFieldsTakeTheirProtojsonForm(t *testing.T) {
	fd := fixture(t, itemMessages(), fixtureMethod{"PutItem", "Item", "Reply",
		&annotations.HttpRule{Pattern: &annotations.HttpRule_Post{Post: "/items"}, Body: "*"}})
	props := dig(t, generate(t, fd), "components", "schemas", "fixture.v1.Item", "properties")
	if got := dig(t, props, "count", "type"); got != "string" {
		t.Errorf("an int64 is %v, want string as protojson writes it", got)
	}
	if got := dig(t, props, "colour", "$ref"); got != "#/components/schemas/fixture.v1.Colour" {
		t.Errorf("an enum is %v", got)
	}
	if got := dig(t, props, "labels", "type"); got != "array" {
		t.Errorf("a repeated field is %v", got)
	}
	if got := dig(t, props, "createdAt", "format"); got != "date-time" {
		t.Errorf("a Timestamp is %v, want an RFC 3339 string", got)
	}
}

// leftOut returns the reasons Document gives for the rules it left out of fd's
// document, by method name, and checks the document lists the same ones.
func leftOut(t *testing.T, fd protoreflect.FileDescriptor) map[string]string {
	t.Helper()
	b, unstated, err := Document(Info{Title: "fixture", Version: "v1"}, []protoreflect.FileDescriptor{fd})
	if err != nil {
		t.Fatalf("Document: %v", err)
	}
	var doc struct {
		Unstated []Unstated `json:"x-orbtr-unstated"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("the document is not JSON: %v", err)
	}
	if len(doc.Unstated) != len(unstated) {
		t.Errorf("the document lists %d left-out rules, Document returned %d", len(doc.Unstated), len(unstated))
	}
	out := map[string]string{}
	for _, u := range unstated {
		out[u.Method] = u.Reason
	}
	return out
}

func TestAPathVariableNamingNoFieldIsLeftOutAndListed(t *testing.T) {
	fd := fixture(t, itemMessages(),
		fixtureMethod{"GetItem", "Item", "Reply", &annotations.HttpRule{Pattern: &annotations.HttpRule_Get{Get: "/items/{itemID}"}}},
		fixtureMethod{"PutItem", "Item", "Reply", &annotations.HttpRule{Pattern: &annotations.HttpRule_Post{Post: "/items"}, Body: "*"}})
	reasons := leftOut(t, fd)
	if !strings.Contains(reasons["fixture.v1.S.GetItem"], "{itemID}") {
		t.Errorf("left out = %v, want GetItem's stale variable", reasons)
	}
	paths := dig(t, generate(t, fd), "paths").(map[string]any)
	if _, ok := paths["/items/{itemID}"]; ok || len(paths) != 1 {
		t.Errorf("paths = %v, want only the stated PutItem", paths)
	}
}

// callerItem is itemMessages with Item's itemId stamped from the proved caller's
// partition.
func callerItem() []*descriptorpb.DescriptorProto {
	msgs := itemMessages()
	opts := &descriptorpb.FieldOptions{}
	proto.SetExtension(opts, options.E_Caller, options.CallerIdentity_CALLER_PARTITION)
	msgs[0].Field[0].Options = opts
	return msgs
}

func TestAPathVariableBindingACallerFieldIsLeftOut(t *testing.T) {
	fd := fixture(t, callerItem(), fixtureMethod{"GetItem", "Item", "Reply",
		&annotations.HttpRule{Pattern: &annotations.HttpRule_Get{Get: "/items/{itemId}"}}})
	if reason := leftOut(t, fd)["fixture.v1.S.GetItem"]; !strings.Contains(reason, "CALLER_PARTITION") {
		t.Errorf("reason = %q, want the caller-stamped variable named", reason)
	}
}

func TestACallerFieldIsNoQueryParameterAndIsMarked(t *testing.T) {
	fd := fixture(t, callerItem(), fixtureMethod{"ListItems", "Item", "Reply",
		&annotations.HttpRule{Pattern: &annotations.HttpRule_Get{Get: "/items"}}})
	doc := generate(t, fd)
	for _, name := range paramNames(t, dig(t, doc, "paths", "/items", "get"), "query") {
		if name == "itemId" {
			t.Error("the caller-stamped itemId is offered as a query parameter")
		}
	}
	if got := dig(t, doc, "components", "schemas", "fixture.v1.Item", "properties", "itemId", "x-orbtr-caller"); got != "CALLER_PARTITION" {
		t.Errorf("itemId's x-orbtr-caller = %v, want CALLER_PARTITION", got)
	}
}

func TestAHeadRuleIsAHeadOperationWithNoContent(t *testing.T) {
	fd := fixture(t, itemMessages(), fixtureMethod{"Probe", "Item", "Reply",
		&annotations.HttpRule{Pattern: &annotations.HttpRule_Custom{Custom: &annotations.CustomHttpPattern{Kind: "HEAD", Path: "/items"}}}})
	op := dig(t, generate(t, fd), "paths", "/items", "head")
	if op == nil {
		t.Fatal("no head operation")
	}
	if dig(t, op, "responses", "200", "content") != nil {
		t.Error("a HEAD answer carries content")
	}
}

func TestTwoMethodsOnOneRouteAreRefused(t *testing.T) {
	rule := func() *annotations.HttpRule {
		return &annotations.HttpRule{Pattern: &annotations.HttpRule_Post{Post: "/items"}, Body: "*"}
	}
	fd := fixture(t, itemMessages(),
		fixtureMethod{"PutItem", "Item", "Reply", rule()},
		fixtureMethod{"SaveItem", "Item", "Reply", rule()})
	_, _, err := Document(Info{}, []protoreflect.FileDescriptor{fd})
	if err == nil || !strings.Contains(err.Error(), "POST /items") {
		t.Fatalf("Document = %v, want the shared route refused", err)
	}
}

func TestAVerbOpenAPIHasNoOperationForIsLeftOut(t *testing.T) {
	fd := fixture(t, itemMessages(), fixtureMethod{"Act", "Item", "Reply",
		&annotations.HttpRule{Pattern: &annotations.HttpRule_Custom{Custom: &annotations.CustomHttpPattern{Kind: "LINK", Path: "/items"}}}})
	if reason := leftOut(t, fd)["fixture.v1.S.Act"]; !strings.Contains(reason, "LINK") {
		t.Errorf("reason = %q, want the LINK verb named", reason)
	}
}

func TestAQueryFieldNoParameterCanCarryIsLeftOut(t *testing.T) {
	msgs := itemMessages()
	msgs[0].Field = append(msgs[0].Field, field("children", 6, tMessage, ".fixture.v1.Item", true))
	fd := fixture(t, msgs, fixtureMethod{"ListItems", "Item", "Reply",
		&annotations.HttpRule{Pattern: &annotations.HttpRule_Get{Get: "/items"}}})
	if reason := leftOut(t, fd)["fixture.v1.S.ListItems"]; !strings.Contains(reason, "children") {
		t.Errorf("reason = %q, want the message list named", reason)
	}
}

func TestAMethodWithNoRuleIsLeftOut(t *testing.T) {
	fd := fixture(t, itemMessages(),
		fixtureMethod{"Hidden", "Item", "Reply", nil},
		fixtureMethod{"PutItem", "Item", "Reply", &annotations.HttpRule{Pattern: &annotations.HttpRule_Post{Post: "/items"}, Body: "*"}})
	paths := dig(t, generate(t, fd), "paths").(map[string]any)
	if len(paths) != 1 {
		t.Errorf("paths = %v, want the one ruled method", paths)
	}
	if reasons := leftOut(t, fd); len(reasons) != 0 {
		t.Errorf("a method with no rule is listed as left out: %v", reasons)
	}
}

// TestEveryRulesPathVariableNamesAField reads every google.api.http rule of
// contracts' methods: each path variable names a field of the method's request,
// so a route a server mounts from the rule fills a field the handler reads.
func TestEveryRulesPathVariableNamesAField(t *testing.T) {
	for _, fd := range Contracts() {
		services := fd.Services()
		for i := 0; i < services.Len(); i++ {
			methods := services.Get(i).Methods()
			for j := 0; j < methods.Len(); j++ {
				m := methods.Get(j)
				rule := httpRule(m)
				if rule == nil {
					continue
				}
				_, path, err := pattern(rule)
				if err != nil {
					continue
				}
				for _, match := range pathParam.FindAllStringSubmatch(path, -1) {
					if _, err := fieldPath(m.Input(), match[1]); err != nil && strings.Contains(err.Error(), "names no field") {
						t.Errorf("%s: %s: {%s} %v", m.FullName(), path, match[1], err)
					}
				}
			}
		}
	}
}

// TestEveryContractRuleIsStated generates contracts' document: no rule is left
// out, so every route a server mounts from a rule is one the document states.
func TestEveryContractRuleIsStated(t *testing.T) {
	_, unstated, err := Document(ContractsInfo, Contracts())
	if err != nil {
		t.Fatalf("Document: %v", err)
	}
	for _, u := range unstated {
		t.Errorf("%s: %s", u.Method, u.Reason)
	}
}
