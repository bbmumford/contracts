/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

package options

import (
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// TestTheOptionsAreTheOnesThePlatformReads holds options.proto to the extensions
// something reads: rateLimit and internal, which library endpoint's contract
// reader writes onto each registered handler, and caller, which the session-tier
// injector stamps. Numbers 50105 and 50106 stay unassigned, because a descriptor
// built with a value under either would have it read as the new option's.
func TestTheOptionsAreTheOnesThePlatformReads(t *testing.T) {
	want := map[protoreflect.FieldNumber]protoreflect.FullName{
		50102: "contracts.options.v1.internal",
		50104: "contracts.options.v1.rateLimit",
		50107: "contracts.options.v1.caller",
	}
	got := map[protoreflect.FieldNumber]protoreflect.FullName{}
	exts := File_contracts_options_v1_options_proto.Extensions()
	for i := 0; i < exts.Len(); i++ {
		x := exts.Get(i)
		got[x.Number()] = x.FullName()
	}
	for n, name := range want {
		if got[n] != name {
			t.Errorf("extension %d is %q, want %s", n, got[n], name)
		}
	}
	for n, name := range got {
		if _, read := want[n]; !read {
			t.Errorf("extension %d (%s) is declared and nothing reads it", n, name)
		}
	}
	for _, n := range []protoreflect.FieldNumber{50105, 50106} {
		if name, ok := got[n]; ok {
			t.Errorf("extension number %d is assigned to %s; it stays unassigned", n, name)
		}
	}
}
