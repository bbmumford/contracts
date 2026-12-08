/*
 * Copyright (c) 2026 Brandon Miller-Mumford. Licensed under the MIT License; see LICENSE.
 */

package protobuf

// FQNGetDispatchSourceFacts is the name under which the AI endpoint serving the
// conversation and flow run stores registers GetDispatchSourceFacts and the device
// domain's endpoint dials it: the bare namespace, the domain and the operation
// DispatchSourceService declares in dispatch_source.proto. Both sides read it from
// here, so a rename fails at compile time in both trees; the generator writes no
// such constant.
const FQNGetDispatchSourceFacts = "orbtr.dispatchsource.GetDispatchSourceFacts"

// FQNGetHolderAuthority is the name under which the same AI endpoint registers
// GetHolderAuthority and the device domain's endpoint dials it before an allowance
// write, read from here by both sides as FQNGetDispatchSourceFacts is.
const FQNGetHolderAuthority = "orbtr.dispatchsource.GetHolderAuthority"
