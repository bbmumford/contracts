/*
 * Copyright (c) 2026 Brandon Miller-Mumford. Licensed under the MIT License; see LICENSE.
 */

package protobuf

// FQNApplyBillingHold is the name under which the device domain registers
// ApplyBillingHold and the billing hold rule dials it: the bare namespace, the
// domain and the operation DeviceService declares in device.proto. The serving
// domain's declaration and the dialling endpoint's rpc.Call both read it from
// here, so the two sides compile against one spelling and a rename fails at
// compile time in both trees; it sits beside the generated code because this
// module is the one both products already resolve and the generator writes no
// such constant. It carries no capability: the capability the operation requires
// is composed from the control realm in the shared security library.
const FQNApplyBillingHold = "orbtr.device.ApplyBillingHold"

// FQNCheckDeviceAccess is the name under which the device domain registers
// CheckDeviceAccess and the tool router's mesh device-access check dials it,
// read from here by both sides for the reason FQNApplyBillingHold is. Like it,
// it carries no capability: the serving declaration names the device write
// capability it admits on.
const FQNCheckDeviceAccess = "orbtr.device.CheckDeviceAccess"

// FQNSetDeviceAllowance is the name under which the device domain registers
// SetDeviceAllowance, read from here by the serving declaration and by every
// dialling writer (a person's page, a flow step, a plugin) for the reason
// FQNApplyBillingHold is.
const FQNSetDeviceAllowance = "orbtr.device.SetDeviceAllowance"

// FQNAssignDevice is the name under which the device domain registers
// AssignDevice, read from here by both sides for the reason FQNApplyBillingHold
// is.
const FQNAssignDevice = "orbtr.device.AssignDevice"
