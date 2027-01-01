# Changelog

## [1.29.0](https://github.com/slice-soft/keel/compare/v1.28.3...v1.29.0) (2027-01-01)


### Features

* **new:** ask one question instead of eight ([#86](https://github.com/slice-soft/keel/issues/86)) ([007eabe](https://github.com/slice-soft/keel/commit/007eabecf6c73496e259efaf7769b77fc7d4bf7a))

## [1.28.3](https://github.com/slice-soft/keel/compare/v1.28.2...v1.28.3) (2027-01-01)


### Bug Fixes

* **new:** use Air's entrypoint instead of the deprecated build.bin ([#84](https://github.com/slice-soft/keel/issues/84)) ([94237c9](https://github.com/slice-soft/keel/commit/94237c9c44cfbe2093e92d40d573aca37bfd69b3))

## [1.28.2](https://github.com/slice-soft/keel/compare/v1.28.1...v1.28.2) (2027-01-01)


### Bug Fixes

* **add:** retry transient GitHub download failures; rewrite README ([#80](https://github.com/slice-soft/keel/issues/80)) ([278f4d8](https://github.com/slice-soft/keel/commit/278f4d81cb74faecdd7632108e9c8f0484d95e94))

## [1.28.1](https://github.com/slice-soft/keel/compare/v1.28.0...v1.28.1) (2026-12-05)


### Bug Fixes

* **add:** refresh a stale registry for unknown aliases; smoke dr-mail ([#76](https://github.com/slice-soft/keel/issues/76)) ([b831da5](https://github.com/slice-soft/keel/commit/b831da530b8a1cd76317cf92c13f0cf4226fd930))
* **add:** refresh the registry when an alias is missing from the cached copy ([b831da5](https://github.com/slice-soft/keel/commit/b831da530b8a1cd76317cf92c13f0cf4226fd930))

## [1.28.0](https://github.com/slice-soft/keel/compare/v1.27.0...v1.28.0) (2026-11-30)


### Features

* keel generate scheduler registers jobs with ss-keel-cron when installed ([#74](https://github.com/slice-soft/keel/issues/74)) ([2ba3f92](https://github.com/slice-soft/keel/commit/2ba3f92adc4352878c406ef2979e6b33f63216dc))
* main_code after_app places global middlewares ahead of other setups; services smoke test ([#73](https://github.com/slice-soft/keel/issues/73)) ([194cb35](https://github.com/slice-soft/keel/commit/194cb35c3233587bd1bde40608fadda4fa4202ac))

## [1.27.0](https://github.com/slice-soft/keel/compare/v1.26.1...v1.27.0) (2026-11-30)


### Features

* require Go 1.26; new projects target Go 1.26 ([#71](https://github.com/slice-soft/keel/issues/71)) ([9c5cfb5](https://github.com/slice-soft/keel/commit/9c5cfb5a4e8b1ef983b427dfe42962fd12927450))

## [1.26.1](https://github.com/slice-soft/keel/compare/v1.26.0...v1.26.1) (2026-11-29)


### Bug Fixes

* **add:** install the release the manifest was read from ([#69](https://github.com/slice-soft/keel/issues/69)) ([95b6e50](https://github.com/slice-soft/keel/commit/95b6e505249d97ca66fa1ed1b19b8a2851656057))

## [1.26.0](https://github.com/slice-soft/keel/compare/v1.25.0...v1.26.0) (2026-11-29)


### Features

* projects without internal/, grouped main.go calls, generate help, doctor replace check ([#67](https://github.com/slice-soft/keel/issues/67)) ([a7313e4](https://github.com/slice-soft/keel/commit/a7313e4cec860a6e0cb9a2808b2e82b58d783ae8))

## [1.25.0](https://github.com/slice-soft/keel/compare/v1.24.0...v1.25.0) (2026-11-28)


### Features

* keel add registers addons with DevPanel ([#65](https://github.com/slice-soft/keel/issues/65)) ([872538e](https://github.com/slice-soft/keel/commit/872538ef2be2baa88e19ca120627737ee1412a6c))

## [1.24.0](https://github.com/slice-soft/keel/compare/v1.23.0...v1.24.0) (2026-11-28)


### Features

* ecosystem smoke test and clearer doctor tidy errors ([#61](https://github.com/slice-soft/keel/issues/61)) ([9fe3bda](https://github.com/slice-soft/keel/commit/9fe3bda1d6501281b174aedc3687e11f69eb40c0))


### Bug Fixes

* generated code compiles in every generator combination ([#62](https://github.com/slice-soft/keel/issues/62)) ([c11e533](https://github.com/slice-soft/keel/commit/c11e5332c73921d5bbffcc11a50e4887359c413e))

## [1.23.0](https://github.com/slice-soft/keel/compare/v1.22.0...v1.23.0) (2026-09-02)


### Features

* doctor reports when the addon version check could not run ([#59](https://github.com/slice-soft/keel/issues/59)) ([9d9ba42](https://github.com/slice-soft/keel/commit/9d9ba42ac69a2602825672dc97dbbacd9a4e19b9))

## [1.22.0](https://github.com/slice-soft/keel/compare/v1.21.0...v1.22.0) (2026-09-02)


### Features

* generate base SQL schema for GORM modules and check it in doctor ([#57](https://github.com/slice-soft/keel/issues/57)) ([138fbea](https://github.com/slice-soft/keel/commit/138fbeaaab06c9b1b86d16fbcbb1b14706f2bbaa))

## [1.21.0](https://github.com/slice-soft/keel/compare/v1.20.0...v1.21.0) (2026-05-11)


### Features

* implement addon version checks and update notifications in CLI ([115f5fd](https://github.com/slice-soft/keel/commit/115f5fd0e59c5c627701657bf76c0383eb5fc40b))

## [1.20.0](https://github.com/slice-soft/keel/compare/v1.19.0...v1.20.0) (2026-05-08)


### Features

* add addon management commands for Keel CLI ([#51](https://github.com/slice-soft/keel/issues/51)) ([4ea45be](https://github.com/slice-soft/keel/commit/4ea45be53a427cac0c783ff8030d0a3e7997b08e))

## [1.19.0](https://github.com/slice-soft/keel/compare/v1.18.0...v1.19.0) (2026-05-06)


### Features

* implement upgrade command for Keel CLI with installation detection and update instructions ([#49](https://github.com/slice-soft/keel/issues/49)) ([e35ca5d](https://github.com/slice-soft/keel/commit/e35ca5dec3e744fa40c8526c431fd05fe42679f2))

## [1.18.0](https://github.com/slice-soft/keel/compare/v1.17.0...v1.18.0) (2026-04-22)


### Features

* add OAuth configuration checks and enhance go.mod update summary ([#46](https://github.com/slice-soft/keel/issues/46)) ([e529725](https://github.com/slice-soft/keel/commit/e5297254acdbe6a358511a2f95a015654e5739ef))

## [1.17.0](https://github.com/slice-soft/keel/compare/v1.16.0...v1.17.0) (2026-04-22)


### Features

* implement rollback mechanism for addon installation and enhance keel.toml validation ([#44](https://github.com/slice-soft/keel/issues/44)) ([dbace96](https://github.com/slice-soft/keel/commit/dbace96a65d6d45edccdd2ea440091e32177a709))

## [1.16.0](https://github.com/slice-soft/keel/compare/v1.15.0...v1.16.0) (2026-04-20)


### Features

* add telemetry command for managing anonymous usage data collection ([#42](https://github.com/slice-soft/keel/issues/42)) ([a825b3c](https://github.com/slice-soft/keel/commit/a825b3c149c71c45c75a8e8647e2fa0c303f4edc))

## [1.15.0](https://github.com/slice-soft/keel/compare/v1.14.0...v1.15.0) (2026-03-27)


### Features

* refactor repository generation and enhance error handling; add tests for app properties parsing and tidy command execution ([#40](https://github.com/slice-soft/keel/issues/40)) ([58f32dd](https://github.com/slice-soft/keel/commit/58f32ddc63cda724e31d5dd91c5a32798e748408))

## [1.14.0](https://github.com/slice-soft/keel/compare/v1.13.0...v1.14.0) (2026-03-26)


### Features

* enhance addon installation prompts with auto-approval and non-interactive options; add warnings for insecure placeholder secrets in doctor checks ([#38](https://github.com/slice-soft/keel/issues/38)) ([9ddd656](https://github.com/slice-soft/keel/commit/9ddd6567bde256ab499436e521863c3d65f80ade))

## [1.13.0](https://github.com/slice-soft/keel/compare/v1.12.0...v1.13.0) (2026-03-26)


### Features

* add `keel env` command group for managing environment variables ([#31](https://github.com/slice-soft/keel/issues/31)) ([121e13a](https://github.com/slice-soft/keel/commit/121e13a545e342c7edfce805968ea82e84882782))
* add addon management functionality ([#3](https://github.com/slice-soft/keel/issues/3)) ([d87f64a](https://github.com/slice-soft/keel/commit/d87f64a7b1243377fc73e3fce9740e8af42f335b))
* add build info retrieval and associated tests ([#7](https://github.com/slice-soft/keel/issues/7)) ([8747665](https://github.com/slice-soft/keel/commit/87476656fc3790aa5e08c13557a388a884530cbf))
* add support for dependency installation and partial updates in addons ([#19](https://github.com/slice-soft/keel/issues/19)) ([a36c190](https://github.com/slice-soft/keel/commit/a36c19094d99261f4c5f5349cd63923cbd72e8cf))
* add support for MongoDB repository backend and enhance generation logic ([#11](https://github.com/slice-soft/keel/issues/11)) ([8083a20](https://github.com/slice-soft/keel/commit/8083a203cf99200b325f2cf414f1308d2f4a96a4))
* add support for skipping initial commit and enhance main code insertion logic ([#25](https://github.com/slice-soft/keel/issues/25)) ([c8c09ab](https://github.com/slice-soft/keel/commit/c8c09ab2e6de8801dda7ea77ddd65ca90b558e5d))
* add tests for dependency handling and project readiness checks ([#35](https://github.com/slice-soft/keel/issues/35)) ([b7ec1a7](https://github.com/slice-soft/keel/commit/b7ec1a72983f826cfe1c6e72501397db66b3a4f8))
* **cli:** add generate subcommand ([d2c402e](https://github.com/slice-soft/keel/commit/d2c402e695ceec4dd5904af7f8dd34f6ca256d7a))
* **cli:** add main entry point ([bf9d9f6](https://github.com/slice-soft/keel/commit/bf9d9f6b71de5b79e03b7d0fb1e8199c67623b22))
* **cli:** add new subcommand for project scaffolding ([918d889](https://github.com/slice-soft/keel/commit/918d8892ac4ecb0e0fed7801afe6a2be1e77a583))
* **cli:** add run subcommand ([649701c](https://github.com/slice-soft/keel/commit/649701c6aea1045d661f6664034bc053a3ed8a97))
* **cli:** add upgrade subcommand ([61c2f67](https://github.com/slice-soft/keel/commit/61c2f675c727da7fd413f155fe7612c257870f9e))
* **cli:** implement root command with version management ([8a0f956](https://github.com/slice-soft/keel/commit/8a0f9562a8d5887e6cddb3fd92a5d9da30663004))
* complete cli ([#1](https://github.com/slice-soft/keel/issues/1)) ([3cdcc07](https://github.com/slice-soft/keel/commit/3cdcc07ceabd7c2c5c88cf4aca84092d5138d3cd))
* enhance module generation to use plural routes and improve entity templates ([#21](https://github.com/slice-soft/keel/issues/21)) ([1a903c2](https://github.com/slice-soft/keel/commit/1a903c2e62183e3e6f5b4b2cc53dab26d36b6222))
* enhance module generation with test file creation and update entity templates ([#17](https://github.com/slice-soft/keel/issues/17)) ([88e0a9d](https://github.com/slice-soft/keel/commit/88e0a9dd10c647ac8826d3e27bb4a4bd9b735cb3))
* enhance project setup and normalization features, add support for note steps in addons ([#27](https://github.com/slice-soft/keel/issues/27)) ([31f6029](https://github.com/slice-soft/keel/commit/31f602921f4759f77acbdd1dec61ce2fab1d1770))
* **generator:** implement template-based code generator ([aeb075e](https://github.com/slice-soft/keel/commit/aeb075eba16dd2d9a11b4cfdbfdc0933fc780d6e))
* refactor configuration handling and add application.properties support ([#33](https://github.com/slice-soft/keel/issues/33)) ([e154183](https://github.com/slice-soft/keel/commit/e154183c5977b8dd628e7718fd7d143ab39f7966))
* refactor go mod tidy handling and add tests for module generation ([#29](https://github.com/slice-soft/keel/issues/29)) ([8ba68ae](https://github.com/slice-soft/keel/commit/8ba68ae909455e82a6ee1c93fd9561af944a0778))
* **templates:** add code generation templates ([f96fcfd](https://github.com/slice-soft/keel/commit/f96fcfd1223e0964be713ddcf9faa6265eadd32f))
* **updater:** add module version checking ([46bdf5b](https://github.com/slice-soft/keel/commit/46bdf5b3b749edd1b6e12f6e2fac3dd3f4b9baa8))


### Bug Fixes

* correct ldflags and update version command in goreleaser configuration ([#5](https://github.com/slice-soft/keel/issues/5)) ([c111a99](https://github.com/slice-soft/keel/commit/c111a992e8f91614bda9438d8dd4fd63e4f0a599))
* support mongo ([#13](https://github.com/slice-soft/keel/issues/13)) ([f782215](https://github.com/slice-soft/keel/commit/f7822151746b7bcdacc22ccf259efa1cd09d9bea))
* update DTOs and repository templates to include CreatedAt and UpdatedAt fields ([#23](https://github.com/slice-soft/keel/issues/23)) ([9af332e](https://github.com/slice-soft/keel/commit/9af332e68131147e7abd3b314596ef4ca72e4ecc))
* update imports to use contracts package and adjust related types ([#15](https://github.com/slice-soft/keel/issues/15)) ([1d3d5b7](https://github.com/slice-soft/keel/commit/1d3d5b76a32a433e6413b1430f9f202c75130e1c))
* update installation instructions and enhance build info handling ([#9](https://github.com/slice-soft/keel/issues/9)) ([5887230](https://github.com/slice-soft/keel/commit/5887230836e955dcd8b0802d319dd032f367c800))

## [1.12.0](https://github.com/slice-soft/keel/compare/v1.11.0...v1.12.0) (2026-03-26)


### Features

* add tests for dependency handling and project readiness checks ([#35](https://github.com/slice-soft/keel/issues/35)) ([b7ec1a7](https://github.com/slice-soft/keel/commit/b7ec1a72983f826cfe1c6e72501397db66b3a4f8))

## [1.11.0](https://github.com/slice-soft/keel/compare/v1.10.0...v1.11.0) (2026-03-25)


### Features

* refactor configuration handling and add application.properties support ([#33](https://github.com/slice-soft/keel/issues/33)) ([e154183](https://github.com/slice-soft/keel/commit/e154183c5977b8dd628e7718fd7d143ab39f7966))

## [1.10.0](https://github.com/slice-soft/keel/compare/v1.9.0...v1.10.0) (2026-03-25)


### Features

* add `keel env` command group for managing environment variables ([#31](https://github.com/slice-soft/keel/issues/31)) ([121e13a](https://github.com/slice-soft/keel/commit/121e13a545e342c7edfce805968ea82e84882782))

## [1.9.0](https://github.com/slice-soft/keel/compare/v1.8.0...v1.9.0) (2026-03-21)


### Features

* refactor go mod tidy handling and add tests for module generation ([#29](https://github.com/slice-soft/keel/issues/29)) ([8ba68ae](https://github.com/slice-soft/keel/commit/8ba68ae909455e82a6ee1c93fd9561af944a0778))

## [1.8.0](https://github.com/slice-soft/keel/compare/v1.7.0...v1.8.0) (2026-03-17)


### Features

* enhance project setup and normalization features, add support for note steps in addons ([#27](https://github.com/slice-soft/keel/issues/27)) ([31f6029](https://github.com/slice-soft/keel/commit/31f602921f4759f77acbdd1dec61ce2fab1d1770))

## [1.7.0](https://github.com/slice-soft/keel/compare/v1.6.1...v1.7.0) (2026-03-17)


### Features

* add support for skipping initial commit and enhance main code insertion logic ([#25](https://github.com/slice-soft/keel/issues/25)) ([c8c09ab](https://github.com/slice-soft/keel/commit/c8c09ab2e6de8801dda7ea77ddd65ca90b558e5d))

## [1.6.1](https://github.com/slice-soft/keel/compare/v1.6.0...v1.6.1) (2026-03-17)


### Bug Fixes

* update DTOs and repository templates to include CreatedAt and UpdatedAt fields ([#23](https://github.com/slice-soft/keel/issues/23)) ([9af332e](https://github.com/slice-soft/keel/commit/9af332e68131147e7abd3b314596ef4ca72e4ecc))

## [1.6.0](https://github.com/slice-soft/keel/compare/v1.5.0...v1.6.0) (2026-03-16)


### Features

* enhance module generation to use plural routes and improve entity templates ([#21](https://github.com/slice-soft/keel/issues/21)) ([1a903c2](https://github.com/slice-soft/keel/commit/1a903c2e62183e3e6f5b4b2cc53dab26d36b6222))

## [1.5.0](https://github.com/slice-soft/keel/compare/v1.4.0...v1.5.0) (2026-03-15)


### Features

* add support for dependency installation and partial updates in addons ([#19](https://github.com/slice-soft/keel/issues/19)) ([a36c190](https://github.com/slice-soft/keel/commit/a36c19094d99261f4c5f5349cd63923cbd72e8cf))

## [1.4.0](https://github.com/slice-soft/keel/compare/v1.3.2...v1.4.0) (2026-03-12)


### Features

* enhance module generation with test file creation and update entity templates ([#17](https://github.com/slice-soft/keel/issues/17)) ([88e0a9d](https://github.com/slice-soft/keel/commit/88e0a9dd10c647ac8826d3e27bb4a4bd9b735cb3))

## [1.3.2](https://github.com/slice-soft/keel/compare/v1.3.1...v1.3.2) (2026-03-11)


### Bug Fixes

* update imports to use contracts package and adjust related types ([#15](https://github.com/slice-soft/keel/issues/15)) ([1d3d5b7](https://github.com/slice-soft/keel/commit/1d3d5b76a32a433e6413b1430f9f202c75130e1c))

## [1.3.1](https://github.com/slice-soft/keel/compare/v1.3.0...v1.3.1) (2026-03-11)


### Bug Fixes

* support mongo ([#13](https://github.com/slice-soft/keel/issues/13)) ([f782215](https://github.com/slice-soft/keel/commit/f7822151746b7bcdacc22ccf259efa1cd09d9bea))

## [1.3.0](https://github.com/slice-soft/keel/compare/v1.2.1...v1.3.0) (2026-03-08)


### Features

* add support for MongoDB repository backend and enhance generation logic ([#11](https://github.com/slice-soft/keel/issues/11)) ([8083a20](https://github.com/slice-soft/keel/commit/8083a203cf99200b325f2cf414f1308d2f4a96a4))

## [1.2.1](https://github.com/slice-soft/keel/compare/v1.2.0...v1.2.1) (2026-03-08)


### Bug Fixes

* update installation instructions and enhance build info handling ([#9](https://github.com/slice-soft/keel/issues/9)) ([5887230](https://github.com/slice-soft/keel/commit/5887230836e955dcd8b0802d319dd032f367c800))

## [1.2.0](https://github.com/slice-soft/keel/compare/v1.1.1...v1.2.0) (2026-03-07)


### Features

* add build info retrieval and associated tests ([#7](https://github.com/slice-soft/keel/issues/7)) ([8747665](https://github.com/slice-soft/keel/commit/87476656fc3790aa5e08c13557a388a884530cbf))

## [1.1.1](https://github.com/slice-soft/keel/compare/v1.1.0...v1.1.1) (2026-03-07)


### Bug Fixes

* correct ldflags and update version command in goreleaser configuration ([#5](https://github.com/slice-soft/keel/issues/5)) ([c111a99](https://github.com/slice-soft/keel/commit/c111a992e8f91614bda9438d8dd4fd63e4f0a599))

## [1.1.0](https://github.com/slice-soft/keel/compare/v1.0.0...v1.1.0) (2026-03-07)


### Features

* add addon management functionality ([#3](https://github.com/slice-soft/keel/issues/3)) ([d87f64a](https://github.com/slice-soft/keel/commit/d87f64a7b1243377fc73e3fce9740e8af42f335b))

## 1.0.0 (2026-03-05)


### Features

* **cli:** add generate subcommand ([d2c402e](https://github.com/slice-soft/keel/commit/d2c402e695ceec4dd5904af7f8dd34f6ca256d7a))
* **cli:** add main entry point ([bf9d9f6](https://github.com/slice-soft/keel/commit/bf9d9f6b71de5b79e03b7d0fb1e8199c67623b22))
* **cli:** add new subcommand for project scaffolding ([918d889](https://github.com/slice-soft/keel/commit/918d8892ac4ecb0e0fed7801afe6a2be1e77a583))
* **cli:** add run subcommand ([649701c](https://github.com/slice-soft/keel/commit/649701c6aea1045d661f6664034bc053a3ed8a97))
* **cli:** add upgrade subcommand ([61c2f67](https://github.com/slice-soft/keel/commit/61c2f675c727da7fd413f155fe7612c257870f9e))
* **cli:** implement root command with version management ([8a0f956](https://github.com/slice-soft/keel/commit/8a0f9562a8d5887e6cddb3fd92a5d9da30663004))
* complete cli ([#1](https://github.com/slice-soft/keel/issues/1)) ([3cdcc07](https://github.com/slice-soft/keel/commit/3cdcc07ceabd7c2c5c88cf4aca84092d5138d3cd))
* **generator:** implement template-based code generator ([aeb075e](https://github.com/slice-soft/keel/commit/aeb075eba16dd2d9a11b4cfdbfdc0933fc780d6e))
* **templates:** add code generation templates ([f96fcfd](https://github.com/slice-soft/keel/commit/f96fcfd1223e0964be713ddcf9faa6265eadd32f))
* **updater:** add module version checking ([46bdf5b](https://github.com/slice-soft/keel/commit/46bdf5b3b749edd1b6e12f6e2fac3dd3f4b9baa8))
