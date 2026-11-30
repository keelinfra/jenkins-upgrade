# Jenkins upgrade plan: 2.60.3 → 2.580.3

Source: results/2.60.3-top100/plugins-2.60.3.txt · generated 2026-11-30 15:47 UTC by jenkins-upgrade dev

**3 core upgrades**, 154 plugins: 105 to upgrade, 46 new dependencies; 47 with security warnings today, 16 deprecated, 3 not from the update center.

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
2. **Run the controller and every agent on Java 8**, upgrade Jenkins to **2.346.3**, start it, then update plugins (130 changes).
3. **Run the controller and every agent on Java 17**, upgrade Jenkins to **2.541.3**, start it, then update plugins (148 changes).
4. **Run the controller and every agent on Java 21**, upgrade Jenkins to **2.580.3**, start it, then update plugins (22 changes).

No Java version runs both the current and the target core, so the upgrade stops at the last release of each Java generation on the way.

## Needs a decision

| Plugin | Now | After | Why |
|---|---|---|---|
| ace-editor | 1.0.1 | 1.1 | not listed by the update center (removed from distribution, or a private build); it stays at this version, so find a replacement or test it yourself |
| blueocean-commons | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-commons) |
| blueocean-core-js | – | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-core-js) |
| blueocean-dashboard | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-dashboard) |
| blueocean-git-pipeline | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-git-pipeline) |
| blueocean-github-pipeline | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-github-pipeline) |
| blueocean-jwt | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-jwt) |
| blueocean-pipeline-api-impl | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-pipeline-api-impl) |
| blueocean-pipeline-scm-api | 1.3.6 | 1.27.26 | [SECURITY-714](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-714) fixed by the upgrade<br>[deprecated](https://plugins.jenkins.io/blueocean-pipeline-scm-api) |
| blueocean-rest | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-rest) |
| blueocean-rest-impl | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-rest-impl) |
| blueocean-web | 1.3.6 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-web) |
| cloudbees-bitbucket-branch-source | 2.5.0 | 937.4.0 | [SECURITY-2033](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2033) fixed by the upgrade<br>[SECURITY-2467](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2467) fixed by the upgrade<br>[SECURITY-3300](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3300) fixed by the upgrade<br>[SECURITY-3363](https://www.jenkins.io/security/advisory/2024-06-26/#SECURITY-3363) fixed by the upgrade |
| cloudbees-folder | 6.5.1 | 6.1107.v31f8955765c8 | [SECURITY-3105](https://www.jenkins.io/security/advisory/2023-08-16/#SECURITY-3105) fixed by the upgrade<br>[SECURITY-3106](https://www.jenkins.io/security/advisory/2023-08-16/#SECURITY-3106) fixed by the upgrade<br>[SECURITY-3109](https://www.jenkins.io/security/advisory/2023-08-16/#SECURITY-3109) fixed by the upgrade |
| config-file-provider | 3.6.2 | 1015.v4567853b_8df9 | [SECURITY-2202](https://www.jenkins.io/security/advisory/2021-04-21/#SECURITY-2202) fixed by the upgrade<br>[SECURITY-2203](https://www.jenkins.io/security/advisory/2021-04-21/#SECURITY-2203) fixed by the upgrade<br>[SECURITY-2204](https://www.jenkins.io/security/advisory/2021-04-21/#SECURITY-2204) fixed by the upgrade<br>[SECURITY-2254](https://www.jenkins.io/security/advisory/2021-04-21/#SECURITY-2254) fixed by the upgrade<br>[SECURITY-3090](https://www.jenkins.io/security/advisory/2023-08-16/#SECURITY-3090) fixed by the upgrade |
| credentials | 2.1.19 | 1521.v1e4763284417 | [SECURITY-2349](https://www.jenkins.io/security/advisory/2021-05-11/#SECURITY-2349) fixed by the upgrade<br>[SECURITY-2617-credentials](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) fixed by the upgrade<br>[SECURITY-3373](https://www.jenkins.io/security/advisory/2024-10-02/#SECURITY-3373) fixed by the upgrade |
| credentials-binding | 1.18 | 728.v902a_273b_8947 | [SECURITY-1374](https://jenkins.io/security/advisory/2020-05-06/#SECURITY-1374) fixed by the upgrade<br>[SECURITY-1835](https://jenkins.io/security/advisory/2020-05-06/#SECURITY-1835) fixed by the upgrade<br>[SECURITY-2342](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2342) fixed by the upgrade<br>[SECURITY-3499](https://www.jenkins.io/security/advisory/2025-07-09/#SECURITY-3499) fixed by the upgrade<br>[SECURITY-3672](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3672) fixed by the upgrade<br>[SECURITY-3790](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3790) fixed by the upgrade |
| docker-commons | 1.14 | 477.v289085a_b_6896 | [SECURITY-1878](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-1878) fixed by the upgrade |
| email-ext | 2.65 | 2038.v7b_8817a_499d9 | [SECURITY-1851](https://www.jenkins.io/security/advisory/2020-09-16/#SECURITY-1851) fixed by the upgrade<br>[SECURITY-2931](https://www.jenkins.io/security/advisory/2023-02-15/#SECURITY-2931) fixed by the upgrade<br>[SECURITY-2934](https://www.jenkins.io/security/advisory/2023-02-15/#SECURITY-2934) fixed by the upgrade<br>[SECURITY-2939](https://www.jenkins.io/security/advisory/2023-02-15/#SECURITY-2939) fixed by the upgrade<br>[SECURITY-3088-1](https://www.jenkins.io/security/advisory/2023-05-16/#SECURITY-3088%20(1)) fixed by the upgrade<br>[SECURITY-3088-2](https://www.jenkins.io/security/advisory/2023-05-16/#SECURITY-3088%20(2)) fixed by the upgrade<br>[SECURITY-3705](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3705) fixed by the upgrade |
| external-monitor-job | 1.7.1 | 223.vb_fddcf42c9b_3 | [SECURITY-3133](https://www.jenkins.io/security/advisory/2023-07-12/#SECURITY-3133) fixed by the upgrade |
| favorite | 2.3.2 | 2.275.v84e8229f6164 | [SECURITY-2557](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-2557) fixed by the upgrade |
| git | 3.9.4 | 5.11.0 | [SECURITY-1723](https://jenkins.io/security/advisory/2020-03-09/#SECURITY-1723) fixed by the upgrade<br>[SECURITY-2499](https://www.jenkins.io/security/advisory/2021-10-06/#SECURITY-2499) fixed by the upgrade<br>[SECURITY-2478-git](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2478) fixed by the upgrade<br>[SECURITY-284](https://www.jenkins.io/security/advisory/2022-07-27/#SECURITY-284) fixed by the upgrade<br>[SECURITY-2796](https://www.jenkins.io/security/advisory/2022-08-23/#SECURITY-2796) fixed by the upgrade |
| git-client | 2.7.7.1 | 6.7.1 | [SECURITY-1534](https://jenkins.io/security/advisory/2019-09-12/#SECURITY-1534) fixed by the upgrade<br>[SECURITY-1468](https://www.jenkins.io/security/advisory/2022-07-27/#SECURITY-1468) fixed by the upgrade<br>[SECURITY-3590](https://www.jenkins.io/security/advisory/2025-09-03/#SECURITY-3590) fixed by the upgrade<br>[SECURITY-3614](https://www.jenkins.io/security/advisory/2025-12-10/#SECURITY-3614) fixed by the upgrade<br>[SECURITY-3723](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3723) fixed by the upgrade |
| git-parameter | 0.9.10 | 462.463.v496a_59f698e5 | [SECURITY-1709](https://jenkins.io/security/advisory/2020-02-12/#SECURITY-1709) fixed by the upgrade<br>[SECURITY-1884](https://jenkins.io/security/advisory/2020-09-01/#SECURITY-1884) fixed by the upgrade<br>[SECURITY-2617-git-parameter](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) fixed by the upgrade<br>[SECURITY-3419](https://www.jenkins.io/security/advisory/2025-07-09/#SECURITY-3419) fixed by the upgrade<br>[SECURITY-3745](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3745) fixed by the upgrade |
| git-server | 1.7 | 137.ve0060b_432302 | [SECURITY-3319](https://www.jenkins.io/security/advisory/2024-01-24/#SECURITY-3319) fixed by the upgrade<br>[SECURITY-3342](https://www.jenkins.io/security/advisory/2024-05-02/#SECURITY-3342) fixed by the upgrade |
| github | 1.30.0 | 1.47.0 | [SECURITY-1849](https://www.jenkins.io/security/advisory/2022-07-27/#SECURITY-1849) fixed by the upgrade<br>[SECURITY-3246](https://www.jenkins.io/security/advisory/2023-10-25/#SECURITY-3246) fixed by the upgrade<br>[SECURITY-3704](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3704) fixed by the upgrade |
| github-branch-source | 2.4.2 | 1988.v87ea_66346560 | [SECURITY-3702](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3702) fixed by the upgrade<br>[SECURITY-3808](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3808) fixed by the upgrade |
| gradle | 1.34 | 2.22.1283.v53b_41fe4cb_d9 | [SECURITY-4028](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-4028) fixed by the upgrade<br>[SECURITY-4075](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4075) fixed by the upgrade |
| handlebars | 1.1.1 | 1.1.1 | not listed by the update center (removed from distribution, or a private build); it stays at this version, so find a replacement or test it yourself |
| htmlpublisher | 1.21 | 429 | [SECURITY-3301](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3301) fixed by the upgrade<br>[SECURITY-3302](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3302) fixed by the upgrade<br>[SECURITY-3303](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3303) fixed by the upgrade<br>[SECURITY-3547](https://www.jenkins.io/security/advisory/2025-07-09/#SECURITY-3547) fixed by the upgrade<br>[SECURITY-3706](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3706) fixed by the upgrade |
| jenkins-design-language | – | 1.27.26 | [deprecated](https://plugins.jenkins.io/jenkins-design-language) |
| jquery-detached | 1.2.1 | 1.2.1 | [deprecated](https://plugins.jenkins.io/jquery-detached) |
| junit | 1.27 | 1458.1460.vd53b_087eeb_2c | [SECURITY-2760](https://www.jenkins.io/security/advisory/2022-06-22/#SECURITY-2760) fixed by the upgrade<br>[SECURITY-2888](https://www.jenkins.io/security/advisory/2022-11-15/#SECURITY-2888) fixed by the upgrade<br>[SECURITY-3032](https://www.jenkins.io/security/advisory/2023-02-15/#SECURITY-3032) fixed by the upgrade |
| ldap | 1.25 | 825.v2fca_37dd5b_cb_ | [SECURITY-3046](https://www.jenkins.io/security/advisory/2023-05-16/#SECURITY-3046) fixed by the upgrade<br>[SECURITY-3654](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3654) fixed by the upgrade<br>[SECURITY-3678](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3678) fixed by the upgrade |
| lockable-resources | 2.7 | 1612.ve6a_40d240718 | [SECURITY-1958](https://www.jenkins.io/security/advisory/2020-09-23/#SECURITY-1958) fixed by the upgrade |
| mailer | 1.23 | 534.v1b_36f5864073 | [SECURITY-1813](https://www.jenkins.io/security/advisory/2020-09-16/#SECURITY-1813) fixed by the upgrade<br>[SECURITY-2163](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2163) fixed by the upgrade |
| matrix-auth | 2.3 | 3.3 | [SECURITY-1909](https://jenkins.io/security/advisory/2020-07-15/#SECURITY-1909) fixed by the upgrade<br>[SECURITY-2180](https://www.jenkins.io/security/advisory/2021-03-18/#SECURITY-2180) fixed by the upgrade<br>[SECURITY-3676](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3676) fixed by the upgrade |
| matrix-project | 1.14.1 | 954.v656d2cf610c4 | [SECURITY-2017](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2017) fixed by the upgrade<br>[SECURITY-3289](https://www.jenkins.io/security/advisory/2024-01-24/#SECURITY-3289) fixed by the upgrade |
| mercurial | 2.6 | 1337.vea_68390dca_5b_ | [SECURITY-2104](https://www.jenkins.io/security/advisory/2020-11-04/#SECURITY-2104) fixed by the upgrade<br>[SECURITY-2115](https://www.jenkins.io/security/advisory/2020-11-04/#SECURITY-2115) fixed by the upgrade<br>[SECURITY-2478-mercurial](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2478) fixed by the upgrade<br>[SECURITY-2831](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2831) fixed by the upgrade |
| metrics | 4.0.2.6 | 4.2.37-494.v06f9a_939d33a_ | [SECURITY-1624](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-1624) fixed by the upgrade |
| momentjs | 1.1 | 1.1.1 | not listed by the update center (removed from distribution, or a private build); it stays at this version, so find a replacement or test it yourself |
| nodejs | 1.3.4 | 1.6.6 | [SECURITY-3196](https://www.jenkins.io/security/advisory/2023-08-16/#SECURITY-3196) fixed by the upgrade |
| parameterized-trigger | 2.36 | 893.va_383a_9b_a_4c11 | [SECURITY-2185](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-2185) fixed by the upgrade |
| pipeline-build-step | 2.7 | 605.v00486e8f4b_3e | [SECURITY-2519](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2519) fixed by the upgrade<br>[SECURITY-3019](https://www.jenkins.io/security/advisory/2023-02-15/#SECURITY-3019) fixed by the upgrade<br>[SECURITY-3870](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3870) fixed by the upgrade |
| pipeline-input-step | 2.9 | 568.v0c9db_2652741 | [SECURITY-2705](https://www.jenkins.io/security/advisory/2022-06-22/#SECURITY-2705) fixed by the upgrade<br>[SECURITY-2880](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2880) fixed by the upgrade |
| pipeline-model-declarative-agent | 1.1.1 | 1.1.1 | [deprecated](https://plugins.jenkins.io/pipeline-model-declarative-agent) |
| pipeline-model-definition | 1.2.7 | 2.2293.v6e7193cec599 | [SECURITY-1266-pipeline-model-definition](https://jenkins.io/security/advisory/2019-01-08/#SECURITY-1266) fixed by the upgrade<br>[SECURITY-3361](https://www.jenkins.io/security/advisory/2024-11-13/#SECURITY-3361) fixed by the upgrade |
| pipeline-stage-view | 2.19 | 2.41 | [SECURITY-2828](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2828) fixed by the upgrade |
| pipeline-utility-steps | 2.0.2 | 3.810.va_7672d206740 | [SECURITY-2948](https://www.jenkins.io/security/advisory/2022-11-15/#SECURITY-2948) fixed by the upgrade<br>[SECURITY-2949](https://www.jenkins.io/security/advisory/2022-11-15/#SECURITY-2949) fixed by the upgrade<br>[SECURITY-2196](https://www.jenkins.io/security/advisory/2023-05-16/#SECURITY-2196) fixed by the upgrade |
| plain-credentials | 1.6 | 199.v9f8e1f741799 | [SECURITY-2495](https://www.jenkins.io/security/advisory/2024-06-26/#SECURITY-2495) fixed by the upgrade |
| popper2-api | – | 2.11.6-5 | [deprecated](https://plugins.jenkins.io/popper2-api) |
| publish-over-ssh | 1.20.1 | 409.v73ca_23a_5b_48e | [SECURITY-2287](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2287) fixed by the upgrade<br>[SECURITY-2290](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2290) fixed by the upgrade<br>[SECURITY-2291](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2291) fixed by the upgrade<br>[SECURITY-2307](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2307) fixed by the upgrade |
| role-strategy | 2.16 | 933.veec76415202f | [SECURITY-1767](https://www.jenkins.io/security/advisory/2020-10-08/#SECURITY-1767) fixed by the upgrade<br>[SECURITY-2182](https://www.jenkins.io/security/advisory/2021-03-18/#SECURITY-2182) fixed by the upgrade<br>[SECURITY-3053](https://www.jenkins.io/security/advisory/2023-03-21/#SECURITY-3053) fixed by the upgrade |
| script-security | 1.71 | 1436.1438.v3dc5ef7d16f2 | [SECURITY-1866](https://jenkins.io/security/advisory/2020-06-03/#SECURITY-1866) fixed by the upgrade<br>[SECURITY-2020](https://www.jenkins.io/security/advisory/2020-09-23/#SECURITY-2020) fixed by the upgrade<br>[SECURITY-2116](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2116) fixed by the upgrade<br>[SECURITY-2824-1-script-security](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2824%20(1)) fixed by the upgrade<br>[SECURITY-2564](https://www.jenkins.io/security/advisory/2022-11-15/#SECURITY-2564) fixed by the upgrade<br>[SECURITY-3016](https://www.jenkins.io/security/advisory/2023-01-24/#SECURITY-3016) fixed by the upgrade<br>[SECURITY-3341](https://www.jenkins.io/security/advisory/2024-05-02/#SECURITY-3341) fixed by the upgrade<br>[SECURITY-3447](https://www.jenkins.io/security/advisory/2024-11-13/#SECURITY-3447) fixed by the upgrade<br>[SECURITY-3662](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3662) fixed by the upgrade<br>[SECURITY-3792](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3792) fixed by the upgrade<br>[SECURITY-3793](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3793) fixed by the upgrade<br>[SECURITY-3986](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3986) fixed by the upgrade<br>[SECURITY-3897](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3897) fixed by the upgrade<br>[SECURITY-3923](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3923) fixed by the upgrade<br>[SECURITY-3925-1](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3925%20(1)) fixed by the upgrade<br>[SECURITY-3925-2](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3925%20(2)) fixed by the upgrade<br>[SECURITY-3929](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3929) fixed by the upgrade<br>[SECURITY-3931](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3931) fixed by the upgrade<br>[SECURITY-3932](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3932) fixed by the upgrade<br>[SECURITY-3977](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3977) fixed by the upgrade<br>[SECURITY-4278](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4278) fixed by the upgrade |
| ssh-agent | 1.20 | 433.v9e73d67c3f74 | [SECURITY-2189](https://www.jenkins.io/security/advisory/2022-01-12/#SECURITY-2189) fixed by the upgrade |
| structs | 1.19 | 362.va_b_695ef4fdf9 | [SECURITY-3371](https://www.jenkins.io/security/advisory/2024-06-26/#SECURITY-3371) fixed by the upgrade |
| subversion | 2.11.1 | 1351.v86fb_1d6b_e10e | [SECURITY-1725](https://jenkins.io/security/advisory/2020-02-12/#SECURITY-1725) fixed by the upgrade<br>[SECURITY-2145](https://www.jenkins.io/security/advisory/2020-11-04/#SECURITY-2145) fixed by the upgrade<br>[SECURITY-2506](https://www.jenkins.io/security/advisory/2021-11-04/#SECURITY-2506) fixed by the upgrade<br>[SECURITY-2075](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2075) fixed by the upgrade<br>[SECURITY-2617-subversion](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) fixed by the upgrade<br>[SECURITY-4342](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4342) fixed by the upgrade |
| timestamper | 1.8.10 | 1.30 | [SECURITY-1784](https://jenkins.io/security/advisory/2020-03-09/#SECURITY-1784) fixed by the upgrade |
| token-macro | 2.6 | 477.vd4f0dc3cb_cf1 | [SECURITY-1399](https://jenkins.io/security/advisory/2019-06-11/#SECURITY-1399) fixed by the upgrade |
| workflow-cps | 2.45 | 4403.4405.va_b_cdb_b_d0b_89f | [SECURITY-1186-workflow-cps](https://jenkins.io/security/advisory/2018-10-29/#SECURITY-1186) fixed by the upgrade<br>[SECURITY-1266-workflow-cps](https://jenkins.io/security/advisory/2019-01-08/#SECURITY-1266) fixed by the upgrade<br>[SECURITY-1336/2](https://jenkins.io/security/advisory/2019-03-06/#SECURITY-1336%20(2)) fixed by the upgrade<br>[SECURITY-1353-workflow-cps](https://jenkins.io/security/advisory/2019-03-25/#SECURITY-1353) fixed by the upgrade<br>[SECURITY-1710](https://jenkins.io/security/advisory/2020-02-12/#SECURITY-1710) fixed by the upgrade<br>[SECURITY-2443](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2443) fixed by the upgrade<br>[SECURITY-2463-workflow-cps](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2463) fixed by the upgrade<br>[SECURITY-2613-workflow-cps](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2613) fixed by the upgrade<br>[SECURITY-359](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-359) fixed by the upgrade<br>[SECURITY-2824-1-workflow-cps](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2824%20(1)) fixed by the upgrade<br>[SECURITY-3362](https://www.jenkins.io/security/advisory/2024-11-13/#SECURITY-3362) fixed by the upgrade<br>[SECURITY-3677](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3677) fixed by the upgrade<br>[SECURITY-4152](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4152) fixed by the upgrade |
| workflow-cps-global-lib | 2.11 | 636.v3d2c06d018a_6 | [SECURITY-1422](https://jenkins.io/security/advisory/2019-07-31/#SECURITY-1422) fixed by the upgrade<br>[SECURITY-2422](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2422) fixed by the upgrade<br>[SECURITY-2441](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2441) fixed by the upgrade<br>[SECURITY-2463-workflow-cps-global-lib](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2463) fixed by the upgrade<br>[SECURITY-2586](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2586) fixed by the upgrade<br>[SECURITY-2613-workflow-cps-global-lib](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2613) fixed by the upgrade<br>[SECURITY-1951](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-1951) fixed by the upgrade<br>[SECURITY-2824-2-workflow-cps-global-lib](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2824%20(2)) fixed by the upgrade<br>[deprecated](https://plugins.jenkins.io/workflow-cps-global-lib) |
| workflow-job | 2.12.2 | 1624.ve973eb_34e031 | [SECURITY-3042](https://www.jenkins.io/security/advisory/2023-05-16/#SECURITY-3042) fixed by the upgrade |
| workflow-multibranch | 2.16 | 842.v3a_b_59b_57b_e6e | [SECURITY-2463-workflow-multibranch](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2463) fixed by the upgrade<br>[SECURITY-2613-workflow-multibranch](https://www.jenkins.io/security/advisory/2022-02-15/#SECURITY-2613) fixed by the upgrade<br>[SECURITY-3729](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3729) fixed by the upgrade |
| workflow-support | 2.18 | 1035.v6a_23b_e298a_5d | [SECURITY-2881](https://www.jenkins.io/security/advisory/2022-10-19/#SECURITY-2881) fixed by the upgrade |

<details><summary>Every plugin</summary>

| Plugin | Now | After |
|---|---|---|
| ace-editor | 1.0.1 | 1.1 |
| ant | 1.8 | 536.vd42b_474b_74b_f |
| antisamy-markup-formatter | 1.8 | 173.v680e3a_b_69ff3 |
| apache-httpcomponents-client-4-api | 4.5.13-1.0 | 4.5.14-269.vfa_2321039a_83 |
| apache-httpcomponents-client-5-api | – | 5.6.5-210.vb_95c2c3fa_6c7 (new, for cloudbees-bitbucket-branch-source) |
| asm-api | – | 9.11.1-226.vff833a_e4c58e (new, for json-path-api, scm-api) |
| auth-commons | – | 4.v3a_81b_3693e3d (new, for role-strategy) |
| authentication-tokens | 1.3 | 1.144.v5ff4a_5ec5c33 |
| blueocean-commons | 1.3.6 | 1.27.26 |
| blueocean-core-js | – | 1.27.26 (new, for blueocean-web) |
| blueocean-dashboard | 1.3.6 | 1.27.26 |
| blueocean-git-pipeline | 1.3.6 | 1.27.26 |
| blueocean-github-pipeline | 1.3.6 | 1.27.26 |
| blueocean-jwt | 1.3.6 | 1.27.26 |
| blueocean-pipeline-api-impl | 1.3.6 | 1.27.26 |
| blueocean-pipeline-scm-api | 1.3.6 | 1.27.26 |
| blueocean-rest | 1.3.6 | 1.27.26 |
| blueocean-rest-impl | 1.3.6 | 1.27.26 |
| blueocean-web | 1.3.6 | 1.27.26 |
| bootstrap5-api | – | 5.3.9-1156.va_4c7fef67c56 (new, for echarts-api, junit, prism-api) |
| bouncycastle-api | 2.18 | 2.30.1.86.2-310.v4655f6742752 |
| branch-api | 2.0.20 | 2.1303.v9f3b_95dc329d |
| build-timeout | 1.19.1 | 1.41 |
| caffeine-api | – | 3.3.1-214.v18eb_56b_34920 (new, for blueocean-pipeline-api-impl, blueocean-rest-impl, branch-api, github, github-branch-source, lockable-resources, role-strategy, script-security, workflow-support) |
| checks-api | – | 441.v54e82638ca_71 (new, for junit) |
| cloudbees-bitbucket-branch-source | 2.5.0 | 937.4.0 |
| cloudbees-folder | 6.5.1 | 6.1107.v31f8955765c8 |
| command-launcher | – | 144.vb_6cb_566c6c04 (new, for jquery, jquery-detached, jsoup, pipeline-model-declarative-agent, publish-over) |
| commons-collections4-api | – | 4.5.0-8.va_d5448ef9011 (new, for cloudbees-bitbucket-branch-source) |
| commons-compress-api | – | 1.28.0-100.v784338f94806 (new, for pipeline-utility-steps) |
| commons-lang3-api | – | 3.21.0-122.v6a_ea_4fd34049 (new, for ant, authentication-tokens, blueocean-commons, bootstrap5-api, branch-api, checks-api, cloudbees-bitbucket-branch-source, commons-compress-api, commons-text-api, credentials, echarts-api, email-ext, font-awesome-api, git, git-client, git-parameter, github, github-api, github-branch-source, gradle, htmlpublisher, ionicons-api, maven-plugin, mercurial, metrics, nodejs, pipeline-graph-analysis, pipeline-model-api, pipeline-model-definition, pipeline-model-extensions, pipeline-rest-api, pipeline-utility-steps, plugin-util-api, popper2-api, prism-api, publish-over, publish-over-ssh, role-strategy, scm-api, ssh-slaves, subversion, timestamper, token-macro, workflow-basic-steps) |
| commons-text-api | – | 1.15.0-218.va_61573470393 (new, for blueocean-commons, bootstrap5-api, checks-api, credentials, echarts-api, email-ext, font-awesome-api, pipeline-model-api, pipeline-utility-steps, plugin-util-api, popper2-api, prism-api, publish-over-ssh, token-macro) |
| conditional-buildstep | 1.3.6 | 1.5.0 |
| config-file-provider | 3.6.2 | 1015.v4567853b_8df9 |
| credentials | 2.1.19 | 1521.v1e4763284417 |
| credentials-binding | 1.18 | 728.v902a_273b_8947 |
| display-url-api | 2.3.0 | 2.226.vff1391f4a_9c4 |
| docker-commons | 1.14 | 477.v289085a_b_6896 |
| docker-workflow | 1.21 | 653.v2f2c08eff0ec |
| durable-task | 1.30 | 686.v80ff80875b_82 |
| echarts-api | – | 6.1.0-1321.v86c4c5114494 (new, for junit) |
| eddsa-api | – | 0.3.0.1-29.v67e9a_1c969b_b_ (new, for mina-sshd-api-common, subversion, trilead-api) |
| email-ext | 2.65 | 2038.v7b_8817a_499d9 |
| external-monitor-job | 1.7.1 | 223.vb_fddcf42c9b_3 |
| favorite | 2.3.2 | 2.275.v84e8229f6164 |
| font-awesome-api | – | 7.3.1-1013.v0835a_879ec6d (new, for bootstrap5-api, echarts-api, prism-api) |
| git | 3.9.4 | 5.11.0 |
| git-client | 2.7.7.1 | 6.7.1 |
| git-parameter | 0.9.10 | 462.463.v496a_59f698e5 |
| git-server | 1.7 | 137.ve0060b_432302 |
| github | 1.30.0 | 1.47.0 |
| github-api | 1.95 | 1.330-492.v3941a_032db_2a_ |
| github-branch-source | 2.4.2 | 1988.v87ea_66346560 |
| gradle | 1.34 | 2.22.1283.v53b_41fe4cb_d9 |
| gson-api | – | 2.15.0-212.v085f60a_8093b_ (new, for git-client, trilead-api) |
| handlebars | 1.1.1 | 1.1.1 |
| handy-uri-templates-2-api | 2.1.8-1.0 | 2.1.8-38.vcea_5d521d5f3 |
| htmlpublisher | 1.21 | 429 |
| instance-identity | – | 203.v15e81a_1b_7a_38 (new, for git-server, github, jquery-detached, mailer, pipeline-model-declarative-agent, pubsub-light, sshd) |
| ionicons-api | – | 94.vcc3065403257 (new, for branch-api, cloudbees-folder, config-file-provider, credentials, favorite, git, github-branch-source, junit, matrix-auth, matrix-project, metrics, pipeline-model-definition, role-strategy, scm-api, workflow-cps, workflow-job, workflow-multibranch) |
| jackson-annotations2-api | – | 2.23-28.v3db_d0f5f2387 (new, for jackson2-api, jackson3-api) |
| jackson2-api | 2.9.9.1 | 2.22.4-449.v4ee9f4ec4123 |
| jackson3-api | – | 3.3.0-106.v7fce5d2b_e547 (new, for echarts-api, junit, pipeline-utility-steps) |
| jakarta-activation-api | – | 2.1.4-1 (new, for jackson2-api, jakarta-mail-api, jakarta-xml-bind-api) |
| jakarta-mail-api | – | 2.1.5-1 (new, for email-ext, mailer, workflow-basic-steps) |
| jakarta-xml-bind-api | – | 4.0.9-19.v2b_a_5b_44d9a_1c (new, for jackson2-api) |
| javadoc | 1.6 | 412.vfb_3b_0b_829063 |
| javax-activation-api | – | 1.2.0-8 (new, for ant, antisamy-markup-formatter, apache-httpcomponents-client-4-api, authentication-tokens, blueocean-commons, blueocean-core-js, blueocean-dashboard, blueocean-git-pipeline, blueocean-github-pipeline, blueocean-jwt, blueocean-pipeline-api-impl, blueocean-pipeline-scm-api, blueocean-rest, blueocean-rest-impl, blueocean-web, bouncycastle-api, caffeine-api, cloudbees-folder, commons-lang3-api, commons-text-api, conditional-buildstep, credentials-binding, docker-commons, durable-task, external-monitor-job, favorite, git-parameter, git-server, github-api, gradle, handy-uri-templates-2-api, htmlpublisher, jackson2-api, javadoc, javax-mail-api, jaxb, jenkins-design-language, jjwt-api, jquery, jquery-detached, jsch, jsoup, localization-support, localization-zh-cn, lockable-resources, mapdb-api, matrix-auth, matrix-project, mercurial, mina-sshd-api-common, mina-sshd-api-core, nodejs, okhttp-api, pam-auth, pipeline-build-step, pipeline-github-lib, pipeline-graph-analysis, pipeline-input-step, pipeline-milestone-step, pipeline-model-declarative-agent, pipeline-rest-api, pipeline-stage-view, pipeline-utility-steps, plain-credentials, publish-over, publish-over-ssh, pubsub-light, resource-disposer, role-strategy, run-condition, sse-gateway, sshd, structs, token-macro, trilead-api, variant, workflow-aggregator, workflow-cps-global-lib, workflow-multibranch, workflow-scm-step, workflow-step-api, ws-cleanup) |
| javax-mail-api | – | 1.6.2-11 (new, for ant, antisamy-markup-formatter, apache-httpcomponents-client-4-api, authentication-tokens, blueocean-commons, blueocean-core-js, blueocean-dashboard, blueocean-git-pipeline, blueocean-github-pipeline, blueocean-jwt, blueocean-pipeline-api-impl, blueocean-pipeline-scm-api, blueocean-rest, blueocean-rest-impl, blueocean-web, bouncycastle-api, caffeine-api, cloudbees-folder, commons-lang3-api, commons-text-api, conditional-buildstep, credentials-binding, docker-commons, durable-task, external-monitor-job, favorite, git-parameter, git-server, github-api, gradle, handy-uri-templates-2-api, htmlpublisher, jackson2-api, javadoc, jenkins-design-language, jjwt-api, jquery, jquery-detached, jsch, jsoup, localization-support, localization-zh-cn, lockable-resources, mapdb-api, matrix-auth, matrix-project, mercurial, mina-sshd-api-common, mina-sshd-api-core, nodejs, okhttp-api, pam-auth, pipeline-build-step, pipeline-github-lib, pipeline-graph-analysis, pipeline-input-step, pipeline-milestone-step, pipeline-model-declarative-agent, pipeline-rest-api, pipeline-stage-view, pipeline-utility-steps, plain-credentials, publish-over, publish-over-ssh, pubsub-light, resource-disposer, role-strategy, run-condition, sse-gateway, sshd, structs, token-macro, trilead-api, variant, workflow-aggregator, workflow-cps-global-lib, workflow-multibranch, workflow-scm-step, workflow-step-api, ws-cleanup) |
| jaxb | 2.3.0 | 2.3.9-143.v5979df3304e6 |
| jdk-tool | – | 105.v6cc391d48d4c (new, for jquery, jquery-detached, jsoup, pipeline-model-declarative-agent, publish-over) |
| jenkins-design-language | – | 1.27.26 (new, for blueocean-core-js, blueocean-web) |
| jjwt-api | – | 0.13.0-141.vd58b_a_9592b_6c (new, for github-api, github-branch-source) |
| joda-time-api | – | 2.15.1-211.ve499f52b_da_33 (new, for handy-uri-templates-2-api, pipeline-model-api) |
| jquery | 1.12.4-1 | 1.12.4-92.v6a_fca_7ffa_079 |
| jquery-detached | 1.2.1 | 1.2.1 |
| jquery3-api | – | 3.7.1-687.v68d468e40b_30 (new, for echarts-api, git-parameter) |
| jsch | 0.1.55.1 | 0.2.16-95.v3eecb_55fa_b_78 |
| json-api | – | 20260814-226.v20f9685d642c (new, for jackson2-api) |
| json-path-api | – | 3.0.0-236.v4298487c9d01 (new, for build-timeout, token-macro) |
| jsoup | 1.10.3 | 1.24.1-112.va_e71e68b_60f9 |
| junit | 1.27 | 1458.1460.vd53b_087eeb_2c |
| ldap | 1.25 | 825.v2fca_37dd5b_cb_ |
| localization-support | – | 1.41.v186a_c1569458 (new, for localization-zh-cn) |
| localization-zh-cn | 0.0.15 | 371.v23851f835d6b_ |
| lockable-resources | 2.7 | 1612.ve6a_40d240718 |
| mailer | 1.23 | 534.v1b_36f5864073 |
| mapdb-api | 1.0.9.0 | 1.0.9-44.va_1e1310c9118 |
| matrix-auth | 2.3 | 3.3 |
| matrix-project | 1.14.1 | 954.v656d2cf610c4 |
| maven-plugin | 3.6.1 | 3.28 |
| mercurial | 2.6 | 1337.vea_68390dca_5b_ |
| metrics | 4.0.2.6 | 4.2.37-494.v06f9a_939d33a_ |
| mina-sshd-api-common | – | 2.20.1-199.v8ce76b_c93542 (new, for git-client, mina-sshd-api-core, sshd, subversion) |
| mina-sshd-api-core | – | 2.20.1-199.v8ce76b_c93542 (new, for git-client, sshd, subversion) |
| momentjs | 1.1 | 1.1.1 |
| nodejs | 1.3.4 | 1.6.6 |
| okhttp-api | – | 5.5.0-242.v1482d48d3ea_3 (new, for github, github-api, github-branch-source, gradle) |
| oss-symbols-api | – | 477.v7197b_eb_3d8b_8 (new, for javadoc, maven-plugin) |
| pam-auth | 1.4.1 | 1.12 |
| parameterized-trigger | 2.36 | 893.va_383a_9b_a_4c11 |
| pipeline-build-step | 2.7 | 605.v00486e8f4b_3e |
| pipeline-github-lib | 1.0 | 65.v203688e7727e |
| pipeline-graph-analysis | 1.9 | 254.v0f63a_a_447dca_ |
| pipeline-groovy-lib | – | 822.vc95f70dea_db_7 (new, for pipeline-github-lib, pipeline-model-definition, subversion, workflow-aggregator, workflow-cps-global-lib) |
| pipeline-input-step | 2.9 | 568.v0c9db_2652741 |
| pipeline-milestone-step | 1.3.2 | 152.v6e22b_8cfc66c |
| pipeline-model-api | 1.2.7 | 2.2293.v6e7193cec599 |
| pipeline-model-declarative-agent | 1.1.1 | 1.1.1 |
| pipeline-model-definition | 1.2.7 | 2.2293.v6e7193cec599 |
| pipeline-model-extensions | 1.2.7 | 2.2293.v6e7193cec599 |
| pipeline-rest-api | 2.19 | 2.41 |
| pipeline-stage-step | 2.4 | 345.va_96187909426 |
| pipeline-stage-tags-metadata | 1.2.7 | 2.2293.v6e7193cec599 |
| pipeline-stage-view | 2.19 | 2.41 |
| pipeline-utility-steps | 2.0.2 | 3.810.va_7672d206740 |
| plain-credentials | 1.6 | 199.v9f8e1f741799 |
| plugin-util-api | – | 7.1403.vd380b_c42e90c (new, for checks-api, echarts-api, font-awesome-api, junit, prism-api) |
| popper2-api | – | 2.11.6-5 (new, for bootstrap5-api) |
| prism-api | – | 1.30.0-830.v51e96b_cd8df4 (new, for junit) |
| publish-over | 0.22 | 242.vf56f6892cb_b_a_ |
| publish-over-ssh | 1.20.1 | 409.v73ca_23a_5b_48e |
| pubsub-light | 1.12 | 1.19 |
| resource-disposer | 0.14 | 0.25 |
| role-strategy | 2.16 | 933.veec76415202f |
| run-condition | 1.2 | 276.v97298f3a_cd51 |
| scm-api | 2.4.1 | 732.v830c71a_cfed3 |
| script-security | 1.71 | 1436.1438.v3dc5ef7d16f2 |
| snakeyaml-api | – | 2.7-152.vc672728cf536 (new, for jackson2-api, pipeline-utility-steps) |
| snakeyaml-engine-api | – | 3.2-18.v885ed7ff698f (new, for jackson3-api) |
| sse-gateway | 1.19 | 1.29 |
| ssh-agent | 1.20 | 433.v9e73d67c3f74 |
| ssh-credentials | 1.14 | 372.va_250881b_08cd |
| ssh-slaves | 1.26 | 3.1097.v868116049892 |
| sshd | – | 3.384.vc89b_5e138cf9 (new, for antisamy-markup-formatter, authentication-tokens, blueocean-commons, blueocean-core-js, blueocean-dashboard, blueocean-git-pipeline, blueocean-github-pipeline, blueocean-jwt, blueocean-pipeline-api-impl, blueocean-pipeline-scm-api, blueocean-rest, blueocean-rest-impl, blueocean-web, docker-commons, external-monitor-job, git-server, jackson2-api, jenkins-design-language, jquery, jquery-detached, jsoup, localization-zh-cn, matrix-auth, pipeline-model-declarative-agent, publish-over, publish-over-ssh, pubsub-light, run-condition, sse-gateway) |
| structs | 1.19 | 362.va_b_695ef4fdf9 |
| subversion | 2.11.1 | 1351.v86fb_1d6b_e10e |
| timestamper | 1.8.10 | 1.30 |
| token-macro | 2.6 | 477.vd4f0dc3cb_cf1 |
| trilead-api | – | 2.284.v1974ea_324382 (new, for authentication-tokens, git-client, jquery, jquery-detached, jsch, jsoup, localization-zh-cn, pipeline-model-declarative-agent, publish-over, ssh-credentials, ssh-slaves, subversion) |
| variant | 1.3 | 70.va_d9f17f859e0 |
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

</details>

---
This report is a plan, not a guarantee: plugins that break on an API change only show it when they are started. Run `jenkins-upgrade dry-run` to start your plugin set on the target version in a throwaway container. If you would rather not do the upgrade alone, keelinfra does Jenkins upgrade checks and upgrades: https://keelinfra.io/jenkins/pricing/
