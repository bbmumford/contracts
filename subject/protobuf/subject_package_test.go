/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

package protobuf

import (
	"strings"
	"testing"
)

// TestTheSubjectContractIsTheOrbtrSubjectPackage holds the contract's proto package
// to the name of the domain whose operations carry its messages: library subjectdoc serves them as orbtr.subject.<Operation>, so every
// message carries orbtr.subject.v1 and the operation name and the package name read
// the same word. The file stays at its import path, so the proto imports and the
// Go import path of this package do not move.
func TestTheSubjectContractIsTheOrbtrSubjectPackage(t *testing.T) {
	fd := File_contracts_subject_v1_subject_proto
	if fd.Package() != "orbtr.subject.v1" || fd.Path() != "contracts/subject/v1/subject.proto" {
		t.Errorf("the file is %s at %s, want orbtr.subject.v1 at contracts/subject/v1/subject.proto", fd.Package(), fd.Path())
	}
	msgs := fd.Messages()
	if msgs.Len() == 0 {
		t.Fatal("the file declares no message")
	}
	for i := 0; i < msgs.Len(); i++ {
		if name := string(msgs.Get(i).FullName()); !strings.HasPrefix(name, "orbtr.subject.v1.") {
			t.Errorf("message %s is outside orbtr.subject.v1", name)
		}
	}
}
