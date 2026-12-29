# Changelog

## [0.2.1](https://github.com/PiszczaN/FifthPath/compare/v0.2.0...v0.2.1) (2026-12-29)


### Documentation

* explain how to install the command-line tool ([20f1591](https://github.com/PiszczaN/FifthPath/commit/20f15918282e7216c7aaee2990d2e5f0d0960439))


### Build System

* bump golangci-lint to 2.16.0 ([1766e61](https://github.com/PiszczaN/FifthPath/commit/1766e61a8d02bfc9c236c0a33d4a5a16374d1032))
* **deps-dev:** bump the frontend group across 1 directory with 6 updates ([2813068](https://github.com/PiszczaN/FifthPath/commit/281306882bf881dd3e0c6107799c314171eb1b04))
* **deps-dev:** bump vite in /frontend in the frontend group ([4d1a11b](https://github.com/PiszczaN/FifthPath/commit/4d1a11b580bae64c2680e11c6cf70e6dd487037a))
* **go:** suggest toolchain 1.27.5 ([fc3648a](https://github.com/PiszczaN/FifthPath/commit/fc3648a0fa0b8d9d2db5f2de8e005c69347aaf6f))


### Continuous Integration

* **deps:** bump golangci/golangci-lint-action from 9.3.0 to 10.0.0 ([f7b3779](https://github.com/PiszczaN/FifthPath/commit/f7b37799ab659f662569178bf3cfa871c0557057))
* **deps:** bump googleapis/release-please-action ([132a737](https://github.com/PiszczaN/FifthPath/commit/132a73726ca48f79314bca0f084c936892dd5e77))
* take the release-please schema from its main branch ([4177b8c](https://github.com/PiszczaN/FifthPath/commit/4177b8cb3ca8ebc58115c26238b050e104eaffef))

## [0.2.0](https://github.com/PiszczaN/FifthPath/compare/v0.1.0...v0.2.0) (2026-12-27)


### Features

* **analysis:** analyze a score end to end ([a40926c](https://github.com/PiszczaN/FifthPath/commit/a40926c562c3f0f49c4ac30e5347abe6c1bb5ef0))
* **cli:** add a command-line analyzer ([84460f0](https://github.com/PiszczaN/FifthPath/commit/84460f0ba68a4d4a8e46fb96430dc508ef4eedcd))
* **fifths:** build a trajectory and its center ([d98a7e4](https://github.com/PiszczaN/FifthPath/commit/d98a7e4dca4e9c39699bbac88852552463fca567))
* **fifths:** compute the four mode coefficients ([b7c7a2e](https://github.com/PiszczaN/FifthPath/commit/b7c7a2eeaec87f418cefacb6d37478302d9a8d82))
* **fifths:** compute the signature of fifths of a window ([8392fd1](https://github.com/PiszczaN/FifthPath/commit/8392fd1fcd1c17c1bd38f9ab177cabc7b9dc5d20))
* **fifths:** decide the mode from the coefficients ([7790b87](https://github.com/PiszczaN/FifthPath/commit/7790b87f6cb57e943e65b7b65f1ce6d94b08dfcf))
* **fifths:** find the main directed axis and the key pair ([6ef2c82](https://github.com/PiszczaN/FifthPath/commit/6ef2c8207a995aae4e15094f1fe25c6951b09fbd))
* **fifths:** measure angles from the mode axis and count quadrants ([34fed6a](https://github.com/PiszczaN/FifthPath/commit/34fed6a1b80ff57cc7ac50ad021291a887d3349d))
* **fifths:** model pitch classes on the circle of fifths ([73fc00f](https://github.com/PiszczaN/FifthPath/commit/73fc00f69c7cac4548707fcb9ea91840a1f718d8))
* **midi:** read chunks and variable-length numbers ([d7f2b5a](https://github.com/PiszczaN/FifthPath/commit/d7f2b5ad9bd452c9f257bffc5124985b114886d7))
* **midi:** read standard MIDI files into a score ([af617c4](https://github.com/PiszczaN/FifthPath/commit/af617c47482bda2282c551aa00b5233def268ec5))
* **midi:** read the events of a track ([6ec877d](https://github.com/PiszczaN/FifthPath/commit/6ec877d89d35e4f799a47fb2b4bfeb6243e5efcd))
* **score:** cut a score into windows and count pitch classes ([72bbc63](https://github.com/PiszczaN/FifthPath/commit/72bbc63c4253cd2827510dbf993391dd6934ec82))
* **score:** model notes and ticks without MIDI ([862f52d](https://github.com/PiszczaN/FifthPath/commit/862f52d960e95b7ff054531213767909da94bf09))


### Bug Fixes

* **midi:** parse MIDI files without gomidi ([84a34f2](https://github.com/PiszczaN/FifthPath/commit/84a34f2f260c8597bdcf2eb78df49e0612115e76))
* **score:** limit the number of windows ([8d88ef2](https://github.com/PiszczaN/FifthPath/commit/8d88ef24515bbc4f2ac08655f391936080e96af4))


### Documentation

* **cli:** fix the key pair in the README example ([b96db94](https://github.com/PiszczaN/FifthPath/commit/b96db94384a857d65ec5785ea581489d31a003c8))
* describe the algorithm and the architecture ([55adeb2](https://github.com/PiszczaN/FifthPath/commit/55adeb281c846b329e300464136c7d1687468a2e))
* fix a typo in the MIDI parser record ([cee4886](https://github.com/PiszczaN/FifthPath/commit/cee4886aac800ea4c27c649160d00bbdbdbaecbd))
* fix typos in the algorithm and architecture pages ([09193b5](https://github.com/PiszczaN/FifthPath/commit/09193b5ea00d7d452b6b6843c4a9882efba58a6a))
* record why we parse MIDI files ourselves ([ada6989](https://github.com/PiszczaN/FifthPath/commit/ada698922f47e7af3b8c9177807d69de77b98d3b))


### Tests

* **fifths:** check the sum of the four coefficients ([aeaf08e](https://github.com/PiszczaN/FifthPath/commit/aeaf08ea0bdb8a31e19683fe1c0f491b31cf8919))
* **fifths:** prove transposition invariance across all twelve keys ([23c28d8](https://github.com/PiszczaN/FifthPath/commit/23c28d820f184f27a49de1e017c1e7a801ef13fd))
* **fifths:** stop a case without an axis and fix typos ([0ed1f6b](https://github.com/PiszczaN/FifthPath/commit/0ed1f6bf67855b9a5be52b2016f1a70c9570e7e8))
* **midi:** fuzz the reader with malformed input ([8e5909c](https://github.com/PiszczaN/FifthPath/commit/8e5909cf54cd53ce1fc7260f91c720838f098800))
* **midi:** print the error when a chunk test fails ([62a3630](https://github.com/PiszczaN/FifthPath/commit/62a363052ee15ab415ecaca6d0d926455ec2b32a))


### Build System

* **deps-dev:** bump the frontend group in /frontend with 4 updates ([4a5c166](https://github.com/PiszczaN/FifthPath/commit/4a5c16609901d3c2e07efe04a78a8209379af39e))
* **deps-dev:** bump the frontend group in /frontend with 8 updates ([a4c9e72](https://github.com/PiszczaN/FifthPath/commit/a4c9e72e724c0e60d5d8fcdb31127eb68e8adc14))
* **deps:** remove gomidi ([4f4d90f](https://github.com/PiszczaN/FifthPath/commit/4f4d90fad0dc1dc0b8946287534ff204098c7d4d))


### Continuous Integration

* build the macOS app on an Intel runner ([4925820](https://github.com/PiszczaN/FifthPath/commit/492582044ffb706ad973482283fb60602b8714c3))
* **deps:** bump actions/setup-node ([21a2266](https://github.com/PiszczaN/FifthPath/commit/21a22669d1a149e975ed77f788d877a2a6bbb66d))
* raise the build time limit to 30 minutes ([aea169e](https://github.com/PiszczaN/FifthPath/commit/aea169ef3eca2cba97a44aef2e502fc9a0cee75d))

## 0.1.0 (2026-11-28)


### Documentation

* add development instructions to the README ([9fd875c](https://github.com/PiszczaN/FifthPath/commit/9fd875c3471e17fa3384c74eb91bf9b602179210))
* fix a typo in the README ([e02b4bf](https://github.com/PiszczaN/FifthPath/commit/e02b4bf7ff7dc347f1efdec7be28264db1bc3cc1))
* record the first architecture decisions ([896c5a5](https://github.com/PiszczaN/FifthPath/commit/896c5a5a3c353735329d8370776e030396a1296a))
* write the README stub ([8046f40](https://github.com/PiszczaN/FifthPath/commit/8046f40c179bcea19ac7510abe4aa96d74aaed65))


### Tests

* **frontend:** add Vitest and smoke test ([9cc1ae2](https://github.com/PiszczaN/FifthPath/commit/9cc1ae2ff6e42482e5054f463b8799f1d07ed346))


### Build System

* add check, lint and test tasks ([f0a892a](https://github.com/PiszczaN/FifthPath/commit/f0a892aa42c275e3728d4e70e6181736381283ef))
* check spelling with cspell ([e171a62](https://github.com/PiszczaN/FifthPath/commit/e171a62139c495e29252e88f01da3c5a0907e124))
* **deps-dev:** bump the frontend group in /frontend with 3 updates ([7d1af98](https://github.com/PiszczaN/FifthPath/commit/7d1af9814830884cb93afda7770f4435a06eaaed))
* **frontend:** tighten the TypeScript configuration ([0fe1541](https://github.com/PiszczaN/FifthPath/commit/0fe15416f15d7f10744d923135ed3a79d1c41c88))
* **frontend:** upgrade to React 19 and TypeScript 7 ([5fcfdff](https://github.com/PiszczaN/FifthPath/commit/5fcfdffd005fcf00ae979722f97cb2ed831c7f70))
* generate the platform files from build/config.yml ([eb230fc](https://github.com/PiszczaN/FifthPath/commit/eb230fce35789cd07fe1e06715d68e85138597a3))
* **go:** require Go 1.27 and suggest toolchain 1.27.4 ([eb9215e](https://github.com/PiszczaN/FifthPath/commit/eb9215eca2f59b66f34f9c5df2d47345aabd8c50))
* use pnpm for the frontend ([aef12d2](https://github.com/PiszczaN/FifthPath/commit/aef12d2db9b8ef01e0b029bb13e6356f26450b61))
* warn instead of failing on another Node.js version ([59a2817](https://github.com/PiszczaN/FifthPath/commit/59a28179a5c951b0f0b0d4e7531b5cadf32bed89))


### Continuous Integration

* attach the builds to each GitHub release ([a64ca7a](https://github.com/PiszczaN/FifthPath/commit/a64ca7ada44c15173a354cd8fa05d3af1f856e51))
* automate versioning and releases with release-please ([1326c59](https://github.com/PiszczaN/FifthPath/commit/1326c5931efe9959e326b2b17c55191e028ad137))
* build the app on windows, macOS and Linux ([e57ebba](https://github.com/PiszczaN/FifthPath/commit/e57ebbafd0ebbc6ae332d57ea2bc046eb686fd74))
* lint and test on every pull request ([8aa189b](https://github.com/PiszczaN/FifthPath/commit/8aa189b017266d097e7b394f9f1f9d1ee2b2c22c))
* move the build job into a reusable workflow ([9432795](https://github.com/PiszczaN/FifthPath/commit/9432795ac925c272e490d44d51e4407d9ff275cd))
* move the tool setup into a composite action ([c30feec](https://github.com/PiszczaN/FifthPath/commit/c30feec5a042aa64ab16c39205c1a4e4de97b7da))


### Miscellaneous Chores

* add lefthook hooks and commitlint ([fc091f9](https://github.com/PiszczaN/FifthPath/commit/fc091f9d45061a6580d6f86889c685fd70d95bec))
* **frontend:** add Biome ([07e00c0](https://github.com/PiszczaN/FifthPath/commit/07e00c08878474537acb44f9b7e297c3b72a1750))
* **go:** configure golangci-lint ([8334859](https://github.com/PiszczaN/FifthPath/commit/83348594c55b31a40b996a4990c6a1c5344f6194))
* initialize the repository ([ca66278](https://github.com/PiszczaN/FifthPath/commit/ca66278e0578cd8a62352ec29f6f5b2f8b4acce8))
* keep dependencies up to date with Dependabot ([9f01991](https://github.com/PiszczaN/FifthPath/commit/9f019910e6ba6d6c6897b42a71256cf58ecae8ba))
* remove template demo ([f8d397a](https://github.com/PiszczaN/FifthPath/commit/f8d397a9422948ad8a65384e5081c803a2f53bce))
* scaffold the Wails v3 app from the React Typescript template ([bae516a](https://github.com/PiszczaN/FifthPath/commit/bae516ac8cb9d66e72c64e549d3ae16e5908f33a))
* set the product metadata ([f4f6de8](https://github.com/PiszczaN/FifthPath/commit/f4f6de84807d43931f95ca16e76db8eacf4bc583))
* trim the scaffold to desktop targets ([b4121cf](https://github.com/PiszczaN/FifthPath/commit/b4121cf4905ef00dddfb195b405aed551bd286a6))
