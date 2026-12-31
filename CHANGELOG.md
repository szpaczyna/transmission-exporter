# Changelog

## [1.0.6](https://github.com/szpaczyna/transmission-exporter/compare/v1.0.5...v1.0.6) (2026-12-31)


### Bug Fixes

* drop the redundant ca-certificates install from the image ([#31](https://github.com/szpaczyna/transmission-exporter/issues/31)) ([5b7957c](https://github.com/szpaczyna/transmission-exporter/commit/5b7957c817f3181ea9bdb3fea3aa61a7b7d730ac))


### CI/CD

* drop the no-op v prefix strip from the release version ([#33](https://github.com/szpaczyna/transmission-exporter/issues/33)) ([abadc07](https://github.com/szpaczyna/transmission-exporter/commit/abadc07397ff261a58ceee30d14b43614bef8365))

## [1.0.5](https://github.com/szpaczyna/transmission-exporter/compare/v1.0.4...v1.0.5) (2026-12-23)


### Bug Fixes

* resolve audit findings in RPC client, scrape payload and docs ([#29](https://github.com/szpaczyna/transmission-exporter/issues/29)) ([d79200c](https://github.com/szpaczyna/transmission-exporter/commit/d79200c210dd79514c5e8df411275f28f1d80338))

## [1.0.4](https://github.com/szpaczyna/transmission-exporter/compare/v1.0.3...v1.0.4) (2026-12-20)


### Bug Fixes

* **deps:** update alpine docker tag to v3.25 ([#23](https://github.com/szpaczyna/transmission-exporter/issues/23)) ([a15f288](https://github.com/szpaczyna/transmission-exporter/commit/a15f2881ac653b68f1fb9fd9c24448fccc1b6dee))
* **deps:** update golang docker tag to v1.27.5 ([#22](https://github.com/szpaczyna/transmission-exporter/issues/22)) ([187cf2a](https://github.com/szpaczyna/transmission-exporter/commit/187cf2ad0ac1bb30e4fe23a16a60840b67f5d705))
* make build-exporter the default make target ([#27](https://github.com/szpaczyna/transmission-exporter/issues/27)) ([1fae40b](https://github.com/szpaczyna/transmission-exporter/commit/1fae40baf04e8bd97240d4bacffd00d256d7161c))
* use the repository module path and drop the duplicate Dockerfile ([#25](https://github.com/szpaczyna/transmission-exporter/issues/25)) ([a739d43](https://github.com/szpaczyna/transmission-exporter/commit/a739d4359037c6b385883d6115c0855bbc8ef29f))


### Miscellaneous

* add Buy Me a Coffee funding link and badge ([#28](https://github.com/szpaczyna/transmission-exporter/issues/28)) ([fc28ed0](https://github.com/szpaczyna/transmission-exporter/commit/fc28ed055d7f880d5d81f5cb83fb93d3e8293639))


### CI/CD

* unify release-please, tests, and Renovate patch labels ([#21](https://github.com/szpaczyna/transmission-exporter/issues/21)) ([0d2094b](https://github.com/szpaczyna/transmission-exporter/commit/0d2094bde1819a3386f7729ce79148d9b6d8efe5))


### Documentation

* add AGENTS.md ([#26](https://github.com/szpaczyna/transmission-exporter/issues/26)) ([5427ad6](https://github.com/szpaczyna/transmission-exporter/commit/5427ad6d1dcc30fc8c80fbe8d4e03a02f1e1ccb5))

## [1.0.3](https://github.com/szpaczyna/transmission-exporter/compare/v1.0.2...v1.0.3) (2026-11-21)


### Bug Fixes

* **ci:** show only versioned image in release notes ([#18](https://github.com/szpaczyna/transmission-exporter/issues/18)) ([07c863a](https://github.com/szpaczyna/transmission-exporter/commit/07c863ae8a3cf3f50d272887d178e1f98d1f8e75))


### Miscellaneous

* **ci:** publish release images to ghcr.io ([#20](https://github.com/szpaczyna/transmission-exporter/issues/20)) ([a86d5d2](https://github.com/szpaczyna/transmission-exporter/commit/a86d5d24d7cf6bf60e4021f57735f55621c9d790))

## [1.0.2](https://github.com/szpaczyna/transmission-exporter/compare/v1.0.1...v1.0.2) (2026-11-21)


### Bug Fixes

* **ci:** remove duplicate Docker Hub publish trigger ([#17](https://github.com/szpaczyna/transmission-exporter/issues/17)) ([d1699cc](https://github.com/szpaczyna/transmission-exporter/commit/d1699cc97f78001193b65c8ee10bcbeaee4d5611))
* **ci:** tidy modules for Go 1.26 ([#15](https://github.com/szpaczyna/transmission-exporter/issues/15)) ([0e6ae0f](https://github.com/szpaczyna/transmission-exporter/commit/0e6ae0f2cd6de00e0dcae72d80932431db1a91e5))


### CI/CD

* add release-please workflow and config ([#14](https://github.com/szpaczyna/transmission-exporter/issues/14)) ([5f0c780](https://github.com/szpaczyna/transmission-exporter/commit/5f0c780c067e78604351acc86ad23c1405b693f6))


### Documentation

* update README for fork, image name, and source build ([#13](https://github.com/szpaczyna/transmission-exporter/issues/13)) ([f74b886](https://github.com/szpaczyna/transmission-exporter/commit/f74b886e4fc9f887f0fcec93d291550a87d9edb9))
