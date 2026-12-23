# Changelog

## [0.9.0](https://github.com/oregister/openregister-cli/compare/v0.8.0...v0.9.0) (2026-12-23)


### Features

* add the match-company-v1 command ([#19](https://github.com/oregister/openregister-cli/issues/19)) ([9115aea](https://github.com/oregister/openregister-cli/commit/9115aea450a597c6a1607317bd7b3a9bba23bc52))


### Chores

* use Go SDK v2.15.0 ([#21](https://github.com/oregister/openregister-cli/issues/21)) ([d923c51](https://github.com/oregister/openregister-cli/commit/d923c511b24b281fdc3ac67f742b9a13d8d27020))

## [0.8.0](https://github.com/oregister/openregister-cli/compare/v0.7.0...v0.8.0) (2026-12-02)


### Features

* add Transparenzregister jobs ([#18](https://github.com/oregister/openregister-cli/issues/18)) ([0a33478](https://github.com/oregister/openregister-cli/commit/0a3347829720476c5dc94202624c4535475073ef))
* list and delete Transparenzregister credentials ([#16](https://github.com/oregister/openregister-cli/issues/16)) ([7f9bc35](https://github.com/oregister/openregister-cli/commit/7f9bc35bc3f5794eccfa3dae21fbacfee867d153))

## [0.7.0](https://github.com/oregister/openregister-cli/compare/v0.6.0...v0.7.0) (2026-11-05)


### Features

* add the jobs commands ([#13](https://github.com/oregister/openregister-cli/issues/13)) ([d6dc5c9](https://github.com/oregister/openregister-cli/commit/d6dc5c9f83c68df76183fc479ab492aaf1919320))

## 0.6.0 (2026-07-28)

Full Changelog: [v0.5.3...v0.6.0](https://github.com/oregister/openregister-cli/compare/v0.5.3...v0.6.0)

### Features

* **api:** daily monitor updates for companies ([b73a291](https://github.com/oregister/openregister-cli/commit/b73a2915a51ad04979e8dbbf6ec79f3d277cebe4))
* **api:** insolvencies & m&a ([47ee27a](https://github.com/oregister/openregister-cli/commit/47ee27a1ed3b9d5f8bb08471af53d1a6243aed6c))
* **api:** manual updates ([52b28fa](https://github.com/oregister/openregister-cli/commit/52b28fae69706d5b33c5731fcaa1604a88c95644))
* **api:** manual updates ([1c383bc](https://github.com/oregister/openregister-cli/commit/1c383bc53a93ad236baa6517306adec27f89a34f))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([4d86d0c](https://github.com/oregister/openregister-cli/commit/4d86d0c35f1083ddb887fa3575ea9e7767240b3c))


### Bug Fixes

* **go:** remove a nonexistent release workflow from release-please extra-files ([c0408fe](https://github.com/oregister/openregister-cli/commit/c0408fe242001d365e48bec66a0e9e9245e4b919))


### Chores

* **internal:** codegen related update ([956a9dd](https://github.com/oregister/openregister-cli/commit/956a9dd634abf09be5cc1df1ac162d9549edd4f7))

## 0.5.3 (2026-07-15)

Full Changelog: [v0.5.2...v0.5.3](https://github.com/oregister/openregister-cli/compare/v0.5.2...v0.5.3)

### Chores

* **internal:** codegen related update ([0471f06](https://github.com/oregister/openregister-cli/commit/0471f0690a19faa2b2647223fbbcebeaa2a42f8c))
* **internal:** codegen related update ([5554818](https://github.com/oregister/openregister-cli/commit/555481882e329362965fc42c0f06d87407d26719))

## 0.5.2 (2026-05-14)

Full Changelog: [v0.5.1...v0.5.2](https://github.com/oregister/openregister-cli/compare/v0.5.1...v0.5.2)

### Chores

* **internal:** codegen related update ([f719667](https://github.com/oregister/openregister-cli/commit/f719667dc39d3740a003d1f20cacd532426a2c48))

## 0.5.1 (2026-05-13)

Full Changelog: [v0.5.0...v0.5.1](https://github.com/oregister/openregister-cli/compare/v0.5.0...v0.5.1)

### Chores

* avoid embedding reflect.Type for dead code elimination ([95a6870](https://github.com/oregister/openregister-cli/commit/95a68708beda4ba97b448fd4a08e0c6ee7a22c0c))
* **internal:** codegen related update ([4d41962](https://github.com/oregister/openregister-cli/commit/4d4196298a64023a7a9f39859fdcb58028d05a7a))
* **internal:** codegen related update ([deb2afd](https://github.com/oregister/openregister-cli/commit/deb2afda57f58ed8068faa84c302014dbe93e787))
* redact api-key headers in debug logs ([c2d02cc](https://github.com/oregister/openregister-cli/commit/c2d02cc7c09c2a78edae2008dd1ad2bb27585657))

## 0.5.0 (2026-04-30)

Full Changelog: [v0.4.0...v0.5.0](https://github.com/oregister/openregister-cli/compare/v0.4.0...v0.5.0)

### Features

* support passing path and query params over stdin ([66c0ae1](https://github.com/oregister/openregister-cli/commit/66c0ae1141b281ac3997e83bd4a2550ff6d2edd8))


### Bug Fixes

* **cli:** correctly load zsh autocompletion ([60effc1](https://github.com/oregister/openregister-cli/commit/60effc16bf2452201c181e478eab09bd23a019e8))
* flags for nullable body scalar fields are strictly typed ([326c308](https://github.com/oregister/openregister-cli/commit/326c308d388b8328ebb84e151eef5d53b23bf2a8))


### Chores

* **internal:** codegen related update ([c8c5f58](https://github.com/oregister/openregister-cli/commit/c8c5f58088cd792599dbfc3aed66354e6af07115))
* **internal:** codegen related update ([a98ea1b](https://github.com/oregister/openregister-cli/commit/a98ea1b54111759a03951b7b5ead83657bd2a3be))
* **internal:** more robust bootstrap script ([24bbe0a](https://github.com/oregister/openregister-cli/commit/24bbe0a16314d9abea5f2178308fc525bdf42e30))

## 0.4.0 (2026-04-22)

Full Changelog: [v0.3.0...v0.4.0](https://github.com/oregister/openregister-cli/compare/v0.3.0...v0.4.0)

### Features

* **api:** transparenzregister ([4ea6bfe](https://github.com/oregister/openregister-cli/commit/4ea6bfedc82475713810e50c07a660e69661ebd0))
* **api:** transparenzregister ([3359632](https://github.com/oregister/openregister-cli/commit/33596328a8e0a812f00ce82c25652f95cae632cd))
* **api:** transparenzregister endpoints ([bf5d36f](https://github.com/oregister/openregister-cli/commit/bf5d36f769fbe8b0c71cb34df6ee551d0d198959))
* **api:** transparenzregister endpoints ([b72c703](https://github.com/oregister/openregister-cli/commit/b72c70322ec12c127b67f7530966c439d85a53b0))
* **cli:** add `--raw-output`/`-r` option to print raw (non-JSON) strings ([f03ce10](https://github.com/oregister/openregister-cli/commit/f03ce10334fc8da3caf2ae1171d04c548f90d280))
* **cli:** alias parameters in data with `x-stainless-cli-data-alias` ([96de518](https://github.com/oregister/openregister-cli/commit/96de518633484ec4251884e7c406b31987486167))
* **cli:** send filename and content type when reading input from files ([58243d3](https://github.com/oregister/openregister-cli/commit/58243d3f09417921d0f07ccd1a1113228beddf05))


### Chores

* **ci:** support manually triggering release workflow ([519d2ab](https://github.com/oregister/openregister-cli/commit/519d2ab6ff13c65f513c544d1eb2a9373c0460d3))
* **cli:** fall back to JSON when using default "explore" with non-TTY ([98bc74d](https://github.com/oregister/openregister-cli/commit/98bc74d3a263152a4dfb05ff60b616bf385664db))
* **cli:** switch long lists of positional args over to param structs ([991ef2d](https://github.com/oregister/openregister-cli/commit/991ef2db18f1a9c04b88f272553589df269ec0c4))
* **cli:** use `ShowJSONOpts` as argument to `formatJSON` instead of many positionals ([7e2e8ee](https://github.com/oregister/openregister-cli/commit/7e2e8eecc76478085462748bbe02113117097e21))
* **internal:** codegen related update ([2dbf441](https://github.com/oregister/openregister-cli/commit/2dbf4418649c9a8ebad3d59b6c4603021b38f2d6))

## 0.3.0 (2026-04-14)

Full Changelog: [v0.2.2...v0.3.0](https://github.com/oregister/openregister-cli/compare/v0.2.2...v0.3.0)

### Features

* **api:** notarized_at & best_available ([464d60c](https://github.com/oregister/openregister-cli/commit/464d60ca76174afa9f84d7a159fd20959d83f008))


### Chores

* add documentation for ./scripts/link ([2f4eb5c](https://github.com/oregister/openregister-cli/commit/2f4eb5c8f1c200973de1cc07cf16bf6448c65146))

## 0.2.2 (2026-04-13)

Full Changelog: [v0.2.1...v0.2.2](https://github.com/oregister/openregister-cli/compare/v0.2.1...v0.2.2)

### Chores

* **internal:** codegen related update ([20c3613](https://github.com/oregister/openregister-cli/commit/20c3613fc46eae020c7670c0883c3877e40cae8a))

## 0.2.1 (2026-04-11)

Full Changelog: [v0.2.0...v0.2.1](https://github.com/oregister/openregister-cli/compare/v0.2.0...v0.2.1)

### Bug Fixes

* **cli:** fix incompatible Go types for flag generated as array of maps ([052f8b5](https://github.com/oregister/openregister-cli/commit/052f8b5214227c5f1937d01864106b3f1e21bbf5))
* fix for failing to drop invalid module replace in link script ([dd8a5f0](https://github.com/oregister/openregister-cli/commit/dd8a5f0e05c4815b82d9a8fc2fe3698f7b7f6890))


### Chores

* **cli:** additional test cases for `ShowJSONIterator` ([7bcaf2a](https://github.com/oregister/openregister-cli/commit/7bcaf2a397d1ece712ec50b906343d554a6d7d6d))
* **cli:** let `--format raw` be used in conjunction with `--transform` ([bd09e98](https://github.com/oregister/openregister-cli/commit/bd09e98ba5abbb045cdf6749b53d6ee17e7f0308))

## 0.2.0 (2026-04-08)

Full Changelog: [v0.1.1...v0.2.0](https://github.com/oregister/openregister-cli/compare/v0.1.1...v0.2.0)

### Features

* allow `-` as value representing stdin to binary-only file parameters in CLIs ([3e1beec](https://github.com/oregister/openregister-cli/commit/3e1beec62d593dd1442851fe647f10f81701da58))
* better error message if scheme forgotten in CLI `*_BASE_URL`/`--base-url` ([dc2c6a4](https://github.com/oregister/openregister-cli/commit/dc2c6a465fd7eb8c4e8caf06110a119672605f47))
* binary-only parameters become CLI flags that take filenames only ([b44a04c](https://github.com/oregister/openregister-cli/commit/b44a04c0e4b6d0a640d1e2ed7bc302d10ac3c38f))


### Bug Fixes

* fall back to main branch if linking fails in CI ([d828452](https://github.com/oregister/openregister-cli/commit/d828452ffa84cf983892261ab2483fb791fd5926))
* fix quoting typo ([18b4fac](https://github.com/oregister/openregister-cli/commit/18b4fac5c13bee6c4a47d963478f3801e49cf72c))


### Chores

* mark all CLI-related tests in Go with `t.Parallel()` ([8ad5740](https://github.com/oregister/openregister-cli/commit/8ad57409f88fec5653fb331f2abe64d1bc3b5201))
* modify CLI tests to inject stdout so mutating `os.Stdout` isn't necessary ([d0bb945](https://github.com/oregister/openregister-cli/commit/d0bb94526adca83aa5a8e5ebaef5799df865a362))
* switch some CLI Go tests from `os.Chdir` to `t.Chdir` ([ee444ba](https://github.com/oregister/openregister-cli/commit/ee444bad45ab0e7f1240ce5b2905f0fd11cbb340))

## 0.1.1 (2026-04-02)

Full Changelog: [v0.1.0...v0.1.1](https://github.com/oregister/openregister-cli/compare/v0.1.0...v0.1.1)

### Bug Fixes

* handle empty data set using `--format explore` ([309a4c3](https://github.com/oregister/openregister-cli/commit/309a4c37d63ba09846ccb972c95ca71258ef59fa))
* use `RawJSON` when iterating items with `--format explore` in the CLI ([a02e2ae](https://github.com/oregister/openregister-cli/commit/a02e2ae3a5df3da490006ccb6d3e0e48aab103a9))

## 0.1.0 (2026-03-30)

Full Changelog: [v0.0.1...v0.1.0](https://github.com/oregister/openregister-cli/compare/v0.0.1...v0.1.0)

### Features

* add default description for enum CLI flags without an explicit description ([d739a6a](https://github.com/oregister/openregister-cli/commit/d739a6a725f92b32d6759a6cc784b4ffa000397f))
* **api:** monitoring endpoints ([9fa2061](https://github.com/oregister/openregister-cli/commit/9fa2061ef3dd059e0a5233beca9362b2ccf18bfb))
* set CLI flag constant values automatically where `x-stainless-const` is set ([caa77db](https://github.com/oregister/openregister-cli/commit/caa77dba71c08c2b58f1de8280208c8823b9d04d))


### Bug Fixes

* avoid reading from stdin unless request body is form encoded or json ([b5bf15b](https://github.com/oregister/openregister-cli/commit/b5bf15b033806d50c130e217a80dd7623278197e))
* better support passing client args in any position ([4bf840c](https://github.com/oregister/openregister-cli/commit/4bf840c84255521ae7cd9ddd9d8d1143b4c0b1ad))
* cli no longer hangs when stdin is attached to a pipe with empty input ([60ff5ae](https://github.com/oregister/openregister-cli/commit/60ff5ae85c829f0dff108eefdea2d354d403479d))
* fix for off-by-one error in pagination logic ([5df6d25](https://github.com/oregister/openregister-cli/commit/5df6d2509e2f74497a59e755aa222e03ec76f8df))
* improve linking behavior when developing on a branch not in the Go SDK ([7ee5b5a](https://github.com/oregister/openregister-cli/commit/7ee5b5a9c151a7f2e4dc34e41e4e60792adb35da))
* improved workflow for developing on branches ([97a419f](https://github.com/oregister/openregister-cli/commit/97a419f625391da0a04a5309e3aee3e6599acc36))
* no longer require an API key when building on production repos ([8d1ba9a](https://github.com/oregister/openregister-cli/commit/8d1ba9a56195f0cb30281c1bf8c2bd462e241f24))


### Chores

* **ci:** skip lint on metadata-only changes ([885e009](https://github.com/oregister/openregister-cli/commit/885e0095adbc85a38abb8b69b8ad600f0da121a9))
* configure new SDK language ([a53a041](https://github.com/oregister/openregister-cli/commit/a53a041fdbf9179295fdd7bc852957836ea8bd5a))
* **internal:** tweak CI branches ([2574e45](https://github.com/oregister/openregister-cli/commit/2574e459cbe8085e5b9ac690881ef735821b5a44))
* **internal:** update gitignore ([520c179](https://github.com/oregister/openregister-cli/commit/520c179289ea988eb47da11fe2e425d5300e8003))
* omit full usage information when missing required CLI parameters ([3637626](https://github.com/oregister/openregister-cli/commit/3637626da1c59adbc287e2df5fede611c3caa84f))
* update SDK settings ([bda436e](https://github.com/oregister/openregister-cli/commit/bda436e0c089d4c2d11a1ff04f7c390caa13dd42))
* update SDK settings ([59dd686](https://github.com/oregister/openregister-cli/commit/59dd6862475f792d05b906f9d2aedf1509afd0aa))
