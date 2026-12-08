/*
 * Copyright (c) 2026 Brandon Miller-Mumford. Licensed under the MIT License; see LICENSE.
 */

package protobuf

import (
	"strings"
	"testing"
)

// TestEachFQNNamesADeclaredOperationUnderTheDeviceDomain pins the names both
// sides dial and declare: DeviceService declares exactly the methods the
// constants name, read from the descriptor, and each constant is its method
// under the device domain and the bare namespace every device operation is
// registered under.
func TestEachFQNNamesADeclaredOperationUnderTheDeviceDomain(t *testing.T) {
	s := File_contracts_device_v1_device_proto.Services().ByName("DeviceService")
	if s == nil {
		t.Fatal("DeviceService is not declared")
	}
	fqns := map[string]string{
		"ApplyBillingHold":   FQNApplyBillingHold,
		"CheckDeviceAccess":  FQNCheckDeviceAccess,
		"SetDeviceAllowance": FQNSetDeviceAllowance,
		"AssignDevice":       FQNAssignDevice,
	}
	if s.Methods().Len() != len(fqns) {
		t.Fatalf("DeviceService declares %d methods, want the %d these constants name", s.Methods().Len(), len(fqns))
	}
	for i := 0; i < s.Methods().Len(); i++ {
		method := string(s.Methods().Get(i).Name())
		got, ok := fqns[method]
		if !ok {
			t.Fatalf("DeviceService declares %s, which no constant names", method)
		}
		if want := "orbtr.device." + method; got != want {
			t.Fatalf("the constant for %s = %q, want %q", method, got, want)
		}
		if strings.Count(got, ".") != 2 {
			t.Fatalf("%q, want namespace.domain.Operation", got)
		}
	}
}
