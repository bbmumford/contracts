/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

package protobuf

import (
	"strings"
	"testing"
)

// TestTheDomainsContractIsTheOrbtrDomainsPackage holds the contract's proto package
// to the name of the domain whose operations carry its messages: library verifieddomains serves them as orbtr.domains.<Operation>, so every
// message carries orbtr.domains.v1 and the operation name and the package name read
// the same word. The file stays at its import path, so the proto imports and the
// Go import path of this package do not move.
func TestTheDomainsContractIsTheOrbtrDomainsPackage(t *testing.T) {
	fd := File_contracts_domains_v1_domains_proto
	if fd.Package() != "orbtr.domains.v1" || fd.Path() != "contracts/domains/v1/domains.proto" {
		t.Errorf("the file is %s at %s, want orbtr.domains.v1 at contracts/domains/v1/domains.proto", fd.Package(), fd.Path())
	}
	msgs := fd.Messages()
	if msgs.Len() == 0 {
		t.Fatal("the file declares no message")
	}
	for i := 0; i < msgs.Len(); i++ {
		if name := string(msgs.Get(i).FullName()); !strings.HasPrefix(name, "orbtr.domains.v1.") {
			t.Errorf("message %s is outside orbtr.domains.v1", name)
		}
	}
}
