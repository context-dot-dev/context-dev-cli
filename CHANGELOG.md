# Changelog

## [1.35.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.34.1...v1.35.0) (2026-12-17)


### Features

* **news:** allow seven more publisher countries in search ([#4134](https://github.com/context-dot-dev/context-dev-cli/issues/4134)) ([e00a054](https://github.com/context-dot-dev/context-dev-cli/commit/e00a054aacfc9f80969fb58dc847f1ebf7011ae9))


### Chores

* **ml:** merge main and use shared TEI authentication for Modal ingestion ([e00a054](https://github.com/context-dot-dev/context-dev-cli/commit/e00a054aacfc9f80969fb58dc847f1ebf7011ae9))


### Refactors

* **scholar:** keep the ingestion deployment separate in the shared Modal script ([e00a054](https://github.com/context-dot-dev/context-dev-cli/commit/e00a054aacfc9f80969fb58dc847f1ebf7011ae9))

## [1.34.1](https://github.com/context-dot-dev/context-dev-cli/compare/v1.34.0...v1.34.1) (2026-12-17)


### Documentation

* **openapi:** rewrite public API descriptions for customers ([#4092](https://github.com/context-dot-dev/context-dev-cli/issues/4092)) ([94ffd88](https://github.com/context-dot-dev/context-dev-cli/commit/94ffd882c91ef036f0a5cab2df1ab859d74cbea2))

## [1.34.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.33.1...v1.34.0) (2026-12-16)


### Features

* **brand:** add POST /brand returning a brand with its styleguide ([#4038](https://github.com/context-dot-dev/context-dev-cli/issues/4038)) ([5dd45cc](https://github.com/context-dot-dev/context-dev-cli/commit/5dd45cc347d4f57e972ec2c2b0d1515ab4f2dcf2))

## [1.33.1](https://github.com/context-dot-dev/context-dev-cli/compare/v1.33.0...v1.33.1) (2026-12-13)


### Bug Fixes

* **news:** reject probable epoch-second date filters ([#3912](https://github.com/context-dot-dev/context-dev-cli/issues/3912)) ([7546e17](https://github.com/context-dot-dev/context-dev-cli/commit/7546e171eb0135d0f69630dfe7057741053eb6fa))


### Documentation

* **web-search:** clarify highlights use the search query ([#3925](https://github.com/context-dot-dev/context-dev-cli/issues/3925)) ([2c395e7](https://github.com/context-dot-dev/context-dev-cli/commit/2c395e7f1502ccf3635089c105997bc4eed7fdd0))

## [1.33.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.32.0...v1.33.0) (2026-12-12)


### Features

* **scrape:** choose which checks decide whether a page changed ([#3891](https://github.com/context-dot-dev/context-dev-cli/issues/3891)) ([672e41b](https://github.com/context-dot-dev/context-dev-cli/commit/672e41b0127649998617601b060cafd6a7fb4c59))


### Bug Fixes

* **web-extract:** fetch crawled pages with their trailing slash and default to return-partial ([#3901](https://github.com/context-dot-dev/context-dev-cli/issues/3901)) ([a822e5b](https://github.com/context-dot-dev/context-dev-cli/commit/a822e5b7b45729e0a394c124c349357882bec08c))

## [1.32.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.31.0...v1.32.0) (2026-12-11)


### Features

* **scrape:** report whether a page changed since the last scrape ([#3867](https://github.com/context-dot-dev/context-dev-cli/issues/3867)) ([1e8ca67](https://github.com/context-dot-dev/context-dev-cli/commit/1e8ca67ff257166da9814538174851a4d6e37cb4))

## [1.31.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.30.0...v1.31.0) (2026-12-11)


### Features

* **scrape:** return background network responses matching URL patterns ([#3859](https://github.com/context-dot-dev/context-dev-cli/issues/3859)) ([27eb503](https://github.com/context-dot-dev/context-dev-cli/commit/27eb503a4b8dbe5d77c737640d845f206182ec8b))

## [1.30.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.29.0...v1.30.0) (2026-12-09)


### Features

* **parse:** describe pdf charts, diagrams and pictures with a vision model on request ([#3806](https://github.com/context-dot-dev/context-dev-cli/issues/3806)) ([521d319](https://github.com/context-dot-dev/context-dev-cli/commit/521d319ed00da091afe0b381208962ca3fb6a6e4))

## [1.29.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.28.1...v1.29.0) (2026-12-09)


### Features

* **answers:** limit research to listed sources with controls ([#3252](https://github.com/context-dot-dev/context-dev-cli/issues/3252)) ([93c0ce3](https://github.com/context-dot-dev/context-dev-cli/commit/93c0ce37a228a77ab46a7a1da5773d19ffe3f8ad))
* **feedback:** add bad_brand feedback category ([#3136](https://github.com/context-dot-dev/context-dev-cli/issues/3136)) ([9978818](https://github.com/context-dot-dev/context-dev-cli/commit/9978818e6dfcdd55c06261b37d5d8182343f8edb))
* let the SDK clients run without an API key ([#3530](https://github.com/context-dot-dev/context-dev-cli/issues/3530)) ([22c39a8](https://github.com/context-dot-dev/context-dev-cli/commit/22c39a8329813f3cbc5eb64a129787d7cb90c089))
* **monitors:** filter monitor credit usage by tag ([#3077](https://github.com/context-dot-dev/context-dev-cli/issues/3077)) ([7d65914](https://github.com/context-dot-dev/context-dev-cli/commit/7d65914d94831c7da700115d187fc9d426916c5c))
* **people:** add explicit filter search to people search ([#3354](https://github.com/context-dot-dev/context-dev-cli/issues/3354)) ([1e21b9c](https://github.com/context-dot-dev/context-dev-cli/commit/1e21b9c789cbf788c96136cd0d574ffbb43459a6))
* **scholar:** add POST /scholar/search endpoint ([#2997](https://github.com/context-dot-dev/context-dev-cli/issues/2997)) ([b5ca466](https://github.com/context-dot-dev/context-dev-cli/commit/b5ca466b1045358ce393062766c4a05b19325785))
* **scrape:** accept includeFrames auto and make it the default ([#3280](https://github.com/context-dot-dev/context-dev-cli/issues/3280)) ([9ba11a6](https://github.com/context-dot-dev/context-dev-cli/commit/9ba11a68e8bbf6d34114bcf558ca3f750ed8fefb))
* **scrape:** accept the caller's own proxy as customProxy ([#3356](https://github.com/context-dot-dev/context-dev-cli/issues/3356)) ([6cbef9d](https://github.com/context-dot-dev/context-dev-cli/commit/6cbef9dcb91dbf67466177dd8598786dee3dddef))
* **scrape:** fetch through customProxy on map URLs, crawl and unified batches ([#3407](https://github.com/context-dot-dev/context-dev-cli/issues/3407)) ([a5f9110](https://github.com/context-dot-dev/context-dev-cli/commit/a5f91104588bdf163975a69cbf925c5698434b08))


### Bug Fixes

* **access-policies:** tell callers to drop `policies` when the feature is off ([#3090](https://github.com/context-dot-dev/context-dev-cli/issues/3090)) ([241be81](https://github.com/context-dot-dev/context-dev-cli/commit/241be810aab6fd53ed1eb43f1c18d9828f3bfcea))
* **batch:** list every batch and remove shouldIncludeUnified ([#3322](https://github.com/context-dot-dev/context-dev-cli/issues/3322)) ([8e03362](https://github.com/context-dot-dev/context-dev-cli/commit/8e03362faaf35d4146eda50a3923c2a674dc1a2c))
* **brand:** rename country_gl to country and CountryGL to LowercaseCountryCode ([#3326](https://github.com/context-dot-dev/context-dev-cli/issues/3326)) ([e53d9f0](https://github.com/context-dot-dev/context-dev-cli/commit/e53d9f0fb24fb7e06011770534ca0f2bd0221aec))
* **parse:** ocr pdf pages whose text layer is garbage and add forceOcr ([#3766](https://github.com/context-dot-dev/context-dev-cli/issues/3766)) ([ef76cc3](https://github.com/context-dot-dev/context-dev-cli/commit/ef76cc3c29de48d4d0c31da7e83ba7054892b3fd))
* **scrape:** read google play ratings from the storefront that offers the app ([#3084](https://github.com/context-dot-dev/context-dev-cli/issues/3084)) ([7d65914](https://github.com/context-dot-dev/context-dev-cli/commit/7d65914d94831c7da700115d187fc9d426916c5c))


### Documentation

* **answers:** state the 2000-character task limit in its description ([#3137](https://github.com/context-dot-dev/context-dev-cli/issues/3137)) ([9978818](https://github.com/context-dot-dev/context-dev-cli/commit/9978818e6dfcdd55c06261b37d5d8182343f8edb))
* **openapi:** hide superseded inputs and document missing 403 and 402 responses ([#3323](https://github.com/context-dot-dev/context-dev-cli/issues/3323)) ([9dd0bb2](https://github.com/context-dot-dev/context-dev-cli/commit/9dd0bb291637418ea3b1e760c1711ef83ce48b86))
* **openapi:** rewrite public reference copy and normalize field order ([#3325](https://github.com/context-dot-dev/context-dev-cli/issues/3325)) ([ad99d61](https://github.com/context-dot-dev/context-dev-cli/commit/ad99d61bce742236cd7e5326f69c5dc1e60d049c))
* **scrape:** describe late scrape outputs as per-output REQUEST_TIMEOUT in a 200 ([#3080](https://github.com/context-dot-dev/context-dev-cli/issues/3080)) ([fe03e8b](https://github.com/context-dot-dev/context-dev-cli/commit/fe03e8bde4c624dea344ebd839c4f39fb190e5e2))

## [1.28.1](https://github.com/context-dot-dev/context-dev-cli/compare/v1.28.0...v1.28.1) (2026-11-18)


### Chores

* run release-please centrally from brand-dev-server ([e04020a](https://github.com/context-dot-dev/context-dev-cli/commit/e04020a0531f20d70cfd587dfa0d059f82797b01))

## [1.28.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.27.0...v1.28.0) (2026-11-12)


### Features

* **zdr:** accept zero data retention on people search and company search ([#2852](https://github.com/context-dot-dev/context-dev-cli/issues/2852)) ([a586170](https://github.com/context-dot-dev/context-dev-cli/commit/a586170472c5ba3999aa9ebbeabeff05cf9457ff))

## [1.27.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.26.0...v1.27.0) (2026-11-09)


### Features

* **parse:** support WARC archives in parsing and scraping ([#2761](https://github.com/context-dot-dev/context-dev-cli/issues/2761)) ([2c4ef4b](https://github.com/context-dot-dev/context-dev-cli/commit/2c4ef4b28b8b40a9f8bd079ba3bf311a71ede93c))

## [1.26.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.25.0...v1.26.0) (2026-11-08)


### Features

* **batch:** raise batch submissions to 2,500 per minute per organization ([#2734](https://github.com/context-dot-dev/context-dev-cli/issues/2734)) ([e06a001](https://github.com/context-dot-dev/context-dev-cli/commit/e06a0014ce50c79ad9006c66104972323dc1d410))

## [1.25.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.24.1...v1.25.0) (2026-11-07)


### Features

* **batch:** accept lightweight submissions and queue pending work ([#2683](https://github.com/context-dot-dev/context-dev-cli/issues/2683)) ([140be90](https://github.com/context-dot-dev/context-dev-cli/commit/140be90f1d0df87d23df1d5898dd86a9617d2eae))

## [1.24.1](https://github.com/context-dot-dev/context-dev-cli/compare/v1.24.0...v1.24.1) (2026-11-05)


### Documentation

* **logs:** say that a request log appears a few seconds after the request ([#2564](https://github.com/context-dot-dev/context-dev-cli/issues/2564)) ([177caae](https://github.com/context-dot-dev/context-dev-cli/commit/177caaeff369bbf15957648f429c842207960cd5))

## [1.24.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.23.1...v1.24.0) (2026-11-05)


### Features

* **scrape:** add Tripadvisor reviews parser ([#2508](https://github.com/context-dot-dev/context-dev-cli/issues/2508)) ([3c2e330](https://github.com/context-dot-dev/context-dev-cli/commit/3c2e33014dce8b6ba7431072444394018de0db0e))

## [1.23.1](https://github.com/context-dot-dev/context-dev-cli/compare/v1.23.0...v1.23.1) (2026-10-29)


### Bug Fixes

* **scrape:** derive the /web/scrape request spec from its zod schema ([#2044](https://github.com/context-dot-dev/context-dev-cli/issues/2044)) ([9d9a0d7](https://github.com/context-dot-dev/context-dev-cli/commit/9d9a0d73bd586e9ce7c7bcfd8090fc2f4e7066a8))

## [1.23.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.22.0...v1.23.0) (2026-10-28)


### Features

* **access-policies:** limit which websites API requests can reach ([#2213](https://github.com/context-dot-dev/context-dev-cli/issues/2213)) ([de6d2cb](https://github.com/context-dot-dev/context-dev-cli/commit/de6d2cbfc75b87734e147d17054e3453eae0a9c1))
* **access-policies:** limit which websites API requests can reach ([#2213](https://github.com/context-dot-dev/context-dev-cli/issues/2213)) ([d834285](https://github.com/context-dot-dev/context-dev-cli/commit/d834285939f71ee9f02a7e64f88060d7336c0327))
* **access-policies:** limit which websites API requests can reach ([#2213](https://github.com/context-dot-dev/context-dev-cli/issues/2213)) ([8bcacae](https://github.com/context-dot-dev/context-dev-cli/commit/8bcacae1949b95afcc1c768aacfb25836bfd4bd8))
* **access-policies:** limit which websites API requests can reach ([#2213](https://github.com/context-dot-dev/context-dev-cli/issues/2213)) ([b45f902](https://github.com/context-dot-dev/context-dev-cli/commit/b45f902e1d99193a4f78c694934650220c246387))
* **brand:** support log-free brand and styleguide requests ([#2231](https://github.com/context-dot-dev/context-dev-cli/issues/2231)) ([de6d2cb](https://github.com/context-dot-dev/context-dev-cli/commit/de6d2cbfc75b87734e147d17054e3453eae0a9c1))
* **brand:** support log-free brand and styleguide requests ([#2231](https://github.com/context-dot-dev/context-dev-cli/issues/2231)) ([d834285](https://github.com/context-dot-dev/context-dev-cli/commit/d834285939f71ee9f02a7e64f88060d7336c0327))
* **brand:** support log-free brand and styleguide requests ([#2231](https://github.com/context-dot-dev/context-dev-cli/issues/2231)) ([8bcacae](https://github.com/context-dot-dev/context-dev-cli/commit/8bcacae1949b95afcc1c768aacfb25836bfd4bd8))
* **monitors:** add search target to watch the web for new developments ([#2215](https://github.com/context-dot-dev/context-dev-cli/issues/2215)) ([de6d2cb](https://github.com/context-dot-dev/context-dev-cli/commit/de6d2cbfc75b87734e147d17054e3453eae0a9c1))


### Bug Fixes

* **brand:** keep metadata-only usage logs for ZDR brand requests ([#2234](https://github.com/context-dot-dev/context-dev-cli/issues/2234)) ([de6d2cb](https://github.com/context-dot-dev/context-dev-cli/commit/de6d2cbfc75b87734e147d17054e3453eae0a9c1))
* **brand:** keep metadata-only usage logs for ZDR brand requests ([#2234](https://github.com/context-dot-dev/context-dev-cli/issues/2234)) ([d834285](https://github.com/context-dot-dev/context-dev-cli/commit/d834285939f71ee9f02a7e64f88060d7336c0327))
* **openapi:** keep legacy batch inputs in the spec as deprecated ([#2225](https://github.com/context-dot-dev/context-dev-cli/issues/2225)) ([de6d2cb](https://github.com/context-dot-dev/context-dev-cli/commit/de6d2cbfc75b87734e147d17054e3453eae0a9c1))
* **openapi:** keep legacy batch inputs in the spec as deprecated ([#2225](https://github.com/context-dot-dev/context-dev-cli/issues/2225)) ([d834285](https://github.com/context-dot-dev/context-dev-cli/commit/d834285939f71ee9f02a7e64f88060d7336c0327))
* **openapi:** keep legacy batch inputs in the spec as deprecated ([#2225](https://github.com/context-dot-dev/context-dev-cli/issues/2225)) ([8bcacae](https://github.com/context-dot-dev/context-dev-cli/commit/8bcacae1949b95afcc1c768aacfb25836bfd4bd8))
* **openapi:** keep legacy batch inputs in the spec as deprecated ([#2225](https://github.com/context-dot-dev/context-dev-cli/issues/2225)) ([b45f902](https://github.com/context-dot-dev/context-dev-cli/commit/b45f902e1d99193a4f78c694934650220c246387))

## [1.22.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.21.1...v1.22.0) (2026-10-27)


### Features

* **parse:** mark PDF page numbers inline in Markdown with includeNumberedPages ([#2110](https://github.com/context-dot-dev/context-dev-cli/issues/2110)) ([56653ad](https://github.com/context-dot-dev/context-dev-cli/commit/56653ad48cadf607d345179a60b08dac28b04473))


### Bug Fixes

* **people:** split ultra people ranking on its strongest phrase signals ([#2209](https://github.com/context-dot-dev/context-dev-cli/issues/2209)) ([29fdba0](https://github.com/context-dot-dev/context-dev-cli/commit/29fdba02207215a66d76d0455c97ea1fdaf9e867))

## [1.21.1](https://github.com/context-dot-dev/context-dev-cli/compare/v1.21.0...v1.21.1) (2026-10-27)


### Documentation

* **people:** note that complex ultra people searches can take up to 60 seconds ([#2206](https://github.com/context-dot-dev/context-dev-cli/issues/2206)) ([1486b9b](https://github.com/context-dot-dev/context-dev-cli/commit/1486b9bbaf9b344291159d73cbb4df1d9c5f2871))

## [1.21.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.20.0...v1.21.0) (2026-10-27)


### Features

* **people:** add ultra mode to people search ([#2149](https://github.com/context-dot-dev/context-dev-cli/issues/2149)) ([519ce28](https://github.com/context-dot-dev/context-dev-cli/commit/519ce28caa2dbf5bb5d04578fc52412414dee232))

## [1.20.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.19.1...v1.20.0) (2026-10-26)


### Features

* **people:** publish people search in the API specification ([#2094](https://github.com/context-dot-dev/context-dev-cli/issues/2094)) ([a4ebbf1](https://github.com/context-dot-dev/context-dev-cli/commit/a4ebbf18af3825489773684de04a2e974f4e05b5))

## [1.19.1](https://github.com/context-dot-dev/context-dev-cli/compare/v1.19.0...v1.19.1) (2026-10-21)


### Documentation

* **openapi:** unify regex wording and shorten sourcePreference descriptions ([#2051](https://github.com/context-dot-dev/context-dev-cli/issues/2051)) ([e4e8b47](https://github.com/context-dot-dev/context-dev-cli/commit/e4e8b478ad6b55fb6059f5ab1deb5b80c057e2a2))

## [1.19.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.18.1...v1.19.0) (2026-10-21)


### Features

* **scrape:** add sourcePreference to choose between HTML conversion and published Markdown ([#2010](https://github.com/context-dot-dev/context-dev-cli/issues/2010)) ([fcdf0a1](https://github.com/context-dot-dev/context-dev-cli/commit/fcdf0a17ac9a9ffa7fd786e1cf1ec767986183a1))

## [1.18.1](https://github.com/context-dot-dev/context-dev-cli/compare/v1.18.0...v1.18.1) (2026-10-21)


### Bug Fixes

* **openapi:** document request_id and key_metadata on every response in one place ([#2042](https://github.com/context-dot-dev/context-dev-cli/issues/2042)) ([d5a84d7](https://github.com/context-dot-dev/context-dev-cli/commit/d5a84d70c84415ceb67b3b4776b2087ca90e0841))

## [1.18.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.17.0...v1.18.0) (2026-10-21)


### Features

* **company-search:** prepare public response contract ([#2021](https://github.com/context-dot-dev/context-dev-cli/issues/2021)) ([2aebf21](https://github.com/context-dot-dev/context-dev-cli/commit/2aebf210f72f171fa351b37c2d904a42993d3a9a))

## [1.17.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.16.0...v1.17.0) (2026-10-19)


### Features

* **crawl:** add exclude URL regex to crawl and sitemap endpoints ([#1982](https://github.com/context-dot-dev/context-dev-cli/issues/1982)) ([70096c2](https://github.com/context-dot-dev/context-dev-cli/commit/70096c2b04297fdf7827e4fa7d937b69dbe45878))

## [1.16.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.15.0...v1.16.0) (2026-10-19)


### Features

* **news:** add natural-language search to POST /news/search ([#1975](https://github.com/context-dot-dev/context-dev-cli/issues/1975)) ([b9fdc24](https://github.com/context-dot-dev/context-dev-cli/commit/b9fdc241fcf37d84f848514c5f02eee4510f7560))

## [1.15.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.14.0...v1.15.0) (2026-10-18)


### Features

* **people:** allow enrichment on free plans ([#1961](https://github.com/context-dot-dev/context-dev-cli/issues/1961)) ([28cee50](https://github.com/context-dot-dev/context-dev-cli/commit/28cee504b98775250d6655f3dabc413881d42fd8))

## [1.14.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.13.1...v1.14.0) (2026-10-17)


### Features

* **batches:** keep batch result files for 180 days ([#1638](https://github.com/context-dot-dev/context-dev-cli/issues/1638)) ([a63190d](https://github.com/context-dot-dev/context-dev-cli/commit/a63190db1976e55c6f108bf8d00aab9f5fbf9f34))
* **batch:** support Scrape Anything batches up to 100k URLs ([#1883](https://github.com/context-dot-dev/context-dev-cli/issues/1883)) ([403f0b2](https://github.com/context-dot-dev/context-dev-cli/commit/403f0b2c6bc0829d489f77820706306b0892d210))
* **brand:** add search metadata and country and language filters ([#1945](https://github.com/context-dot-dev/context-dev-cli/issues/1945)) ([62df7fe](https://github.com/context-dot-dev/context-dev-cli/commit/62df7fe640328a3d22cc1b9e8cf8f67dcb21dc28))
* **search:** /web/search - for news results extend description with matching passages from article. ([563d59d](https://github.com/context-dot-dev/context-dev-cli/commit/563d59d3ebc0ff8ddd40c20fac1e82b843ecf2d5))
* **search:** add languages filter to web search ([#1833](https://github.com/context-dot-dev/context-dev-cli/issues/1833)) ([90701fc](https://github.com/context-dot-dev/context-dev-cli/commit/90701fca61494842859958c9d33c62f6d6f495b0))
* **search:** allow requesting a single result ([#1880](https://github.com/context-dot-dev/context-dev-cli/issues/1880)) ([fc43a74](https://github.com/context-dot-dev/context-dev-cli/commit/fc43a74e9c16576ec16142f674813b7567ea4601))
* **web-search:** charge markdown per delivered page ([#1729](https://github.com/context-dot-dev/context-dev-cli/issues/1729)) ([d408dfc](https://github.com/context-dot-dev/context-dev-cli/commit/d408dfc3871e492825a6fbf6998de72e2db7ddcd))


### Documentation

* **sdks:** lead generated READMEs with Context.dev scraping ([#1669](https://github.com/context-dot-dev/context-dev-cli/issues/1669)) ([4d9adde](https://github.com/context-dot-dev/context-dev-cli/commit/4d9adde80335dfd702a23a3c4729dca5b35d4bf9))

## [1.13.1](https://github.com/context-dot-dev/context-dev-cli/compare/v1.13.0...v1.13.1) (2026-09-30)


### Bug Fixes

* **api:** derive OpenAPI request docs from runtime Zod schemas ([#1421](https://github.com/context-dot-dev/context-dev-cli/issues/1421)) ([9d63939](https://github.com/context-dot-dev/context-dev-cli/commit/9d63939d08a20d32642a84788bf47d2c971979ff))

## [1.13.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.12.0...v1.13.0) (2026-09-29)


### Features

* **answers:** route people and company research with faster answers ([#1336](https://github.com/context-dot-dev/context-dev-cli/issues/1336)) ([89aa64e](https://github.com/context-dot-dev/context-dev-cli/commit/89aa64eab8bd67244f8cb3c3c8a6135eec6d028b))
* **monitors:** support browser actions on page monitors ([#1365](https://github.com/context-dot-dev/context-dev-cli/issues/1365)) ([1cf2e4a](https://github.com/context-dot-dev/context-dev-cli/commit/1cf2e4a95e62219aa6c70ceafed49d9d133ea70d))
* **scrape:** default POST /web/scrape deadline to 90s ([#1428](https://github.com/context-dot-dev/context-dev-cli/issues/1428)) ([a3d1b58](https://github.com/context-dot-dev/context-dev-cli/commit/a3d1b5805b673c421b3e97e54d614881e214ec2d))
* **search:** add highlights to web search and bill page reads per 10 results ([#1387](https://github.com/context-dot-dev/context-dev-cli/issues/1387)) ([b5ffb30](https://github.com/context-dot-dev/context-dev-cli/commit/b5ffb309e99c714c38946f528eccb26ed9d3f792))
* **web-search:** extend page cache defaults ([#1408](https://github.com/context-dot-dev/context-dev-cli/issues/1408)) ([4cb3f9c](https://github.com/context-dot-dev/context-dev-cli/commit/4cb3f9c58f33795255532994e6c2e48a5245164a))


### Bug Fixes

* **api:** document search domain limits and clarify scrape parameter errors ([#1388](https://github.com/context-dot-dev/context-dev-cli/issues/1388)) ([6635afc](https://github.com/context-dot-dev/context-dev-cli/commit/6635afc3531000dc1baab3e7633ea0010002d3e8))
* **openapi:** document exclusive news filters ([#1265](https://github.com/context-dot-dev/context-dev-cli/issues/1265)) ([2ed83fb](https://github.com/context-dot-dev/context-dev-cli/commit/2ed83fb006e021cfd3117bb1c8ebd7dd6b7faca4))


### Documentation

* **openapi:** complete concise API reference metadata ([#1329](https://github.com/context-dot-dev/context-dev-cli/issues/1329)) ([3fc839d](https://github.com/context-dot-dev/context-dev-cli/commit/3fc839d159980463cf821a727458358f740a1787))

## [1.12.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.11.0...v1.12.0) (2026-09-22)


### Features

* **answers:** add live web research with fast and ultra modes ([#954](https://github.com/context-dot-dev/context-dev-cli/issues/954)) ([8f226f8](https://github.com/context-dot-dev/context-dev-cli/commit/8f226f8287e196fcd383f1bef037d804a493c222))
* **api-keys:** enforce scoped API key permissions ([#1038](https://github.com/context-dot-dev/context-dev-cli/issues/1038)) ([f2427ba](https://github.com/context-dot-dev/context-dev-cli/commit/f2427ba6e9d7538546b0dee7b90a037c082b6d03))
* **api:** api update ([985ccab](https://github.com/context-dot-dev/context-dev-cli/commit/985ccab2173e91b5cf40749f33133d7c92527652))
* **api:** api update ([3583e1a](https://github.com/context-dot-dev/context-dev-cli/commit/3583e1aff934cfb1ce1bad257ffbfa262b3a8733))
* **api:** api update ([7b5b53f](https://github.com/context-dot-dev/context-dev-cli/commit/7b5b53f167b6bf29d2c4de02f348edc2122d5e80))
* **api:** api update ([af18337](https://github.com/context-dot-dev/context-dev-cli/commit/af1833778a6a1620a5e3f0008b7f67cd5dae53c0))
* **api:** api update ([42b486d](https://github.com/context-dot-dev/context-dev-cli/commit/42b486d2ef88a5dff7e3217b01adae0ab433c36f))
* **api:** api update ([22478e2](https://github.com/context-dot-dev/context-dev-cli/commit/22478e2f26fc4bcc47509a449e47a7f4e0ec8a23))
* **api:** api update ([7e6e3b7](https://github.com/context-dot-dev/context-dev-cli/commit/7e6e3b7c6d540b53660b82ec81cf1d92fc4fe1b5))
* **api:** api update ([eb22b56](https://github.com/context-dot-dev/context-dev-cli/commit/eb22b56ccf04e0c18195a7bc0f5289de452c2952))
* **api:** api update ([18adfb0](https://github.com/context-dot-dev/context-dev-cli/commit/18adfb09e23af7efc8a64370e13d5cc38fe73859))
* **api:** api update ([df232b5](https://github.com/context-dot-dev/context-dev-cli/commit/df232b58f81c68fd6a914e7fe63882a0f3de9fd4))
* **api:** api update ([e21a8ff](https://github.com/context-dot-dev/context-dev-cli/commit/e21a8ff46d495a59b9c751965bb9d980a0765c78))
* **api:** api update ([48a68cb](https://github.com/context-dot-dev/context-dev-cli/commit/48a68cb9ad422157ee55deef66773a161e320f44))
* **api:** api update ([ad50292](https://github.com/context-dot-dev/context-dev-cli/commit/ad502925051676385440177ba5a4113631ff2dfa))
* **api:** api update ([5650e87](https://github.com/context-dot-dev/context-dev-cli/commit/5650e87248bd4d1dabd6027007f510650684d511))
* **api:** api update ([4ca42b8](https://github.com/context-dot-dev/context-dev-cli/commit/4ca42b8b8bdbe6750a50db1bc39b4ff098346f65))
* **api:** api update ([92be0b6](https://github.com/context-dot-dev/context-dev-cli/commit/92be0b69f74d40bddb2748939d27c5b9f2660f46))
* **api:** api update ([90cad89](https://github.com/context-dot-dev/context-dev-cli/commit/90cad89d5524f42fcd1e84e040bc19ab3e9d1052))
* **api:** api update ([e216795](https://github.com/context-dot-dev/context-dev-cli/commit/e216795e82dfdbf993710845866636a503bda557))
* **api:** api update ([b649e03](https://github.com/context-dot-dev/context-dev-cli/commit/b649e034740d7aae62e30bccf0446c846a39e282))
* **api:** api update ([ccba916](https://github.com/context-dot-dev/context-dev-cli/commit/ccba91605a6095370892bec901f58a75f91a04c6))
* **api:** api update ([b8de4ec](https://github.com/context-dot-dev/context-dev-cli/commit/b8de4ec1e8a39c97e3bbf04dd259c9fa3e8aa44f))
* **api:** api update ([3c2c3c2](https://github.com/context-dot-dev/context-dev-cli/commit/3c2c3c2daf40ad8df4df6b9861ed88291b539f91))
* **api:** api update ([0b487b1](https://github.com/context-dot-dev/context-dev-cli/commit/0b487b175434d6db1ce66501382164a55b68c557))
* **api:** api update ([cd4503b](https://github.com/context-dot-dev/context-dev-cli/commit/cd4503b7722a10614512c2d1ea9c3dffc670f434))
* **api:** api update ([af90e28](https://github.com/context-dot-dev/context-dev-cli/commit/af90e280f6fe278065c1d873be594fae7f9d61a4))
* **api:** api update ([5f2e61b](https://github.com/context-dot-dev/context-dev-cli/commit/5f2e61b15cc331ec398111cac0d43b409826da40))
* **api:** api update ([e21218b](https://github.com/context-dot-dev/context-dev-cli/commit/e21218b5cb90979c8a2ef32539859d671a33967a))
* **api:** api update ([21c81e4](https://github.com/context-dot-dev/context-dev-cli/commit/21c81e4faf5385a5c02c21585524d8d04794f598))
* **api:** api update ([0468ad1](https://github.com/context-dot-dev/context-dev-cli/commit/0468ad177e1bfb23732f4bda41ad34fb37f972b4))
* **api:** api update ([349f90c](https://github.com/context-dot-dev/context-dev-cli/commit/349f90c23ba4ac35c8c5dee81060a495475435c3))
* **api:** api update ([47fc775](https://github.com/context-dot-dev/context-dev-cli/commit/47fc77546b9d9979e7d14d80d0bed7a6cfaa9e44))
* **api:** api update ([0a8b58e](https://github.com/context-dot-dev/context-dev-cli/commit/0a8b58e4e26794d3c2a67f2d4ff92a85a8396d54))
* **api:** api update ([16201c6](https://github.com/context-dot-dev/context-dev-cli/commit/16201c67e3dd1e192a0ca50557518d4bf8314580))
* **api:** api update ([e636b6d](https://github.com/context-dot-dev/context-dev-cli/commit/e636b6d51d9c58cfb2f0845900e22eddcd939d50))
* **api:** api update ([e16a2a9](https://github.com/context-dot-dev/context-dev-cli/commit/e16a2a9ef5a60f1b135bc081867e7404c1e2c8f5))
* **api:** api update ([fd7e3fe](https://github.com/context-dot-dev/context-dev-cli/commit/fd7e3fec2da55fc91c40c2e4f0e7d9247ebf5400))
* **api:** api update ([058e8d0](https://github.com/context-dot-dev/context-dev-cli/commit/058e8d0a1dd1728ab42524cd52a39fa83c8d5aee))
* **api:** api update ([487caec](https://github.com/context-dot-dev/context-dev-cli/commit/487caec519e5299562b2b864240395e13a8a5791))
* **api:** api update ([40129c5](https://github.com/context-dot-dev/context-dev-cli/commit/40129c5f3a5fb562d1ef4c0a2f2ab408d0ca2732))
* **api:** api update ([8b611d1](https://github.com/context-dot-dev/context-dev-cli/commit/8b611d174d071bd86accc7c31ce6233949247457))
* **api:** api update ([a0e254f](https://github.com/context-dot-dev/context-dev-cli/commit/a0e254f262eb656902ba18f4894a29e19c81b3a7))
* **api:** api update ([a9d6531](https://github.com/context-dot-dev/context-dev-cli/commit/a9d6531da6214adc7f8bd0b0e147c11b0fe9e1d1))
* **api:** api update ([4d0ddd0](https://github.com/context-dot-dev/context-dev-cli/commit/4d0ddd0adb859f0103c397807ed41afb6190329c))
* **api:** api update ([6a98028](https://github.com/context-dot-dev/context-dev-cli/commit/6a9802898695bda06edd6aaee2f5ce1b7d90f746))
* **api:** api update ([6b8d1cc](https://github.com/context-dot-dev/context-dev-cli/commit/6b8d1cc9593681bdee01369a730094ebca3d6fc4))
* **api:** api update ([1722d54](https://github.com/context-dot-dev/context-dev-cli/commit/1722d543bb09c25729bf6af74de4642c77b3b078))
* **api:** api update ([5deab14](https://github.com/context-dot-dev/context-dev-cli/commit/5deab142468bc18e41383400e9d14ad5cc905508))
* **api:** api update ([f0bbbf0](https://github.com/context-dot-dev/context-dev-cli/commit/f0bbbf071979c9eae27bd53804b9a0b60d32037c))
* **api:** api update ([3a5899b](https://github.com/context-dot-dev/context-dev-cli/commit/3a5899babfedea3bed0980934c4a7c87cecb4c63))
* **api:** api update ([17b3e2c](https://github.com/context-dot-dev/context-dev-cli/commit/17b3e2c78ef859b656f78deb7ae2b7d295865f27))
* **api:** api update ([e9b3454](https://github.com/context-dot-dev/context-dev-cli/commit/e9b3454a43a4f9f7614a56a6039eb260b398de52))
* **api:** api update ([d9b903c](https://github.com/context-dot-dev/context-dev-cli/commit/d9b903c39a5521064f49f658d32205f310f54e00))
* **api:** api update ([e4387a5](https://github.com/context-dot-dev/context-dev-cli/commit/e4387a54271251c65f16cfd1dce035e177393db2))
* **api:** api update ([f6c4de7](https://github.com/context-dot-dev/context-dev-cli/commit/f6c4de7fc399ff172e50ec287aa6302d69741c13))
* **api:** api update ([c1a847a](https://github.com/context-dot-dev/context-dev-cli/commit/c1a847ad433d451d723b8dcd37359b1fc3dd95f2))
* **api:** enable ZDR on remaining AI endpoints via OpenAI ([#1099](https://github.com/context-dot-dev/context-dev-cli/issues/1099)) ([cd708ca](https://github.com/context-dot-dev/context-dev-cli/commit/cd708cab6ed78bd33d9d6237f09cbc38e45347d4))
* **api:** manual updates ([6a9b2f5](https://github.com/context-dot-dev/context-dev-cli/commit/6a9b2f59ae223e0e70e61a8e63012c8c4160a431))
* **api:** manual updates ([35e256a](https://github.com/context-dot-dev/context-dev-cli/commit/35e256a85572f24f11f89dbc452a7fa81640cef3))
* **api:** manual updates ([0a31daa](https://github.com/context-dot-dev/context-dev-cli/commit/0a31daa87ff77541579b3e9147c08981779c073f))
* **api:** manual updates ([5b0ef3e](https://github.com/context-dot-dev/context-dev-cli/commit/5b0ef3ebae76534b4a1997d4e13311cc225bb555))
* **api:** manual updates ([e02d02e](https://github.com/context-dot-dev/context-dev-cli/commit/e02d02e69c215116d5d3e1aec5cab2be279da032))
* **api:** manual updates ([d742101](https://github.com/context-dot-dev/context-dev-cli/commit/d74210104ea1f0a693d91aa8f8b53d6ea433ec70))
* **api:** manual updates ([1aef807](https://github.com/context-dot-dev/context-dev-cli/commit/1aef8079dd1d7f31da5c7f5e65291396c178283b))
* **api:** manual updates ([85a84a1](https://github.com/context-dot-dev/context-dev-cli/commit/85a84a193090a6f424364c9196f7b24619953635))
* **api:** manual updates ([d416480](https://github.com/context-dot-dev/context-dev-cli/commit/d416480c31a74e1dc682c23b5c838f8b4147b31f))
* **api:** unify timeout configuration and return partial results ([#1030](https://github.com/context-dot-dev/context-dev-cli/issues/1030)) ([467f13a](https://github.com/context-dot-dev/context-dev-cli/commit/467f13ab47753ff0889e46d3315604841dab78d4))
* **billing:** charge for 404s and skip fraud accounting ([#1152](https://github.com/context-dot-dev/context-dev-cli/issues/1152)) ([da081b1](https://github.com/context-dot-dev/context-dev-cli/commit/da081b109221008938d7e9665584fcbbedc3a49c))
* initial stlc build ([5dc353c](https://github.com/context-dot-dev/context-dev-cli/commit/5dc353c8190ed4d2747a3e07c09fffb4ad7ec710))
* **logs:** expose request log endpoints in SDKs ([#1025](https://github.com/context-dot-dev/context-dev-cli/issues/1025)) ([08ee0eb](https://github.com/context-dot-dev/context-dev-cli/commit/08ee0ebeb58a3fa865c4df7c5ba2364d2745b9ee))
* **monitors:** add page selector filters ([#1037](https://github.com/context-dot-dev/context-dev-cli/issues/1037)) ([39ca377](https://github.com/context-dot-dev/context-dev-cli/commit/39ca377527e965766a22a5dcf583101cbffd1692))
* **scrape:** add cache age support to byte downloads ([#1171](https://github.com/context-dot-dev/context-dev-cli/issues/1171)) ([5f66062](https://github.com/context-dot-dev/context-dev-cli/commit/5f66062092a3fa099f0cd043915e726f315c0de5))
* **scrape:** add CSS extraction rules to HTML scraping ([#1146](https://github.com/context-dot-dev/context-dev-cli/issues/1146)) ([7312544](https://github.com/context-dot-dev/context-dev-cli/commit/7312544df2c45bcc1a83b53385349c5c0f587280))
* **scrape:** align timeout options and public SDK methods ([#1207](https://github.com/context-dot-dev/context-dev-cli/issues/1207)) ([b022ea7](https://github.com/context-dot-dev/context-dev-cli/commit/b022ea7a62ec6e043d354c691ddaa16df07f1b2b))
* **scrape:** support country for image scraping ([#1172](https://github.com/context-dot-dev/context-dev-cli/issues/1172)) ([5f66062](https://github.com/context-dot-dev/context-dev-cli/commit/5f66062092a3fa099f0cd043915e726f315c0de5))
* **scrape:** support custom screenshot headers ([#1169](https://github.com/context-dot-dev/context-dev-cli/issues/1169)) ([efaf864](https://github.com/context-dot-dev/context-dev-cli/commit/efaf86495456996b4b0e7f21eb1f7608da6ff1e6))
* **scrape:** support waitForMs for byte downloads ([#1170](https://github.com/context-dot-dev/context-dev-cli/issues/1170)) ([0d84fa4](https://github.com/context-dot-dev/context-dev-cli/commit/0d84fa4da25faa2ba9687880140bf82e6868199b))
* **sitemap:** add subdomain discovery ([126d27d](https://github.com/context-dot-dev/context-dev-cli/commit/126d27d4684b5f3e75de83dfe32de7c34f9c5a81))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([d55d529](https://github.com/context-dot-dev/context-dev-cli/commit/d55d5297e92d05dc7bc507f2ac9f3c02f1f9d178))
* **web:** add raw bytes scraping endpoint ([#1081](https://github.com/context-dot-dev/context-dev-cli/issues/1081)) ([5d45957](https://github.com/context-dot-dev/context-dev-cli/commit/5d4595725c6a850bc9df5e265ddcd2b6eb8321eb))
* **web:** add URL-based scrape screenshot endpoint ([#1150](https://github.com/context-dot-dev/context-dev-cli/issues/1150)) ([7309030](https://github.com/context-dot-dev/context-dev-cli/commit/730903032b70d9bbd6026d005946170cd79ef560))
* **webhooks:** add configurable retries and manual replay ([d366bd3](https://github.com/context-dot-dev/context-dev-cli/commit/d366bd323f7875132dfe35ceb8fdfe3d92e9edaf))
* **webhooks:** simplify delivery APIs ([7fd54b9](https://github.com/context-dot-dev/context-dev-cli/commit/7fd54b92fa451965a26df73df1ac6b4cc0d8d458))


### Bug Fixes

* **api:** guarantee search descriptions and align response types ([#1089](https://github.com/context-dot-dev/context-dev-cli/issues/1089)) ([1fc274a](https://github.com/context-dot-dev/context-dev-cli/commit/1fc274a8c9bbe1711442c49f0cef7d393318c270))
* **api:** honour maxAgeMs=0 on brand retrieve, styleguide and fonts endpoints ([#998](https://github.com/context-dot-dev/context-dev-cli/issues/998)) ([97370fd](https://github.com/context-dot-dev/context-dev-cli/commit/97370fd41d8d503270a786dc474ffe2a84c94214))
* **api:** lower partial scrape timeout minimum to five seconds ([#1118](https://github.com/context-dot-dev/context-dev-cli/issues/1118)) ([29338a1](https://github.com/context-dot-dev/context-dev-cli/commit/29338a15ff1b82c1c1908af5db66c6011461814d))
* **api:** reject timeoutMS too short for waitForMs ([7e03bf3](https://github.com/context-dot-dev/context-dev-cli/commit/7e03bf3075934de07ee9364819531f14756816e5))
* **deps:** bump context-go-sdk to v1.4.0 for Monitors support ([65efe3d](https://github.com/context-dot-dev/context-dev-cli/commit/65efe3d9954b7d31dce3fac9e4db41bc054ef499))
* **deps:** bump context-go-sdk to v1.4.0 for Monitors support ([4d95632](https://github.com/context-dot-dev/context-dev-cli/commit/4d956323f13357bdecae14c57fa47bcf7560b1a0))
* **openapi:** strip empty-object defaults from the generated spec ([9cb38d9](https://github.com/context-dot-dev/context-dev-cli/commit/9cb38d9e7702224885e18d5060b151d9e9d2ae8e))
* **webhooks:** format Slack webhook notifications ([#1045](https://github.com/context-dot-dev/context-dev-cli/issues/1045)) ([d7173ff](https://github.com/context-dot-dev/context-dev-cli/commit/d7173ff5eff964c53db99e59a4da62df112bdaba))


### Chores

* configure new SDK language ([e89b37b](https://github.com/context-dot-dev/context-dev-cli/commit/e89b37b1061f3d846832b13852a6a4117c49910b))
* **internal:** codegen related update ([87780eb](https://github.com/context-dot-dev/context-dev-cli/commit/87780eb7d4bbb0df65fde3ecfbc74bfa191c04b7))
* **internal:** codegen related update ([3c366ea](https://github.com/context-dot-dev/context-dev-cli/commit/3c366ea25e8f6ac84cbbe835a03bf3c8294831dc))
* release 1.10.0 ([a874a70](https://github.com/context-dot-dev/context-dev-cli/commit/a874a70ab78e646ccf82a33d670daeed84282e81))
* update SDK settings ([2cb5f95](https://github.com/context-dot-dev/context-dev-cli/commit/2cb5f95e56c35f5bf415999f877917625025e7ef))

## [1.11.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.10.0...v1.11.0) (2026-09-22)


### Features

* **api:** enable ZDR on remaining AI endpoints via OpenAI ([#1099](https://github.com/context-dot-dev/context-dev-cli/issues/1099)) ([cd708ca](https://github.com/context-dot-dev/context-dev-cli/commit/cd708cab6ed78bd33d9d6237f09cbc38e45347d4))
* **billing:** charge for 404s and skip fraud accounting ([#1152](https://github.com/context-dot-dev/context-dev-cli/issues/1152)) ([da081b1](https://github.com/context-dot-dev/context-dev-cli/commit/da081b109221008938d7e9665584fcbbedc3a49c))
* **scrape:** add cache age support to byte downloads ([#1171](https://github.com/context-dot-dev/context-dev-cli/issues/1171)) ([5f66062](https://github.com/context-dot-dev/context-dev-cli/commit/5f66062092a3fa099f0cd043915e726f315c0de5))
* **scrape:** add CSS extraction rules to HTML scraping ([#1146](https://github.com/context-dot-dev/context-dev-cli/issues/1146)) ([7312544](https://github.com/context-dot-dev/context-dev-cli/commit/7312544df2c45bcc1a83b53385349c5c0f587280))
* **scrape:** align timeout options and public SDK methods ([#1207](https://github.com/context-dot-dev/context-dev-cli/issues/1207)) ([b022ea7](https://github.com/context-dot-dev/context-dev-cli/commit/b022ea7a62ec6e043d354c691ddaa16df07f1b2b))
* **scrape:** support country for image scraping ([#1172](https://github.com/context-dot-dev/context-dev-cli/issues/1172)) ([5f66062](https://github.com/context-dot-dev/context-dev-cli/commit/5f66062092a3fa099f0cd043915e726f315c0de5))
* **scrape:** support custom screenshot headers ([#1169](https://github.com/context-dot-dev/context-dev-cli/issues/1169)) ([efaf864](https://github.com/context-dot-dev/context-dev-cli/commit/efaf86495456996b4b0e7f21eb1f7608da6ff1e6))
* **scrape:** support waitForMs for byte downloads ([#1170](https://github.com/context-dot-dev/context-dev-cli/issues/1170)) ([0d84fa4](https://github.com/context-dot-dev/context-dev-cli/commit/0d84fa4da25faa2ba9687880140bf82e6868199b))
* **web:** add URL-based scrape screenshot endpoint ([#1150](https://github.com/context-dot-dev/context-dev-cli/issues/1150)) ([7309030](https://github.com/context-dot-dev/context-dev-cli/commit/730903032b70d9bbd6026d005946170cd79ef560))


### Bug Fixes

* **api:** lower partial scrape timeout minimum to five seconds ([#1118](https://github.com/context-dot-dev/context-dev-cli/issues/1118)) ([29338a1](https://github.com/context-dot-dev/context-dev-cli/commit/29338a15ff1b82c1c1908af5db66c6011461814d))

## [1.10.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.9.0...v1.10.0) (2026-09-15)


### Features

* **answers:** add live web research with fast and ultra modes ([#954](https://github.com/context-dot-dev/context-dev-cli/issues/954)) ([8f226f8](https://github.com/context-dot-dev/context-dev-cli/commit/8f226f8287e196fcd383f1bef037d804a493c222))
* **api-keys:** enforce scoped API key permissions ([#1038](https://github.com/context-dot-dev/context-dev-cli/issues/1038)) ([f2427ba](https://github.com/context-dot-dev/context-dev-cli/commit/f2427ba6e9d7538546b0dee7b90a037c082b6d03))
* **api:** unify timeout configuration and return partial results ([#1030](https://github.com/context-dot-dev/context-dev-cli/issues/1030)) ([467f13a](https://github.com/context-dot-dev/context-dev-cli/commit/467f13ab47753ff0889e46d3315604841dab78d4))
* **logs:** expose request log endpoints in SDKs ([#1025](https://github.com/context-dot-dev/context-dev-cli/issues/1025)) ([08ee0eb](https://github.com/context-dot-dev/context-dev-cli/commit/08ee0ebeb58a3fa865c4df7c5ba2364d2745b9ee))
* **monitors:** add page selector filters ([#1037](https://github.com/context-dot-dev/context-dev-cli/issues/1037)) ([39ca377](https://github.com/context-dot-dev/context-dev-cli/commit/39ca377527e965766a22a5dcf583101cbffd1692))
* **sitemap:** add subdomain discovery ([126d27d](https://github.com/context-dot-dev/context-dev-cli/commit/126d27d4684b5f3e75de83dfe32de7c34f9c5a81))
* **web:** add raw bytes scraping endpoint ([#1081](https://github.com/context-dot-dev/context-dev-cli/issues/1081)) ([5d45957](https://github.com/context-dot-dev/context-dev-cli/commit/5d4595725c6a850bc9df5e265ddcd2b6eb8321eb))
* **webhooks:** add configurable retries and manual replay ([d366bd3](https://github.com/context-dot-dev/context-dev-cli/commit/d366bd323f7875132dfe35ceb8fdfe3d92e9edaf))
* **webhooks:** simplify delivery APIs ([7fd54b9](https://github.com/context-dot-dev/context-dev-cli/commit/7fd54b92fa451965a26df73df1ac6b4cc0d8d458))


### Bug Fixes

* **api:** guarantee search descriptions and align response types ([#1089](https://github.com/context-dot-dev/context-dev-cli/issues/1089)) ([1fc274a](https://github.com/context-dot-dev/context-dev-cli/commit/1fc274a8c9bbe1711442c49f0cef7d393318c270))
* **api:** honour maxAgeMs=0 on brand retrieve, styleguide and fonts endpoints ([#998](https://github.com/context-dot-dev/context-dev-cli/issues/998)) ([97370fd](https://github.com/context-dot-dev/context-dev-cli/commit/97370fd41d8d503270a786dc474ffe2a84c94214))
* **api:** reject timeoutMS too short for waitForMs ([7e03bf3](https://github.com/context-dot-dev/context-dev-cli/commit/7e03bf3075934de07ee9364819531f14756816e5))
* **openapi:** strip empty-object defaults from the generated spec ([9cb38d9](https://github.com/context-dot-dev/context-dev-cli/commit/9cb38d9e7702224885e18d5060b151d9e9d2ae8e))
* **webhooks:** format Slack webhook notifications ([#1045](https://github.com/context-dot-dev/context-dev-cli/issues/1045)) ([d7173ff](https://github.com/context-dot-dev/context-dev-cli/commit/d7173ff5eff964c53db99e59a4da62df112bdaba))

## [1.9.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.8.0...v1.9.0) (2026-08-27)


### Features

* initial stlc build ([5dc353c](https://github.com/context-dot-dev/context-dev-cli/commit/5dc353c8190ed4d2747a3e07c09fffb4ad7ec710))

## 1.8.0 (2026-08-23)

Full Changelog: [v1.7.0...v1.8.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.7.0...v1.8.0)

### Features

* **api:** api update ([985ccab](https://github.com/context-dot-dev/context-dev-cli/commit/985ccab2173e91b5cf40749f33133d7c92527652))
* **api:** api update ([3583e1a](https://github.com/context-dot-dev/context-dev-cli/commit/3583e1aff934cfb1ce1bad257ffbfa262b3a8733))
* **api:** api update ([7b5b53f](https://github.com/context-dot-dev/context-dev-cli/commit/7b5b53f167b6bf29d2c4de02f348edc2122d5e80))
* **api:** api update ([af18337](https://github.com/context-dot-dev/context-dev-cli/commit/af1833778a6a1620a5e3f0008b7f67cd5dae53c0))

## 1.7.0 (2026-08-18)

Full Changelog: [v1.6.0...v1.7.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.6.0...v1.7.0)

### Features

* **api:** api update ([42b486d](https://github.com/context-dot-dev/context-dev-cli/commit/42b486d2ef88a5dff7e3217b01adae0ab433c36f))
* **api:** api update ([22478e2](https://github.com/context-dot-dev/context-dev-cli/commit/22478e2f26fc4bcc47509a449e47a7f4e0ec8a23))

## 1.6.0 (2026-08-17)

Full Changelog: [v1.5.0...v1.6.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.5.0...v1.6.0)

### Features

* **api:** api update ([7e6e3b7](https://github.com/context-dot-dev/context-dev-cli/commit/7e6e3b7c6d540b53660b82ec81cf1d92fc4fe1b5))
* **api:** api update ([eb22b56](https://github.com/context-dot-dev/context-dev-cli/commit/eb22b56ccf04e0c18195a7bc0f5289de452c2952))
* **api:** api update ([18adfb0](https://github.com/context-dot-dev/context-dev-cli/commit/18adfb09e23af7efc8a64370e13d5cc38fe73859))
* **api:** api update ([df232b5](https://github.com/context-dot-dev/context-dev-cli/commit/df232b58f81c68fd6a914e7fe63882a0f3de9fd4))
* **api:** manual updates ([6a9b2f5](https://github.com/context-dot-dev/context-dev-cli/commit/6a9b2f59ae223e0e70e61a8e63012c8c4160a431))

## 1.5.0 (2026-08-07)

Full Changelog: [v1.4.0...v1.5.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.4.0...v1.5.0)

### Features

* **api:** api update ([e21a8ff](https://github.com/context-dot-dev/context-dev-cli/commit/e21a8ff46d495a59b9c751965bb9d980a0765c78))
* **api:** api update ([48a68cb](https://github.com/context-dot-dev/context-dev-cli/commit/48a68cb9ad422157ee55deef66773a161e320f44))
* **api:** api update ([ad50292](https://github.com/context-dot-dev/context-dev-cli/commit/ad502925051676385440177ba5a4113631ff2dfa))
* **api:** api update ([5650e87](https://github.com/context-dot-dev/context-dev-cli/commit/5650e87248bd4d1dabd6027007f510650684d511))
* **api:** api update ([4ca42b8](https://github.com/context-dot-dev/context-dev-cli/commit/4ca42b8b8bdbe6750a50db1bc39b4ff098346f65))
* **api:** api update ([92be0b6](https://github.com/context-dot-dev/context-dev-cli/commit/92be0b69f74d40bddb2748939d27c5b9f2660f46))
* **api:** manual updates ([35e256a](https://github.com/context-dot-dev/context-dev-cli/commit/35e256a85572f24f11f89dbc452a7fa81640cef3))

## 1.4.0 (2026-08-05)

Full Changelog: [v1.3.0...v1.4.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.3.0...v1.4.0)

### Features

* **api:** api update ([90cad89](https://github.com/context-dot-dev/context-dev-cli/commit/90cad89d5524f42fcd1e84e040bc19ab3e9d1052))
* **api:** manual updates ([0a31daa](https://github.com/context-dot-dev/context-dev-cli/commit/0a31daa87ff77541579b3e9147c08981779c073f))

## 1.3.0 (2026-08-01)

Full Changelog: [v1.2.0...v1.3.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.2.0...v1.3.0)

### Features

* **api:** api update ([e216795](https://github.com/context-dot-dev/context-dev-cli/commit/e216795e82dfdbf993710845866636a503bda557))
* **api:** api update ([b649e03](https://github.com/context-dot-dev/context-dev-cli/commit/b649e034740d7aae62e30bccf0446c846a39e282))

## 1.2.0 (2026-07-31)

Full Changelog: [v1.1.0...v1.2.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.1.0...v1.2.0)

### Features

* **api:** api update ([ccba916](https://github.com/context-dot-dev/context-dev-cli/commit/ccba91605a6095370892bec901f58a75f91a04c6))
* **api:** api update ([b8de4ec](https://github.com/context-dot-dev/context-dev-cli/commit/b8de4ec1e8a39c97e3bbf04dd259c9fa3e8aa44f))
* **api:** api update ([3c2c3c2](https://github.com/context-dot-dev/context-dev-cli/commit/3c2c3c2daf40ad8df4df6b9861ed88291b539f91))
* **api:** api update ([0b487b1](https://github.com/context-dot-dev/context-dev-cli/commit/0b487b175434d6db1ce66501382164a55b68c557))
* **api:** manual updates ([5b0ef3e](https://github.com/context-dot-dev/context-dev-cli/commit/5b0ef3ebae76534b4a1997d4e13311cc225bb555))


### Chores

* **internal:** codegen related update ([87780eb](https://github.com/context-dot-dev/context-dev-cli/commit/87780eb7d4bbb0df65fde3ecfbc74bfa191c04b7))

## 1.1.0 (2026-07-22)

Full Changelog: [v1.0.0...v1.1.0](https://github.com/context-dot-dev/context-dev-cli/compare/v1.0.0...v1.1.0)

### Features

* **api:** api update ([cd4503b](https://github.com/context-dot-dev/context-dev-cli/commit/cd4503b7722a10614512c2d1ea9c3dffc670f434))
* **api:** api update ([af90e28](https://github.com/context-dot-dev/context-dev-cli/commit/af90e280f6fe278065c1d873be594fae7f9d61a4))
* **api:** api update ([5f2e61b](https://github.com/context-dot-dev/context-dev-cli/commit/5f2e61b15cc331ec398111cac0d43b409826da40))
* **api:** api update ([e21218b](https://github.com/context-dot-dev/context-dev-cli/commit/e21218b5cb90979c8a2ef32539859d671a33967a))
* **api:** api update ([21c81e4](https://github.com/context-dot-dev/context-dev-cli/commit/21c81e4faf5385a5c02c21585524d8d04794f598))
* **api:** api update ([0468ad1](https://github.com/context-dot-dev/context-dev-cli/commit/0468ad177e1bfb23732f4bda41ad34fb37f972b4))
* **api:** api update ([349f90c](https://github.com/context-dot-dev/context-dev-cli/commit/349f90c23ba4ac35c8c5dee81060a495475435c3))
* **api:** manual updates ([e02d02e](https://github.com/context-dot-dev/context-dev-cli/commit/e02d02e69c215116d5d3e1aec5cab2be279da032))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([d55d529](https://github.com/context-dot-dev/context-dev-cli/commit/d55d5297e92d05dc7bc507f2ac9f3c02f1f9d178))

## 1.0.0 (2026-07-12)

Full Changelog: [v0.11.0...v1.0.0](https://github.com/context-dot-dev/context-dev-cli/compare/v0.11.0...v1.0.0)

### Features

* **api:** api update ([47fc775](https://github.com/context-dot-dev/context-dev-cli/commit/47fc77546b9d9979e7d14d80d0bed7a6cfaa9e44))

## 0.11.0 (2026-07-12)

Full Changelog: [v0.10.0...v0.11.0](https://github.com/context-dot-dev/context-dev-cli/compare/v0.10.0...v0.11.0)

### Features

* **api:** api update ([0a8b58e](https://github.com/context-dot-dev/context-dev-cli/commit/0a8b58e4e26794d3c2a67f2d4ff92a85a8396d54))
* **api:** api update ([16201c6](https://github.com/context-dot-dev/context-dev-cli/commit/16201c67e3dd1e192a0ca50557518d4bf8314580))
* **api:** api update ([e636b6d](https://github.com/context-dot-dev/context-dev-cli/commit/e636b6d51d9c58cfb2f0845900e22eddcd939d50))
* **api:** api update ([e16a2a9](https://github.com/context-dot-dev/context-dev-cli/commit/e16a2a9ef5a60f1b135bc081867e7404c1e2c8f5))
* **api:** manual updates ([d742101](https://github.com/context-dot-dev/context-dev-cli/commit/d74210104ea1f0a693d91aa8f8b53d6ea433ec70))

## 0.10.0 (2026-07-10)

Full Changelog: [v0.9.0...v0.10.0](https://github.com/context-dot-dev/context-dev-cli/compare/v0.9.0...v0.10.0)

### Features

* **api:** api update ([fd7e3fe](https://github.com/context-dot-dev/context-dev-cli/commit/fd7e3fec2da55fc91c40c2e4f0e7d9247ebf5400))

## 0.9.0 (2026-07-08)

Full Changelog: [v0.8.0...v0.9.0](https://github.com/context-dot-dev/context-dev-cli/compare/v0.8.0...v0.9.0)

### Features

* **api:** api update ([058e8d0](https://github.com/context-dot-dev/context-dev-cli/commit/058e8d0a1dd1728ab42524cd52a39fa83c8d5aee))
* **api:** api update ([487caec](https://github.com/context-dot-dev/context-dev-cli/commit/487caec519e5299562b2b864240395e13a8a5791))
* **api:** api update ([40129c5](https://github.com/context-dot-dev/context-dev-cli/commit/40129c5f3a5fb562d1ef4c0a2f2ab408d0ca2732))

## 0.8.0 (2026-07-06)

Full Changelog: [v0.7.1...v0.8.0](https://github.com/context-dot-dev/context-dev-cli/compare/v0.7.1...v0.8.0)

### Features

* **api:** api update ([8b611d1](https://github.com/context-dot-dev/context-dev-cli/commit/8b611d174d071bd86accc7c31ce6233949247457))
* **api:** api update ([a0e254f](https://github.com/context-dot-dev/context-dev-cli/commit/a0e254f262eb656902ba18f4894a29e19c81b3a7))
* **api:** api update ([a9d6531](https://github.com/context-dot-dev/context-dev-cli/commit/a9d6531da6214adc7f8bd0b0e147c11b0fe9e1d1))
* **api:** api update ([4d0ddd0](https://github.com/context-dot-dev/context-dev-cli/commit/4d0ddd0adb859f0103c397807ed41afb6190329c))
* **api:** api update ([6a98028](https://github.com/context-dot-dev/context-dev-cli/commit/6a9802898695bda06edd6aaee2f5ce1b7d90f746))
* **api:** manual updates ([1aef807](https://github.com/context-dot-dev/context-dev-cli/commit/1aef8079dd1d7f31da5c7f5e65291396c178283b))
* **api:** manual updates ([85a84a1](https://github.com/context-dot-dev/context-dev-cli/commit/85a84a193090a6f424364c9196f7b24619953635))


### Chores

* **internal:** codegen related update ([3c366ea](https://github.com/context-dot-dev/context-dev-cli/commit/3c366ea25e8f6ac84cbbe835a03bf3c8294831dc))

## 0.7.1 (2026-06-30)

Full Changelog: [v0.7.0...v0.7.1](https://github.com/context-dot-dev/context-dev-cli/compare/v0.7.0...v0.7.1)

## 0.7.0 (2026-06-30)

Full Changelog: [v0.6.0...v0.7.0](https://github.com/context-dot-dev/context-dev-cli/compare/v0.6.0...v0.7.0)

### Features

* **api:** api update ([6b8d1cc](https://github.com/context-dot-dev/context-dev-cli/commit/6b8d1cc9593681bdee01369a730094ebca3d6fc4))
* **api:** api update ([1722d54](https://github.com/context-dot-dev/context-dev-cli/commit/1722d543bb09c25729bf6af74de4642c77b3b078))

## 0.6.0 (2026-06-29)

Full Changelog: [v0.5.0...v0.6.0](https://github.com/context-dot-dev/context-dev-cli/compare/v0.5.0...v0.6.0)

### Features

* **api:** manual updates ([d416480](https://github.com/context-dot-dev/context-dev-cli/commit/d416480c31a74e1dc682c23b5c838f8b4147b31f))

## 0.5.0 (2026-06-29)

Full Changelog: [v0.4.0...v0.5.0](https://github.com/context-dot-dev/context-dev-cli/compare/v0.4.0...v0.5.0)

### Features

* **api:** api update ([5deab14](https://github.com/context-dot-dev/context-dev-cli/commit/5deab142468bc18e41383400e9d14ad5cc905508))

## 0.4.0 (2026-06-27)

Full Changelog: [v0.3.0...v0.4.0](https://github.com/context-dot-dev/context-dev-cli/compare/v0.3.0...v0.4.0)

### Features

* **api:** api update ([f0bbbf0](https://github.com/context-dot-dev/context-dev-cli/commit/f0bbbf071979c9eae27bd53804b9a0b60d32037c))
* **api:** api update ([3a5899b](https://github.com/context-dot-dev/context-dev-cli/commit/3a5899babfedea3bed0980934c4a7c87cecb4c63))
* **api:** api update ([17b3e2c](https://github.com/context-dot-dev/context-dev-cli/commit/17b3e2c78ef859b656f78deb7ae2b7d295865f27))
* **api:** api update ([e9b3454](https://github.com/context-dot-dev/context-dev-cli/commit/e9b3454a43a4f9f7614a56a6039eb260b398de52))
* **api:** api update ([d9b903c](https://github.com/context-dot-dev/context-dev-cli/commit/d9b903c39a5521064f49f658d32205f310f54e00))

## 0.3.0 (2026-06-25)

Full Changelog: [v0.2.0...v0.3.0](https://github.com/context-dot-dev/context-dev-cli/compare/v0.2.0...v0.3.0)

### Features

* **api:** api update ([e4387a5](https://github.com/context-dot-dev/context-dev-cli/commit/e4387a54271251c65f16cfd1dce035e177393db2))

## 0.2.0 (2026-06-21)

Full Changelog: [v0.1.0...v0.2.0](https://github.com/context-dot-dev/context-dev-cli/compare/v0.1.0...v0.2.0)

### Features

* **api:** api update ([f6c4de7](https://github.com/context-dot-dev/context-dev-cli/commit/f6c4de7fc399ff172e50ec287aa6302d69741c13))

## 0.1.0 (2026-06-19)

Full Changelog: [v0.0.2...v0.1.0](https://github.com/context-dot-dev/context-dev-cli/compare/v0.0.2...v0.1.0)

### Features

* **api:** api update ([c1a847a](https://github.com/context-dot-dev/context-dev-cli/commit/c1a847ad433d451d723b8dcd37359b1fc3dd95f2))

## 0.0.2 (2026-06-11)

Full Changelog: [v0.0.1...v0.0.2](https://github.com/context-dot-dev/context-dev-cli/compare/v0.0.1...v0.0.2)

### Chores

* configure new SDK language ([e89b37b](https://github.com/context-dot-dev/context-dev-cli/commit/e89b37b1061f3d846832b13852a6a4117c49910b))
* update SDK settings ([2cb5f95](https://github.com/context-dot-dev/context-dev-cli/commit/2cb5f95e56c35f5bf415999f877917625025e7ef))
