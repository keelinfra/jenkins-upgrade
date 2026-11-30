# Jenkins upgrade plan: 2.60.3 → 2.580.3

Source: results/2.60.3-top300/plugins-2.60.3.txt · generated 2026-11-30 15:47 UTC by jenkins-upgrade dev

**3 core upgrades**, 408 plugins: 289 to upgrade, 103 new dependencies; 133 with security warnings today, 6 still with warnings after the upgrade, 38 deprecated, 4 not from the update center.

Jenkins 2.60.3 runs on Java 8; Jenkins 2.580.3 runs on Java 21, 25.

## Security warnings for the running core

- [core-2_84](https://jenkins.io/security/advisory/2017-10-11/): Multiple security vulnerabilities in Jenkins 2.83 and earlier, and LTS 2.73.1 and earlier
- [core-2_89](https://jenkins.io/security/advisory/2017-11-08/): Multiple security vulnerabilities in Jenkins 2.88 and earlier, and LTS 2.73.2 and earlier
- [core-2_95](https://jenkins.io/security/advisory/2017-12-14/): Multiple security vulnerabilities in Jenkins 2.94 and earlier, and LTS 2.89.1 and earlier
- [core-2_107](https://jenkins.io/security/advisory/2018-02-14/): Multiple security vulnerabilities in Jenkins 2.106 and earlier, and LTS 2.89.3 and earlier
- [core-2_116](https://jenkins.io/security/advisory/2018-04-11/): Multiple security vulnerabilities in Jenkins 2.115 and earlier, and LTS 2.107.1 and earlier
- [core-2_121](https://jenkins.io/security/advisory/2018-05-09/): Multiple security vulnerabilities in Jenkins 2.120 and earlier, and LTS 2.107.2 and earlier
- [core-2_133](https://jenkins.io/security/advisory/2018-07-18/): Multiple security vulnerabilities in Jenkins 2.132 and earlier, and LTS 2.121.1 and earlier
- [core-2_138](https://jenkins.io/security/advisory/2018-08-15/): Multiple security vulnerabilities in Jenkins 2.137 and earlier, and LTS 2.121.2 and earlier
- [core-2_146](https://jenkins.io/security/advisory/2018-10-10/): Multiple security vulnerabilities in Jenkins 2.145 and earlier, and LTS 2.138.1 and earlier
- [core-2_154](https://jenkins.io/security/advisory/2018-12-05/): Multiple security vulnerabilities in Jenkins 2.153 and earlier, and LTS 2.138.3 and earlier
- [core-2_160](https://jenkins.io/security/advisory/2019-01-16/): Multiple security vulnerabilities in Jenkins 2.159 and earlier, and LTS 2.150.1 and earlier
- [core-2_172](https://jenkins.io/security/advisory/2019-04-10/): Multiple security vulnerabilities in Jenkins 2.171 and earlier, and LTS 2.164.1 and earlier
- [core-2_186](https://jenkins.io/security/advisory/2019-07-17/): Multiple security vulnerabilities in Jenkins 2.185 and earlier, and LTS 2.176.1 and earlier
- [core-2_192](https://jenkins.io/security/advisory/2019-08-28/): Multiple security vulnerabilities in Jenkins 2.191 and earlier, and LTS 2.176.2 and earlier
- [core-2_197](https://jenkins.io/security/advisory/2019-09-25/): Multiple security vulnerabilities in Jenkins 2.196 and earlier, and LTS 2.176.3 and earlier
- [core-2_219](https://jenkins.io/security/advisory/2020-01-29/): Multiple vulnerabilities in Jenkins 2.218 and earlier, LTS 2.204.1 and earlier
- [core-2_228](https://jenkins.io/security/advisory/2020-03-25/): Multiple security vulnerabilities in Jenkins 2.227 and earlier, LTS 2.204.5 and earlier
- [core-2_245](https://jenkins.io/security/advisory/2020-07-15/): Multiple security vulnerabilities in Jenkins 2.244 and earlier, LTS 2.235.1 and earlier
- [core-2_252](https://jenkins.io/security/advisory/2020-08-12/): Multiple security vulnerabilities in Jenkins 2.251 and earlier, LTS 2.235.3 and earlier
- [core-2_275](https://www.jenkins.io/security/advisory/2021-01-13/): Multiple security vulnerabilities in Jenkins 2.274 and earlier, LTS 2.263.1 and earlier
- [core-2_287](https://www.jenkins.io/security/advisory/2021-04-07/): Multiple security vulnerabilities in Jenkins 2.286 and earlier, LTS 2.277.1 and earlier
- [core-2_286](https://www.jenkins.io/security/advisory/2021-04-20/): Denial of service vulnerability in bundled Jetty
- [core-2_300](https://www.jenkins.io/security/advisory/2021-06-30/): Multiple security vulnerabilities in Jenkins 2.299 and earlier, LTS 2.289.1 and earlier
- [core-2_315](https://www.jenkins.io/security/advisory/2021-10-06/): Multiple security vulnerabilities in Jenkins 2.314 and earlier, LTS 2.303.1 and earlier
- [core-2_319](https://www.jenkins.io/security/advisory/2021-11-04/): Multiple security vulnerabilities in Jenkins 2.318 and earlier, LTS 2.303.2 and earlier
- [core-2_330](https://www.jenkins.io/security/advisory/2022-01-12/): CSRF vulnerability in build triggers
- [core-2_334](https://www.jenkins.io/security/advisory/2022-02-09/): DoS vulnerability in bundled XStream library
- [core-2_356](https://www.jenkins.io/security/advisory/2022-06-22/): Multiple security vulnerabilities in Jenkins 2.355 and earlier, LTS 2.332.3 and earlier
- [core-2_263](https://www.jenkins.io/security/advisory/2022-09-09/): HTTP/2 denial of service vulnerability in bundled Jetty
- [core-2_394](https://www.jenkins.io/security/advisory/2023-03-08/): Multiple security vulnerabilities in Jenkins 2.393 and earlier, LTS 2.375.3 and earlier
- [core-2_400](https://www.jenkins.io/security/advisory/2023-06-14/): CSRF bypass vulnerability
- [core-2_416](https://www.jenkins.io/security/advisory/2023-07-26/): Stored XSS vulnerability
- [core-2_424](https://www.jenkins.io/security/advisory/2023-09-20/): Multiple security vulnerabilities in Jenkins 2.423 and earlier, LTS 2.414.1 and earlier
- [core-2_428](https://www.jenkins.io/security/advisory/2023-10-18/): HTTP/2 denial of service vulnerabilities in bundled Jetty
- [core-2_442](https://www.jenkins.io/security/advisory/2024-01-24/): Multiple security vulnerabilities in Jenkins 2.441 and earlier, LTS 2.426.2 and earlier
- [core-2_444](https://www.jenkins.io/security/advisory/2024-03-20/): HTTP/2 denial of service vulnerability in bundled Jetty
- [core-2_452](https://www.jenkins.io/security/advisory/2024-04-17/): Terrapin SSH vulnerability in Jenkins CLI client
- [core-2_471](https://www.jenkins.io/security/advisory/2024-08-07/): Multiple security vulnerabilities in Jenkins 2.470 and earlier, LTS 2.452.3 and earlier
- [core-2_479](https://www.jenkins.io/security/advisory/2024-10-02/): Multiple security vulnerabilities in Jenkins 2.478 and earlier, LTS 2.462.2 and earlier
- [core-2_487](https://www.jenkins.io/security/advisory/2024-11-27/): Denial of service vulnerability in bundled json-lib
- [core-2_500](https://www.jenkins.io/security/advisory/2025-03-05/): Multiple security vulnerabilities in Jenkins 2.499 and earlier, LTS 2.492.1 and earlier
- [core-2_504](https://www.jenkins.io/security/advisory/2025-04-02/): Multiple security vulnerabilities in Jenkins 2.503 and earlier, LTS 2.492.2 and earlier
- [core-2_528](https://www.jenkins.io/security/advisory/2025-09-17/): Multiple security vulnerabilities in Jenkins 2.527 and earlier, LTS 2.516.2 and earlier
- [core-2_541](https://www.jenkins.io/security/advisory/2025-12-10/): Multiple security vulnerabilities in Jenkins 2.540 and earlier, LTS 2.528.2 and earlier
- [core-2_551](https://www.jenkins.io/security/advisory/2026-02-18/): Multiple security vulnerabilities in Jenkins 2.550 and earlier, LTS 2.541.1 and earlier
- [core-2_555](https://www.jenkins.io/security/advisory/2026-03-18/): Multiple security vulnerabilities in Jenkins 2.554 and earlier, LTS 2.541.2 and earlier
- [core-2_568](https://www.jenkins.io/security/advisory/2026-06-10/): Multiple security vulnerabilities in Jenkins 2.567 and earlier, LTS 2.555.2 and earlier
- [core-2_576](https://www.jenkins.io/security/advisory/2026-08-05/): Multiple security vulnerabilities in Jenkins 2.575 and earlier, LTS 2.568.1 and earlier
- [core-2_580](https://www.jenkins.io/security/advisory/2026-09-02/): Multiple security vulnerabilities in Jenkins 2.579 and earlier, LTS 2.568.2 and earlier
- [core-2_588](https://www.jenkins.io/security/advisory/2026-10-28/): Multiple security vulnerabilities in Jenkins 2.587 and earlier, LTS 2.580.1 and earlier

## Steps

1. **On 2.60.3, update plugins** (0 changes). Back up `$JENKINS_HOME` first.
2. **Run the controller and every agent on Java 8**, upgrade Jenkins to **2.346.3**, start it, then update plugins (314 changes).
3. **Run the controller and every agent on Java 17**, upgrade Jenkins to **2.541.3**, start it, then update plugins (371 changes).
4. **Run the controller and every agent on Java 21**, upgrade Jenkins to **2.580.3**, start it, then update plugins (45 changes).

No Java version runs both the current and the target core, so the upgrade stops at the last release of each Java generation on the way.

## Needs a decision

| Plugin | Now | After | Why |
|---|---|---|---|
| JDK_Parameter_Plugin | 1.0 | 1.4 | [SECURITY-2717-JDK_Parameter_Plugin](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2717) fixed by the upgrade |
| Parameterized-Remote-Trigger | 3.1.6.1 | 3.2.3 | [SECURITY-3768](https://www.jenkins.io/security/advisory/2026-08-05/#SECURITY-3768) **no fix yet**<br>[SECURITY-3800](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3800) **no fix yet** |
| PrioritySorter | 3.6.0 | 936.937.v5581d0b_2ccb_a_ | [SECURITY-3769](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3769) fixed by the upgrade |
| ace-editor | 1.0.1 | 1.1 | not listed by the update center (removed from distribution, or a private build); it stays at this version, so find a replacement or test it yourself |
| active-directory | 2.16.1 | 2.971.v653d8b_6e5548 | [SECURITY-1389](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-1389) fixed by the upgrade<br>[SECURITY-3059](https://www.jenkins.io/security/advisory/2023-07-12/#SECURITY-3059) fixed by the upgrade<br>[SECURITY-3659](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3659) fixed by the upgrade<br>[SECURITY-3651](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3651) fixed by the upgrade |
| allure-jenkins-plugin | 2.30.3 | 3.0.0 | [SECURITY-3645](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3645) fixed by the upgrade |
| analysis-core | 1.94 | 1.94 | not listed by the update center (removed from distribution, or a private build); it stays at this version, so find a replacement or test it yourself |
| ansible | 1.1 | 635.v34b_48e979c86 | [SECURITY-3017](https://www.jenkins.io/security/advisory/2023-05-16/#SECURITY-3017) fixed by the upgrade |
| artifactory | 3.4.1 | 4.0.8 | [SECURITY-1542-1](https://jenkins.io/security/advisory/2020-03-25/#SECURITY-1542%20(1)) fixed by the upgrade<br>[SECURITY-1542-2](https://jenkins.io/security/advisory/2020-03-25/#SECURITY-1542%20(2)) fixed by the upgrade |
| audit-trail | 2.6 | 472.vb_51e5934ec50 | [SECURITY-1722](https://jenkins.io/security/advisory/2020-03-09/#SECURITY-1722) fixed by the upgrade<br>[SECURITY-1815](https://www.jenkins.io/security/advisory/2020-10-08/#SECURITY-1815) fixed by the upgrade<br>[SECURITY-1846](https://www.jenkins.io/security/advisory/2020-10-08/#SECURITY-1846) fixed by the upgrade |
| authorize-project | 1.3.0 | 534.v2f208c45e11c | [SECURITY-3010](https://www.jenkins.io/security/advisory/2024-11-13/#SECURITY-3010) fixed by the upgrade |
| aws-credentials | 1.24 | 265.v8422a_f384cd9 | [SECURITY-2032](https://www.jenkins.io/security/advisory/2021-03-18/#SECURITY-2032) fixed by the upgrade<br>[SECURITY-2351](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-2351) fixed by the upgrade |
| azure-ad | 0.3.4 | 723.v212c114e2fb_f | [SECURITY-1717](https://jenkins.io/security/advisory/2020-02-12/#SECURITY-1717) fixed by the upgrade<br>[SECURITY-2470](https://www.jenkins.io/security/advisory/2021-08-31/#SECURITY-2470) fixed by the upgrade<br>[SECURITY-2980](https://www.jenkins.io/security/advisory/2023-01-24/#SECURITY-2980) fixed by the upgrade<br>[SECURITY-3227](https://www.jenkins.io/security/advisory/2023-09-06/#SECURITY-3227) fixed by the upgrade<br>[SECURITY-3760](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3760) fixed by the upgrade<br>[SECURITY-3935](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3935) fixed by the upgrade |
| azure-commons | 1.0.4 | 1.1.3 | [deprecated](https://plugins.jenkins.io/azure-commons) |
| azure-credentials | 2.0.2 | 426.v5627e6a_4c7a_7 | [SECURITY-1756](https://www.jenkins.io/security/advisory/2023-02-15/#SECURITY-1756) fixed by the upgrade<br>[SECURITY-1757](https://www.jenkins.io/security/advisory/2023-02-15/#SECURITY-1757) fixed by the upgrade |
| badge | 1.8 | 3.615.vb_ed967ca_b_e93 | [SECURITY-2547](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2547) fixed by the upgrade |
| blueocean | 1.3.6 | 1.27.26 | [SECURITY-1201](https://jenkins.io/security/advisory/2019-01-28/#SECURITY-1201) fixed by the upgrade<br>[SECURITY-1204](https://jenkins.io/security/advisory/2019-01-28/#SECURITY-1204) fixed by the upgrade<br>[SECURITY-1956](https://www.jenkins.io/security/advisory/2020-09-16/#SECURITY-1956) fixed by the upgrade<br>[SECURITY-1961](https://www.jenkins.io/security/advisory/2020-09-16/#SECURITY-1961) fixed by the upgrade<br>[SECURITY-2502](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2502) fixed by the upgrade<br>[SECURITY-3116](https://www.jenkins.io/security/advisory/2023-08-16/#SECURITY-3116) fixed by the upgrade<br>[deprecated](https://plugins.jenkins.io/blueocean) |
| blueocean-bitbucket-pipeline | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-bitbucket-pipeline) |
| blueocean-commons | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-commons) |
| blueocean-config | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-config) |
| blueocean-core-js | – | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-core-js) |
| blueocean-dashboard | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-dashboard) |
| blueocean-events | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-events) |
| blueocean-git-pipeline | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-git-pipeline) |
| blueocean-github-pipeline | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-github-pipeline) |
| blueocean-i18n | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-i18n) |
| blueocean-jira | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-jira) |
| blueocean-jwt | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-jwt) |
| blueocean-personalization | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-personalization) |
| blueocean-pipeline-api-impl | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-pipeline-api-impl) |
| blueocean-pipeline-editor | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-pipeline-editor) |
| blueocean-pipeline-scm-api | 1.3.6 | 1.27.26 | [SECURITY-714](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-714) fixed by the upgrade<br>[deprecated](https://plugins.jenkins.io/blueocean-pipeline-scm-api) |
| blueocean-rest | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-rest) |
| blueocean-rest-impl | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-rest-impl) |
| blueocean-web | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-web) |
| build-failure-analyzer | 1.22.0 | 3.889.vda_d3b_30435fc | [SECURITY-1651](https://jenkins.io/security/advisory/2019-12-17/#SECURITY-1651) fixed by the upgrade<br>[SECURITY-1770](https://jenkins.io/security/advisory/2020-09-01/#SECURITY-1770) fixed by the upgrade<br>[SECURITY-3226](https://www.jenkins.io/security/advisory/2023-09-20/#SECURITY-3226) fixed by the upgrade<br>[SECURITY-3239](https://www.jenkins.io/security/advisory/2023-09-20/#SECURITY-3239) fixed by the upgrade<br>[SECURITY-3244](https://www.jenkins.io/security/advisory/2023-09-20/#SECURITY-3244) fixed by the upgrade |
| build-monitor-plugin | 1.12+build.201809061734 | 1176.vfd8241782a_0a_ | [SECURITY-3280](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3280) fixed by the upgrade |
| build-pipeline-plugin | 1.5.8 | 2.2.0 | [SECURITY-879](https://jenkins.io/security/advisory/2019-08-07/#SECURITY-879) fixed by the upgrade |
| checkmarx | 8.90.4 | 2025.4.1 | [SECURITY-1017](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-1017) fixed by the upgrade<br>[SECURITY-2869](https://www.jenkins.io/security/advisory/2022-12-07/#SECURITY-2869) fixed by the upgrade<br>[SECURITY-2870](https://www.jenkins.io/security/advisory/2023-06-14/#SECURITY-2870) fixed by the upgrade |
| cloud-stats | 0.23 | 423.v63f017a_f582c | [SECURITY-2246](https://www.jenkins.io/security/advisory/2021-03-30/#SECURITY-2246) fixed by the upgrade |
| cloudbees-bitbucket-branch-source | 2.5.0 | 937.4.0 | [SECURITY-2033](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2033) fixed by the upgrade<br>[SECURITY-2467](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2467) fixed by the upgrade<br>[SECURITY-3300](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3300) fixed by the upgrade<br>[SECURITY-3363](https://www.jenkins.io/security/advisory/2024-06-26/#SECURITY-3363) fixed by the upgrade |
| cloudbees-folder | 6.5.1 | 6.1107.v31f8955765c8 | [SECURITY-3105](https://www.jenkins.io/security/advisory/2023-08-16/#SECURITY-3105) fixed by the upgrade<br>[SECURITY-3106](https://www.jenkins.io/security/advisory/2023-08-16/#SECURITY-3106) fixed by the upgrade<br>[SECURITY-3109](https://www.jenkins.io/security/advisory/2023-08-16/#SECURITY-3109) fixed by the upgrade |
| cobertura | 1.16 | 1.17 | [deprecated](https://plugins.jenkins.io/cobertura) |
| code-coverage-api | 1.1.6 | 4.99.0 | [SECURITY-2376](https://www.jenkins.io/security/advisory/2021-08-31/#SECURITY-2376) fixed by the upgrade<br>[deprecated](https://plugins.jenkins.io/code-coverage-api) |
| config-file-provider | 3.6.2 | 1015.v4567853b_8df9 | [SECURITY-2202](https://www.jenkins.io/security/advisory/2021-04-21/#SECURITY-2202) fixed by the upgrade<br>[SECURITY-2203](https://www.jenkins.io/security/advisory/2021-04-21/#SECURITY-2203) fixed by the upgrade<br>[SECURITY-2204](https://www.jenkins.io/security/advisory/2021-04-21/#SECURITY-2204) fixed by the upgrade<br>[SECURITY-2254](https://www.jenkins.io/security/advisory/2021-04-21/#SECURITY-2254) fixed by the upgrade<br>[SECURITY-3090](https://www.jenkins.io/security/advisory/2023-08-16/#SECURITY-3090) fixed by the upgrade |
| configuration-as-code | 1.36.2 | 2151.va_012b_08f3cc4 | [SECURITY-2141](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2141) fixed by the upgrade<br>[SECURITY-4429](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4429) fixed by the upgrade |
| configurationslicing | 1.47 | 715.vcc64f669003e | [SECURITY-2003](https://www.jenkins.io/security/advisory/2021-02-24/#SECURITY-2003) fixed by the upgrade |
| copyartifact | 1.39.1 | 805.v9d1393350780 | [SECURITY-988](https://jenkins.io/security/advisory/2020-05-06/#SECURITY-988) fixed by the upgrade |
| credentials | 2.1.19 | 1521.v1e4763284417 | [SECURITY-2349](https://www.jenkins.io/security/advisory/2021-05-11/#SECURITY-2349) fixed by the upgrade<br>[SECURITY-2617-credentials](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) fixed by the upgrade<br>[SECURITY-3373](https://www.jenkins.io/security/advisory/2024-10-02/#SECURITY-3373) fixed by the upgrade |
| credentials-binding | 1.18 | 728.v902a_273b_8947 | [SECURITY-1374](https://jenkins.io/security/advisory/2020-05-06/#SECURITY-1374) fixed by the upgrade<br>[SECURITY-1835](https://jenkins.io/security/advisory/2020-05-06/#SECURITY-1835) fixed by the upgrade<br>[SECURITY-2342](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2342) fixed by the upgrade<br>[SECURITY-3499](https://www.jenkins.io/security/advisory/2025-07-09/#SECURITY-3499) fixed by the upgrade<br>[SECURITY-3672](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3672) fixed by the upgrade<br>[SECURITY-3790](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3790) fixed by the upgrade |
| cvs | 2.17 | 502.v02d5a_0c6b_9a_3 | [SECURITY-2617-cvs](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) fixed by the upgrade |
| dashboard-view | 2.10 | 2.569.v5ddb_c9b_a_7264 | [SECURITY-1489](https://jenkins.io/security/advisory/2019-09-12/#SECURITY-1489) fixed by the upgrade<br>[SECURITY-2233](https://www.jenkins.io/security/advisory/2021-05-11/#SECURITY-2233) fixed by the upgrade<br>[SECURITY-2559](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-2559) fixed by the upgrade |
| database | 1.5 | 343.v7fdd4652e742 | [SECURITY-1023](https://jenkins.io/security/advisory/2020-09-01/#SECURITY-1023) fixed by the upgrade<br>[SECURITY-1024](https://jenkins.io/security/advisory/2020-09-01/#SECURITY-1024) fixed by the upgrade |
| date-parameter | 0.0.4 | 58.v0ee8d1c59323 | [SECURITY-2784-date-parameter](https://www.jenkins.io/security/advisory/2022-06-22/#SECURITY-2784) **no fix yet** |
| dependency-check-jenkins-plugin | 4.0.2 | 5.6.5 | [SECURITY-2488](https://www.jenkins.io/security/advisory/2021-11-12/#SECURITY-2488) fixed by the upgrade<br>[SECURITY-3344](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3344) fixed by the upgrade<br>[SECURITY-3992](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3992) fixed by the upgrade |
| dependency-track | 2.2.1 | 7.2.0 | [SECURITY-2250](https://www.jenkins.io/security/advisory/2021-03-30/#SECURITY-2250) fixed by the upgrade |
| dingding-notifications | 1.9 | 2.9.1 | [SECURITY-1423](https://jenkins.io/security/advisory/2019-10-01/#SECURITY-1423) fixed by the upgrade<br>[SECURITY-3353](https://www.jenkins.io/security/advisory/2025-05-14/#SECURITY-3353) fixed by the upgrade |
| docker-build-step | 2.3 | 2.14 | [SECURITY-3200](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3200) fixed by the upgrade |
| docker-commons | 1.14 | 477.v289085a_b_6896 | [SECURITY-1878](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-1878) fixed by the upgrade |
| ec2 | 1.43 | 2068.vd80935072db_b_ | [SECURITY-673](https://jenkins.io/security/advisory/2019-07-31/#SECURITY-673) fixed by the upgrade<br>[SECURITY-1004](https://jenkins.io/security/advisory/2020-01-15/#SECURITY-1004) fixed by the upgrade<br>[SECURITY-1408](https://jenkins.io/security/advisory/2020-05-06/#SECURITY-1408) fixed by the upgrade<br>[SECURITY-1528](https://jenkins.io/security/advisory/2020-05-06/#SECURITY-1528) fixed by the upgrade<br>[SECURITY-1844](https://jenkins.io/security/advisory/2020-05-06/#SECURITY-1844) fixed by the upgrade<br>[SECURITY-381](https://jenkins.io/security/advisory/2020-05-06/#SECURITY-381) fixed by the upgrade |
| email-ext | 2.65 | 2038.v7b_8817a_499d9 | [SECURITY-1851](https://www.jenkins.io/security/advisory/2020-09-16/#SECURITY-1851) fixed by the upgrade<br>[SECURITY-2931](https://www.jenkins.io/security/advisory/2023-02-15/#SECURITY-2931) fixed by the upgrade<br>[SECURITY-2934](https://www.jenkins.io/security/advisory/2023-02-15/#SECURITY-2934) fixed by the upgrade<br>[SECURITY-2939](https://www.jenkins.io/security/advisory/2023-02-15/#SECURITY-2939) fixed by the upgrade<br>[SECURITY-3088-1](https://www.jenkins.io/security/advisory/2023-05-16/#SECURITY-3088%20(1)) fixed by the upgrade<br>[SECURITY-3088-2](https://www.jenkins.io/security/advisory/2023-05-16/#SECURITY-3088%20(2)) fixed by the upgrade<br>[SECURITY-3705](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3705) fixed by the upgrade |
| extended-choice-parameter | 346.vd87693c5a_86c | 388.ve7b_d0b_920e10 | [SECURITY-1350](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-1350) **no fix yet**<br>[SECURITY-1351](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-1351) **no fix yet**<br>[SECURITY-2232](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-2232) **no fix yet**<br>[SECURITY-2617-extended-choice-parameter](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) **no fix yet**<br>[deprecated](https://github.com/jenkinsci/extended-choice-parameter-plugin?tab=readme-ov-file#end-of-life) |
| extensible-choice-parameter | 1.8.0 | 255.vfa_41f46828ef | [SECURITY-3583](https://www.jenkins.io/security/advisory/2025-10-29/#SECURITY-3583) fixed by the upgrade |
| external-monitor-job | 1.7.1 | 223.vb_fddcf42c9b_3 | [SECURITY-3133](https://www.jenkins.io/security/advisory/2023-07-12/#SECURITY-3133) fixed by the upgrade |
| favorite | 2.3.2 | 2.275.v84e8229f6164 | [SECURITY-2557](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-2557) fixed by the upgrade |
| generic-webhook-trigger | 1.76 | 2.5.0 | [SECURITY-2592](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2592) fixed by the upgrade<br>[SECURITY-2874](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2874) fixed by the upgrade |
| gerrit-trigger | 2.28.0 | 3.2004.v6dfb_e55425a_8 | [SECURITY-1527](https://jenkins.io/security/advisory/2019-12-17/#SECURITY-1527) fixed by the upgrade<br>[SECURITY-2617-gerrit-trigger](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) fixed by the upgrade<br>[SECURITY-2137](https://www.jenkins.io/security/advisory/2023-01-24/#SECURITY-2137) fixed by the upgrade |
| ghprb | 1.42.2 | 1.42.2 | [SECURITY-2789-1](https://www.jenkins.io/security/advisory/2023-01-24/#SECURITY-2789%20(1)) **no fix yet**<br>[SECURITY-2789-2](https://www.jenkins.io/security/advisory/2023-01-24/#SECURITY-2789%20(2)) **no fix yet**<br>[deprecated](https://plugins.jenkins.io/ghprb) |
| git | 3.9.4 | 5.11.0 | [SECURITY-1723](https://jenkins.io/security/advisory/2020-03-09/#SECURITY-1723) fixed by the upgrade<br>[SECURITY-2499](https://www.jenkins.io/security/advisory/2021-10-06/#SECURITY-2499) fixed by the upgrade<br>[SECURITY-2478-git](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2478) fixed by the upgrade<br>[SECURITY-284](https://www.jenkins.io/security/advisory/2022-07-27/#SECURITY-284) fixed by the upgrade<br>[SECURITY-2796](https://www.jenkins.io/security/advisory/2022-08-23/#SECURITY-2796) fixed by the upgrade |
| git-client | 2.7.7.1 | 6.7.1 | [SECURITY-1534](https://jenkins.io/security/advisory/2019-09-12/#SECURITY-1534) fixed by the upgrade<br>[SECURITY-1468](https://www.jenkins.io/security/advisory/2022-07-27/#SECURITY-1468) fixed by the upgrade<br>[SECURITY-3590](https://www.jenkins.io/security/advisory/2025-09-03/#SECURITY-3590) fixed by the upgrade<br>[SECURITY-3614](https://www.jenkins.io/security/advisory/2025-12-10/#SECURITY-3614) fixed by the upgrade<br>[SECURITY-3723](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3723) fixed by the upgrade |
| git-parameter | 0.9.10 | 462.463.v496a_59f698e5 | [SECURITY-1709](https://jenkins.io/security/advisory/2020-02-12/#SECURITY-1709) fixed by the upgrade<br>[SECURITY-1884](https://jenkins.io/security/advisory/2020-09-01/#SECURITY-1884) fixed by the upgrade<br>[SECURITY-2617-git-parameter](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) fixed by the upgrade<br>[SECURITY-3419](https://www.jenkins.io/security/advisory/2025-07-09/#SECURITY-3419) fixed by the upgrade<br>[SECURITY-3745](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3745) fixed by the upgrade |
| git-server | 1.7 | 137.ve0060b_432302 | [SECURITY-3319](https://www.jenkins.io/security/advisory/2024-01-24/#SECURITY-3319) fixed by the upgrade<br>[SECURITY-3342](https://www.jenkins.io/security/advisory/2024-05-02/#SECURITY-3342) fixed by the upgrade |
| gitea | 1.1.2 | 291.vcf54f1934a_84 | [SECURITY-2661](https://www.jenkins.io/security/advisory/2022-12-07/#SECURITY-2661) fixed by the upgrade |
| github | 1.30.0 | 1.47.0 | [SECURITY-1849](https://www.jenkins.io/security/advisory/2022-07-27/#SECURITY-1849) fixed by the upgrade<br>[SECURITY-3246](https://www.jenkins.io/security/advisory/2023-10-25/#SECURITY-3246) fixed by the upgrade<br>[SECURITY-3704](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3704) fixed by the upgrade |
| github-branch-source | 2.4.2 | 1988.v87ea_66346560 | [SECURITY-3702](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3702) fixed by the upgrade<br>[SECURITY-3808](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3808) fixed by the upgrade |
| github-organization-folder | 1.6 | 1.6 | [deprecated](https://plugins.jenkins.io/github-organization-folder) |
| github-pullrequest | 0.2.6 | 0.7.5 | [SECURITY-3776](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3776) fixed by the upgrade |
| gitlab-oauth | 1.0.9 | 1.31 | [SECURITY-795](https://jenkins.io/security/advisory/2019-08-07/#SECURITY-795) fixed by the upgrade<br>[SECURITY-796](https://jenkins.io/security/advisory/2019-08-07/#SECURITY-796) fixed by the upgrade<br>[SECURITY-1792](https://jenkins.io/security/advisory/2020-07-15/#SECURITY-1792) fixed by the upgrade<br>[SECURITY-1833](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-1833) fixed by the upgrade<br>[SECURITY-1891](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-1891) fixed by the upgrade<br>[SECURITY-2696](https://www.jenkins.io/security/advisory/2023-07-26/#SECURITY-2696) fixed by the upgrade |
| gitlab-plugin | 1.5.13 | 1.2169.v80265e3a_2f4d | [SECURITY-2753](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2753) fixed by the upgrade<br>[SECURITY-2316](https://www.jenkins.io/security/advisory/2022-06-30/#SECURITY-2316) fixed by the upgrade<br>[SECURITY-2877](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2877) fixed by the upgrade<br>[SECURITY-3260](https://www.jenkins.io/security/advisory/2025-01-22/#SECURITY-3260) fixed by the upgrade<br>[SECURITY-4097](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4097) fixed by the upgrade<br>[SECURITY-3851](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3851) fixed by the upgrade |
| global-build-stats | 1.5 | 360.vd08338d06c53 | [SECURITY-1886](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-1886) fixed by the upgrade<br>[SECURITY-3535](https://www.jenkins.io/security/advisory/2025-09-03/#SECURITY-3535) fixed by the upgrade |
| google-login | 1.6 | 109.v022b_cf87b_e5b_ | [SECURITY-2967](https://www.jenkins.io/security/advisory/2022-12-07/#SECURITY-2967) fixed by the upgrade<br>[SECURITY-3228](https://www.jenkins.io/security/advisory/2023-09-06/#SECURITY-3228) fixed by the upgrade |
| google-oauth-plugin | 0.8 | 1.346.v712b_a_e0d1e60 | [SECURITY-1583](https://jenkins.io/security/advisory/2019-10-16/#SECURITY-1583) fixed by the upgrade |
| gradle | 1.34 | 2.22.1283.v53b_41fe4cb_d9 | [SECURITY-4028](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-4028) fixed by the upgrade<br>[SECURITY-4075](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4075) fixed by the upgrade |
| greenballs | 1.15 | 1.15.1 | [deprecated](https://github.com/jenkins-infra/update-center2/pull/735) |
| handlebars | 1.1.1 | 1.1.1 | not listed by the update center (removed from distribution, or a private build); it stays at this version, so find a replacement or test it yourself |
| hashicorp-vault-plugin | 2.4.0 | 384.vda_86ec66c537 | [SECURITY-2213](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2213) fixed by the upgrade<br>[SECURITY-2429](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2429) fixed by the upgrade<br>[SECURITY-2521](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2521) fixed by the upgrade<br>[SECURITY-2593](https://www.jenkins.io/security/advisory/2022-07-27/#SECURITY-2593) fixed by the upgrade<br>[SECURITY-3077](https://www.jenkins.io/security/advisory/2023-05-16/#SECURITY-3077) fixed by the upgrade<br>[SECURITY-3045](https://www.jenkins.io/security/advisory/2025-12-10/#SECURITY-3045) fixed by the upgrade |
| hidden-parameter | 0.0.4 | 562.v8994966553fc | [SECURITY-2784-hidden-parameter](https://www.jenkins.io/security/advisory/2022-06-22/#SECURITY-2784) fixed by the upgrade |
| htmlpublisher | 1.21 | 429 | [SECURITY-3301](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3301) fixed by the upgrade<br>[SECURITY-3302](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3302) fixed by the upgrade<br>[SECURITY-3303](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3303) fixed by the upgrade<br>[SECURITY-3547](https://www.jenkins.io/security/advisory/2025-07-09/#SECURITY-3547) fixed by the upgrade<br>[SECURITY-3706](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3706) fixed by the upgrade |
| http_request | 1.8.26 | 1.659.v1b_9d9e942a_e6 | [SECURITY-2053](https://www.jenkins.io/security/advisory/2022-07-27/#SECURITY-2053) fixed by the upgrade |
| icon-shim | 2.0.3 | 3.0.0 | [deprecated](https://plugins.jenkins.io/icon-shim) |
| ivy | 1.28 | 609.v66779e68503d | [SECURITY-2924](https://www.jenkins.io/security/advisory/2023-09-06/#SECURITY-2924) fixed by the upgrade<br>[SECURITY-3093](https://www.jenkins.io/security/advisory/2023-09-06/#SECURITY-3093) fixed by the upgrade |
| jacoco | 3.0.4 | 3.3.7 | [SECURITY-3061](https://www.jenkins.io/security/advisory/2023-03-21/#SECURITY-3061) fixed by the upgrade<br>[deprecated](https://plugins.jenkins.io/jacoco) |
| jenkins-design-language | – | 1.27.26 | [deprecated](https://plugins.jenkins.io/jenkins-design-language) |
| jenkins-multijob-plugin | 1.32 | 682.v4ed91b_52d621 | [SECURITY-3781](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3781) fixed by the upgrade<br>[SECURITY-3823-1](https://www.jenkins.io/security/advisory/2026-08-05/#SECURITY-3823%20(1)) fixed by the upgrade<br>[SECURITY-3823-2](https://www.jenkins.io/security/advisory/2026-08-05/#SECURITY-3823%20(2)) fixed by the upgrade<br>[deprecated](https://plugins.jenkins.io/jenkins-multijob-plugin) |
| jira | 3.0.13 | 3.23-e6d2843d355d | [SECURITY-2617-jira](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) fixed by the upgrade<br>[SECURITY-3225](https://www.jenkins.io/security/advisory/2023-11-29/#SECURITY-3225) fixed by the upgrade |
| jira-steps | 1.5.5 | 2.1.197.vdd1b_3987e040 | [SECURITY-2774](https://www.jenkins.io/security/advisory/2023-01-24/#SECURITY-2774) fixed by the upgrade<br>[SECURITY-2786](https://www.jenkins.io/security/advisory/2023-01-24/#SECURITY-2786) fixed by the upgrade |
| job-dsl | 1.67 | 3752.vb_199526b_20c3 | [SECURITY-1342](https://jenkins.io/security/advisory/2019-03-06/#SECURITY-1342) fixed by the upgrade |
| job-import-plugin | 2.1 | 143.145.v48f9a_a_6ff384 | [SECURITY-1302](https://jenkins.io/security/advisory/2019-01-28/#SECURITY-1302) fixed by the upgrade<br>[SECURITY-905/1](https://jenkins.io/security/advisory/2019-01-28/#SECURITY-905%20%281%29) fixed by the upgrade<br>[SECURITY-905/2](https://jenkins.io/security/advisory/2019-01-28/#SECURITY-905%20%282%29) fixed by the upgrade<br>[SECURITY-2791](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2791) fixed by the upgrade<br>[SECURITY-3783](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3783) fixed by the upgrade |
| jobConfigHistory | 2.23.1 | 1380.v762185b_9a_793 | [SECURITY-2766](https://www.jenkins.io/security/advisory/2022-07-27/#SECURITY-2766) fixed by the upgrade<br>[SECURITY-2765](https://www.jenkins.io/security/advisory/2022-08-23/#SECURITY-2765) fixed by the upgrade<br>[SECURITY-3233](https://www.jenkins.io/security/advisory/2023-09-06/#SECURITY-3233) fixed by the upgrade<br>[SECURITY-3235](https://www.jenkins.io/security/advisory/2023-09-06/#SECURITY-3235) fixed by the upgrade<br>[SECURITY-3742](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3742) fixed by the upgrade<br>[SECURITY-4098](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4098) fixed by the upgrade |
| jquery-detached | 1.2.1 | 1.2.1 | [deprecated](https://plugins.jenkins.io/jquery-detached) |
| jquery-ui | 1.0.2 | 1.0.2 | [deprecated](https://plugins.jenkins.io/jquery-ui) |
| junit | 1.27 | 1458.1460.vd53b_087eeb_2c | [SECURITY-2760](https://www.jenkins.io/security/advisory/2022-06-22/#SECURITY-2760) fixed by the upgrade<br>[SECURITY-2888](https://www.jenkins.io/security/advisory/2022-11-15/#SECURITY-2888) fixed by the upgrade<br>[SECURITY-3032](https://www.jenkins.io/security/advisory/2023-02-15/#SECURITY-3032) fixed by the upgrade |
| kubernetes | 1.8.4 | 4560.vc25b_83890c34 | [SECURITY-1016](https://jenkins.io/security/advisory/2018-07-30/#SECURITY-1016) fixed by the upgrade<br>[SECURITY-1646](https://www.jenkins.io/security/advisory/2020-11-04/#SECURITY-1646) fixed by the upgrade<br>[SECURITY-2102](https://www.jenkins.io/security/advisory/2020-11-04/#SECURITY-2102) fixed by the upgrade<br>[SECURITY-2103](https://www.jenkins.io/security/advisory/2020-11-04/#SECURITY-2103) fixed by the upgrade<br>[SECURITY-3075-kubernetes](https://www.jenkins.io/security/advisory/2023-04-12/#SECURITY-3075) fixed by the upgrade |
| kubernetes-cli | 1.7.0 | 1.375.v8001982544ba | [SECURITY-2370](https://www.jenkins.io/security/advisory/2021-06-10/#SECURITY-2370) fixed by the upgrade |
| ldap | 1.25 | 825.v2fca_37dd5b_cb_ | [SECURITY-3046](https://www.jenkins.io/security/advisory/2023-05-16/#SECURITY-3046) fixed by the upgrade<br>[SECURITY-3654](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3654) fixed by the upgrade<br>[SECURITY-3678](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3678) fixed by the upgrade |
| list-git-branches-parameter | 0.0.11 | 76.v7a_a_7a_5065278 | [SECURITY-2167](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-2167) fixed by the upgrade |
| lockable-resources | 2.7 | 1612.ve6a_40d240718 | [SECURITY-1958](https://www.jenkins.io/security/advisory/2020-09-23/#SECURITY-1958) fixed by the upgrade |
| log-parser | 2.0 | 3.0.9 | [SECURITY-732](https://jenkins.io/security/advisory/2019-09-25/#SECURITY-732) fixed by the upgrade |
| m2release | 0.15.0 | 547.v78681a_45411a_ | [SECURITY-1681](https://jenkins.io/security/advisory/2019-12-17/#SECURITY-1681) fixed by the upgrade |
| mailer | 1.23 | 534.v1b_36f5864073 | [SECURITY-1813](https://www.jenkins.io/security/advisory/2020-09-16/#SECURITY-1813) fixed by the upgrade<br>[SECURITY-2163](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2163) fixed by the upgrade |
| mask-passwords | 2.13 | 220.v95819055b_265 | [SECURITY-2617-mask-passwords](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) fixed by the upgrade |
| matrix-auth | 2.3 | 3.3 | [SECURITY-1909](https://jenkins.io/security/advisory/2020-07-15/#SECURITY-1909) fixed by the upgrade<br>[SECURITY-2180](https://www.jenkins.io/security/advisory/2021-03-18/#SECURITY-2180) fixed by the upgrade<br>[SECURITY-3676](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3676) fixed by the upgrade |
| matrix-project | 1.14.1 | 954.v656d2cf610c4 | [SECURITY-2017](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2017) fixed by the upgrade<br>[SECURITY-3289](https://www.jenkins.io/security/advisory/2024-01-24/#SECURITY-3289) fixed by the upgrade |
| mercurial | 2.6 | 1337.vea_68390dca_5b_ | [SECURITY-2104](https://www.jenkins.io/security/advisory/2020-11-04/#SECURITY-2104) fixed by the upgrade<br>[SECURITY-2115](https://www.jenkins.io/security/advisory/2020-11-04/#SECURITY-2115) fixed by the upgrade<br>[SECURITY-2478-mercurial](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2478) fixed by the upgrade<br>[SECURITY-2831](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2831) fixed by the upgrade |
| metrics | 4.0.2.6 | 4.2.37-494.v06f9a_939d33a_ | [SECURITY-1624](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-1624) fixed by the upgrade |
| momentjs | 1.1 | 1.1.1 | not listed by the update center (removed from distribution, or a private build); it stays at this version, so find a replacement or test it yourself |
| multiple-scms | 0.6 | 0.8 | [deprecated](https://plugins.jenkins.io/multiple-scms) |
| nested-view | 1.17 | 263.v4ce2f3c58778 | [SECURITY-2411](https://www.jenkins.io/security/advisory/2021-08-31/#SECURITY-2411) fixed by the upgrade<br>[SECURITY-2768](https://www.jenkins.io/security/advisory/2022-06-22/#SECURITY-2768) fixed by the upgrade<br>[SECURITY-4284](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4284) **no fix yet** |
| nodejs | 1.3.4 | 1.6.6 | [SECURITY-3196](https://www.jenkins.io/security/advisory/2023-08-16/#SECURITY-3196) fixed by the upgrade |
| nodelabelparameter | 1.7.2 | 851.vd94e5048d321 | [SECURITY-2617-nodelabelparameter](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) fixed by the upgrade |
| oic-auth | 1.8 | 4.737.vb_3d1a_0e7cf0b_ | [SECURITY-2978](https://www.jenkins.io/security/advisory/2023-01-24/#SECURITY-2978) fixed by the upgrade<br>[SECURITY-2979](https://www.jenkins.io/security/advisory/2023-12-13/#SECURITY-2979) fixed by the upgrade<br>[SECURITY-3168](https://www.jenkins.io/security/advisory/2023-12-13/#SECURITY-3168) fixed by the upgrade<br>[SECURITY-3441-1](https://www.jenkins.io/security/advisory/2024-10-02/#SECURITY-3441%20(1)) fixed by the upgrade<br>[SECURITY-3441-2](https://www.jenkins.io/security/advisory/2024-10-02/#SECURITY-3441%20(2)) fixed by the upgrade<br>[SECURITY-3473](https://www.jenkins.io/security/advisory/2024-11-13/#SECURITY-3473) fixed by the upgrade<br>[SECURITY-3461](https://www.jenkins.io/security/advisory/2025-01-22/#SECURITY-3461) fixed by the upgrade |
| p4 | 1.8.15 | 1.18.1 | [SECURITY-1765](https://jenkins.io/security/advisory/2020-03-09/#SECURITY-1765) fixed by the upgrade<br>[SECURITY-2327](https://www.jenkins.io/security/advisory/2021-05-11/#SECURITY-2327) fixed by the upgrade |
| parameterized-trigger | 2.36 | 893.va_383a_9b_a_4c11 | [SECURITY-2185](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-2185) fixed by the upgrade |
| performance | 3.20 | 1025.ve64297f8ccb_c | [SECURITY-2394](https://www.jenkins.io/security/advisory/2021-11-12/#SECURITY-2394) fixed by the upgrade<br>[SECURITY-4026](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4026) fixed by the upgrade<br>[SECURITY-4285](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4285) fixed by the upgrade |
| pipeline-build-step | 2.7 | 605.v00486e8f4b_3e | [SECURITY-2519](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2519) fixed by the upgrade<br>[SECURITY-3019](https://www.jenkins.io/security/advisory/2023-02-15/#SECURITY-3019) fixed by the upgrade<br>[SECURITY-3870](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3870) fixed by the upgrade |
| pipeline-input-step | 2.9 | 568.v0c9db_2652741 | [SECURITY-2705](https://www.jenkins.io/security/advisory/2022-06-22/#SECURITY-2705) fixed by the upgrade<br>[SECURITY-2880](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2880) fixed by the upgrade |
| pipeline-maven | 3.5.12 | 1760.v9a_a_e6dcb_0444 | [SECURITY-1409](https://jenkins.io/security/advisory/2019-05-31/#SECURITY-1409) fixed by the upgrade<br>[SECURITY-1794-1](https://jenkins.io/security/advisory/2020-08-12/#SECURITY-1794%20(1)) fixed by the upgrade<br>[SECURITY-1794-2](https://jenkins.io/security/advisory/2020-08-12/#SECURITY-1794%20(2)) fixed by the upgrade<br>[SECURITY-1976](https://www.jenkins.io/security/advisory/2020-09-16/#SECURITY-1976) fixed by the upgrade<br>[SECURITY-3257](https://www.jenkins.io/security/advisory/2023-09-06/#SECURITY-3257) fixed by the upgrade |
| pipeline-model-declarative-agent | 1.1.1 | 1.1.1 | [deprecated](https://plugins.jenkins.io/pipeline-model-declarative-agent) |
| pipeline-model-definition | 1.2.7 | 2.2293.v6e7193cec599 | [SECURITY-1266-pipeline-model-definition](https://jenkins.io/security/advisory/2019-01-08/#SECURITY-1266) fixed by the upgrade<br>[SECURITY-3361](https://www.jenkins.io/security/advisory/2024-11-13/#SECURITY-3361) fixed by the upgrade |
| pipeline-stage-view | 2.19 | 2.41 | [SECURITY-2828](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2828) fixed by the upgrade |
| pipeline-utility-steps | 2.0.2 | 3.810.va_7672d206740 | [SECURITY-2948](https://www.jenkins.io/security/advisory/2022-11-15/#SECURITY-2948) fixed by the upgrade<br>[SECURITY-2949](https://www.jenkins.io/security/advisory/2022-11-15/#SECURITY-2949) fixed by the upgrade<br>[SECURITY-2196](https://www.jenkins.io/security/advisory/2023-05-16/#SECURITY-2196) fixed by the upgrade |
| plain-credentials | 1.6 | 199.v9f8e1f741799 | [SECURITY-2495](https://www.jenkins.io/security/advisory/2024-06-26/#SECURITY-2495) fixed by the upgrade |
| plot | 2.1.8 | 698.v42408994b_b_b_a_ | [SECURITY-2220](https://www.jenkins.io/security/advisory/2022-06-30/#SECURITY-2220) fixed by the upgrade<br>[SECURITY-2940](https://www.jenkins.io/security/advisory/2022-12-07/#SECURITY-2940) fixed by the upgrade |
| popper2-api | – | 2.11.6-5 | [deprecated](https://plugins.jenkins.io/popper2-api) |
| promoted-builds | 3.2 | 1029.v979cc7835e39 | [SECURITY-2293](https://www.jenkins.io/security/advisory/2021-04-07/#SECURITY-2293) fixed by the upgrade<br>[SECURITY-2617-promoted-builds](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) fixed by the upgrade<br>[SECURITY-2655](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2655) fixed by the upgrade |
| publish-over-ftp | 1.16 | 261.v87f1561f44a_8 | [SECURITY-2321](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2321) fixed by the upgrade |
| publish-over-ssh | 1.20.1 | 409.v73ca_23a_5b_48e | [SECURITY-2287](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2287) fixed by the upgrade<br>[SECURITY-2290](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2290) fixed by the upgrade<br>[SECURITY-2291](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2291) fixed by the upgrade<br>[SECURITY-2307](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2307) fixed by the upgrade |
| python | 1.3 | 1.3 | [deprecated](https://plugins.jenkins.io/python) |
| rebuild | 1.31 | 344.v805899551b_13 | [SECURITY-3033](https://www.jenkins.io/security/advisory/2023-07-12/#SECURITY-3033) fixed by the upgrade |
| robot | 2.0.1 | 6.4.0 | [SECURITY-3971](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3971) fixed by the upgrade |
| role-strategy | 2.16 | 933.veec76415202f | [SECURITY-1767](https://www.jenkins.io/security/advisory/2020-10-08/#SECURITY-1767) fixed by the upgrade<br>[SECURITY-2182](https://www.jenkins.io/security/advisory/2021-03-18/#SECURITY-2182) fixed by the upgrade<br>[SECURITY-3053](https://www.jenkins.io/security/advisory/2023-03-21/#SECURITY-3053) fixed by the upgrade |
| s3 | 0.11.2 | 522.vc73d01440c29 | [SECURITY-1684](https://jenkins.io/security/advisory/2020-02-12/#SECURITY-1684) fixed by the upgrade<br>[SECURITY-2200](https://www.jenkins.io/security/advisory/2021-05-11/#SECURITY-2200) fixed by the upgrade<br>[SECURITY-2201](https://www.jenkins.io/security/advisory/2021-05-11/#SECURITY-2201) fixed by the upgrade |
| saml | 1.1.0 | 4.623.v7875d61cd9f5 | [SECURITY-2469](https://www.jenkins.io/security/advisory/2021-08-31/#SECURITY-2469) fixed by the upgrade<br>[SECURITY-3613](https://www.jenkins.io/security/advisory/2025-10-29/#SECURITY-3613) fixed by the upgrade<br>[SECURITY-4065](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4065) fixed by the upgrade |
| script-security | 1.71 | 1436.1438.v3dc5ef7d16f2 | [SECURITY-1866](https://jenkins.io/security/advisory/2020-06-03/#SECURITY-1866) fixed by the upgrade<br>[SECURITY-2020](https://www.jenkins.io/security/advisory/2020-09-23/#SECURITY-2020) fixed by the upgrade<br>[SECURITY-2116](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2116) fixed by the upgrade<br>[SECURITY-2824-1-script-security](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2824%20(1)) fixed by the upgrade<br>[SECURITY-2564](https://www.jenkins.io/security/advisory/2022-11-15/#SECURITY-2564) fixed by the upgrade<br>[SECURITY-3016](https://www.jenkins.io/security/advisory/2023-01-24/#SECURITY-3016) fixed by the upgrade<br>[SECURITY-3341](https://www.jenkins.io/security/advisory/2024-05-02/#SECURITY-3341) fixed by the upgrade<br>[SECURITY-3447](https://www.jenkins.io/security/advisory/2024-11-13/#SECURITY-3447) fixed by the upgrade<br>[SECURITY-3662](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3662) fixed by the upgrade<br>[SECURITY-3792](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3792) fixed by the upgrade<br>[SECURITY-3793](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3793) fixed by the upgrade<br>[SECURITY-3986](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3986) fixed by the upgrade<br>[SECURITY-3897](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3897) fixed by the upgrade<br>[SECURITY-3923](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3923) fixed by the upgrade<br>[SECURITY-3925-1](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3925%20(1)) fixed by the upgrade<br>[SECURITY-3925-2](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3925%20(2)) fixed by the upgrade<br>[SECURITY-3929](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3929) fixed by the upgrade<br>[SECURITY-3931](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3931) fixed by the upgrade<br>[SECURITY-3932](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3932) fixed by the upgrade<br>[SECURITY-3977](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3977) fixed by the upgrade<br>[SECURITY-4278](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4278) fixed by the upgrade |
| sidebar-link | 1.11.0 | 2.5.0 | [SECURITY-3125](https://www.jenkins.io/security/advisory/2023-05-16/#SECURITY-3125) fixed by the upgrade |
| slack | 2.14 | 857.v586f3c9318f2 | [SECURITY-976](https://jenkins.io/security/advisory/2019-03-25/#SECURITY-976) fixed by the upgrade |
| sonar | 2.6.1 | 2.19.1 | [SECURITY-1163](https://jenkins.io/security/advisory/2018-09-25/#SECURITY-1163) fixed by the upgrade<br>[SECURITY-3989](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3989) fixed by the upgrade |
| sonar-quality-gates | 1.1.2 | 365.v76b_3ef6cf9b_e | [SECURITY-1523](https://jenkins.io/security/advisory/2020-03-09/#SECURITY-1523) fixed by the upgrade |
| ssh | 2.6.1 | 159.v496ca_25e5e82 | [SECURITY-2093](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2093) **no fix yet**<br>[SECURITY-2315](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2315) **no fix yet** |
| ssh-agent | 1.20 | 433.v9e73d67c3f74 | [SECURITY-2189](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2189) fixed by the upgrade |
| ssh2easy | 1.4 | 1.6 | [SECURITY-3064](https://www.jenkins.io/security/advisory/2023-09-06/#SECURITY-3064) fixed by the upgrade |
| structs | 1.19 | 362.va_b_695ef4fdf9 | [SECURITY-3371](https://www.jenkins.io/security/advisory/2024-06-26/#SECURITY-3371) fixed by the upgrade |
| subversion | 2.11.1 | 1351.v86fb_1d6b_e10e | [SECURITY-1725](https://jenkins.io/security/advisory/2020-02-12/#SECURITY-1725) fixed by the upgrade<br>[SECURITY-2145](https://www.jenkins.io/security/advisory/2020-11-04/#SECURITY-2145) fixed by the upgrade<br>[SECURITY-2506](https://www.jenkins.io/security/advisory/2021-11-04/#SECURITY-2506) fixed by the upgrade<br>[SECURITY-2075](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2075) fixed by the upgrade<br>[SECURITY-2617-subversion](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) fixed by the upgrade<br>[SECURITY-4342](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4342) fixed by the upgrade |
| support-core | 2.45.1 | 1876.va_195a_b_645f3f | [SECURITY-1634](https://jenkins.io/security/advisory/2019-11-21/#SECURITY-1634) fixed by the upgrade<br>[SECURITY-2150](https://www.jenkins.io/security/advisory/2021-02-24/#SECURITY-2150) fixed by the upgrade<br>[SECURITY-2186](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2186) fixed by the upgrade<br>[SECURITY-2804](https://www.jenkins.io/security/advisory/2022-11-15/#SECURITY-2804) fixed by the upgrade |
| swarm | 3.17 | 1258.vda_14ddda_0613 | [SECURITY-1200](https://jenkins.io/security/advisory/2020-06-03/#SECURITY-1200) fixed by the upgrade |
| testng-plugin | 1.15 | 981.v1dc64d227855 | [SECURITY-2788](https://www.jenkins.io/security/advisory/2022-06-30/#SECURITY-2788) fixed by the upgrade<br>[SECURITY-3047](https://www.jenkins.io/security/advisory/2023-05-16/#SECURITY-3047) fixed by the upgrade |
| thinBackup | 1.10 | 2.1.5 | [SECURITY-4099](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4099) fixed by the upgrade |
| timestamper | 1.8.10 | 1.30 | [SECURITY-1784](https://jenkins.io/security/advisory/2020-03-09/#SECURITY-1784) fixed by the upgrade |
| token-macro | 2.6 | 477.vd4f0dc3cb_cf1 | [SECURITY-1399](https://jenkins.io/security/advisory/2019-06-11/#SECURITY-1399) fixed by the upgrade |
| translation | 1.16 | 1.16 | [deprecated](https://github.com/jenkins-infra/update-center2/pull/719) |
| uno-choice | 2.2.2 | 2.8.11 | [SECURITY-1954](https://www.jenkins.io/security/advisory/2020-10-08/#SECURITY-1954) fixed by the upgrade<br>[SECURITY-2008](https://www.jenkins.io/security/advisory/2020-10-08/#SECURITY-2008) fixed by the upgrade<br>[SECURITY-2192](https://www.jenkins.io/security/advisory/2021-02-24/#SECURITY-2192) fixed by the upgrade<br>[SECURITY-2219](https://www.jenkins.io/security/advisory/2021-11-12/#SECURITY-2219) fixed by the upgrade |
| workflow-cps | 2.45 | 4403.4405.va_b_cdb_b_d0b_89f | [SECURITY-1186-workflow-cps](https://jenkins.io/security/advisory/2018-10-29/#SECURITY-1186) fixed by the upgrade<br>[SECURITY-1266-workflow-cps](https://jenkins.io/security/advisory/2019-01-08/#SECURITY-1266) fixed by the upgrade<br>[SECURITY-1336/2](https://jenkins.io/security/advisory/2019-03-06/#SECURITY-1336%20(2)) fixed by the upgrade<br>[SECURITY-1353-workflow-cps](https://jenkins.io/security/advisory/2019-03-25/#SECURITY-1353) fixed by the upgrade<br>[SECURITY-1710](https://jenkins.io/security/advisory/2020-02-12/#SECURITY-1710) fixed by the upgrade<br>[SECURITY-2443](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2443) fixed by the upgrade<br>[SECURITY-2463-workflow-cps](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2463) fixed by the upgrade<br>[SECURITY-2613-workflow-cps](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2613) fixed by the upgrade<br>[SECURITY-359](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-359) fixed by the upgrade<br>[SECURITY-2824-1-workflow-cps](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2824%20(1)) fixed by the upgrade<br>[SECURITY-3362](https://www.jenkins.io/security/advisory/2024-11-13/#SECURITY-3362) fixed by the upgrade<br>[SECURITY-3677](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3677) fixed by the upgrade<br>[SECURITY-4152](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4152) fixed by the upgrade |
| workflow-cps-global-lib | 2.11 | 636.v3d2c06d018a_6 | [SECURITY-1422](https://jenkins.io/security/advisory/2019-07-31/#SECURITY-1422) fixed by the upgrade<br>[SECURITY-2422](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2422) fixed by the upgrade<br>[SECURITY-2441](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2441) fixed by the upgrade<br>[SECURITY-2463-workflow-cps-global-lib](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2463) fixed by the upgrade<br>[SECURITY-2586](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2586) fixed by the upgrade<br>[SECURITY-2613-workflow-cps-global-lib](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2613) fixed by the upgrade<br>[SECURITY-1951](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-1951) fixed by the upgrade<br>[SECURITY-2824-2-workflow-cps-global-lib](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2824%20(2)) fixed by the upgrade<br>[deprecated](https://plugins.jenkins.io/workflow-cps-global-lib) |
| workflow-job | 2.12.2 | 1624.ve973eb_34e031 | [SECURITY-3042](https://www.jenkins.io/security/advisory/2023-05-16/#SECURITY-3042) fixed by the upgrade |
| workflow-multibranch | 2.16 | 842.v3a_b_59b_57b_e6e | [SECURITY-2463-workflow-multibranch](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2463) fixed by the upgrade<br>[SECURITY-2613-workflow-multibranch](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2613) fixed by the upgrade<br>[SECURITY-3729](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3729) fixed by the upgrade |
| workflow-support | 2.18 | 1035.v6a_23b_e298a_5d | [SECURITY-2881](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2881) fixed by the upgrade |
| xunit | 2.3.4 | 3.1.7 | [SECURITY-2549](https://www.jenkins.io/security/advisory/2022-06-22/#SECURITY-2549) fixed by the upgrade |

<details><summary>Every plugin</summary>

| Plugin | Now | After |
|---|---|---|
| JDK_Parameter_Plugin | 1.0 | 1.4 |
| Office-365-Connector | 4.13.0 | 5.4.0 |
| Parameterized-Remote-Trigger | 3.1.6.1 | 3.2.3 |
| PrioritySorter | 3.6.0 | 936.937.v5581d0b_2ccb_a_ |
| ace-editor | 1.0.1 | 1.1 |
| active-directory | 2.16.1 | 2.971.v653d8b_6e5548 |
| allure-jenkins-plugin | 2.30.3 | 3.0.0 |
| amazon-ecr | 1.6 | 1.175.ve233e80e56fd |
| analysis-core | 1.94 | 1.94 |
| ansible | 1.1 | 635.v34b_48e979c86 |
| ansicolor | 0.5.2 | 542.v03d235fee02d |
| ant | 1.8 | 536.vd42b_474b_74b_f |
| antisamy-markup-formatter | 1.8 | 173.v680e3a_b_69ff3 |
| apache-httpcomponents-client-4-api | 4.5.13-1.0 | 4.5.14-269.vfa_2321039a_83 |
| apache-httpcomponents-client-5-api | – | 5.6.5-210.vb_95c2c3fa_6c7 (new, for Office-365-Connector, audit-trail, cloudbees-bitbucket-branch-source, docker-java-api, file-operations, http_request, saml, slack, sonar-quality-gates) |
| artifactory | 3.4.1 | 4.0.8 |
| asm-api | – | 9.11.1-226.vff833a_e4c58e (new, for cvs, jacoco, jnr-posix-api, json-path-api, oic-auth, scm-api) |
| audit-trail | 2.6 | 472.vb_51e5934ec50 |
| auth-commons | – | 4.v3a_81b_3693e3d (new, for azure-ad, role-strategy) |
| authentication-tokens | 1.3 | 1.144.v5ff4a_5ec5c33 |
| authorize-project | 1.3.0 | 534.v2f208c45e11c |
| aws-credentials | 1.24 | 265.v8422a_f384cd9 |
| aws-java-sdk | 1.11.636 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-api-gateway | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-autoscaling | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-cloudformation | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-cloudfront | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-cloudwatch | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-codebuild | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-codedeploy | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-ec2 | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-credentials, aws-java-sdk, ec2) |
| aws-java-sdk-ecr | – | 1.12.780-480.v4a_0819121a_9e (new, for amazon-ecr, aws-java-sdk) |
| aws-java-sdk-ecs | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-efs | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-elasticbeanstalk | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-elasticloadbalancingv2 | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-iam | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-kinesis | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-lambda | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-logs | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-minimal | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk, aws-java-sdk-api-gateway, aws-java-sdk-autoscaling, aws-java-sdk-cloudformation, aws-java-sdk-cloudfront, aws-java-sdk-cloudwatch, aws-java-sdk-codebuild, aws-java-sdk-codedeploy, aws-java-sdk-ec2, aws-java-sdk-ecr, aws-java-sdk-ecs, aws-java-sdk-efs, aws-java-sdk-elasticbeanstalk, aws-java-sdk-elasticloadbalancingv2, aws-java-sdk-iam, aws-java-sdk-kinesis, aws-java-sdk-lambda, aws-java-sdk-logs, aws-java-sdk-organizations, aws-java-sdk-secretsmanager, aws-java-sdk-sns, aws-java-sdk-sqs, aws-java-sdk-ssm, hashicorp-vault-plugin, s3) |
| aws-java-sdk-organizations | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-secretsmanager | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-sns | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-sqs | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk, aws-java-sdk-sns) |
| aws-java-sdk-ssm | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk2-apigateway | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-cloudformation | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-cloudfront | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-codedeploy | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-core | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for aws-java-sdk2-apigateway, aws-java-sdk2-cloudformation, aws-java-sdk2-cloudfront, aws-java-sdk2-codedeploy, aws-java-sdk2-ec2, aws-java-sdk2-ecr, aws-java-sdk2-elasticbeanstalk, aws-java-sdk2-elasticloadbalancingv2, aws-java-sdk2-iam, aws-java-sdk2-lambda, aws-java-sdk2-netty-nio-client, aws-java-sdk2-organizations, aws-java-sdk2-s3, aws-java-sdk2-sns, ec2, pipeline-aws, s3) |
| aws-java-sdk2-ec2 | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for aws-credentials, ec2, pipeline-aws) |
| aws-java-sdk2-ecr | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for amazon-ecr, pipeline-aws) |
| aws-java-sdk2-elasticbeanstalk | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-elasticloadbalancingv2 | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-iam | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-lambda | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-netty-nio-client | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws, s3) |
| aws-java-sdk2-organizations | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-s3 | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws, s3) |
| aws-java-sdk2-sns | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| azure-ad | 0.3.4 | 723.v212c114e2fb_f |
| azure-commons | 1.0.4 | 1.1.3 |
| azure-credentials | 2.0.2 | 426.v5627e6a_4c7a_7 |
| azure-sdk | – | 299.v3996878fe83a_ (new, for azure-ad, azure-credentials, microsoft-graph-api) |
| badge | 1.8 | 3.615.vb_ed967ca_b_e93 |
| basic-branch-build-strategies | 1.0.1 | 317.v85b_331d6cc42 |
| bitbucket | 1.1.13 | 322.v882c6a_b_82c52 |
| bitbucket-build-status-notifier | 1.4.2 | 1.4.2 |
| blueocean | 1.3.6 | 1.27.26 |
| blueocean-autofavorite | 1.0.0 | 1.2.5 |
| blueocean-bitbucket-pipeline | 1.3.6 | 1.27.26 |
| blueocean-commons | 1.3.6 | 1.27.26 |
| blueocean-config | 1.3.6 | 1.27.26 |
| blueocean-core-js | – | 1.27.26 (new, for blueocean, blueocean-web) |
| blueocean-dashboard | 1.3.6 | 1.27.26 |
| blueocean-display-url | 2.2.0 | 2.4.4 |
| blueocean-events | 1.3.6 | 1.27.26 |
| blueocean-git-pipeline | 1.3.6 | 1.27.26 |
| blueocean-github-pipeline | 1.3.6 | 1.27.26 |
| blueocean-i18n | 1.3.6 | 1.27.26 |
| blueocean-jira | 1.3.6 | 1.27.26 |
| blueocean-jwt | 1.3.6 | 1.27.26 |
| blueocean-personalization | 1.3.6 | 1.27.26 |
| blueocean-pipeline-api-impl | 1.3.6 | 1.27.26 |
| blueocean-pipeline-editor | 1.3.6 | 1.27.26 |
| blueocean-pipeline-scm-api | 1.3.6 | 1.27.26 |
| blueocean-rest | 1.3.6 | 1.27.26 |
| blueocean-rest-impl | 1.3.6 | 1.27.26 |
| blueocean-web | 1.3.6 | 1.27.26 |
| bootstrap5-api | – | 5.3.9-1156.va_4c7fef67c56 (new, for code-coverage-api, coverage, data-tables-api, echarts-api, forensics-api, junit, prism-api) |
| bouncycastle-api | 2.18 | 2.30.1.86.2-310.v4655f6742752 |
| branch-api | 2.0.20 | 2.1303.v9f3b_95dc329d |
| build-blocker-plugin | 1.7.3 | 177.ve433d85b_3fd7 |
| build-environment | 1.7 | 1.7 |
| build-failure-analyzer | 1.22.0 | 3.889.vda_d3b_30435fc |
| build-monitor-plugin | 1.12+build.201809061734 | 1176.vfd8241782a_0a_ |
| build-name-setter | 2.0.4 | 2.5.1 |
| build-pipeline-plugin | 1.5.8 | 2.2.0 |
| build-timeout | 1.19.1 | 1.41 |
| build-timestamp | 1.0.3 | 1.1.1 |
| build-token-root | 1.4 | 365.v717f8685a_09e |
| build-user-vars-plugin | 1.5 | 214.va_eed2ed849ca_ |
| build-with-parameters | 1.6 | 124.v5669a_3d71b_e6 |
| built-on-column | 1.1 | 122.vf10eb_02ea_660 |
| byte-buddy-api | – | 1.18.17-268.v26c7391a_12b_2 (new, for database) |
| caffeine-api | – | 3.3.1-214.v18eb_56b_34920 (new, for active-directory, azure-ad, azure-credentials, blueocean-events, blueocean-pipeline-api-impl, blueocean-rest-impl, branch-api, configuration-as-code, gerrit-trigger, github, github-branch-source, github-oauth, gitlab-oauth, gitlab-plugin, jira, kubernetes, lockable-resources, role-strategy, saml, script-security, slack, sonar, workflow-support) |
| checkmarx | 8.90.4 | 2025.4.1 |
| checks-api | – | 441.v54e82638ca_71 (new, for code-coverage-api, coverage, junit) |
| cloud-stats | 0.23 | 423.v63f017a_f582c |
| cloudbees-bitbucket-branch-source | 2.5.0 | 937.4.0 |
| cloudbees-disk-usage-simple | 0.9 | 275.v56e74c9dd0d3 |
| cloudbees-folder | 6.5.1 | 6.1107.v31f8955765c8 |
| cobertura | 1.16 | 1.17 |
| code-coverage-api | 1.1.6 | 4.99.0 |
| command-launcher | – | 144.vb_6cb_566c6c04 (new, for allure-jenkins-plugin, ansible, bitbucket-build-status-notifier, build-environment, build-pipeline-plugin, build-timestamp, checkmarx, configuration-as-code-groovy, date-parameter, description-setter, disk-usage, docker-compose-build-step, docker-java-api, ec2, extensible-choice-parameter, file-operations, folder-properties, ghprb, git-changelog, github-organization-folder, gitlab-merge-request-jenkins, job-restrictions, jquery, jquery-detached, jquery-ui, jsoup, monitoring, mstest, naginator, nunit, p4, performance, pipeline-aws, pipeline-model-declarative-agent, pipeline-npm, publish-over, pyenv-pipeline, python, ssh, ssh2easy, startup-trigger-plugin, terraform, translation) |
| commons-collections4-api | – | 4.5.0-8.va_d5448ef9011 (new, for cloudbees-bitbucket-branch-source, configurationslicing, cucumber-reports, jira) |
| commons-compress-api | – | 1.28.0-100.v784338f94806 (new, for docker-java-api, pipeline-utility-steps) |
| commons-httpclient3-api | – | 3.1-3 (new, for Office-365-Connector, nexus-artifact-uploader) |
| commons-lang3-api | – | 3.21.0-122.v6a_ea_4fd34049 (new, for Office-365-Connector, Parameterized-Remote-Trigger, allure-jenkins-plugin, amazon-ecr, ansible, ant, audit-trail, authentication-tokens, azure-ad, azure-credentials, basic-branch-build-strategies, blueocean-commons, bootstrap5-api, branch-api, build-blocker-plugin, build-failure-analyzer, build-name-setter, build-user-vars-plugin, checks-api, cloudbees-bitbucket-branch-source, code-coverage-api, commons-compress-api, commons-text-api, configuration-as-code, configurationslicing, copyartifact, coverage, credentials, cucumber-reports, data-tables-api, dependency-check-jenkins-plugin, deploy, dingding-notifications, docker-build-step, docker-java-api, docker-plugin, echarts-api, email-ext, extended-choice-parameter, font-awesome-api, forensics-api, git, git-client, git-parameter, gitea, github, github-api, github-branch-source, github-oauth, github-pullrequest, gitlab-oauth, gitlab-plugin, gradle, hashicorp-vault-plugin, htmlpublisher, ionicons-api, ivy, jira, job-dsl, job-import-plugin, list-git-branches-parameter, mask-passwords, maven-plugin, mercurial, metrics, nexus-artifact-uploader, nodejs, nodelabelparameter, nunit, oic-auth, p4, pipeline-graph-analysis, pipeline-maven, pipeline-maven-api, pipeline-model-api, pipeline-model-definition, pipeline-model-extensions, pipeline-npm, pipeline-rest-api, pipeline-utility-steps, plot, plugin-util-api, popper2-api, powershell, prism-api, prometheus, publish-over, publish-over-ftp, publish-over-ssh, robot, role-strategy, saml, scm-api, slack, sonar, ssh-slaves, stashNotifier, subversion, swarm, testng-plugin, throttle-concurrents, timestamper, token-macro, uno-choice, workflow-basic-steps, xunit) |
| commons-text-api | – | 1.15.0-218.va_61573470393 (new, for ansicolor, blueocean-commons, bootstrap5-api, build-failure-analyzer, checks-api, code-coverage-api, configuration-as-code, coverage, credentials, cucumber-reports, data-tables-api, dependency-check-jenkins-plugin, echarts-api, email-ext, embeddable-build-status, extended-choice-parameter, font-awesome-api, forensics-api, github-pullrequest, groovy-postbuild, hashicorp-vault-plugin, job-dsl, job-import-plugin, log-parser, oic-auth, p4, parameter-separator, pipeline-model-api, pipeline-utility-steps, plot, plugin-util-api, popper2-api, prism-api, publish-over-ssh, saml, stashNotifier, token-macro, uno-choice) |
| conditional-buildstep | 1.3.6 | 1.5.0 |
| config-file-provider | 3.6.2 | 1015.v4567853b_8df9 |
| configuration-as-code | 1.36.2 | 2151.va_012b_08f3cc4 |
| configuration-as-code-groovy | 1.1 | 1.1 |
| configurationslicing | 1.47 | 715.vcc64f669003e |
| copyartifact | 1.39.1 | 805.v9d1393350780 |
| coverage | – | 4.3648.v5e77ec1a_a_664 (new, for code-coverage-api, pipeline-maven, prometheus) |
| credentials | 2.1.19 | 1521.v1e4763284417 |
| credentials-binding | 1.18 | 728.v902a_273b_8947 |
| cucumber-reports | 4.5.0 | 5.12.1 |
| cvs | 2.17 | 502.v02d5a_0c6b_9a_3 |
| dashboard-view | 2.10 | 2.569.v5ddb_c9b_a_7264 |
| data-tables-api | – | 2.3.8-1647.vb_492e141cc87 (new, for code-coverage-api, coverage, dependency-check-jenkins-plugin, forensics-api) |
| database | 1.5 | 343.v7fdd4652e742 |
| date-parameter | 0.0.4 | 58.v0ee8d1c59323 |
| delivery-pipeline-plugin | 1.1.1 | 1131.v20dd664f6ddd |
| dependency-check-jenkins-plugin | 4.0.2 | 5.6.5 |
| dependency-track | 2.2.1 | 7.2.0 |
| deploy | 1.15 | 329.vd9ec45431fb_e |
| description-setter | 1.10 | 264.v1957f215dcd5 |
| dingding-notifications | 1.9 | 2.9.1 |
| discard-old-build | 1.05 | 1.08 |
| disk-usage | 0.28 | 581.vc0d1ca_994d05 |
| display-url-api | 2.3.0 | 2.226.vff1391f4a_9c4 |
| docker-build-publish | 1.3.2 | 1.4.0 |
| docker-build-step | 2.3 | 2.14 |
| docker-commons | 1.14 | 477.v289085a_b_6896 |
| docker-compose-build-step | 1.0 | 1.0 |
| docker-java-api | 3.2.13-35.vb82bff5c8bd0 | 3.7.1-136.v5d70f77a_c3d6 |
| docker-plugin | 1.2.1 | 1337.v3ca_fd1b_b_25ef |
| docker-workflow | 1.21 | 653.v2f2c08eff0ec |
| dtkit-api | – | 3.0.3 (new, for xunit) |
| durable-task | 1.30 | 686.v80ff80875b_82 |
| ec2 | 1.43 | 2068.vd80935072db_b_ |
| echarts-api | – | 6.1.0-1321.v86c4c5114494 (new, for code-coverage-api, coverage, dependency-check-jenkins-plugin, forensics-api, junit, test-results-analyzer) |
| eddsa-api | – | 0.3.0.1-29.v67e9a_1c969b_b_ (new, for mina-sshd-api-common, p4, subversion, trilead-api) |
| email-ext | 2.65 | 2038.v7b_8817a_499d9 |
| emailext-template | 1.1 | 263.v2fe056038c08 |
| embeddable-build-status | 2.0.4 | 666.vcb_0de9eb_43d8 |
| emoji-symbols-api | – | 17.0-57.v8d44b_9a_b_d5ea_ (new, for badge) |
| envinject | 2.1.6 | 2.941.v351a_20c0a_3ca_ |
| envinject-api | 1.5 | 1.241.vdd714803b_403 |
| extended-choice-parameter | 346.vd87693c5a_86c | 388.ve7b_d0b_920e10 |
| extended-read-permission | 2.0 | 92.v1b_f0c20b_75db_ |
| extensible-choice-parameter | 1.8.0 | 255.vfa_41f46828ef |
| external-monitor-job | 1.7.1 | 223.vb_fddcf42c9b_3 |
| extra-columns | 1.23 | 1.29 |
| favorite | 2.3.2 | 2.275.v84e8229f6164 |
| file-operations | 1.11 | 439.vdc9d3b_d74b_d9 |
| flatpickr-api | – | 4.6.13-32.v60a_51029c136 (new, for schedule-build) |
| flexible-publish | 0.15.2 | 0.17 |
| folder-properties | 1.2.1 | 97.v0c61a_c452eb_b_ |
| font-awesome-api | – | 7.3.1-1013.v0835a_879ec6d (new, for bootstrap5-api, code-coverage-api, coverage, data-tables-api, dependency-check-jenkins-plugin, echarts-api, forensics-api, prism-api) |
| forensics-api | – | 4.1977.v0f55b_7ee93a_4 (new, for code-coverage-api, coverage) |
| generic-webhook-trigger | 1.76 | 2.5.0 |
| gerrit-trigger | 2.28.0 | 3.2004.v6dfb_e55425a_8 |
| ghprb | 1.42.2 | 1.42.2 |
| git | 3.9.4 | 5.11.0 |
| git-changelog | 3.31 | 3.45 |
| git-client | 2.7.7.1 | 6.7.1 |
| git-parameter | 0.9.10 | 462.463.v496a_59f698e5 |
| git-server | 1.7 | 137.ve0060b_432302 |
| gitea | 1.1.2 | 291.vcf54f1934a_84 |
| github | 1.30.0 | 1.47.0 |
| github-api | 1.95 | 1.330-492.v3941a_032db_2a_ |
| github-branch-source | 2.4.2 | 1988.v87ea_66346560 |
| github-oauth | 0.33 | 685.v53b_070455063 |
| github-organization-folder | 1.6 | 1.6 |
| github-pullrequest | 0.2.6 | 0.7.5 |
| gitlab-api | 1.0.6 | 6.3.0-133.v302f2e9feb_85 |
| gitlab-logo | 1.0.5 | 262.v8b_c3a_8896fcf |
| gitlab-merge-request-jenkins | 2.0.0 | 2.0.0 |
| gitlab-oauth | 1.0.9 | 1.31 |
| gitlab-plugin | 1.5.13 | 1.2169.v80265e3a_2f4d |
| global-build-stats | 1.5 | 360.vd08338d06c53 |
| global-slack-notifier | 1.3 | 1.5 |
| golang | 1.2 | 1.4 |
| google-login | 1.6 | 109.v022b_cf87b_e5b_ |
| google-oauth-plugin | 0.8 | 1.346.v712b_a_e0d1e60 |
| gradle | 1.34 | 2.22.1283.v53b_41fe4cb_d9 |
| greenballs | 1.15 | 1.15.1 |
| groovy | 2.3 | 537.v741a_5a_f1b_581 |
| groovy-postbuild | 2.4.3 | 335.vf10eb_c1b_5e14 |
| gson-api | – | 2.15.0-212.v085f60a_8093b_ (new, for Office-365-Connector, azure-ad, dingding-notifications, generic-webhook-trigger, gerrit-trigger, git-client, google-login, google-oauth-plugin, microsoft-graph-api, p4, performance, sonar-quality-gates, trilead-api) |
| h2-api | – | 11.1.4.199-36.vb_ee07e965744 (new, for pipeline-maven) |
| handlebars | 1.1.1 | 1.1.1 |
| handy-uri-templates-2-api | 2.1.8-1.0 | 2.1.8-38.vcea_5d521d5f3 |
| hashicorp-vault-plugin | 2.4.0 | 384.vda_86ec66c537 |
| hidden-parameter | 0.0.4 | 562.v8994966553fc |
| htmlpublisher | 1.21 | 429 |
| http_request | 1.8.26 | 1.659.v1b_9d9e942a_e6 |
| icon-shim | 2.0.3 | 3.0.0 |
| instance-identity | – | 203.v15e81a_1b_7a_38 (new, for artifactory, azure-commons, bitbucket-build-status-notifier, blueocean-autofavorite, build-environment, checkmarx, cobertura, commons-httpclient3-api, configuration-as-code-groovy, docker-build-publish, docker-compose-build-step, docker-plugin, ghprb, git-server, github, github-organization-folder, gitlab-merge-request-jenkins, global-slack-notifier, golang, greenballs, icon-shim, jquery-detached, jquery-ui, mailer, multiple-scms, permissive-script-security, persistent-parameter, pipeline-githubnotify-step, pipeline-model-declarative-agent, pipeline-multibranch-defaults, pubsub-light, pyenv-pipeline, python, sshd, terraform, translation, xvfb) |
| ionicons-api | – | 94.vcc3065403257 (new, for PrioritySorter, active-directory, badge, branch-api, build-failure-analyzer, cloudbees-disk-usage-simple, cloudbees-folder, code-coverage-api, config-file-provider, coverage, credentials, dashboard-view, docker-plugin, emailext-template, embeddable-build-status, favorite, gerrit-trigger, git, github-branch-source, global-build-stats, jobConfigHistory, junit, matrix-auth, matrix-project, metrics, naginator, nested-view, next-build-number, pipeline-model-definition, role-strategy, schedule-build, scm-api, test-results-analyzer, thinBackup, workflow-cps, workflow-job, workflow-multibranch) |
| ivy | 1.28 | 609.v66779e68503d |
| jackson-annotations2-api | – | 2.23-28.v3db_d0f5f2387 (new, for jackson2-api, jackson3-api) |
| jackson2-api | 2.9.9.1 | 2.22.4-449.v4ee9f4ec4123 |
| jackson3-api | – | 3.3.0-106.v7fce5d2b_e547 (new, for coverage, data-tables-api, echarts-api, file-operations, forensics-api, junit, pipeline-utility-steps) |
| jacoco | 3.0.4 | 3.3.7 |
| jakarta-activation-api | – | 2.1.4-1 (new, for configurationslicing, gitlab-api, jackson2-api, jakarta-mail-api, jakarta-xml-bind-api, jersey3-api, jobConfigHistory) |
| jakarta-mail-api | – | 2.1.5-1 (new, for configurationslicing, disk-usage, email-ext, mailer, p4, workflow-basic-steps) |
| jakarta-xml-bind-api | – | 4.0.9-19.v2b_a_5b_44d9a_1c (new, for gitlab-oauth, gitlab-plugin, jackson2-api, jersey3-api, jobConfigHistory) |
| javadoc | 1.6 | 412.vfb_3b_0b_829063 |
| javax-activation-api | – | 1.2.0-8 (new, for Office-365-Connector, PrioritySorter, allure-jenkins-plugin, ansible, ansicolor, ant, antisamy-markup-formatter, apache-httpcomponents-client-4-api, artifactory, authentication-tokens, authorize-project, aws-credentials, aws-java-sdk, aws-java-sdk-cloudformation, aws-java-sdk-codebuild, aws-java-sdk-ec2, aws-java-sdk-ecr, aws-java-sdk-ecs, aws-java-sdk-efs, aws-java-sdk-elasticbeanstalk, aws-java-sdk-iam, aws-java-sdk-logs, aws-java-sdk-minimal, aws-java-sdk-sns, aws-java-sdk-sqs, aws-java-sdk-ssm, azure-ad, azure-commons, azure-credentials, azure-sdk, badge, bitbucket, bitbucket-build-status-notifier, blueocean, blueocean-autofavorite, blueocean-bitbucket-pipeline, blueocean-commons, blueocean-config, blueocean-core-js, blueocean-dashboard, blueocean-display-url, blueocean-events, blueocean-git-pipeline, blueocean-github-pipeline, blueocean-i18n, blueocean-jira, blueocean-jwt, blueocean-personalization, blueocean-pipeline-api-impl, blueocean-pipeline-editor, blueocean-pipeline-scm-api, blueocean-rest, blueocean-rest-impl, blueocean-web, bouncycastle-api, build-blocker-plugin, build-environment, build-failure-analyzer, build-monitor-plugin, build-name-setter, build-pipeline-plugin, build-timestamp, build-token-root, caffeine-api, checkmarx, cloudbees-folder, cobertura, commons-httpclient3-api, commons-lang3-api, commons-text-api, conditional-buildstep, configuration-as-code, configuration-as-code-groovy, configurationslicing, copyartifact, credentials-binding, cucumber-reports, cvs, database, date-parameter, delivery-pipeline-plugin, dependency-check-jenkins-plugin, dependency-track, deploy, description-setter, disk-usage, docker-build-publish, docker-build-step, docker-commons, docker-compose-build-step, docker-java-api, dtkit-api, durable-task, ec2, extended-read-permission, extensible-choice-parameter, external-monitor-job, extra-columns, favorite, file-operations, flexible-publish, folder-properties, generic-webhook-trigger, ghprb, git-changelog, git-parameter, git-server, gitea, github-api, github-oauth, github-organization-folder, gitlab-api, gitlab-logo, gitlab-merge-request-jenkins, gitlab-oauth, gitlab-plugin, global-slack-notifier, golang, google-login, google-oauth-plugin, gradle, greenballs, groovy, groovy-postbuild, h2-api, handy-uri-templates-2-api, hashicorp-vault-plugin, hidden-parameter, htmlpublisher, http_request, icon-shim, ivy, jackson2-api, jacoco, javadoc, javax-mail-api, jaxb, jenkins-design-language, jersey2-api, jjwt-api, job-dsl, job-import-plugin, job-restrictions, jquery, jquery-detached, jquery-ui, jsch, jsoup, localization-support, localization-zh-cn, lockable-resources, m2release, mapdb-api, mask-passwords, matrix-auth, matrix-project, mercurial, mina-sshd-api-common, mina-sshd-api-core, monitoring, msbuild, mstest, multiple-scms, naginator, next-build-number, nexus-artifact-uploader, nodejs, nodelabelparameter, nunit, oauth-credentials, okhttp-api, pam-auth, parameter-separator, parameterized-scheduler, performance, permissive-script-security, persistent-parameter, pipeline-aws, pipeline-build-step, pipeline-github, pipeline-github-lib, pipeline-githubnotify-step, pipeline-graph-analysis, pipeline-input-step, pipeline-milestone-step, pipeline-model-declarative-agent, pipeline-multibranch-defaults, pipeline-npm, pipeline-rest-api, pipeline-stage-view, pipeline-utility-steps, plain-credentials, plugin-usage-plugin, postbuild-task, postbuildscript, powershell, prometheus, promoted-builds, publish-over, publish-over-ftp, publish-over-ssh, pubsub-light, purge-job-history, pyenv-pipeline, python, rebuild, resource-disposer, role-strategy, run-condition, s3, slack, sonar, sonar-quality-gates, sse-gateway, ssh, ssh2easy, sshd, startup-trigger-plugin, structs, swarm, terraform, testng-plugin, throttle-concurrents, token-macro, translation, trilead-api, validating-string-parameter, variant, versioncolumn, view-job-filters, workflow-aggregator, workflow-cps-global-lib, workflow-multibranch, workflow-scm-step, workflow-step-api, ws-cleanup, xunit, xvfb) |
| javax-mail-api | – | 1.6.2-11 (new, for Office-365-Connector, PrioritySorter, allure-jenkins-plugin, ansible, ansicolor, ant, antisamy-markup-formatter, apache-httpcomponents-client-4-api, artifactory, authentication-tokens, authorize-project, aws-credentials, aws-java-sdk, aws-java-sdk-cloudformation, aws-java-sdk-codebuild, aws-java-sdk-ec2, aws-java-sdk-ecr, aws-java-sdk-ecs, aws-java-sdk-efs, aws-java-sdk-elasticbeanstalk, aws-java-sdk-iam, aws-java-sdk-logs, aws-java-sdk-minimal, aws-java-sdk-sns, aws-java-sdk-sqs, aws-java-sdk-ssm, azure-ad, azure-commons, azure-credentials, azure-sdk, badge, bitbucket, bitbucket-build-status-notifier, blueocean, blueocean-autofavorite, blueocean-bitbucket-pipeline, blueocean-commons, blueocean-config, blueocean-core-js, blueocean-dashboard, blueocean-display-url, blueocean-events, blueocean-git-pipeline, blueocean-github-pipeline, blueocean-i18n, blueocean-jira, blueocean-jwt, blueocean-personalization, blueocean-pipeline-api-impl, blueocean-pipeline-editor, blueocean-pipeline-scm-api, blueocean-rest, blueocean-rest-impl, blueocean-web, bouncycastle-api, build-blocker-plugin, build-environment, build-failure-analyzer, build-monitor-plugin, build-name-setter, build-pipeline-plugin, build-timestamp, build-token-root, caffeine-api, checkmarx, cloudbees-folder, cobertura, commons-httpclient3-api, commons-lang3-api, commons-text-api, conditional-buildstep, configuration-as-code, configuration-as-code-groovy, configurationslicing, copyartifact, credentials-binding, cucumber-reports, cvs, database, date-parameter, delivery-pipeline-plugin, dependency-check-jenkins-plugin, dependency-track, deploy, description-setter, disk-usage, docker-build-publish, docker-build-step, docker-commons, docker-compose-build-step, docker-java-api, dtkit-api, durable-task, ec2, extended-read-permission, extensible-choice-parameter, external-monitor-job, extra-columns, favorite, file-operations, flexible-publish, folder-properties, generic-webhook-trigger, ghprb, git-changelog, git-parameter, git-server, gitea, github-api, github-oauth, github-organization-folder, gitlab-api, gitlab-logo, gitlab-merge-request-jenkins, gitlab-oauth, global-slack-notifier, golang, google-login, google-oauth-plugin, gradle, greenballs, groovy, groovy-postbuild, h2-api, handy-uri-templates-2-api, hashicorp-vault-plugin, hidden-parameter, htmlpublisher, http_request, icon-shim, ivy, jackson2-api, jacoco, javadoc, jenkins-design-language, jjwt-api, job-dsl, job-import-plugin, job-restrictions, jquery, jquery-detached, jquery-ui, jsch, jsoup, localization-support, localization-zh-cn, lockable-resources, m2release, mapdb-api, mask-passwords, matrix-auth, matrix-project, mercurial, mina-sshd-api-common, mina-sshd-api-core, monitoring, msbuild, mstest, multiple-scms, naginator, next-build-number, nexus-artifact-uploader, nodejs, nodelabelparameter, nunit, oauth-credentials, okhttp-api, pam-auth, parameter-separator, parameterized-scheduler, performance, permissive-script-security, persistent-parameter, pipeline-aws, pipeline-build-step, pipeline-github, pipeline-github-lib, pipeline-githubnotify-step, pipeline-graph-analysis, pipeline-input-step, pipeline-milestone-step, pipeline-model-declarative-agent, pipeline-multibranch-defaults, pipeline-npm, pipeline-rest-api, pipeline-stage-view, pipeline-utility-steps, plain-credentials, plugin-usage-plugin, postbuild-task, postbuildscript, powershell, prometheus, promoted-builds, publish-over, publish-over-ftp, publish-over-ssh, pubsub-light, purge-job-history, pyenv-pipeline, python, rebuild, resource-disposer, role-strategy, run-condition, s3, slack, sonar, sonar-quality-gates, sse-gateway, ssh, ssh2easy, sshd, startup-trigger-plugin, structs, swarm, terraform, testng-plugin, throttle-concurrents, token-macro, translation, trilead-api, validating-string-parameter, variant, versioncolumn, view-job-filters, workflow-aggregator, workflow-cps-global-lib, workflow-multibranch, workflow-scm-step, workflow-step-api, ws-cleanup, xunit, xvfb) |
| jaxb | 2.3.0 | 2.3.9-143.v5979df3304e6 |
| jdk-tool | – | 105.v6cc391d48d4c (new, for allure-jenkins-plugin, ansible, bitbucket-build-status-notifier, build-environment, build-pipeline-plugin, build-timestamp, checkmarx, configuration-as-code-groovy, date-parameter, description-setter, disk-usage, docker-compose-build-step, docker-java-api, extensible-choice-parameter, file-operations, folder-properties, ghprb, git-changelog, github-organization-folder, gitlab-merge-request-jenkins, h2-api, job-import-plugin, job-restrictions, jquery, jquery-detached, jquery-ui, jsoup, monitoring, mstest, naginator, nunit, performance, permissive-script-security, pipeline-aws, pipeline-model-declarative-agent, pipeline-npm, publish-over, pyenv-pipeline, python, sonar-quality-gates, ssh, ssh2easy, startup-trigger-plugin, terraform, translation) |
| jenkins-design-language | – | 1.27.26 (new, for blueocean, blueocean-core-js, blueocean-web) |
| jenkins-multijob-plugin | 1.32 | 682.v4ed91b_52d621 |
| jersey2-api | – | 2.48-180.ve47b_264f849b_ (new, for artifactory, gitlab-api, gitlab-plugin, jira) |
| jersey3-api | – | 3.1.11-4.v77818819c2e1 (new, for gitlab-api, gitlab-plugin, jira) |
| jira | 3.0.13 | 3.23-e6d2843d355d |
| jira-steps | 1.5.5 | 2.1.197.vdd1b_3987e040 |
| jjwt-api | – | 0.13.0-141.vd58b_a_9592b_6c (new, for github-api, github-branch-source) |
| jnr-posix-api | 3.0.45 | 3.2.9-234.vb_cc6781d9b_04 |
| job-dsl | 1.67 | 3752.vb_199526b_20c3 |
| job-import-plugin | 2.1 | 143.145.v48f9a_a_6ff384 |
| job-restrictions | 0.8 | 242.v6edda_c9e4ca_f |
| jobConfigHistory | 2.23.1 | 1380.v762185b_9a_793 |
| joda-time-api | – | 2.15.1-211.ve499f52b_da_33 (new, for aws-java-sdk-minimal, cucumber-reports, delivery-pipeline-plugin, gitlab-plugin, handy-uri-templates-2-api, jira, pipeline-model-api) |
| jquery | 1.12.4-1 | 1.12.4-92.v6a_fca_7ffa_079 |
| jquery-detached | 1.2.1 | 1.2.1 |
| jquery-ui | 1.0.2 | 1.0.2 |
| jquery3-api | – | 3.7.1-687.v68d468e40b_30 (new, for build-pipeline-plugin, code-coverage-api, coverage, data-tables-api, dingding-notifications, echarts-api, forensics-api, git-parameter, list-git-branches-parameter, uno-choice) |
| jsch | 0.1.55.1 | 0.2.16-95.v3eecb_55fa_b_78 |
| json-api | – | 20260814-226.v20f9685d642c (new, for configuration-as-code, jackson2-api, jira, p4, sonar-quality-gates) |
| json-path-api | – | 3.0.0-236.v4298487c9d01 (new, for azure-sdk, build-timeout, generic-webhook-trigger, oic-auth, token-macro) |
| jsoup | 1.10.3 | 1.24.1-112.va_e71e68b_60f9 |
| junit | 1.27 | 1458.1460.vd53b_087eeb_2c |
| junit-attachments | 1.6 | 396.v4292733a_84a_8 |
| kubernetes | 1.8.4 | 4560.vc25b_83890c34 |
| kubernetes-cli | 1.7.0 | 1.375.v8001982544ba |
| kubernetes-client-api | – | 7.3.1-256.v788a_0b_787114 (new, for kubernetes, kubernetes-credentials) |
| kubernetes-credentials | 0.4.1 | 207.v492f58828b_ed |
| ldap | 1.25 | 825.v2fca_37dd5b_cb_ |
| list-git-branches-parameter | 0.0.11 | 76.v7a_a_7a_5065278 |
| locale | 1.4 | 641.v84f22d75fd8b_ |
| localization-support | – | 1.41.v186a_c1569458 (new, for localization-zh-cn) |
| localization-zh-cn | 0.0.15 | 371.v23851f835d6b_ |
| lockable-resources | 2.7 | 1612.ve6a_40d240718 |
| log-parser | 2.0 | 3.0.9 |
| m2release | 0.15.0 | 547.v78681a_45411a_ |
| mailer | 1.23 | 534.v1b_36f5864073 |
| mapdb-api | 1.0.9.0 | 1.0.9-44.va_1e1310c9118 |
| mask-passwords | 2.13 | 220.v95819055b_265 |
| matrix-auth | 2.3 | 3.3 |
| matrix-project | 1.14.1 | 954.v656d2cf610c4 |
| maven-plugin | 3.6.1 | 3.28 |
| mercurial | 2.6 | 1337.vea_68390dca_5b_ |
| metrics | 4.0.2.6 | 4.2.37-494.v06f9a_939d33a_ |
| microsoft-graph-api | – | 1.225181-2.v4b_0434d7d9c5 (new, for azure-ad) |
| mina-sshd-api-common | – | 2.20.1-199.v8ce76b_c93542 (new, for git-client, mina-sshd-api-core, sshd, subversion) |
| mina-sshd-api-core | – | 2.20.1-199.v8ce76b_c93542 (new, for ec2, git-client, mina-sshd-api-scp, sshd, subversion) |
| mina-sshd-api-scp | – | 2.20.1-199.v8ce76b_c93542 (new, for ec2) |
| momentjs | 1.1 | 1.1.1 |
| monitoring | 1.95.0 | 2.9.1 |
| msbuild | 1.29 | 1.47 |
| mstest | 1.0.3 | 1.0.5 |
| multiple-scms | 0.6 | 0.8 |
| naginator | 1.18.2 | 1.562.ve5f2cfb_04d45 |
| nested-view | 1.17 | 263.v4ce2f3c58778 |
| netty-api | – | 4.2.18.Final-34.v861b_21a_78c0f (new, for aws-java-sdk2-netty-nio-client, azure-sdk) |
| next-build-number | 1.5 | 66.v4b_4762172d53 |
| nexus-artifact-uploader | 2.13 | 2.16 |
| nimbus-jose-jwt-api | – | 10.11-15.v24b_c5b_fddeb_d (new, for configuration-as-code, oic-auth) |
| node-iterator-api | 1.5.1 | 72.vc90e81737df1 |
| nodejs | 1.3.4 | 1.6.6 |
| nodelabelparameter | 1.7.2 | 851.vd94e5048d321 |
| nunit | 0.28 | 648.vdc8c6431f464 |
| oauth-credentials | 0.3 | 0.668.vb_431feb_d8a_4e |
| oic-auth | 1.8 | 4.737.vb_3d1a_0e7cf0b_ |
| okhttp-api | – | 5.5.0-242.v1482d48d3ea_3 (new, for azure-ad, dependency-track, git-changelog, github, github-api, github-branch-source, gradle, kubernetes-client-api, microsoft-graph-api, opentelemetry-api, sonar) |
| opentelemetry-api | – | 1.54.1.102.v276c93ee966d (new, for database, microsoft-graph-api) |
| oss-symbols-api | – | 477.v7197b_eb_3d8b_8 (new, for javadoc, maven-plugin, pipeline-maven-api) |
| p4 | 1.8.15 | 1.18.1 |
| pam-auth | 1.4.1 | 1.12 |
| parameter-separator | 1.0 | 334.v1fc0e534c71d |
| parameterized-scheduler | 0.8 | 379.v95c73f233a_df |
| parameterized-trigger | 2.36 | 893.va_383a_9b_a_4c11 |
| performance | 3.20 | 1025.ve64297f8ccb_c |
| permissive-script-security | 0.4 | 0.7 |
| persistent-parameter | 1.2 | 1.3 |
| pipeline-aws | 1.43 | 767.v48d5c10b_1899 |
| pipeline-build-step | 2.7 | 605.v00486e8f4b_3e |
| pipeline-github | 1.0 | 2.8-191.cb_1a_07f10b_a_f |
| pipeline-github-lib | 1.0 | 65.v203688e7727e |
| pipeline-githubnotify-step | 1.0.5 | 49.vf37bf92d2bc8 |
| pipeline-graph-analysis | 1.9 | 254.v0f63a_a_447dca_ |
| pipeline-groovy-lib | – | 822.vc95f70dea_db_7 (new, for groovy, pipeline-github-lib, pipeline-model-definition, subversion, workflow-aggregator, workflow-cps-global-lib) |
| pipeline-input-step | 2.9 | 568.v0c9db_2652741 |
| pipeline-maven | 3.5.12 | 1760.v9a_a_e6dcb_0444 |
| pipeline-maven-api | – | 1760.v9a_a_e6dcb_0444 (new, for pipeline-maven) |
| pipeline-milestone-step | 1.3.2 | 152.v6e22b_8cfc66c |
| pipeline-model-api | 1.2.7 | 2.2293.v6e7193cec599 |
| pipeline-model-declarative-agent | 1.1.1 | 1.1.1 |
| pipeline-model-definition | 1.2.7 | 2.2293.v6e7193cec599 |
| pipeline-model-extensions | 1.2.7 | 2.2293.v6e7193cec599 |
| pipeline-multibranch-defaults | 1.1 | 2.1 |
| pipeline-npm | 0.9.2 | 515.v5de7b_e10cf39 |
| pipeline-rest-api | 2.19 | 2.41 |
| pipeline-stage-step | 2.4 | 345.va_96187909426 |
| pipeline-stage-tags-metadata | 1.2.7 | 2.2293.v6e7193cec599 |
| pipeline-stage-view | 2.19 | 2.41 |
| pipeline-utility-steps | 2.0.2 | 3.810.va_7672d206740 |
| plain-credentials | 1.6 | 199.v9f8e1f741799 |
| plot | 2.1.8 | 698.v42408994b_b_b_a_ |
| plugin-usage-plugin | 0.4 | 418.v308c3c863d25 |
| plugin-util-api | – | 7.1403.vd380b_c42e90c (new, for checks-api, code-coverage-api, coverage, data-tables-api, echarts-api, font-awesome-api, forensics-api, junit, prism-api) |
| popper2-api | – | 2.11.6-5 (new, for bootstrap5-api) |
| postbuild-task | 1.8 | 78.v24529f1f5cdb_ |
| postbuildscript | 2.8.1 | 3.4.1.821.v08352159216f |
| powershell | 1.3 | 185.v7a_026da_c54ee |
| preSCMbuildstep | 0.3 | 115.vf9808414429d |
| prism-api | – | 1.30.0-830.v51e96b_cd8df4 (new, for code-coverage-api, configuration-as-code, coverage, junit) |
| prometheus | 2.0.0 | 873.v054598e6e84d |
| promoted-builds | 3.2 | 1029.v979cc7835e39 |
| publish-over | 0.22 | 242.vf56f6892cb_b_a_ |
| publish-over-ftp | 1.16 | 261.v87f1561f44a_8 |
| publish-over-ssh | 1.20.1 | 409.v73ca_23a_5b_48e |
| pubsub-light | 1.12 | 1.19 |
| purge-job-history | 1.1 | 74.vf21030329dda_ |
| pyenv-pipeline | 2.1.2 | 2.1.2 |
| python | 1.3 | 1.3 |
| rebuild | 1.31 | 344.v805899551b_13 |
| resource-disposer | 0.14 | 0.25 |
| robot | 2.0.1 | 6.4.0 |
| role-strategy | 2.16 | 933.veec76415202f |
| run-condition | 1.2 | 276.v97298f3a_cd51 |
| s3 | 0.11.2 | 522.vc73d01440c29 |
| saferestart | 0.3 | 131.v257b_a_e7d1116 |
| saml | 1.1.0 | 4.623.v7875d61cd9f5 |
| schedule-build | 0.5.1 | 696.v0a_b_ec7334c89 |
| scm-api | 2.4.1 | 732.v830c71a_cfed3 |
| script-security | 1.71 | 1436.1438.v3dc5ef7d16f2 |
| sidebar-link | 1.11.0 | 2.5.0 |
| simple-theme-plugin | 0.5.1 | 230.v8b_fd91b_b_800c |
| skip-certificate-check | 1.0 | 50.vcfa_cdb_b_27312 |
| slack | 2.14 | 857.v586f3c9318f2 |
| snakeyaml-api | – | 2.7-152.vc672728cf536 (new, for configuration-as-code, jackson2-api, kubernetes-client-api, pipeline-aws, pipeline-utility-steps, robot) |
| snakeyaml-engine-api | – | 3.2-18.v885ed7ff698f (new, for jackson3-api) |
| sonar | 2.6.1 | 2.19.1 |
| sonar-quality-gates | 1.1.2 | 365.v76b_3ef6cf9b_e |
| sse-gateway | 1.19 | 1.29 |
| ssh | 2.6.1 | 159.v496ca_25e5e82 |
| ssh-agent | 1.20 | 433.v9e73d67c3f74 |
| ssh-credentials | 1.14 | 372.va_250881b_08cd |
| ssh-slaves | 1.26 | 3.1097.v868116049892 |
| ssh-steps | 1.2.1 | 2.0.92.vb_a_0583935f9b_ |
| ssh2easy | 1.4 | 1.6 |
| sshd | – | 3.384.vc89b_5e138cf9 (new, for PrioritySorter, allure-jenkins-plugin, ansible, antisamy-markup-formatter, artifactory, authentication-tokens, authorize-project, aws-credentials, aws-java-sdk, aws-java-sdk-cloudformation, aws-java-sdk-codebuild, aws-java-sdk-ec2, aws-java-sdk-ecr, aws-java-sdk-ecs, aws-java-sdk-efs, aws-java-sdk-elasticbeanstalk, aws-java-sdk-iam, aws-java-sdk-logs, aws-java-sdk-minimal, aws-java-sdk-sns, aws-java-sdk-sqs, aws-java-sdk-ssm, azure-commons, azure-sdk, badge, bitbucket-build-status-notifier, blueocean, blueocean-autofavorite, blueocean-bitbucket-pipeline, blueocean-commons, blueocean-config, blueocean-core-js, blueocean-dashboard, blueocean-display-url, blueocean-events, blueocean-git-pipeline, blueocean-github-pipeline, blueocean-i18n, blueocean-jira, blueocean-jwt, blueocean-personalization, blueocean-pipeline-api-impl, blueocean-pipeline-editor, blueocean-pipeline-scm-api, blueocean-rest, blueocean-rest-impl, blueocean-web, build-blocker-plugin, build-environment, build-name-setter, build-pipeline-plugin, build-timestamp, build-token-root, checkmarx, cobertura, configuration-as-code-groovy, cvs, database, date-parameter, delivery-pipeline-plugin, dependency-check-jenkins-plugin, deploy, description-setter, disk-usage, docker-build-publish, docker-commons, docker-compose-build-step, docker-java-api, extended-read-permission, extensible-choice-parameter, external-monitor-job, extra-columns, file-operations, flexible-publish, folder-properties, generic-webhook-trigger, ghprb, git-changelog, git-server, github-organization-folder, gitlab-merge-request-jenkins, global-slack-notifier, golang, google-login, greenballs, groovy-postbuild, h2-api, hidden-parameter, http_request, icon-shim, jackson2-api, jacoco, jenkins-design-language, job-dsl, job-import-plugin, job-restrictions, jquery, jquery-detached, jquery-ui, jsoup, localization-zh-cn, m2release, mask-passwords, matrix-auth, monitoring, msbuild, mstest, multiple-scms, naginator, next-build-number, nunit, oauth-credentials, parameter-separator, performance, permissive-script-security, persistent-parameter, pipeline-aws, pipeline-github, pipeline-githubnotify-step, pipeline-model-declarative-agent, pipeline-multibranch-defaults, pipeline-npm, postbuild-task, powershell, publish-over, publish-over-ssh, pubsub-light, purge-job-history, pyenv-pipeline, python, run-condition, sonar, sonar-quality-gates, sse-gateway, ssh, ssh2easy, startup-trigger-plugin, terraform, translation, validating-string-parameter, versioncolumn, view-job-filters, xvfb) |
| startup-trigger-plugin | 2.9.3 | 2.9.4 |
| stashNotifier | 1.24 | 1.573.v4e7a_47642171 |
| structs | 1.19 | 362.va_b_695ef4fdf9 |
| subversion | 2.11.1 | 1351.v86fb_1d6b_e10e |
| support-core | 2.45.1 | 1876.va_195a_b_645f3f |
| swarm | 3.17 | 1258.vda_14ddda_0613 |
| terraform | 1.0.10 | 1.0.10 |
| test-results-analyzer | 0.3.5 | 353.vea_f73668d8b_5 |
| testng-plugin | 1.15 | 981.v1dc64d227855 |
| text-finder | 1.11 | 1.34 |
| thinBackup | 1.10 | 2.1.5 |
| throttle-concurrents | 2.0.2 | 625.vc8b_e469e9a_b_c |
| timestamper | 1.8.10 | 1.30 |
| token-macro | 2.6 | 477.vd4f0dc3cb_cf1 |
| translation | 1.16 | 1.16 |
| trilead-api | – | 2.284.v1974ea_324382 (new, for allure-jenkins-plugin, ansible, authentication-tokens, bitbucket-build-status-notifier, blueocean-autofavorite, build-environment, build-pipeline-plugin, build-timestamp, checkmarx, configuration-as-code-groovy, date-parameter, delivery-pipeline-plugin, deploy, description-setter, disk-usage, docker-compose-build-step, docker-java-api, ec2, extended-read-permission, extensible-choice-parameter, file-operations, folder-properties, ghprb, git-changelog, git-client, github-organization-folder, gitlab-merge-request-jenkins, global-slack-notifier, groovy-postbuild, h2-api, job-dsl, job-import-plugin, job-restrictions, jquery, jquery-detached, jquery-ui, jsch, jsoup, localization-zh-cn, m2release, monitoring, mstest, naginator, nunit, parameter-separator, performance, permissive-script-security, persistent-parameter, pipeline-aws, pipeline-github, pipeline-model-declarative-agent, pipeline-multibranch-defaults, pipeline-npm, powershell, publish-over, purge-job-history, pyenv-pipeline, python, sonar-quality-gates, ssh, ssh-credentials, ssh-slaves, ssh2easy, startup-trigger-plugin, subversion, terraform, translation) |
| uno-choice | 2.2.2 | 2.8.11 |
| validating-string-parameter | 2.5 | 345.v0f4330488a_f6 |
| variant | 1.3 | 70.va_d9f17f859e0 |
| versioncolumn | 2.1 | 425.v523d71e209ff |
| versionnumber | 1.9 | 234.v315d3b_3cb_fb_5 |
| view-job-filters | 2.1.1 | 408.vb_ca_5e798e5b_5 |
| woodstox-core-api | – | 7.3.0-16.v017f30ed004c (new, for jackson2-api, jackson3-api) |
| workflow-aggregator | 2.5 | 608.v67378e9d3db_1 |
| workflow-api | 2.27 | 1429.v7a_1b_efb_a_f7c5 |
| workflow-basic-steps | 2.8.3 | 1129.v60e3c7e6654d |
| workflow-cps | 2.45 | 4403.4405.va_b_cdb_b_d0b_89f |
| workflow-cps-global-lib | 2.11 | 636.v3d2c06d018a_6 |
| workflow-durable-task-step | 2.19 | 1479.v56e587f413a_7 |
| workflow-job | 2.12.2 | 1624.ve973eb_34e031 |
| workflow-multibranch | 2.16 | 842.v3a_b_59b_57b_e6e |
| workflow-scm-step | 2.11 | 487.v41313a_96b_65d |
| workflow-step-api | 2.18 | 724.v538c2362b_dfb_ |
| workflow-support | 2.18 | 1035.v6a_23b_e298a_5d |
| ws-cleanup | 0.37 | 0.49 |
| xunit | 2.3.4 | 3.1.7 |
| xvfb | 1.1.3 | 1.2 |

</details>

---
This report is a plan, not a guarantee: plugins that break on an API change only show it when they are started. Run `jenkins-upgrade dry-run` to start your plugin set on the target version in a throwaway container. If you would rather not do the upgrade alone, keelinfra does Jenkins upgrade checks and upgrades: https://keelinfra.io/jenkins/pricing/
