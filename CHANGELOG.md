# Changelog

## [0.4.0](https://github.com/sergelogvinov/go-proxmox-pool/compare/v0.3.0...v0.4.0) (2026-12-23)


### Features

* resolve node names case-insensitively ([ae00aed](https://github.com/sergelogvinov/go-proxmox-pool/commit/ae00aedf742cb96241cba9f8a70f4ec36a532476))


### Bug Fixes

* don't treat a node missing from the node list as in no HA group ([444aeee](https://github.com/sergelogvinov/go-proxmox-pool/commit/444aeee1208dff42a398ccba33114408bce57ddd))
* remember that a cluster's HA groups were migrated to rules ([8f194eb](https://github.com/sergelogvinov/go-proxmox-pool/commit/8f194eb5d419444ee1c38dc0b75704ba55c0e462))

## [0.3.0](https://github.com/sergelogvinov/go-proxmox-pool/compare/v0.2.0...v0.3.0) (2026-10-28)


### Features

* update go-proxmox-rest dependency ([2a32266](https://github.com/sergelogvinov/go-proxmox-pool/commit/2a32266e9e71d0944a106fd2ca2c87f42cdf8fc6))


### Bug Fixes

* update go-proxmox-rest dependency ([33ae9bc](https://github.com/sergelogvinov/go-proxmox-pool/commit/33ae9bc299835081310cec2a3ecd5247d5f13d65))
* update go-proxmox-rest dependency ([85c979d](https://github.com/sergelogvinov/go-proxmox-pool/commit/85c979d9e23ecc4396e04f24500bb9ced990d33b))

## [0.2.0](https://github.com/sergelogvinov/go-proxmox-pool/compare/v0.1.0...v0.2.0) (2026-10-05)


### Features

* add support for SRV URL in clusterConfig ([0aca8a8](https://github.com/sergelogvinov/go-proxmox-pool/commit/0aca8a82243314165661dca72535c562e1d88951))

## [0.1.0](https://github.com/sergelogvinov/go-proxmox-pool/compare/v0.0.1...v0.1.0) (2026-09-29)


### Features

* add build check workflow ([d0766b3](https://github.com/sergelogvinov/go-proxmox-pool/commit/d0766b3573715d47a90901806fea2efd4f015fb5))
* enhance HA group handling and add tests ([6bc8336](https://github.com/sergelogvinov/go-proxmox-pool/commit/6bc833630250b160faaf23499cc3ed00dc0b5c69))
* gh-actions ([7480d89](https://github.com/sergelogvinov/go-proxmox-pool/commit/7480d8991b01935ca1d7ae251a16e3f83b90e2d8))
* implement next ID reservation mechanism ([15f4d4b](https://github.com/sergelogvinov/go-proxmox-pool/commit/15f4d4b9f2a43aaf4036fb7a75647638fb9c44d5))
* initial commit ([1039425](https://github.com/sergelogvinov/go-proxmox-pool/commit/1039425055fc115f7c84e80f9c8354960a74e58a))
* update release workflow and add cluster configuration ([c9a102f](https://github.com/sergelogvinov/go-proxmox-pool/commit/c9a102fed024305d62c512adde5eeb1c7a9a5cf8))


### Bug Fixes

* rename region ([90d2c4e](https://github.com/sergelogvinov/go-proxmox-pool/commit/90d2c4ecde33204b1c7f79e92113dbbc2957b706))
* uuid handling ([bad7c5d](https://github.com/sergelogvinov/go-proxmox-pool/commit/bad7c5d4e5f685c8f5a4137e6b74fc4d65586a1d))
* vmconfig ([7d2f061](https://github.com/sergelogvinov/go-proxmox-pool/commit/7d2f06110ee40bc5dc6fd764ded4d33a23037e97))
