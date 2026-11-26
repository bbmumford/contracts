/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

package protobuf

import (
	"strings"
	"testing"
)

// TestThePartitionRootContractIsTheOrbtrPartitionRootPackage holds the contract's proto package
// to the name of the domain whose operations carry its messages: cortex credential/trustchain/partitionrootsigner serves them as orbtr.partition_root.Sign and orbtr.partition_root.Anchor, so every
// message carries orbtr.partition_root.v1 and the operation name and the package name read
// the same word. The file stays at its import path, so the proto imports and the
// Go import path of this package do not move.
func TestThePartitionRootContractIsTheOrbtrPartitionRootPackage(t *testing.T) {
	fd := File_contracts_partition_root_v1_partition_root_proto
	if fd.Package() != "orbtr.partition_root.v1" || fd.Path() != "contracts/partition_root/v1/partition_root.proto" {
		t.Errorf("the file is %s at %s, want orbtr.partition_root.v1 at contracts/partition_root/v1/partition_root.proto", fd.Package(), fd.Path())
	}
	msgs := fd.Messages()
	if msgs.Len() == 0 {
		t.Fatal("the file declares no message")
	}
	for i := 0; i < msgs.Len(); i++ {
		if name := string(msgs.Get(i).FullName()); !strings.HasPrefix(name, "orbtr.partition_root.v1.") {
			t.Errorf("message %s is outside orbtr.partition_root.v1", name)
		}
	}
}
