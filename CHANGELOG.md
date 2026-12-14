# Changelog

## [0.0.1](https://github.com/manuelarte/testcomments/compare/v0.0.8...v0.0.1) (2026-12-14)


### Features

* lint also functions inside tests files that compare two structs ([#26](https://github.com/manuelarte/testcomments/issues/26)) ([58cecfe](https://github.com/manuelarte/testcomments/commit/58cecfe315848b72ec5d79e5522eb92fa809e76c))
* lint also functions inside tests files that compare two structs ([#28](https://github.com/manuelarte/testcomments/issues/28)) ([be71d2c](https://github.com/manuelarte/testcomments/commit/be71d2cd57682d0bc32fa380a87e65e5b27c2e47))
* lint also inline functions call ([#32](https://github.com/manuelarte/testcomments/issues/32)) ([bf41254](https://github.com/manuelarte/testcomments/commit/bf41254ce2a1468a771036d067cb2fe35893a6c6))
* supporting equality-comparison, failure-message and table-driven format ([#2](https://github.com/manuelarte/testcomments/issues/2)) ([84bf0e0](https://github.com/manuelarte/testcomments/commit/84bf0e082f0fd132c327e8b2255ef7112728ac38))


### Bug Fixes

* add plugin settings equality comparison ([#80](https://github.com/manuelarte/testcomments/issues/80)) ([1e0d7f7](https://github.com/manuelarte/testcomments/commit/1e0d7f732d68d5ee8af7007260c90c48c580bd1b))
* adding expected function name ([#77](https://github.com/manuelarte/testcomments/issues/77)) ([06d2783](https://github.com/manuelarte/testcomments/commit/06d27838060ce10c612bbbff011bd1ac9a49f923))
* cmp.Diff not triggering got before want ([#36](https://github.com/manuelarte/testcomments/issues/36)) ([abbf830](https://github.com/manuelarte/testcomments/commit/abbf83078c6bb05072374c1498b838b78a34c8ab))
* do not lint equality functions with testing.T or compare errors ([#39](https://github.com/manuelarte/testcomments/issues/39)) ([e7a4e6b](https://github.com/manuelarte/testcomments/commit/e7a4e6bcbb512a9787a9829dd8e1fd71768c905e))
* equality function ([#41](https://github.com/manuelarte/testcomments/issues/41)) ([2466d15](https://github.com/manuelarte/testcomments/commit/2466d15d3b7e9e6f5441ccfb2beb83a1cbcb125e))
* err not nil failure message ([#10](https://github.com/manuelarte/testcomments/issues/10)) ([851357b](https://github.com/manuelarte/testcomments/commit/851357b49d467991a32dce913039f75ee88415ce))
* identify function err != nil ([#59](https://github.com/manuelarte/testcomments/issues/59)) ([07db154](https://github.com/manuelarte/testcomments/commit/07db15463ad1b0c730f5b6bcfb4c35caad74a10f))
* no linting got before want when 2 arguments ([#37](https://github.com/manuelarte/testcomments/issues/37)) ([da02b9f](https://github.com/manuelarte/testcomments/commit/da02b9fc37dccfb813408e5a1a76a4f529e948da))
* not reporting cmp functions as tested functions ([#79](https://github.com/manuelarte/testcomments/issues/79)) ([23afe52](https://github.com/manuelarte/testcomments/commit/23afe52f8b9d556597a3cf084433ef8d2efe9b94))
* settings not working ([#65](https://github.com/manuelarte/testcomments/issues/65)) ([c70a452](https://github.com/manuelarte/testcomments/commit/c70a45212f5c6ff492f80faae411f10014cc76e1))
* split failure-message check ([#21](https://github.com/manuelarte/testcomments/issues/21)) ([f18f64a](https://github.com/manuelarte/testcomments/commit/f18f64a8d11faa9fff1c3008e1f08d85648c7118))
* support get tested func before another if ([#12](https://github.com/manuelarte/testcomments/issues/12)) ([88016a6](https://github.com/manuelarte/testcomments/commit/88016a6ae02b67bfd885f6971ce03e3a38fd33f7))
* valid failure message when selector expr ([#15](https://github.com/manuelarte/testcomments/issues/15)) ([17cd106](https://github.com/manuelarte/testcomments/commit/17cd10685eaa2e99e25e5b23f4e37381ecdadcf9))


### Miscellaneous Chores

* release 0.0.1 ([f65143a](https://github.com/manuelarte/testcomments/commit/f65143a5be6c5141409f76af90e0916aa9f47b2b))

## [0.0.8](https://github.com/manuelarte/testcomments/compare/v0.0.7...v0.0.8) (2026-12-14)


### Bug Fixes

* add plugin settings equality comparison ([#80](https://github.com/manuelarte/testcomments/issues/80)) ([1e0d7f7](https://github.com/manuelarte/testcomments/commit/1e0d7f732d68d5ee8af7007260c90c48c580bd1b))
* not reporting cmp functions as tested functions ([#79](https://github.com/manuelarte/testcomments/issues/79)) ([23afe52](https://github.com/manuelarte/testcomments/commit/23afe52f8b9d556597a3cf084433ef8d2efe9b94))

## [0.0.6](https://github.com/manuelarte/testcomments/compare/v0.0.5...v0.0.6) (2026-08-28)


### Bug Fixes

* settings not working ([#65](https://github.com/manuelarte/testcomments/issues/65)) ([c70a452](https://github.com/manuelarte/testcomments/commit/c70a45212f5c6ff492f80faae411f10014cc76e1))

## [0.0.5](https://github.com/manuelarte/testcomments/compare/v0.0.4...v0.0.5) (2026-08-03)


### Bug Fixes

* identify function err != nil ([#59](https://github.com/manuelarte/testcomments/issues/59)) ([07db154](https://github.com/manuelarte/testcomments/commit/07db15463ad1b0c730f5b6bcfb4c35caad74a10f))

## [0.0.3](https://github.com/manuelarte/testcomments/compare/v0.0.2...v0.0.3) (2026-02-16)


### Bug Fixes

* split failure-message check ([#21](https://github.com/manuelarte/testcomments/issues/21)) ([f18f64a](https://github.com/manuelarte/testcomments/commit/f18f64a8d11faa9fff1c3008e1f08d85648c7118))
* valid failure message when selector expr ([#15](https://github.com/manuelarte/testcomments/issues/15)) ([17cd106](https://github.com/manuelarte/testcomments/commit/17cd10685eaa2e99e25e5b23f4e37381ecdadcf9))

## [0.0.2](https://github.com/manuelarte/testcomments/compare/v0.0.1...v0.0.2) (2026-02-13)


### Bug Fixes

* err not nil failure message ([#10](https://github.com/manuelarte/testcomments/issues/10)) ([851357b](https://github.com/manuelarte/testcomments/commit/851357b49d467991a32dce913039f75ee88415ce))
* support get tested func before another if ([#12](https://github.com/manuelarte/testcomments/issues/12)) ([88016a6](https://github.com/manuelarte/testcomments/commit/88016a6ae02b67bfd885f6971ce03e3a38fd33f7))

## 0.0.1 (2026-02-12)


### Features

* supporting equality-comparison, failure-message and table-driven format ([#2](https://github.com/manuelarte/testcomments/issues/2)) ([84bf0e0](https://github.com/manuelarte/testcomments/commit/84bf0e082f0fd132c327e8b2255ef7112728ac38))


### Miscellaneous Chores

* release 0.0.1 ([f65143a](https://github.com/manuelarte/testcomments/commit/f65143a5be6c5141409f76af90e0916aa9f47b2b))

## Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
