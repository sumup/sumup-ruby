# Changelog

## [0.2.1](https://github.com/sumup/sumup-ruby/compare/v0.2.0...v0.2.1) (2027-01-01)


### Features

* add opt-in SDK logging for API deprecations ([#43](https://github.com/sumup/sumup-ruby/issues/43)) ([8e1b4c9](https://github.com/sumup/sumup-ruby/commit/8e1b4c9867139ff42795222246485ea8af8cd857))
* **codegen:** generate webhook handler samples for the developer portal ([#39](https://github.com/sumup/sumup-ruby/issues/39)) ([ca6f11a](https://github.com/sumup/sumup-ruby/commit/ca6f11ae7b796811df3f0b819c7e939b2d345fa4))
* **codegen:** include deprecation details in operation docs ([#44](https://github.com/sumup/sumup-ruby/issues/44)) ([ca58317](https://github.com/sumup/sumup-ruby/commit/ca583174945ce5950a9ab73dca1b2bf9c28020ca))

## [0.2.0](https://github.com/sumup/sumup-ruby/compare/v0.1.0...v0.2.0) (2026-12-09)


### ⚠ BREAKING CHANGES

* Use the scoped checkout and settings model constants in place of the flat constants.

### Features

* **codegen:** support nested SDK resources ([#13](https://github.com/sumup/sumup-ruby/issues/13)) ([7d928f3](https://github.com/sumup/sumup-ruby/commit/7d928f3ff82e20e27a8f8a56a6d337c77463d488))
* scope reader checkout and settings models ([#16](https://github.com/sumup/sumup-ruby/issues/16)) ([47cb0f8](https://github.com/sumup/sumup-ruby/commit/47cb0f82c19a370430b0125250662610ff8ebb5b))

## [0.1.0](https://github.com/sumup/sumup-ruby/compare/v0.0.1...v0.1.0) (2026-11-17)


### ⚠ BREAKING CHANGES

* accept request bodies only through body keyword ([#10](https://github.com/sumup/sumup-ruby/issues/10))

### Code Refactoring

* accept request bodies only through body keyword ([#10](https://github.com/sumup/sumup-ruby/issues/10)) ([e1d1619](https://github.com/sumup/sumup-ruby/commit/e1d1619421662e90582a2732341f767a80fe1d0b))

## 0.0.1 (2026-11-16)


### Features

* init ([611031a](https://github.com/sumup/sumup-ruby/commit/611031ae5fcc2aaedfaf391e3707d3f0987b0728))


### Bug Fixes

* release please config ([53804a1](https://github.com/sumup/sumup-ruby/commit/53804a19e4f35b5afabd1c00f12979d37acc0fea))

## 0.0.1

- Initial Ruby SDK covering the public SumUp API, generated models and RBS
  signatures, signed events, pagination, and configurable HTTP transport.
