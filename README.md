# Unofficial field-test build

evcc 0.319.0 with the Policharger charger driver, built from branch `policharger-0.319.0` of this fork. For field testing only. Not an evcc release.

Built with Go 1.27.0, `CGO_ENABLED=0`, `-tags=release`. The uncompressed binary's SHA-256 starts with `8b726aa030272e63`. Version 0.319.0-policharger.3: same driver as pull request evcc-io/evcc#36129 at commit 14e65a0.

The previous 0.318.1 build is in this branch's history.

`evcc_0.319.0-policharger-slim_linux-amd64.gz`: version 0.319.0-policharger.slim, the simplified driver of pull request evcc-io/evcc#36129 at commit 820ea59 (branch `policharger-0.319.0-slim`). Uncompressed SHA-256 starts with `120d2ed58448476a`.

`evcc_0.319.1-policharger_linux-amd64.gz`: version 0.319.1-policharger, evcc 0.319.1 merged into the 0.319.0-policharger.3 driver (branch `policharger-0.319.1`, commit 90b7cb6). Same driver as 0.319.0-policharger.3. Built with Go 1.27.0, `CGO_ENABLED=0`, `-tags=release`. Uncompressed SHA-256 starts with `64ffa6cffafc8b56`.

`evcc_0.320.0-policharger_linux-amd64.gz`: version 0.320.0-policharger.1, official evcc tag 0.320.0 with the Policharger driver files copied on top (same driver as 0.319.1-policharger). Built with Go 1.27.0, `CGO_ENABLED=0`, `-tags=release`. Uncompressed SHA-256 starts with `9a2af0f7b94d2e11`.

`evcc_pr36960-58e75b9_linux-amd64.gz`: version 0.320.0-pr36960, branch `feat/policharger` of evcc-io/evcc at commit 58e75b9 (pull request evcc-io/evcc#36960 by premultiply), built unchanged for hardware testing. Built with Go 1.27.0, `CGO_ENABLED=0`, `-tags=release`. Uncompressed SHA-256 starts with `e86b3dbf2c8d59d9`. Requires a sponsor token.

`evcc_0.321.1-policharger_linux-amd64.gz`: version 0.321.1-policharger.2, official evcc tag 0.321.1 with the Policharger driver files copied on top. Driver change following the manufacturer's advice: reg 44 (stored in EEPROM) is no longer written; sessions start at the arming setpoint and the requested current is written to reg 80 as soon as the charger reports charging. Built with Go 1.27.0, `CGO_ENABLED=0`, `-tags=release`. Uncompressed SHA-256 starts with `cf98a0f50a2eb76b`.

`evcc_pr36960-9f99da5_linux-amd64.gz`: pull request evcc-io/evcc#36960 at commit 9f99da5, built unchanged for hardware testing (replaces the 58e75b9 build). `evcc_pr36960-9f99da5-ulartec_linux-amd64.gz`: the same plus the commit on branch `policharger-36960-ulartec` of this fork (read reg 80 while idle, template note on reg 28). Both require a sponsor token.
