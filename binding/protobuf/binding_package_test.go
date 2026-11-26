/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

package protobuf

import (
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// TestTheBindingContractIsTheOrbtrBindingPackage holds the contract's proto
// package to the name of the domain that serves it: library domain/binding
// registers Bind, Unbind, ListBindings and Resolve as orbtr.binding.<Operation>,
// so every message and the service carry orbtr.binding.v1 and the operation name
// and the package name read the same word. The file stays at its import path,
// so the proto imports and the Go import path of this package do not move.
func TestTheBindingContractIsTheOrbtrBindingPackage(t *testing.T) {
	fd := File_contracts_binding_v1_binding_proto
	if fd.Package() != "orbtr.binding.v1" || fd.Path() != "contracts/binding/v1/binding.proto" {
		t.Errorf("the file is %s at %s, want orbtr.binding.v1 at contracts/binding/v1/binding.proto",
			fd.Package(), fd.Path())
	}
	s := fd.Services().ByName("BindingService")
	if s == nil {
		t.Fatal("BindingService is not declared")
	}
	if s.FullName() != "orbtr.binding.v1.BindingService" {
		t.Errorf("the service is %s, want orbtr.binding.v1.BindingService", s.FullName())
	}
	for _, op := range []string{"Bind", "Unbind", "ListBindings", "Resolve"} {
		md := s.Methods().ByName(protoreflect.Name(op))
		if md == nil {
			t.Errorf("BindingService.%s is not declared", op)
			continue
		}
		if md.Input().ParentFile() != fd || md.Output().ParentFile() != fd {
			t.Errorf("%s takes %s and answers %s, want both declared in this file", op, md.Input().FullName(), md.Output().FullName())
		}
		if got, want := string(md.Input().FullName()), "orbtr.binding.v1."+op+"Request"; got != want {
			t.Errorf("%s takes %s, want %s", op, got, want)
		}
	}
}
