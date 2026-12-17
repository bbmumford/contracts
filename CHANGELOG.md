# Changelog

## [0.8.0](https://github.com/bbmumford/contracts/compare/v0.7.0...v0.8.0) (2026-12-17)


### Features

* contracts carries UpdatePlanTier's request and response for provisioning's plan-tier write ([b03fa3b](https://github.com/bbmumford/contracts/commit/b03fa3b5ae143ccb59f11e2060a2c20e68201d66))
* identity role definitions carry their field views ([c79a71a](https://github.com/bbmumford/contracts/commit/c79a71a473978713ca672760160ff461a4e11d0b))
* the dispatch source service answers a source's facts and a holder's authority, and the device service writes allowances ([b3b8bb4](https://github.com/bbmumford/contracts/commit/b3b8bb489301d1456667278056299d171abccc30))


### Bug Fixes

* contracts requires golang.org/x/net v0.64.0, whose idna package checks each DNS label's length before converting a hostname, so a long invalid hostname no longer costs unbounded CPU ([db81ca4](https://github.com/bbmumford/contracts/commit/db81ca42127a06a15aba59a05e5bcc832fb0eb76))
* contracts requires google.golang.org/grpc v1.83.2, whose server refuses a request that lacks both the :authority and Host headers instead of panicking ([a3212f0](https://github.com/bbmumford/contracts/commit/a3212f05ded95a570d5ce8ccd633052b34140530))

## [0.7.0](https://github.com/bbmumford/contracts/compare/v0.6.0...v0.7.0) (2026-12-08)


### ⚠ BREAKING CHANGES

* audit's SignExportManifest operation and its messages are removed

### Features

* a device access check names its dispatch's source and answers the allowance leg's decision ([59a9eba](https://github.com/bbmumford/contracts/commit/59a9eba07214ed2f76285638a1119056e6cedb65))
* a partition switch stopped for a second factor carries the token that continues it ([65c8233](https://github.com/bbmumford/contracts/commit/65c8233e1d2975c436599f8044c29bb9ac6319e6))
* a sqlite export part names its file's row digests ([33893c3](https://github.com/bbmumford/contracts/commit/33893c32395256fcd305e4e68d2d0fb50d810f9c))
* an export released in parts names its signed manifest by reference, served in pieces ([d371209](https://github.com/bbmumford/contracts/commit/d371209906fa909f1f2169d2d314ff1e1a41c01c))
* audit exports carry the part of an export released in signed parts ([6108fe3](https://github.com/bbmumford/contracts/commit/6108fe34a022b8d2bba17316f73c61d8ab15307b))
* identity.v1 Membership.partitionName, the name of each partition a member lists ([438c57a](https://github.com/bbmumford/contracts/commit/438c57ae778e579e95cf39df7bc5eca680c69e5f))
* orbtr.identity's SetRelationship and ClearRelationship requests, by which an identity administrator sets or clears a person's manager, a team's lead or a device-group binding ([b14cd73](https://github.com/bbmumford/contracts/commit/b14cd73174bd45f67f9db92dc4d26f47d52f55e9))


### Code Refactoring

* audit's SignExportManifest operation and its messages are removed ([34f0660](https://github.com/bbmumford/contracts/commit/34f06604ab2a32a098756c0821c076fbdef4c5e0))

## [0.6.0](https://github.com/bbmumford/contracts/compare/v0.5.0...v0.6.0) (2026-12-03)


### Features

* a device records its plugin receipts with the catalogue, RecordReceipts ([e23c534](https://github.com/bbmumford/contracts/commit/e23c534144d7ae0407e0ac0fee79295849f31d78))
* a plugin delivery carries a partition-private body sealed to the pulling device ([f0a8b9e](https://github.com/bbmumford/contracts/commit/f0a8b9eb64617f4dfdfb1a75fb1889e12b802c1f))
* CreatePartitionResponse carries the new partition's built-in role ids and its default billing profile id ([968a8ad](https://github.com/bbmumford/contracts/commit/968a8ad671b19c618044547c2be97793c3be42b7))
* partition_root.v1 AnchorResponse names its root generation ([adfade4](https://github.com/bbmumford/contracts/commit/adfade4eef61d755ad99c167dcd3570d1c985c8f))
* the authentication service switches a caller's own native session to another partition ([59811fb](https://github.com/bbmumford/contracts/commit/59811fbfad144597310f3eeaec078d1aa7bb8c34))

## [0.5.0](https://github.com/bbmumford/contracts/compare/v0.4.0...v0.5.0) (2026-12-02)


### Features

* CheckDeviceAccessRequest carries a binary request body, which the device domain decodes by the named operation's request message ([5ce04de](https://github.com/bbmumford/contracts/commit/5ce04decc4b1f6694606bcde6055e9e493b221ef))
* CheckDeviceAccessRequest carries the call's target expressions, which the device domain resolves through the job service as the caller ([3d67546](https://github.com/bbmumford/contracts/commit/3d675468830a283d4ae208980a0893f40ed72c15))
* CheckDeviceAccessRequest names the operation the tool call carries out, so the device domain asks the capability that operation's declaration needs ([2e50f79](https://github.com/bbmumford/contracts/commit/2e50f79b93d3dd0c1355c2faec4486afe933dce7))
* SpendIDRequest carries the single-use kind of the id it spends ([23e7e0b](https://github.com/bbmumford/contracts/commit/23e7e0bbc5540a32ce681f3616fdc310cbd71c25))
* the access-grant contract declares orbtr.accessgrant.ResolveAccessGrant, a mesh-only check of whether a partition is admitted to an invite-only surface ([cf8a717](https://github.com/bbmumford/contracts/commit/cf8a7176947b2e203f994a09526583e0ddcd29de))
* the support contract's LeaseControlOutbox and CompleteControlOutbox carry the control channel's thread work to the holder's poster ([7ef4815](https://github.com/bbmumford/contracts/commit/7ef48158a799f83633138b2e6760cab5e64e1abc))

## [0.4.0](https://github.com/bbmumford/contracts/compare/v0.3.1...v0.4.0) (2026-12-01)


### Features

* ResolveSessionResponse carries the session's audience root, second-factor requirement, allowed applications and providers, and its provider ([29fb5b7](https://github.com/bbmumford/contracts/commit/29fb5b7a5e5569970358c7c837f7d1a04dd015b2))
* the support contract carries the chat control channel's ReceiveControlInteraction and BeginControlLink ([5677f78](https://github.com/bbmumford/contracts/commit/5677f7815b3d46d493e2c91caecde2a9d93ce83e))
* the support contract carries the help widget's visitor session ([fe401c0](https://github.com/bbmumford/contracts/commit/fe401c0982da799de15bedf85d2e20ce50905d38))
* the support contract's GetControlLink lists the calling staff member's own chat links ([9b7f30a](https://github.com/bbmumford/contracts/commit/9b7f30accc7f717f77ec2742f72d79581840af89))
* the support contract's ReceiveSupportEmail files one message the mail edge accepted for a support address ([ef4b029](https://github.com/bbmumford/contracts/commit/ef4b029aaf06442ef464692dac083efc40d2c115))

## [0.3.1](https://github.com/bbmumford/contracts/compare/v0.3.0...v0.3.1) (2026-11-30)


### Bug Fixes

* a partition switch names its target in targetPartitionId, which no bridge stamps ([c43ece8](https://github.com/bbmumford/contracts/commit/c43ece8729228551517486f1e3e6840ff8a4cef9))

## [0.3.0](https://github.com/bbmumford/contracts/compare/v0.2.0...v0.3.0) (2026-11-30)


### ⚠ BREAKING CHANGES

* the descriptor full names are orbtr.partition_root.v1.* (were contracts.partition_root.v1.*). The file declares no service; no hand-written reader names the old package (estate grep at HEAD).
* the descriptor full names are orbtr.domains.v1.* (were contracts.domains.v1.*). The file declares no service; no hand-written reader names the old package (estate grep at HEAD).
* the descriptor full names are orbtr.subject.v1.* (were contracts.subject.v1.*). The file declares no service; no hand-written reader names the old package (estate grep at HEAD). ai/app's generated Dart bindings still name the old package until their next regeneration.
* the descriptor full names are orbtr.binding.v1.* and the gRPC service paths are /orbtr.binding.v1.BindingService/<Method> (were /contracts.binding.v1.BindingService/...). No gRPC server or client registers BindingService outside generated code, and no hand-written reader names the old package (estate grep at HEAD). ai/app's generated Dart bindings still name the old package until their next regeneration; nothing they send changes (the /rpc keys do not depend on the package).
* the descriptor full names are orbtr.device.v1.* and the gRPC service path is /orbtr.device.v1.DeviceService/ApplyBillingHold (was /contracts.device.v1.DeviceService/...). No gRPC server or client registers DeviceService outside generated code, and no hand-written reader names the old package (estate grep at HEAD), so no caller moves.
* options.E_Namespace, the ServiceOptions extension 50106, is removed.

### Features

* a native plugin's executables, one per platform, on admission, Pull and every artifact view ([8511e13](https://github.com/bbmumford/contracts/commit/8511e133dcb133089a5bd4d7346904dc67c51f8b))
* a partition's trust in a publisher's native plugins, under a two-approver approval, and the bundle's list of them ([a556aad](https://github.com/bbmumford/contracts/commit/a556aad7bcf602bf77c0ec734f559e97ce0bb6af))
* openapi writes the OpenAPI 3.1 document of every google.api.http rule, and contracts.openapi.json is that document ([5d4d7c2](https://github.com/bbmumford/contracts/commit/5d4d7c2a5fef5daa1355745062f79eeff1a60cb8))
* openapi.Published writes the document of a given list of operations, each at POST /rpc/&lt;fqn&gt; and at the route its method's rule states ([482238f](https://github.com/bbmumford/contracts/commit/482238f5abbb9c0e49d69845d76ab41464fae278))
* provisioning ScopeDatabaseService, the scope database mint, rotate and create ([2c5af40](https://github.com/bbmumford/contracts/commit/2c5af4063aa9f203e2a1841d416ffec814d5a329))
* provisioning.v1 carries DeletePartitionDatabase, the token-holding host's delete of a deleted partition's database ([0452828](https://github.com/bbmumford/contracts/commit/04528284fdf2409f939e95874f560dcc68e51bc2))
* support stages a confirmation's attachment sent in parts, so a file may be larger than one call carries ([ce7a7e0](https://github.com/bbmumford/contracts/commit/ce7a7e0b9d6e4c9c7a535801812ab0db24fed775))
* support stages a confirmation's attachments and the confirmation names them ([db51e5a](https://github.com/bbmumford/contracts/commit/db51e5a2ab1d9ae00748d4239fc7f33346aae2c0))
* the binding contract is the orbtr.binding.v1 package, the domain its operations register under ([9502665](https://github.com/bbmumford/contracts/commit/950266589cc85e79d0e4678b30068b0c9f11a1df))
* the device contract declares CheckDeviceAccess, the question the tool router's composition asks before a tool call acts on the devices it names ([fda1f98](https://github.com/bbmumford/contracts/commit/fda1f9818c2b0e7aa7826b791fa544461b72d4ff))
* the device contract is the orbtr.device.v1 package, the domain its operation registers under ([efa09b2](https://github.com/bbmumford/contracts/commit/efa09b27bb1cd959057f9e4f7a729bb8572e2984))
* the domains contract is the orbtr.domains.v1 package, the domain its messages serve ([717e1a2](https://github.com/bbmumford/contracts/commit/717e1a2590a873b73a38bae8e0ecb75776864a84))
* the enable card's notices on every artifact view, "runs native code" for a native one ([7ea5b8c](https://github.com/bbmumford/contracts/commit/7ea5b8cf134c5368b0913583d2c554e8d7e77121))
* the namespace service option is removed, and the rateLimit and internal options say what reads them ([2d2c314](https://github.com/bbmumford/contracts/commit/2d2c314c803577e7ff2ec2d6348aa631c5aa8858))
* the partition root contract is the orbtr.partition_root.v1 package, the domain its operations serve ([4abe39a](https://github.com/bbmumford/contracts/commit/4abe39abf1e2dc2622a291b0ab9e3e55ca07fb09))
* the partition's display word on DescribeCallerResponse, and SetPartitionLabel to set it ([52dce68](https://github.com/bbmumford/contracts/commit/52dce68e29de7a1da2dba4b778d3af2802db0bd7))
* the subject contract is the orbtr.subject.v1 package, the domain its messages serve ([e9e8e6a](https://github.com/bbmumford/contracts/commit/e9e8e6a16e5851b1d37a48b380152f86b59ae6c6))
* the subject in ListSubjectPartitionsRequest is the caller's own on a session bridge ([bd1c71f](https://github.com/bbmumford/contracts/commit/bd1c71f0121e469d51271cc3bdda8f1a6d94153a))


### Bug Fixes

* grpc v1.83.1 and golang.org/x/net v0.60.0, the releases that close their HTTP/2 exhaustion flaws ([8012c95](https://github.com/bbmumford/contracts/commit/8012c9583dfccffd0440c603bc1b68ed94329b7d))
* the identity rules name no partition in their paths and the lockout rules name userId, so every rule's path variable names a field of its request ([f110376](https://github.com/bbmumford/contracts/commit/f1103769bf4866b47423897280aef76c2edd6177))
* twelve request fields that name the person a call acts on keep the value sent instead of the caller's subject, so every rule states its route ([4663f82](https://github.com/bbmumford/contracts/commit/4663f82e56615bd33e4e5bf6f2aa8de7797b0748))

## [0.2.0](https://github.com/bbmumford/contracts/compare/v0.1.0...v0.2.0) (2026-11-25)


### Features

* auth.v1 carries a partition's shared sign-in settings (SignInSettings, Get/SetSignInSettings) ([4c3609f](https://github.com/bbmumford/contracts/commit/4c3609fb66dac2d2e4fbb88e8c01edbdeba9bf8c))
* CreateSubscriptionRequest carries idempotencyKey (field 6), the caller's key for the one create it retries ([02a8c1d](https://github.com/bbmumford/contracts/commit/02a8c1d0fcdf6bf06a7589f30414ba6f2225be96))
* partition_root.v1 carries the partition root's signing and anchor messages ([03cbeac](https://github.com/bbmumford/contracts/commit/03cbeac031e328bda93aa80a601c54f090cd8b11))
* ResolveSessionResponse.partitionVia, how the sign-in chose the session's partition ([6136884](https://github.com/bbmumford/contracts/commit/6136884446c71b2434f403e1b0eb118304b45338))
