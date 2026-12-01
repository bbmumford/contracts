/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

package openapi

import (
	"sort"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	// Every contract package, linked so its files are in the registry Contracts
	// reads; TestEveryContractProtoIsLinked refuses a proto under protobuf/ that
	// none of these registers.
	_ "github.com/bbmumford/contracts/accessgrant/protobuf"
	_ "github.com/bbmumford/contracts/anchor/pb"
	_ "github.com/bbmumford/contracts/audit/protobuf"
	_ "github.com/bbmumford/contracts/auth/protobuf"
	_ "github.com/bbmumford/contracts/billing/protobuf"
	_ "github.com/bbmumford/contracts/binding/protobuf"
	_ "github.com/bbmumford/contracts/device/protobuf"
	_ "github.com/bbmumford/contracts/domains/protobuf"
	_ "github.com/bbmumford/contracts/enrollment/protobuf"
	_ "github.com/bbmumford/contracts/executive/protobuf"
	_ "github.com/bbmumford/contracts/identity/protobuf"
	_ "github.com/bbmumford/contracts/inference/protobuf"
	_ "github.com/bbmumford/contracts/maintenance/protobuf"
	_ "github.com/bbmumford/contracts/monitoring/protobuf"
	_ "github.com/bbmumford/contracts/notify/protobuf"
	_ "github.com/bbmumford/contracts/options"
	_ "github.com/bbmumford/contracts/partition_root/protobuf"
	_ "github.com/bbmumford/contracts/plugins/protobuf"
	_ "github.com/bbmumford/contracts/provisioning/protobuf"
	_ "github.com/bbmumford/contracts/storage/protobuf"
	_ "github.com/bbmumford/contracts/subject/protobuf"
	_ "github.com/bbmumford/contracts/support/protobuf"
)

// ContractsInfo is the info object of contracts.openapi.json.
var ContractsInfo = Info{Title: "ORBTR contracts", Version: "v1"}

// Contracts returns this module's proto files (those whose import path starts
// contracts/), sorted by path: the files cmd/openapi documents.
func Contracts() []protoreflect.FileDescriptor {
	var out []protoreflect.FileDescriptor
	protoregistry.GlobalFiles.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		if strings.HasPrefix(fd.Path(), "contracts/") {
			out = append(out, fd)
		}
		return true
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Path() < out[j].Path() })
	return out
}
