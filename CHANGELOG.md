# Changelog

## [0.10.1](https://github.com/momentohq/terraform-provider-momento/compare/v0.10.0...v0.10.1) (2026-12-31)


### Bug Fixes

* **capacity_pool:** failing tests due to smallest available capacity ([eb28381](https://github.com/momentohq/terraform-provider-momento/commit/eb28381413d3623cae268dec5e2fc897d161739d))

## [0.10.0](https://github.com/momentohq/terraform-provider-momento/compare/v0.9.0...v0.10.0) (2026-10-21)


### Features

* **role|key:** use GET API ([#95](https://github.com/momentohq/terraform-provider-momento/issues/95)) ([b28ef64](https://github.com/momentohq/terraform-provider-momento/commit/b28ef643684ddab9cb7263f36cda09bd1f3c7c35))


### Bug Fixes

* MGA endpoint for 3rd cell type ([#94](https://github.com/momentohq/terraform-provider-momento/issues/94)) ([d674409](https://github.com/momentohq/terraform-provider-momento/commit/d674409905249e977f794d062dd45b5dc8cc8e7d))

## [0.9.0](https://github.com/momentohq/terraform-provider-momento/compare/v0.8.0...v0.9.0) (2026-10-16)


### Features

* **pool|database:** Momento Cache ([#92](https://github.com/momentohq/terraform-provider-momento/issues/92)) ([a3cfcce](https://github.com/momentohq/terraform-provider-momento/commit/a3cfccec97ff814863b350e95cb4ea930b3c749b))

## [0.8.0](https://github.com/momentohq/terraform-provider-momento/compare/v0.7.1...v0.8.0) (2026-10-06)


### Features

* API keys ([#90](https://github.com/momentohq/terraform-provider-momento/issues/90)) ([0bb8212](https://github.com/momentohq/terraform-provider-momento/commit/0bb8212498c54de2d2b3443647281aaae90585ab))

## [0.7.1](https://github.com/momentohq/terraform-provider-momento/compare/v0.7.0...v0.7.1) (2026-09-28)


### Miscellaneous

* **role:** require v2 API key ([#87](https://github.com/momentohq/terraform-provider-momento/issues/87)) ([4d13931](https://github.com/momentohq/terraform-provider-momento/commit/4d13931c4bad14b170e1fa229377de033453bed1))

## [0.7.0](https://github.com/momentohq/terraform-provider-momento/compare/v0.6.3...v0.7.0) (2026-09-28)


### Features

* custom roles ([#86](https://github.com/momentohq/terraform-provider-momento/issues/86)) ([f8dd7e4](https://github.com/momentohq/terraform-provider-momento/commit/f8dd7e4c41ca6b8a077705ebe7e7cfeae650ae5e))


### Bug Fixes

* gate test jobs on changed paths so required checks report on doc-only PRs ([#82](https://github.com/momentohq/terraform-provider-momento/issues/82)) ([a70e50b](https://github.com/momentohq/terraform-provider-momento/commit/a70e50b2a37adcef2428b88d49459116db0a4c80))


### Miscellaneous

* bump grpc, x/crypto and circl for security advisories ([#85](https://github.com/momentohq/terraform-provider-momento/issues/85)) ([7d845b6](https://github.com/momentohq/terraform-provider-momento/commit/7d845b6b26da2e18a16be92d7d4fa2c355c0dade))
* retire the machine-user release token ([#84](https://github.com/momentohq/terraform-provider-momento/issues/84)) ([a845f06](https://github.com/momentohq/terraform-provider-momento/commit/a845f06da279aa9f6ebf450fb1ed585e7723dddb))

## [0.6.3](https://github.com/momentohq/terraform-provider-momento/compare/v0.6.2...v0.6.3) (2026-05-11)


### Bug Fixes

* update terraform state by reading limits from momento first ([#80](https://github.com/momentohq/terraform-provider-momento/issues/80)) ([8e546d5](https://github.com/momentohq/terraform-provider-momento/commit/8e546d52d7722d0bea83dbc0da44548f9d15468f))

## [0.6.2](https://github.com/momentohq/terraform-provider-momento/compare/v0.6.1...v0.6.2) (2026-04-24)


### Bug Fixes

* describe cluster state after update ([#78](https://github.com/momentohq/terraform-provider-momento/issues/78)) ([e60cf5d](https://github.com/momentohq/terraform-provider-momento/commit/e60cf5df7f0d76afc8f2c9ae6ea3839e1168047b))

## [0.6.1](https://github.com/momentohq/terraform-provider-momento/compare/v0.6.0...v0.6.1) (2026-04-22)


### Bug Fixes

* return err when trying to delete cluster in use ([#76](https://github.com/momentohq/terraform-provider-momento/issues/76)) ([ba75bc0](https://github.com/momentohq/terraform-provider-momento/commit/ba75bc08f4ee3f4de02f6745f66a26e8183ab8a2))

## [0.6.0](https://github.com/momentohq/terraform-provider-momento/compare/v0.5.3...v0.6.0) (2026-03-26)


### Features

* support object store throttling limits ([#74](https://github.com/momentohq/terraform-provider-momento/issues/74)) ([00931c2](https://github.com/momentohq/terraform-provider-momento/commit/00931c2d4059addbe4f51941a8e50bf1eb13a07c))

## [0.5.3](https://github.com/momentohq/terraform-provider-momento/compare/v0.5.2...v0.5.3) (2026-03-11)


### Bug Fixes

* update object store retry loop ([#72](https://github.com/momentohq/terraform-provider-momento/issues/72)) ([5f3bd6d](https://github.com/momentohq/terraform-provider-momento/commit/5f3bd6da84e9daec5d1fb10fce00784118653f1c))

## [0.5.2](https://github.com/momentohq/terraform-provider-momento/compare/v0.5.1...v0.5.2) (2026-03-10)


### Bug Fixes

* error handling for CreationFailed status ([#70](https://github.com/momentohq/terraform-provider-momento/issues/70)) ([0548ee1](https://github.com/momentohq/terraform-provider-momento/commit/0548ee176a6e3731283dd4298e4723c376bfed5a))

## [0.5.1](https://github.com/momentohq/terraform-provider-momento/compare/v0.5.0...v0.5.1) (2026-03-09)


### Bug Fixes

* docs, clusters, and object store improvements ([#68](https://github.com/momentohq/terraform-provider-momento/issues/68)) ([a230dbe](https://github.com/momentohq/terraform-provider-momento/commit/a230dbee8511bbe8a0e23a2250eaad15e859a331))

## [0.5.0](https://github.com/momentohq/terraform-provider-momento/compare/v0.4.0...v0.5.0) (2026-03-06)


### Features

* add support for updating valkey clusters ([#65](https://github.com/momentohq/terraform-provider-momento/issues/65)) ([5a1bac5](https://github.com/momentohq/terraform-provider-momento/commit/5a1bac5a70e3440dff094bbf7d2bca298da51ab1))


### Bug Fixes

* update cluster http routes ([#66](https://github.com/momentohq/terraform-provider-momento/issues/66)) ([a32d46e](https://github.com/momentohq/terraform-provider-momento/commit/a32d46e86ca3b799f0fe7b57b803d5eede92ffe3))

## [0.4.0](https://github.com/momentohq/terraform-provider-momento/compare/v0.3.2...v0.4.0) (2026-02-25)


### Features

* add optional metrics_config to create object store and support object store updates ([#63](https://github.com/momentohq/terraform-provider-momento/issues/63)) ([ed44a7b](https://github.com/momentohq/terraform-provider-momento/commit/ed44a7b431fc664cf05bd305229dd16e3a267522))

## [0.3.2](https://github.com/momentohq/terraform-provider-momento/compare/v0.3.1...v0.3.2) (2026-02-25)


### Bug Fixes

* cluster and object store improvements, docs, examples ([#61](https://github.com/momentohq/terraform-provider-momento/issues/61)) ([966c19b](https://github.com/momentohq/terraform-provider-momento/commit/966c19b4adfb0ffc1572ac208e69cff681aa2622))

## [0.3.1](https://github.com/momentohq/terraform-provider-momento/compare/v0.3.0...v0.3.1) (2026-02-14)


### Miscellaneous

* release 0.3.1 ([#59](https://github.com/momentohq/terraform-provider-momento/issues/59)) ([a5fe387](https://github.com/momentohq/terraform-provider-momento/commit/a5fe3878526fac374ebf1cd12ea69c912f4d6748))

## [0.3.0](https://github.com/momentohq/terraform-provider-momento/compare/v0.2.2...v0.3.0) (2026-02-14)


### Features

* add support for authenticating with v2 api keys ([#56](https://github.com/momentohq/terraform-provider-momento/issues/56)) ([057c274](https://github.com/momentohq/terraform-provider-momento/commit/057c27420708f054c4997403acdda2a1dac76317))
* support object store control plane commands ([#58](https://github.com/momentohq/terraform-provider-momento/issues/58)) ([05fa54e](https://github.com/momentohq/terraform-provider-momento/commit/05fa54e058e785c86b8ec6037a0349df5608e710))
* support valkey cluster control plane commands ([#57](https://github.com/momentohq/terraform-provider-momento/issues/57)) ([a9cc05c](https://github.com/momentohq/terraform-provider-momento/commit/a9cc05c54dfd0b4cd2e619443fd494190f463704))


### Miscellaneous

* update license file and CI git diff check ([#54](https://github.com/momentohq/terraform-provider-momento/issues/54)) ([fbbeaa7](https://github.com/momentohq/terraform-provider-momento/commit/fbbeaa7a4f7d1ddff88042cc617ae98a32193beb))

## [0.2.2](https://github.com/momentohq/terraform-provider-momento/compare/v0.2.1...v0.2.2) (2024-07-29)


### Miscellaneous

* **deps:** bump github.com/hashicorp/terraform-plugin-framework ([#24](https://github.com/momentohq/terraform-provider-momento/issues/24)) ([3a630d4](https://github.com/momentohq/terraform-provider-momento/commit/3a630d47033ca1bbfc879daa44c4da7e13d82a0b))
* **deps:** bump github.com/hashicorp/terraform-plugin-testing ([#25](https://github.com/momentohq/terraform-provider-momento/issues/25)) ([e3f7d8a](https://github.com/momentohq/terraform-provider-momento/commit/e3f7d8a2f91c04f30f3de837654adc80d442dd0e))
* **deps:** bump github.com/momentohq/client-sdk-go ([#30](https://github.com/momentohq/terraform-provider-momento/issues/30)) ([8ed8e35](https://github.com/momentohq/terraform-provider-momento/commit/8ed8e35980a3dd2ad3a830182af9b2ebdb043a97))
* update secret name in release workflow file ([#33](https://github.com/momentohq/terraform-provider-momento/issues/33)) ([49c0bad](https://github.com/momentohq/terraform-provider-momento/commit/49c0bad7e5a8f5b4581139469a48d3777cf4a2ba))

## [0.2.1](https://github.com/momentohq/terraform-provider-momento/compare/v0.2.0...v0.2.1) (2024-07-29)


### Miscellaneous

* update release workflow actions versions ([#31](https://github.com/momentohq/terraform-provider-momento/issues/31)) ([3984b5a](https://github.com/momentohq/terraform-provider-momento/commit/3984b5ab44e7e939019ef5f456b60d9f7c8ef172))

## [0.2.0](https://github.com/momentohq/terraform-provider-momento/compare/v0.1.0...v0.2.0) (2024-07-19)


### Features

* **leaderboard:** adding leaderboard ([#23](https://github.com/momentohq/terraform-provider-momento/issues/23)) ([d702cd8](https://github.com/momentohq/terraform-provider-momento/commit/d702cd8992b7e60d0d13be667414878c2140234b))


### Miscellaneous

* update link in readme to point to official provider in registry ([#16](https://github.com/momentohq/terraform-provider-momento/issues/16)) ([354e56e](https://github.com/momentohq/terraform-provider-momento/commit/354e56e0e07ee4f96c855fdee128d4e6afa68f7e))
* update readme ([#18](https://github.com/momentohq/terraform-provider-momento/issues/18)) ([69333f8](https://github.com/momentohq/terraform-provider-momento/commit/69333f849db8e6f1abf290999976767fd2deabcb))

## 0.1.0 (2024-06-13)


### Features

* add contributing doc with instructions for testing locally, update package name to use momentohq ([#7](https://github.com/momentohq/terraform-provider-momento/issues/7)) ([d242374](https://github.com/momentohq/terraform-provider-momento/commit/d242374938930fd4ef063345816014cdb559242e))
* switch from auth token to api key verbiage ([#8](https://github.com/momentohq/terraform-provider-momento/issues/8)) ([37d332c](https://github.com/momentohq/terraform-provider-momento/commit/37d332c84dae993060e126e12ffe834d370389b3))


### Bug Fixes

* ListCaches does not need NextToken, update tests, update comments ([#10](https://github.com/momentohq/terraform-provider-momento/issues/10)) ([c090e17](https://github.com/momentohq/terraform-provider-momento/commit/c090e175c5d8455e14f5379376a606457dd5fd92))
* remove unnecessary line in go.mod and update readme and contributing docs for clarity ([#13](https://github.com/momentohq/terraform-provider-momento/issues/13)) ([8aa7aa0](https://github.com/momentohq/terraform-provider-momento/commit/8aa7aa0636e9f226ce046d40f71bb5fc08216844))


### Miscellaneous

* add github actions workflow to generate Momento readme ([c63bd2f](https://github.com/momentohq/terraform-provider-momento/commit/c63bd2f24f8cf154e5d7d3f3a3a5494ed3922ee9))
* add release-please to create git tags and releases from PRs ([#11](https://github.com/momentohq/terraform-provider-momento/issues/11)) ([411eb4c](https://github.com/momentohq/terraform-provider-momento/commit/411eb4ccdcd3205452df813e5fb611eeaa61db3c))
* re-enable release workflow ([#15](https://github.com/momentohq/terraform-provider-momento/issues/15)) ([992ec2f](https://github.com/momentohq/terraform-provider-momento/commit/992ec2f486beba75eb87d85c264e158d723f51a0))
* release 0.1.0 ([#14](https://github.com/momentohq/terraform-provider-momento/issues/14)) ([bea590a](https://github.com/momentohq/terraform-provider-momento/commit/bea590aab3ec630ea9ce89e724f4c07972561831))
* turn off github actions for now ([604d396](https://github.com/momentohq/terraform-provider-momento/commit/604d396cf001a139ee53832c7f3c397f4f2d0c00))
* update deps and testing workflow ([#9](https://github.com/momentohq/terraform-provider-momento/issues/9)) ([e798f82](https://github.com/momentohq/terraform-provider-momento/commit/e798f82b0c79cd40790f16f86ff647834339bdb7))
* upgrade deps ([#11](https://github.com/momentohq/terraform-provider-momento/issues/11)) ([4b4f108](https://github.com/momentohq/terraform-provider-momento/commit/4b4f10851b27dfe0a4b4cc708b9949ba435fc906))
* use apache-2.0 license instead ([8a2e745](https://github.com/momentohq/terraform-provider-momento/commit/8a2e74562d0be0931d98a84e0529ea229590dbc4))

## 0.1.0 (Unreleased)

FEATURES:
