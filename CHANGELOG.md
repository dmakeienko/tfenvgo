# [2.0.0](https://github.com/dmakeienko/tfenvgo/compare/v1.7.1...v2.0.0) (2026-04-13)


### Bug Fixes

* `listRemote` fetch error; implement pagination for tofu releases ([f71c910](https://github.com/dmakeienko/tfenvgo/commit/f71c91016bb5caa58878ecaf0ddc593885f323ad))


### Features

* add support for OpenTofu ([8d72272](https://github.com/dmakeienko/tfenvgo/commit/8d72272af5c8ab836a9d12c80436de333ef4a5a5))


### BREAKING CHANGES

* support for opentofu

## [2.1.0](https://github.com/dmakeienko/tfenvgo/compare/v2.0.5...v2.1.0) (2026-12-29)


### Features

* verify downloads against signed checksums ([#52](https://github.com/dmakeienko/tfenvgo/issues/52)) ([8c4b936](https://github.com/dmakeienko/tfenvgo/commit/8c4b936907f031ea0ca18aa9f0cb09578b710a87))


### Bug Fixes

* parse ~&gt; and .terraform-version the way they are documented ([d3ee52a](https://github.com/dmakeienko/tfenvgo/commit/d3ee52ae4aaa7a9d2c421e06963a0c99dee54591))
* reject unsupported --flavor and TFENVGO_FLAVOR values ([ced7a34](https://github.com/dmakeienko/tfenvgo/commit/ced7a34e99b1db41982f0f9ba375dde405183719))
* return errors from commands and keep the current version on failure ([323b322](https://github.com/dmakeienko/tfenvgo/commit/323b32263fc01012966af9be67696fbcf111a695))


### CI/CD

* run tests on pushes and pull requests ([937e982](https://github.com/dmakeienko/tfenvgo/commit/937e9829745f92925895ac3e371235aa934f6376))

## [2.0.5](https://github.com/dmakeienko/tfenvgo/compare/v2.0.4...v2.0.5) (2026-12-28)


### Chores

* Update Go version from 1.27.4 to 1.27.5 ([10ce22a](https://github.com/dmakeienko/tfenvgo/commit/10ce22a2c595476898d75cd67b8dad0fc88af7d5))
* Update Go version from 1.27.4 to 1.27.5 ([7ca8c5d](https://github.com/dmakeienko/tfenvgo/commit/7ca8c5d6539355d1c0539c392de5c7b05af0e368))


### Dependencies

* **deps:** bump golang.org/x/net ([f80b65e](https://github.com/dmakeienko/tfenvgo/commit/f80b65ee976b0eebeb0100a310432a482c7f1041))
* **deps:** bump golang.org/x/net from 0.63.0 to 0.64.0 in the go-dependencies group ([dee5386](https://github.com/dmakeienko/tfenvgo/commit/dee53865ca964689c244f65a6ad02cb650608385))
* **deps:** bump the github-actions group across 1 directory with 2 updates ([2da7403](https://github.com/dmakeienko/tfenvgo/commit/2da7403d826e460fbac538c3c0a4af9933f8d453))
* **deps:** bump the github-actions group across 1 directory with 2 updates ([0ef3735](https://github.com/dmakeienko/tfenvgo/commit/0ef37358577efd0cddc86b7aa2e00a35943b668c))

## [2.0.4](https://github.com/dmakeienko/tfenvgo/compare/v2.0.3...v2.0.4) (2026-12-01)


### Bug Fixes

* **uninstall:** report error when version is not installed ([28ace96](https://github.com/dmakeienko/tfenvgo/commit/28ace9695fb2012e3b07b980b2ceef0ebd541803))


### Dependencies

* **deps:** bump actions/setup-go ([f084fc1](https://github.com/dmakeienko/tfenvgo/commit/f084fc11b95c358d4c4ba641a184d4292b6da71b))
* **deps:** bump actions/setup-go from 7.0.0 to 7.1.0 in the github-actions group ([9aeb9a0](https://github.com/dmakeienko/tfenvgo/commit/9aeb9a0043fba52a9bfec3e58a9d0d3f7d36ffdf))
* **deps:** bump golang.org/x/net ([f686675](https://github.com/dmakeienko/tfenvgo/commit/f686675689e470b794edb49eb017e21afcdbeb9f))
* **deps:** bump golang.org/x/net from 0.61.0 to 0.63.0 in the go-dependencies group ([877fc29](https://github.com/dmakeienko/tfenvgo/commit/877fc29ba2142a972c5a01061356872fe08321e4))

## [2.0.3](https://github.com/dmakeienko/tfenvgo/compare/v2.0.2...v2.0.3) (2026-11-18)


### Dependencies

* **deps:** bump go to 1.27.4 ([8e7415d](https://github.com/dmakeienko/tfenvgo/commit/8e7415d3d245ca57256a874a6774356a0d2f6a19))
* **deps:** bump golang.org/x/net ([3fce519](https://github.com/dmakeienko/tfenvgo/commit/3fce5190a4646f4622abce01b40ec4d12befc5b4))
* **deps:** bump golang.org/x/net from 0.58.0 to 0.59.0 in the go-dependencies group ([d40056a](https://github.com/dmakeienko/tfenvgo/commit/d40056a1ea6618ff0fbebfddc772789cf6a10c02))
* **deps:** bump golang.org/x/net from 0.59.0 to 0.61.0 in the go-dependencies group ([2ed0db2](https://github.com/dmakeienko/tfenvgo/commit/2ed0db2013f37f61ce500e91b803eaa85f16f726))
* **deps:** bump golang.org/x/net in the go-dependencies group ([f813ed5](https://github.com/dmakeienko/tfenvgo/commit/f813ed5fd56f235967b04a140d7f51545a498d94))
* **deps:** bump goreleaser/goreleaser-action ([cd673bd](https://github.com/dmakeienko/tfenvgo/commit/cd673bd22d7a81cec402cbb5aa8705214248fdc0))
* **deps:** bump goreleaser/goreleaser-action from 7.2.3 to 7.3.0 in the github-actions group ([0d3fc47](https://github.com/dmakeienko/tfenvgo/commit/0d3fc47cd78efaa16fb5b1bcac01b4c62b5e93ba))

## [2.0.2](https://github.com/dmakeienko/tfenvgo/compare/v2.0.1...v2.0.2) (2026-09-01)


### Bug Fixes

* low default timeout value fails download biinary on slow internet connection ([7cbb901](https://github.com/dmakeienko/tfenvgo/commit/7cbb901a14682acf26ec75e1abbcf35e05878af5))

## [2.0.1](https://github.com/dmakeienko/tfenvgo/compare/v2.0.0...v2.0.1) (2026-08-19)


### CI/CD

* add dependabot config ([7bb7f71](https://github.com/dmakeienko/tfenvgo/commit/7bb7f71b89d08580439bc04e90d46b3d047e2d54))
* add homebrew upload ([c6be90a](https://github.com/dmakeienko/tfenvgo/commit/c6be90a875f9dfebcc9e24a35f8b5e5bfded8c4b))
* add homebrew upload ([ec8c7c0](https://github.com/dmakeienko/tfenvgo/commit/ec8c7c0d61b139ec6762c336ba6ef27dbe6e493f))
* change PAT to GITHUB_TOKEN ([a5ed200](https://github.com/dmakeienko/tfenvgo/commit/a5ed2000377831418f1e02c106e7f47dcf3067c5))
* fix dependabot.yml placing ([8f478f2](https://github.com/dmakeienko/tfenvgo/commit/8f478f2c214469a7d4a3ba81734371d8105b0346))
* migrate from deprecated govulncheck action ([a2bca0a](https://github.com/dmakeienko/tfenvgo/commit/a2bca0a219d61788f145bbd3a88a6788bfa16435))
* migrate from deprecated govulncheck action ([5be5bfe](https://github.com/dmakeienko/tfenvgo/commit/5be5bfe93fcb1fa4e2c7ef815e7af1d4d0a4f7d1))
* migrate from semantic-release to release-please ([43cfc92](https://github.com/dmakeienko/tfenvgo/commit/43cfc9250e178f0987fad94df4aca8fcb777649f))
* migrate to release-please with goreleaser ([2484ba7](https://github.com/dmakeienko/tfenvgo/commit/2484ba7e10a1b89d78aeb7060088d593ae55603a))
* release via homebrew ([67ef985](https://github.com/dmakeienko/tfenvgo/commit/67ef98508b32ccc7423baeed804c07e4e0bb04e8))
* rename merged ci and update rules ([44f2a05](https://github.com/dmakeienko/tfenvgo/commit/44f2a05d4f24630a683c71d8b961f01e1829e009))
* scope permissions to job level ([f0b4d74](https://github.com/dmakeienko/tfenvgo/commit/f0b4d74aac9c6e7ebad74084ba2086dfd0d7a425))


### Chores

* bump go to 1.26.6 ([1c1594f](https://github.com/dmakeienko/tfenvgo/commit/1c1594fcd48c70e7a72be216a04fab19e5a79819))


### Dependencies

* **deps-dev:** bump brace-expansion from 1.1.12 to 1.1.14 ([b6c3fc4](https://github.com/dmakeienko/tfenvgo/commit/b6c3fc43c639efc7f337c81871de9f4eb206e9ae))
* **deps-dev:** bump fast-uri from 3.1.0 to 3.1.2 ([e74517f](https://github.com/dmakeienko/tfenvgo/commit/e74517f4490e1a91c2be3b41f5f2be1bc4d0d076))
* **deps-dev:** bump fast-uri from 3.1.0 to 3.1.2 ([f9d4496](https://github.com/dmakeienko/tfenvgo/commit/f9d4496de608044a610d361719d825aba1ecfba6))
* **deps:** bump brace-expansion from 1.1.12 to 1.1.14 ([d5279b6](https://github.com/dmakeienko/tfenvgo/commit/d5279b6d938dd032dae849effbc5b3466084a7ca))
* **deps:** bump go to 1.26.4 ([a50934e](https://github.com/dmakeienko/tfenvgo/commit/a50934e575051126512994defed8784bdbf74016))
* **deps:** bump golang.org/x/net from 0.53.0 to 0.55.0 ([6f8659a](https://github.com/dmakeienko/tfenvgo/commit/6f8659a5837b7dd435e51c9fee09701961974297))
* **deps:** bump golang.org/x/net from 0.53.0 to 0.55.0 ([c963de5](https://github.com/dmakeienko/tfenvgo/commit/c963de55d57fcd2f752de6736ad8e22558c700e2))
* **deps:** bump the github-actions group with 4 updates ([bc8f59e](https://github.com/dmakeienko/tfenvgo/commit/bc8f59e6b66971efd08f9167c7f8c80afaffd6bf))
* **deps:** bump the github-actions group with 4 updates ([8923fa5](https://github.com/dmakeienko/tfenvgo/commit/8923fa5aa82f2005b58aca3611c3d817f5730626))
* **deps:** bump the go-dependencies group with 2 updates ([8597021](https://github.com/dmakeienko/tfenvgo/commit/85970210a8108236e7099071b48c1062b2f1455a))
* **deps:** bump the go-dependencies group with 2 updates ([acd40ed](https://github.com/dmakeienko/tfenvgo/commit/acd40ed861907b47b8269d7ac61d42a5d4e41664))

## [1.7.1](https://github.com/dmakeienko/tfenvgo/compare/v1.7.0...v1.7.1) (2026-04-12)


### Bug Fixes

* **chore:** upgrade go to 1.26.2 ([9947ed9](https://github.com/dmakeienko/tfenvgo/commit/9947ed989a9d09bfe604a2536fbe225a6c7a2cdd))

# [1.7.0](https://github.com/dmakeienko/tfenvgo/compare/v1.6.1...v1.7.0) (2025-08-15)


### Bug Fixes

* G115: integer overflow conversion uint64 -> int64 (gosec) ([a75917d](https://github.com/dmakeienko/tfenvgo/commit/a75917d49337b77906dbc7b49410da825a3c0c1f))
* getTerraformVersionConstraint() didnt close file ([6c2788c](https://github.com/dmakeienko/tfenvgo/commit/6c2788c4c4dcc03706f7bd234fa87ee0ecf0b9e8))


### Features

* add logger ([b3d4639](https://github.com/dmakeienko/tfenvgo/commit/b3d4639e6b44733dfda294371c9da3d2b081eda6))
* zip bomb vulnerability handling; use HTTPS to for remote calls ([7e23a47](https://github.com/dmakeienko/tfenvgo/commit/7e23a47bb97a12ec79f0d750c4ee6cdd1331ddd5))

## [1.6.1](https://github.com/dmakeienko/tfenvgo/compare/v1.6.0...v1.6.1) (2025-02-24)


### Bug Fixes

* fix getTerraformVersionConstraint() looking all directories recursively and encointering error that prevented proper constraint find ([1591e51](https://github.com/dmakeienko/tfenvgo/commit/1591e512cba3f050fc71c79613bc96882c6d42b9))

# [1.6.0](https://github.com/dmakeienko/tfenvgo/compare/v1.5.1...v1.6.0) (2025-02-23)


### Features

* implement `install/use/uninstall` with regex ([f2483c8](https://github.com/dmakeienko/tfenvgo/commit/f2483c89ace8a9a8fbbd9ad14d4d3b5f032bde5b))

## [1.5.1](https://github.com/dmakeienko/tfenvgo/compare/v1.5.0...v1.5.1) (2025-02-22)


### Bug Fixes

* fix `install` command allowing to download nonexistent files ([e71e010](https://github.com/dmakeienko/tfenvgo/commit/e71e0106d4d4acc2388134de82af4e3950b393b8))
* remove shell update func to prevent conflicts; update docs; `tfenvgo init` is now optional step, folder structure will be created automatically when executing `tfenvgo use` ([c3c7699](https://github.com/dmakeienko/tfenvgo/commit/c3c7699817b2caeebd3508ccfcf60dbb7238e60a))

# [1.5.0](https://github.com/dmakeienko/tfenvgo/compare/v1.4.1...v1.5.0) (2025-02-21)


### Bug Fixes

* fix behaviour of the `use` command: now checks if the required version is installed and installs it if it is not present ([4b0d90d](https://github.com/dmakeienko/tfenvgo/commit/4b0d90d6e8f5b2c2361c59912766bd2a8f816bfe))


### Features

* `list`, `list-remote` can now fetch prerelease versions with `--include-prerelease` flag; commands `install`, `uninstall`, `use` can use flag `--include-prerelease` while using `latest` as an argument ([50209cb](https://github.com/dmakeienko/tfenvgo/commit/50209cbdbb9e5ddf35f4b53c58bbcdee041bef64))
* add `pin` and  `version-name` command ([c6940a1](https://github.com/dmakeienko/tfenvgo/commit/c6940a13908b4be266c77b7d4708b0507463bb7f))

## [1.4.1](https://github.com/dmakeienko/tfenvgo/compare/v1.4.0...v1.4.1) (2025-02-18)


### Bug Fixes

* fix `latest-allowed` and `min-required` commands using only remote versions ([2e74cb1](https://github.com/dmakeienko/tfenvgo/commit/2e74cb1d2cd46e891ce41aed787de20a79474644))

# [1.4.0](https://github.com/dmakeienko/tfenvgo/compare/v1.3.0...v1.4.0) (2025-02-17)


### Bug Fixes

* fix behaviour of `TFENVGO_TERRAFORM_VERSION` env var and `.terraform-version` file ([f6ed64e](https://github.com/dmakeienko/tfenvgo/commit/f6ed64e4e962bd858b098d54008c25320bef4f5c))


### Features

* show current selected version using `tfenvgo list` command ([d2d6033](https://github.com/dmakeienko/tfenvgo/commit/d2d60333efe50e7af04e53b4279862549543a71f))

# [1.3.0](https://github.com/dmakeienko/tfenvgo/compare/v1.2.0...v1.3.0) (2025-02-17)


### Bug Fixes

* "tfenvgo use" didnt set up correct permissions for the selected terraform version ([937f026](https://github.com/dmakeienko/tfenvgo/commit/937f02650da2ace974b4a12f412a983d352c204d))
* goconst ([07ab704](https://github.com/dmakeienko/tfenvgo/commit/07ab7043e82d2c72b7776b76745977eeaa8672cc))


### Features

* "tfenvgo install" now supports `min-required` and `latest-allowed` ([7cd421e](https://github.com/dmakeienko/tfenvgo/commit/7cd421e1de74b5fdcb7fb45f6d3ace300be879ab))
* "tfenvgo use" now supports `min-required` and `latest-allowed` ([1bf7713](https://github.com/dmakeienko/tfenvgo/commit/1bf7713b25079219e1212e3ddb121bde82899549))
* add arg validation to the `use`, `install`, `uninstall`; cosmetic changes in output ([3d9944b](https://github.com/dmakeienko/tfenvgo/commit/3d9944b9656a6b53a3e20709a8f49fe297819277))
* implement support for `.terraform-version` file ([74e93c1](https://github.com/dmakeienko/tfenvgo/commit/74e93c1a32638e567bf2ca4e9f09307e7586ab37))

# [1.2.0](https://github.com/dmakeienko/tfenvgo/compare/v1.1.0...v1.2.0) (2025-02-08)


### Features

* `install` command now supports `TFENVGO_ARCH` and `TFENVGO_OS_TYPE` env variables that allow to download Terraform binary for a different os/arch ([4d87bbc](https://github.com/dmakeienko/tfenvgo/commit/4d87bbcbd4838b4bc89c00e3ea28c96d80e76224))

# [1.1.0](https://github.com/dmakeienko/tfenvgo/compare/v1.0.1...v1.1.0) (2025-02-08)


### Bug Fixes

* golangci-lint: move "latest" to a constant ([43efd2f](https://github.com/dmakeienko/tfenvgo/commit/43efd2f6f1f5cd4a7d2bdb87d6d75dc40e66c22f))


### Features

* `list` now sorts versions from latest to oldest; `install` now accepts `latest` as an argument ([0f57d2b](https://github.com/dmakeienko/tfenvgo/commit/0f57d2b8111c8760f4364e4f6d375d9e10a02f43))
* `tfenvgo install` now supports version from TFENVGO_TERRAFORM_VERSION env variable; if no argument provided, argument default to `latest` ([8ba244d](https://github.com/dmakeienko/tfenvgo/commit/8ba244deab63c18b3bd4fe302cb1458e385b40ba))
* `tfenvgo uninstall` can now accept `latest` as an argument ([5b1bae3](https://github.com/dmakeienko/tfenvgo/commit/5b1bae3c8f275839421858a93799daead2c0334b))
* `tfenvgo use` can now accept `latest` as an argument ([324f899](https://github.com/dmakeienko/tfenvgo/commit/324f899a0bad3bfee1ff6477139fdcf0eff0e57a))
* add `list-remote` command to fetch all available stable terraform versions ([c81ff98](https://github.com/dmakeienko/tfenvgo/commit/c81ff98c792ac5081710c722513c80435bfbdcde))
* support `latest` version in `install` command ([6df5df9](https://github.com/dmakeienko/tfenvgo/commit/6df5df9c1ac323b09279196db3f032e74ed5a6d7))

## [1.0.1](https://github.com/dmakeienko/tfenvgo/compare/v1.0.0...v1.0.1) (2025-02-05)


### Bug Fixes

* G110: Potential DoS vulnerability via decompression bomb ([170460a](https://github.com/dmakeienko/tfenvgo/commit/170460ac159db3d7c6e64ef89f401c0dd88fbfe7))
* lint errcheck, stylecheck, other ([df64edd](https://github.com/dmakeienko/tfenvgo/commit/df64edd1b8cbc599f7b06306589f40e620ea252f))
