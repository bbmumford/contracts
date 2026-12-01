/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

package protobuf

import (
	"strings"
	"testing"
)

// TestTheAccessGrantContractIsTheOrbtrAccessGrantPackage holds the contract's proto
// package to the name of the domain its operation is registered under: library
// accessgrant serves orbtr.accessgrant.ResolveAccessGrant, so every message carries
// orbtr.accessgrant.v1 and the operation name and the package name read the same word.
func TestTheAccessGrantContractIsTheOrbtrAccessGrantPackage(t *testing.T) {
	fd := File_contracts_accessgrant_v1_accessgrant_proto
	if fd.Package() != "orbtr.accessgrant.v1" || fd.Path() != "contracts/accessgrant/v1/accessgrant.proto" {
		t.Errorf("the file is %s at %s, want orbtr.accessgrant.v1 at contracts/accessgrant/v1/accessgrant.proto", fd.Package(), fd.Path())
	}
	msgs := fd.Messages()
	if msgs.Len() == 0 {
		t.Fatal("the file declares no message")
	}
	for i := 0; i < msgs.Len(); i++ {
		if name := string(msgs.Get(i).FullName()); !strings.HasPrefix(name, "orbtr.accessgrant.v1.") {
			t.Errorf("message %s is outside orbtr.accessgrant.v1", name)
		}
	}
}
