# Changelog

## [0.4.15](https://github.com/itsmostafa/system-one-connector/compare/v0.4.14...v0.4.15) (2026-12-03)


### Bug Fixes

* **client:** refuse cross-host redirects and update dependencies ([62921ef](https://github.com/itsmostafa/system-one-connector/commit/62921effa77b1774288850dd98705afe2a9ade20))
* **client:** refuse redirects to another host ([8b8d81a](https://github.com/itsmostafa/system-one-connector/commit/8b8d81a90db591bd9b0df593aac0882f5bd4f558))
* update Go to 1.27.4 and all dependencies ([2971480](https://github.com/itsmostafa/system-one-connector/commit/29714801349e0b44114d5cb2d5fcce274f4d2d9c))

## [0.4.14](https://github.com/itsmostafa/system-one-connector/compare/v0.4.13...v0.4.14) (2026-10-25)


### Bug Fixes

* **eval:** make the taxcat eval neutral and score it only on its own dataset ([12212ee](https://github.com/itsmostafa/system-one-connector/commit/12212eefc24a002f5adf34f461b14b8ba2877263))
* **eval:** show recall per taxcat group when limits differ ([2b0f555](https://github.com/itsmostafa/system-one-connector/commit/2b0f555ececbed1bed2b2ada41586867010b78c2))

## [0.4.13](https://github.com/itsmostafa/system-one-connector/compare/v0.4.12...v0.4.13) (2026-10-23)


### Bug Fixes

* **client:** keep /v1/decisions base URLs as given ([39dcd64](https://github.com/itsmostafa/system-one-connector/commit/39dcd64a8b8a7e31a4ba53a7351fb5ef8821b368))
* **client:** keep /v1/decisions base URLs as given ([702423f](https://github.com/itsmostafa/system-one-connector/commit/702423f1c6111301c05c65c4d2ade05dbd5d95de))
* **eval:** keep code-search scores to one commit and one question set ([b45fac7](https://github.com/itsmostafa/system-one-connector/commit/b45fac711089133cfad8f04ea42b12715a623979))

## [0.4.12](https://github.com/itsmostafa/system-one-connector/compare/v0.4.11...v0.4.12) (2026-10-08)


### Features

* **client:** send extra request headers from TYPESAFE_HEADERS ([e2fcc02](https://github.com/itsmostafa/system-one-connector/commit/e2fcc02c39015daf7ef9cd6854daa5fd10edb481))
* **client:** send extra request headers from TYPESAFE_HEADERS ([adca31b](https://github.com/itsmostafa/system-one-connector/commit/adca31b71e48d90ac0d08b05df0ae4c752560591)), closes [#53](https://github.com/itsmostafa/system-one-connector/issues/53)

## [0.4.11](https://github.com/itsmostafa/system-one-connector/compare/v0.4.10...v0.4.11) (2026-10-04)


### Features

* **tools:** allow min_confidence on score questions ([ea8ca29](https://github.com/itsmostafa/system-one-connector/commit/ea8ca29d0e1a1d40c82cebb260ddb7b756372b1c))
* **tools:** enforce criteria limits and allow min_confidence on score ([7bfd63c](https://github.com/itsmostafa/system-one-connector/commit/7bfd63c54b3a02eb111ccb1f1be22744383affbb))


### Bug Fixes

* **tools:** describe the published score confidence formula ([683d5af](https://github.com/itsmostafa/system-one-connector/commit/683d5af3010b94a4ba4d55bd0715015905feb664))
* **tools:** describe the published score confidence formula ([16cd332](https://github.com/itsmostafa/system-one-connector/commit/16cd332b4803ce1d6697b5524fad0fb90c1903e4)), closes [#46](https://github.com/itsmostafa/system-one-connector/issues/46)
* **tools:** reject score criteria over 10 levels and choice over 255 ([2dabe8c](https://github.com/itsmostafa/system-one-connector/commit/2dabe8c6185feb8901e0adbd560b4ec93f43cbc4))

## [0.4.10](https://github.com/itsmostafa/system-one-connector/compare/v0.4.9...v0.4.10) (2026-10-02)


### Features

* **client:** let profiles target OpenRouter's Decisions router ([72ac7de](https://github.com/itsmostafa/system-one-connector/commit/72ac7de82cb5a2a2dddf68611227efb877f92d91))
* support OpenRouter profiles and Respan Span-01 ([cf74f24](https://github.com/itsmostafa/system-one-connector/commit/cf74f2480d6ed2f13d372c4ea764999e977dfc90))
* **tools:** send items unwrapped to Respan's Span models ([62b8437](https://github.com/itsmostafa/system-one-connector/commit/62b84373ecc4681ebbb57eeaadc0e6eed3992a33))


### Bug Fixes

* **client:** match the OpenRouter host case-insensitively, any port ([3126d8f](https://github.com/itsmostafa/system-one-connector/commit/3126d8f91d93f9687441575c7a98a250ac4b6b45))

## [0.4.9](https://github.com/itsmostafa/system-one-connector/compare/v0.4.8...v0.4.9) (2026-10-01)


### Features

* **cli:** add named model profiles ([1fa9fb7](https://github.com/itsmostafa/system-one-connector/commit/1fa9fb7f2779c195a0c95d44adfd5cb628bd4ec7))
* **cli:** add named model profiles ([53f7489](https://github.com/itsmostafa/system-one-connector/commit/53f748971bb215a53eac4cb7f7ab1e2adceeb3b1))

## [0.4.8](https://github.com/itsmostafa/system-one-connector/compare/v0.4.7...v0.4.8) (2026-09-30)


### Features

* **tools:** let TYPESAFE_MAX_ITEMS lower the per-call items cap ([250f62c](https://github.com/itsmostafa/system-one-connector/commit/250f62c021be02cb63e46467a05ccac19450f5d5))
* **tools:** let TYPESAFE_MAX_ITEMS lower the per-call items cap ([1e88da8](https://github.com/itsmostafa/system-one-connector/commit/1e88da87b8729dcfa1389c3c160c948afd6188cd)), closes [#38](https://github.com/itsmostafa/system-one-connector/issues/38)

## [0.4.7](https://github.com/itsmostafa/system-one-connector/compare/v0.4.6...v0.4.7) (2026-09-25)


### Features

* **client:** add TYPESAFE_MODEL to override the default model ([349f981](https://github.com/itsmostafa/system-one-connector/commit/349f981773d0b0a31257bfe0e886fb99da0dae04))
* **client:** add TYPESAFE_MODEL to override the default model ([2e9fab4](https://github.com/itsmostafa/system-one-connector/commit/2e9fab4c91ad49aad9ff48ba1f405f7c92fd06aa))


### Bug Fixes

* **tools:** scope TYPESAFE_MODEL to the TypeSafe route in the model description ([99c23db](https://github.com/itsmostafa/system-one-connector/commit/99c23db1ace0f408a34ea97c7ad48496352403f4))

## [0.4.6](https://github.com/itsmostafa/system-one-connector/compare/v0.4.5...v0.4.6) (2026-09-25)


### Features

* **setup:** register with Hermes ([1886f20](https://github.com/itsmostafa/system-one-connector/commit/1886f20aefe41a3c65d6368ff865c22d1390944f))
* **setup:** register with Hermes ([e2ebc7a](https://github.com/itsmostafa/system-one-connector/commit/e2ebc7a71ce49a4f9be441ac4ba3b953555b9b02))

## [0.4.5](https://github.com/itsmostafa/typesafe-mcp/compare/v0.4.4...v0.4.5) (2026-09-23)


### ⚠ BREAKING CHANGES

* **tools:** items results no longer carry per-item model and usage by default; read meta, or pass include_item_usage: true.

### Features

* **tools:** abstain below min_confidence ([66c2e7f](https://github.com/itsmostafa/typesafe-mcp/commit/66c2e7f6e1d53e6896c53ae57c95750b085e3047))
* **tools:** announce newer releases in server instructions ([5395c39](https://github.com/itsmostafa/typesafe-mcp/commit/5395c394b01204b632041f210fed11797b705be0))
* **tools:** announce newer releases in server instructions ([185c79c](https://github.com/itsmostafa/typesafe-mcp/commit/185c79c919806ba7abce2b94a3316fa8bbc5542c))
* **tools:** explain noul and hint on bool ([c9661c6](https://github.com/itsmostafa/typesafe-mcp/commit/c9661c671f4526f9098ea8a81f4d2bc6c791c3ae))
* **tools:** raise the items cap to 500 ([4a6d908](https://github.com/itsmostafa/typesafe-mcp/commit/4a6d9088b623f7597b4c6816e6bf9d700a18f9c6))
* **tools:** report item model and usage once in meta ([19c7979](https://github.com/itsmostafa/typesafe-mcp/commit/19c797907ce68528290c48a5b2ec1f35b67b0928))


### Bug Fixes

* **cli:** skip update check for pi and order prereleases before releases ([bb8189e](https://github.com/itsmostafa/typesafe-mcp/commit/bb8189e65c92587e0002c5d56803e1f99be83ed8))
* **cli:** stop evaluate update from downgrading a newer build ([7599d27](https://github.com/itsmostafa/typesafe-mcp/commit/7599d27f18288f17b1c3af9bf2a5def334f9dc8d))
* **setup:** point skipped-client messages at the configuration docs ([84ad7f7](https://github.com/itsmostafa/typesafe-mcp/commit/84ad7f76ef3d56395724fc04569c6448e7b61c49))
* **tools:** always return errors in items results ([17f8608](https://github.com/itsmostafa/typesafe-mcp/commit/17f86086855412bcc94da292df130679d1ae0828))
* **tools:** keep probabilities in criteria order ([2621758](https://github.com/itsmostafa/typesafe-mcp/commit/262175868d02dc07565592cc3f9a615d276ce054))


### Miscellaneous Chores

* release 0.4.5 ([99bffd7](https://github.com/itsmostafa/typesafe-mcp/commit/99bffd74786290f25d483baa784ba068cca30e21))

## [0.4.4](https://github.com/itsmostafa/typesafe-mcp/compare/v0.4.3...v0.4.4) (2026-09-23)


### Features

* **tools:** add items to evaluate one question set over many records ([aa2d57e](https://github.com/itsmostafa/typesafe-mcp/commit/aa2d57e6480fe900d65479d685d39b31829f0380))
* **tools:** add items to evaluate one question set over many records ([adada41](https://github.com/itsmostafa/typesafe-mcp/commit/adada41eed1d368491c83a5b31d2e9948c14f728))
* **tools:** warn agents off arithmetic and oversized state ([04f3f13](https://github.com/itsmostafa/typesafe-mcp/commit/04f3f1306797765866accbfe7b3f70f08cfbf802))


### Bug Fixes

* **client:** reject non-JSON success bodies on every path ([747599f](https://github.com/itsmostafa/typesafe-mcp/commit/747599f5c6441637ea7f493870dbc3d7371d4285))
* **tools:** cap the combined size of an items batch ([7066f46](https://github.com/itsmostafa/typesafe-mcp/commit/7066f46cf73775c5d5d378baab926dd07ca572dd))
* **tools:** reject unknown question types and noul criteria keys the API drops ([a6a0b4e](https://github.com/itsmostafa/typesafe-mcp/commit/a6a0b4e5f8586f97d5410c0fee0472b103126dfe))
* **tools:** reject unknown question types and noul criteria keys the API drops ([d66817c](https://github.com/itsmostafa/typesafe-mcp/commit/d66817cf7fe8b0d238ce6662a768b3a6f3481138))

## [0.4.3](https://github.com/itsmostafa/typesafe-mcp/compare/v0.4.2...v0.4.3) (2026-09-21)


### Features

* **cli:** allow TYPESAFE_BASE_URL to retarget the TypeSafe route ([e701eb8](https://github.com/itsmostafa/typesafe-mcp/commit/e701eb88307f0ee33b2d02ea92cd00bfe9f4ae4f))
* **cli:** allow TYPESAFE_BASE_URL to retarget the TypeSafe route ([c170074](https://github.com/itsmostafa/typesafe-mcp/commit/c170074a7c7c8499e46d839f657e8495e33faf26))
* **cli:** allow TYPESAFE_BASE_URL to retarget the TypeSafe route ([8ca57c9](https://github.com/itsmostafa/typesafe-mcp/commit/8ca57c974b3a349198d7b5cf54141c44e7b3a14a))


### Bug Fixes

* **cli:** validate TYPESAFE_BASE_URL before it reaches client configs ([0a1a200](https://github.com/itsmostafa/typesafe-mcp/commit/0a1a200b81140122657d750cb52f24833b3a1bac))


### Miscellaneous Chores

* release 0.4.3 ([b82458c](https://github.com/itsmostafa/typesafe-mcp/commit/b82458c89f69130de2e01af4761de603bdd406d5))

## [0.4.2](https://github.com/itsmostafa/typesafe-mcp/compare/v0.4.1...v0.4.2) (2026-09-20)


### Bug Fixes

* **client:** reject oversized responses instead of truncating them ([7565a80](https://github.com/itsmostafa/typesafe-mcp/commit/7565a80bf1e8b4778acb4f622ae187f09b0d0246))
* **setup:** stop removing MCP servers named jev ([01d7d1d](https://github.com/itsmostafa/typesafe-mcp/commit/01d7d1d87d904dbf482926fa5f843f47a2827857)), closes [#14](https://github.com/itsmostafa/typesafe-mcp/issues/14)
* stop removing MCP servers named jev ([3a98e16](https://github.com/itsmostafa/typesafe-mcp/commit/3a98e16726e8dca63eae338d3aa04655700c27ab))
* stop silently altering evidence in and out of the evaluate tool ([d700fde](https://github.com/itsmostafa/typesafe-mcp/commit/d700fde14b1c52892f21cc7644eb420cc6e81ea3))
* **tools:** forward numbers as written instead of rounding past 2^53 ([b5aefe4](https://github.com/itsmostafa/typesafe-mcp/commit/b5aefe437d2ffdff2a22aca2b3a99081fb3e1dd2))

## [0.4.1](https://github.com/itsmostafa/typesafe-mcp/compare/v0.4.0...v0.4.1) (2026-09-18)


### Features

* **tools:** reject malformed criteria before the API request ([58c8012](https://github.com/itsmostafa/typesafe-mcp/commit/58c801294f14c5ba8370ed914e1806837a73991c))
* **tools:** reject malformed criteria before the API request ([8ba84b2](https://github.com/itsmostafa/typesafe-mcp/commit/8ba84b26dd79e86a4c9c660461ea02b205992ea3))
* **tools:** warn agents against priming state with their own conclusions ([1167615](https://github.com/itsmostafa/typesafe-mcp/commit/1167615df775d9204f6883b0f5aa72ed86ee58d1))
* **tools:** warn agents against priming state with their own conclusions ([febaa39](https://github.com/itsmostafa/typesafe-mcp/commit/febaa39befaeed6d5f9045f2bb400c71eefb5e73))


### Miscellaneous Chores

* release 0.4.1 ([386726b](https://github.com/itsmostafa/typesafe-mcp/commit/386726bf74be889861bf55f7978ad2c31694309b))

## [0.4.0](https://github.com/itsmostafa/typesafe-mcp/compare/v0.3.0...v0.4.0) (2026-09-18)


### ⚠ BREAKING CHANGES

* `jev` is now `evaluate`. Installed 0.3.x binaries look for a `jev-<os>-<arch>.tar.gz` asset, so `jev update` fails against this release and cannot self-update across the rename; reinstall with install.sh, then re-run `evaluate setup mcp`. `JEV_INSTALL_DIR` is no longer read, and `go install .../cmd/jev@latest` no longer resolves.
* `jev mcp setup` is now `jev setup mcp`.

### Features

* move mcp setup under jev setup and add jev setup pi ([6a74477](https://github.com/itsmostafa/typesafe-mcp/commit/6a7447759fa2dea329064d544e3b12b1a0521fb9))
* move mcp setup under jev setup and add jev setup pi ([8d276bb](https://github.com/itsmostafa/typesafe-mcp/commit/8d276bba83af5bcc2f12539d91d26ba405325663))
* rename the cli from jev to evaluate ([7e96633](https://github.com/itsmostafa/typesafe-mcp/commit/7e9663347b824968480c6fd37a9c01591a8cb7f4))
* **setup:** drop pre-rename jev registrations on setup ([111cf15](https://github.com/itsmostafa/typesafe-mcp/commit/111cf15550f2a0bfd4209112a69bf78ed7a1fce5))
* **tools:** sharpen the evaluate tool description ([7433a7f](https://github.com/itsmostafa/typesafe-mcp/commit/7433a7f06ed43b576c850d86d1904ca6c460bde2))


### Bug Fixes

* **setup:** harden the pi extension and setup command tree ([d199f83](https://github.com/itsmostafa/typesafe-mcp/commit/d199f83e12ae8acc1346c96b19fbbd2aa76e9559))
* **setup:** honor an absolute PI_CODING_AGENT_DIR without HOME ([f29bb7a](https://github.com/itsmostafa/typesafe-mcp/commit/f29bb7acd5f323afd2a261c38a4b0d4482d54909))

## [0.3.0](https://github.com/itsmostafa/typesafe-mcp/compare/v0.2.0...v0.3.0) (2026-09-18)


### Features

* **client:** run Jev through OpenRouter as well as the TypeSafe API ([12c1aaa](https://github.com/itsmostafa/typesafe-mcp/commit/12c1aaabcd614b65477f0110375c3e80600238aa))
* **client:** run Jev through OpenRouter as well as the TypeSafe API ([1c79b89](https://github.com/itsmostafa/typesafe-mcp/commit/1c79b89a36bd78a060e246f0e51d5645a5cf0728))

## [0.2.0](https://github.com/itsmostafa/typesafe-mcp/compare/v0.1.0...v0.2.0) (2026-09-17)


### Features

* **cli:** add jev update self-update ([75ebc49](https://github.com/itsmostafa/typesafe-mcp/commit/75ebc499c6ded4e75d9e1fd2a42b3e68fc134190))
* **cli:** add jev update self-update ([6d3d519](https://github.com/itsmostafa/typesafe-mcp/commit/6d3d5190f800081da26299db18b6b51b69f514b4))

## 0.1.0 (2026-09-17)


### Continuous Integration

* **release:** publish GitHub releases with release-please ([304328f](https://github.com/itsmostafa/typesafe-mcp/commit/304328fe1401ba7d259eb5f52c0ad7da168757a3))

## Changelog
