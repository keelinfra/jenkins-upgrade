# Jenkins upgrade plan: 2.387.3 → 2.580.3

Source: results/2.387.3-top300/plugins-2.387.3.txt · generated 2026-11-30 15:48 UTC by jenkins-upgrade dev

**2 core upgrades**, 342 plugins: 283 to upgrade, 42 new dependencies; 52 with security warnings today, 4 still with warnings after the upgrade, 36 deprecated.

Jenkins 2.387.3 runs on Java 11, 17; Jenkins 2.580.3 runs on Java 21, 25.

## Security warnings for the running core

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

1. **On 2.387.3, update plugins** (0 changes). Back up `$JENKINS_HOME` first.
2. **Run the controller and every agent on Java 17**, upgrade Jenkins to **2.541.3**, start it, then update plugins (324 changes).
3. **Run the controller and every agent on Java 21**, upgrade Jenkins to **2.580.3**, start it, then update plugins (40 changes).

No Java version runs both the current and the target core, so the upgrade stops at the last release of each Java generation on the way.

## Needs a decision

| Plugin | Now | After | Why |
|---|---|---|---|
| Parameterized-Remote-Trigger | 3.2.0 | 3.2.3 | [SECURITY-3768](https://www.jenkins.io/security/advisory/2026-08-05/#SECURITY-3768) **no fix yet**<br>[SECURITY-3800](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3800) **no fix yet** |
| active-directory | 2.35 | 2.971.v653d8b_6e5548 | [SECURITY-3659](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3659) fixed by the upgrade<br>[SECURITY-3651](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3651) fixed by the upgrade |
| allure-jenkins-plugin | 2.32.0 | 3.0.0 | [SECURITY-3645](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3645) fixed by the upgrade |
| atlassian-bitbucket-server-integration | 3.4.2 | 6.0.2 | [SECURITY-3434](https://www.jenkins.io/security/advisory/2025-01-22/#SECURITY-3434) fixed by the upgrade<br>[SECURITY-3778](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3778) fixed by the upgrade |
| authorize-project | 1.7.1 | 534.v2f208c45e11c | [SECURITY-3010](https://www.jenkins.io/security/advisory/2024-11-13/#SECURITY-3010) fixed by the upgrade |
| blueocean | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean) |
| blueocean-bitbucket-pipeline | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-bitbucket-pipeline) |
| blueocean-commons | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-commons) |
| blueocean-config | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-config) |
| blueocean-core-js | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-core-js) |
| blueocean-dashboard | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-dashboard) |
| blueocean-events | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-events) |
| blueocean-git-pipeline | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-git-pipeline) |
| blueocean-github-pipeline | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-github-pipeline) |
| blueocean-i18n | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-i18n) |
| blueocean-jira | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-jira) |
| blueocean-jwt | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-jwt) |
| blueocean-personalization | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-personalization) |
| blueocean-pipeline-api-impl | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-pipeline-api-impl) |
| blueocean-pipeline-editor | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-pipeline-editor) |
| blueocean-pipeline-scm-api | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-pipeline-scm-api) |
| blueocean-rest | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-rest) |
| blueocean-rest-impl | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-rest-impl) |
| blueocean-web | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-web) |
| bootstrap4-api | 4.6.0-6 | 4.6.0-6 | [deprecated](https://plugins.jenkins.io/bootstrap4-api) |
| build-monitor-plugin | 1.14-744.v35fd6fa_a_26b_2 | 1176.vfd8241782a_0a_ | [SECURITY-3280](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3280) fixed by the upgrade |
| cloudbees-bitbucket-branch-source | 856.v04c46c86f911 | 937.4.0 | [SECURITY-3300](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3300) fixed by the upgrade<br>[SECURITY-3363](https://www.jenkins.io/security/advisory/2024-06-26/#SECURITY-3363) fixed by the upgrade |
| cobertura | 1.17 | 1.17 | [deprecated](https://plugins.jenkins.io/cobertura) |
| code-coverage-api | 4.99.0 | 4.99.0 | [deprecated](https://plugins.jenkins.io/code-coverage-api) |
| configuration-as-code | 1700.v6f448841296e | 2151.va_012b_08f3cc4 | [SECURITY-4429](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4429) fixed by the upgrade |
| coverage | 1.10.0 | 4.3648.v5e77ec1a_a_664 | [SECURITY-3611](https://www.jenkins.io/security/advisory/2025-12-10/#SECURITY-3611) fixed by the upgrade<br>[SECURITY-4118](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-4118) fixed by the upgrade |
| credentials | 1319.v7eb_51b_3a_c97b_ | 1521.v1e4763284417 | [SECURITY-3373](https://www.jenkins.io/security/advisory/2024-10-02/#SECURITY-3373) fixed by the upgrade |
| credentials-binding | 642.v737c34dea_6c2 | 728.v902a_273b_8947 | [SECURITY-3499](https://www.jenkins.io/security/advisory/2025-07-09/#SECURITY-3499) fixed by the upgrade<br>[SECURITY-3672](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3672) fixed by the upgrade<br>[SECURITY-3790](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3790) fixed by the upgrade |
| dependency-check-jenkins-plugin | 5.5.0 | 5.6.5 | [SECURITY-3992](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3992) fixed by the upgrade |
| docker-build-step | 2.12 | 2.14 | [SECURITY-3200](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3200) fixed by the upgrade |
| email-ext | 2.105 | 2038.v7b_8817a_499d9 | [SECURITY-3705](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3705) fixed by the upgrade |
| extended-choice-parameter | 382.v5697b_32134e8 | 388.ve7b_d0b_920e10 | [SECURITY-1350](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-1350) **no fix yet**<br>[SECURITY-1351](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-1351) **no fix yet**<br>[SECURITY-2232](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-2232) **no fix yet**<br>[SECURITY-2617-extended-choice-parameter](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) **no fix yet**<br>[deprecated](https://github.com/jenkinsci/extended-choice-parameter-plugin?tab=readme-ov-file#end-of-life) |
| extensible-choice-parameter | 1.8.1 | 255.vfa_41f46828ef | [SECURITY-3583](https://www.jenkins.io/security/advisory/2025-10-29/#SECURITY-3583) fixed by the upgrade |
| file-parameters | 339.v4b_cc83e11455 | 433.va_0b_80359d54d | [SECURITY-4093](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4093) fixed by the upgrade |
| git-client | 4.6.0 | 6.7.1 | [SECURITY-3590](https://www.jenkins.io/security/advisory/2025-09-03/#SECURITY-3590) fixed by the upgrade<br>[SECURITY-3614](https://www.jenkins.io/security/advisory/2025-12-10/#SECURITY-3614) fixed by the upgrade<br>[SECURITY-3723](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3723) fixed by the upgrade |
| git-parameter | 0.9.19 | 462.463.v496a_59f698e5 | [SECURITY-3419](https://www.jenkins.io/security/advisory/2025-07-09/#SECURITY-3419) fixed by the upgrade<br>[SECURITY-3745](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3745) fixed by the upgrade |
| github | 1.37.3.1 | 1.47.0 | [SECURITY-3704](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3704) fixed by the upgrade |
| github-branch-source | 1771.v59b_6a_fa_1b_89e | 1988.v87ea_66346560 | [SECURITY-3702](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3702) fixed by the upgrade<br>[SECURITY-3808](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3808) fixed by the upgrade |
| github-pullrequest | 0.6.1 | 0.7.5 | [SECURITY-3776](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3776) fixed by the upgrade |
| gitlab-plugin | 1.7.18 | 1.2169.v80265e3a_2f4d | [SECURITY-3260](https://www.jenkins.io/security/advisory/2025-01-22/#SECURITY-3260) fixed by the upgrade<br>[SECURITY-4097](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4097) fixed by the upgrade<br>[SECURITY-3851](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3851) fixed by the upgrade |
| gradle | 2.12.0.1 | 2.22.1283.v53b_41fe4cb_d9 | [SECURITY-4028](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-4028) fixed by the upgrade<br>[SECURITY-4075](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4075) fixed by the upgrade |
| greenballs | 1.15.1 | 1.15.1 | [deprecated](https://github.com/jenkins-infra/update-center2/pull/735) |
| hashicorp-vault-plugin | 371.v884a_4dd60fb_6 | 384.vda_86ec66c537 | [SECURITY-3045](https://www.jenkins.io/security/advisory/2025-12-10/#SECURITY-3045) fixed by the upgrade |
| htmlpublisher | 1.36 | 429 | [SECURITY-3547](https://www.jenkins.io/security/advisory/2025-07-09/#SECURITY-3547) fixed by the upgrade<br>[SECURITY-3706](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3706) fixed by the upgrade |
| icon-shim | 3.0.0 | 3.0.0 | [deprecated](https://plugins.jenkins.io/icon-shim) |
| ivy | 2.5 | 609.v66779e68503d | [SECURITY-2924](https://www.jenkins.io/security/advisory/2023-09-06/#SECURITY-2924) fixed by the upgrade<br>[SECURITY-3093](https://www.jenkins.io/security/advisory/2023-09-06/#SECURITY-3093) fixed by the upgrade |
| jacoco | 3.3.4 | 3.3.7 | [deprecated](https://plugins.jenkins.io/jacoco) |
| jakarta-mail-api | 2.1.3-1 | 2.1.5-1 | [SECURITY-3617](https://www.jenkins.io/security/advisory/2025-09-03/#SECURITY-3617) fixed by the upgrade |
| jenkins-design-language | 1.27.5.1 | 1.27.26 | [deprecated](https://plugins.jenkins.io/jenkins-design-language) |
| jenkins-multijob-plugin | 630.v80676e0dc658 | 682.v4ed91b_52d621 | [SECURITY-3781](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3781) fixed by the upgrade<br>[SECURITY-3823-1](https://www.jenkins.io/security/advisory/2026-08-05/#SECURITY-3823%20(1)) fixed by the upgrade<br>[SECURITY-3823-2](https://www.jenkins.io/security/advisory/2026-08-05/#SECURITY-3823%20(2)) fixed by the upgrade<br>[deprecated](https://plugins.jenkins.io/jenkins-multijob-plugin) |
| job-import-plugin | 3.6 | 143.145.v48f9a_a_6ff384 | [SECURITY-3783](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3783) fixed by the upgrade |
| jobConfigHistory | 1283.veb_dfb_00b_5ec0 | 1380.v762185b_9a_793 | [SECURITY-3742](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3742) fixed by the upgrade<br>[SECURITY-4098](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4098) fixed by the upgrade |
| jquery-detached | 1.2.1 | 1.2.1 | [deprecated](https://plugins.jenkins.io/jquery-detached) |
| ldap | 725.v3cb_b_711b_1a_ef | 825.v2fca_37dd5b_cb_ | [SECURITY-3654](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3654) fixed by the upgrade<br>[SECURITY-3678](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3678) fixed by the upgrade |
| matrix-auth | 3.2.2 | 3.3 | [SECURITY-3676](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3676) fixed by the upgrade |
| matrix-project | 818.v7eb_e657db_924 | 954.v656d2cf610c4 | [SECURITY-3289](https://www.jenkins.io/security/advisory/2024-01-24/#SECURITY-3289) fixed by the upgrade |
| multiple-scms | 0.8 | 0.8 | [deprecated](https://plugins.jenkins.io/multiple-scms) |
| nested-view | 1.33 | 263.v4ce2f3c58778 | [SECURITY-4284](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4284) **no fix yet** |
| oic-auth | 4.290.v6f5e8da_e98b_2 | 4.737.vb_3d1a_0e7cf0b_ | [SECURITY-3441-1](https://www.jenkins.io/security/advisory/2024-10-02/#SECURITY-3441%20(1)) fixed by the upgrade<br>[SECURITY-3441-2](https://www.jenkins.io/security/advisory/2024-10-02/#SECURITY-3441%20(2)) fixed by the upgrade<br>[SECURITY-3473](https://www.jenkins.io/security/advisory/2024-11-13/#SECURITY-3473) fixed by the upgrade<br>[SECURITY-3461](https://www.jenkins.io/security/advisory/2025-01-22/#SECURITY-3461) fixed by the upgrade |
| performance | 951.v5600a_c6422ed | 1025.ve64297f8ccb_c | [SECURITY-4026](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4026) fixed by the upgrade<br>[SECURITY-4285](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4285) fixed by the upgrade |
| pipeline-build-step | 540.vb_e8849e1a_b_d8 | 605.v00486e8f4b_3e | [SECURITY-3870](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3870) fixed by the upgrade |
| pipeline-groovy-lib | 689.veec561a_dee13 | 822.vc95f70dea_db_7 | [SECURITY-3727](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3727) fixed by the upgrade<br>[SECURITY-3815](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3815) fixed by the upgrade<br>[SECURITY-3796](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3796) fixed by the upgrade |
| pipeline-model-declarative-agent | 1.1.1 | 1.1.1 | [deprecated](https://plugins.jenkins.io/pipeline-model-declarative-agent) |
| pipeline-model-definition | 2.2150.v4cfd8916915c | 2.2293.v6e7193cec599 | [SECURITY-3361](https://www.jenkins.io/security/advisory/2024-11-13/#SECURITY-3361) fixed by the upgrade |
| plain-credentials | 182.v468b_97b_9dcb_8 | 199.v9f8e1f741799 | [SECURITY-2495](https://www.jenkins.io/security/advisory/2024-06-26/#SECURITY-2495) fixed by the upgrade |
| popper-api | 1.16.1-3 | 1.16.1-3 | [deprecated](https://plugins.jenkins.io/popper-api) |
| popper2-api | 2.11.6-5 | 2.11.6-5 | [deprecated](https://plugins.jenkins.io/popper2-api) |
| python | 1.3 | 1.3 | [deprecated](https://plugins.jenkins.io/python) |
| robot | 3.5.2 | 6.4.0 | [SECURITY-3971](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3971) fixed by the upgrade |
| saml | 4.429.v9a_781a_61f1da_ | 4.623.v7875d61cd9f5 | [SECURITY-3613](https://www.jenkins.io/security/advisory/2025-10-29/#SECURITY-3613) fixed by the upgrade<br>[SECURITY-4065](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4065) fixed by the upgrade |
| script-security | 1369.v9b_98a_4e95b_2d | 1436.1438.v3dc5ef7d16f2 | [SECURITY-3662](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3662) fixed by the upgrade<br>[SECURITY-3792](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3792) fixed by the upgrade<br>[SECURITY-3793](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3793) fixed by the upgrade<br>[SECURITY-3986](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3986) fixed by the upgrade<br>[SECURITY-3897](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3897) fixed by the upgrade<br>[SECURITY-3923](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3923) fixed by the upgrade<br>[SECURITY-3925-1](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3925%20(1)) fixed by the upgrade<br>[SECURITY-3925-2](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3925%20(2)) fixed by the upgrade<br>[SECURITY-3929](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3929) fixed by the upgrade<br>[SECURITY-3931](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3931) fixed by the upgrade<br>[SECURITY-3932](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3932) fixed by the upgrade<br>[SECURITY-3977](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3977) fixed by the upgrade<br>[SECURITY-4278](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4278) fixed by the upgrade |
| sonar | 2.17.2 | 2.19.1 | [SECURITY-3989](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3989) fixed by the upgrade |
| ssh | 2.6.1 | 159.v496ca_25e5e82 | [SECURITY-2093](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2093) **no fix yet**<br>[SECURITY-2315](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2315) **no fix yet** |
| structs | 325.vcb_307d2a_2782 | 362.va_b_695ef4fdf9 | [SECURITY-3371](https://www.jenkins.io/security/advisory/2024-06-26/#SECURITY-3371) fixed by the upgrade |
| subversion | 1256.vee91953217b_6 | 1351.v86fb_1d6b_e10e | [SECURITY-4342](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4342) fixed by the upgrade |
| thinBackup | 1.18 | 2.1.5 | [SECURITY-4099](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4099) fixed by the upgrade |
| translation | 1.16 | 1.16 | [deprecated](https://github.com/jenkins-infra/update-center2/pull/719) |
| warnings-ng | 10.7.0 | 13.10461.v563d8a_cf6a_f8 | [SECURITY-3937](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3937) fixed by the upgrade<br>[SECURITY-4325](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4325) fixed by the upgrade |
| workflow-cps | 3837.v305192405b_c0 | 4403.4405.va_b_cdb_b_d0b_89f | [SECURITY-3362](https://www.jenkins.io/security/advisory/2024-11-13/#SECURITY-3362) fixed by the upgrade<br>[SECURITY-3677](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3677) fixed by the upgrade<br>[SECURITY-4152](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4152) fixed by the upgrade |
| workflow-cps-global-lib | 609.vd95673f149b_b | 636.v3d2c06d018a_6 | [deprecated](https://plugins.jenkins.io/workflow-cps-global-lib) |
| workflow-multibranch | 770.v1a_d0708dd1f6 | 842.v3a_b_59b_57b_e6e | [SECURITY-3729](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3729) fixed by the upgrade |

<details><summary>Every plugin</summary>

| Plugin | Now | After |
|---|---|---|
| Office-365-Connector | 4.20.2 | 5.4.0 |
| Parameterized-Remote-Trigger | 3.2.0 | 3.2.3 |
| active-directory | 2.35 | 2.971.v653d8b_6e5548 |
| allure-jenkins-plugin | 2.32.0 | 3.0.0 |
| amazon-ecr | 1.114.vfd22430621f5 | 1.175.ve233e80e56fd |
| analysis-model-api | 11.15.0 | 14.21.0-1046.vb_feb_1256ee9f |
| ansible | 240.vc26740a_625c0 | 635.v34b_48e979c86 |
| ansicolor | 1.0.4 | 542.v03d235fee02d |
| ant | 497.v94e7d9fffa_b_9 | 536.vd42b_474b_74b_f |
| antisamy-markup-formatter | 162.v0e6ec0fcfcf6 | 173.v680e3a_b_69ff3 |
| apache-httpcomponents-client-4-api | 4.5.14-208.v438351942757 | 4.5.14-269.vfa_2321039a_83 |
| apache-httpcomponents-client-5-api | 5.4-136.v5a_21779c63f8 | 5.6.5-210.vb_95c2c3fa_6c7 |
| artifactory | 4.0.8 | 4.0.8 |
| asm-api | – | 9.11.1-226.vff833a_e4c58e (new, for analysis-model-api, cvs, jacoco, jnr-posix-api, json-path-api, oic-auth, scm-api) |
| atlassian-bitbucket-server-integration | 3.4.2 | 6.0.2 |
| audit-trail | 361.v82cde86c784e | 472.vb_51e5934ec50 |
| auth-commons | – | 4.v3a_81b_3693e3d (new, for role-strategy) |
| authentication-tokens | 1.119.v50285141b_7e1 | 1.144.v5ff4a_5ec5c33 |
| authorize-project | 1.7.1 | 534.v2f208c45e11c |
| aws-credentials | 231.v08a_59f17d742 | 265.v8422a_f384cd9 |
| aws-java-sdk | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-api-gateway | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-autoscaling | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-cloudformation | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-cloudfront | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-cloudwatch | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-codebuild | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-codedeploy | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-ec2 | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-ecr | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-ecs | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-efs | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-elasticbeanstalk | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-elasticloadbalancingv2 | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-iam | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-kinesis | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-lambda | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-logs | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-minimal | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-organizations | – | 1.12.780-480.v4a_0819121a_9e (new, for aws-java-sdk) |
| aws-java-sdk-secretsmanager | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-sns | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-sqs | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-ssm | 1.12.606-418.vce5b_4cd017c6 | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk2-apigateway | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-cloudformation | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-cloudfront | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-codedeploy | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-core | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for aws-java-sdk2-apigateway, aws-java-sdk2-cloudformation, aws-java-sdk2-cloudfront, aws-java-sdk2-codedeploy, aws-java-sdk2-ec2, aws-java-sdk2-ecr, aws-java-sdk2-elasticbeanstalk, aws-java-sdk2-elasticloadbalancingv2, aws-java-sdk2-iam, aws-java-sdk2-lambda, aws-java-sdk2-netty-nio-client, aws-java-sdk2-organizations, aws-java-sdk2-s3, aws-java-sdk2-sns, ec2, pipeline-aws) |
| aws-java-sdk2-ec2 | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for aws-credentials, ec2, pipeline-aws) |
| aws-java-sdk2-ecr | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for amazon-ecr, pipeline-aws) |
| aws-java-sdk2-elasticbeanstalk | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-elasticloadbalancingv2 | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-iam | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-lambda | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-netty-nio-client | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-organizations | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-s3 | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-sns | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| azure-sdk | 174.va_89c1df897d2 | 299.v3996878fe83a_ |
| badge | 1.9.1 | 3.615.vb_ed967ca_b_e93 |
| basic-branch-build-strategies | 81.v05e333931c7d | 317.v85b_331d6cc42 |
| bitbucket | 223.vd12f2bca5430 | 322.v882c6a_b_82c52 |
| blueocean | 1.27.5.1 | 1.27.26 |
| blueocean-autofavorite | 1.2.5 | 1.2.5 |
| blueocean-bitbucket-pipeline | 1.27.5.1 | 1.27.26 |
| blueocean-commons | 1.27.5.1 | 1.27.26 |
| blueocean-config | 1.27.5.1 | 1.27.26 |
| blueocean-core-js | 1.27.5.1 | 1.27.26 |
| blueocean-dashboard | 1.27.5.1 | 1.27.26 |
| blueocean-display-url | 2.4.3 | 2.4.4 |
| blueocean-events | 1.27.5.1 | 1.27.26 |
| blueocean-git-pipeline | 1.27.5.1 | 1.27.26 |
| blueocean-github-pipeline | 1.27.5.1 | 1.27.26 |
| blueocean-i18n | 1.27.5.1 | 1.27.26 |
| blueocean-jira | 1.27.5.1 | 1.27.26 |
| blueocean-jwt | 1.27.5.1 | 1.27.26 |
| blueocean-personalization | 1.27.5.1 | 1.27.26 |
| blueocean-pipeline-api-impl | 1.27.5.1 | 1.27.26 |
| blueocean-pipeline-editor | 1.27.5.1 | 1.27.26 |
| blueocean-pipeline-scm-api | 1.27.5.1 | 1.27.26 |
| blueocean-rest | 1.27.5.1 | 1.27.26 |
| blueocean-rest-impl | 1.27.5.1 | 1.27.26 |
| blueocean-web | 1.27.5.1 | 1.27.26 |
| bootstrap4-api | 4.6.0-6 | 4.6.0-6 |
| bootstrap5-api | 5.3.2-3 | 5.3.9-1156.va_4c7fef67c56 |
| bouncycastle-api | 2.30.1.78.1-248.ve27176eb_46cb_ | 2.30.1.86.2-310.v4655f6742752 |
| branch-api | 2.1128.v717130d4f816 | 2.1303.v9f3b_95dc329d |
| build-blocker-plugin | 1.7.9 | 177.ve433d85b_3fd7 |
| build-monitor-plugin | 1.14-744.v35fd6fa_a_26b_2 | 1176.vfd8241782a_0a_ |
| build-name-setter | 2.4.0 | 2.5.1 |
| build-pipeline-plugin | 2.0.2 | 2.2.0 |
| build-timeout | 1.31 | 1.41 |
| build-timestamp | 1.0.3 | 1.1.1 |
| build-token-root | 151.va_e52fe3215fc | 365.v717f8685a_09e |
| build-user-vars-plugin | 166.v52976843b_435 | 214.va_eed2ed849ca_ |
| build-with-parameters | 76.v9382db_f78962 | 124.v5669a_3d71b_e6 |
| built-on-column | 1.4 | 122.vf10eb_02ea_660 |
| caffeine-api | 3.1.8-133.v17b_1ff2e0599 | 3.3.1-214.v18eb_56b_34920 |
| checks-api | 2.0.2 | 441.v54e82638ca_71 |
| cloud-stats | 336.v788e4055508b_ | 423.v63f017a_f582c |
| cloudbees-bitbucket-branch-source | 856.v04c46c86f911 | 937.4.0 |
| cloudbees-disk-usage-simple | 205.v47f4ee8803d1 | 275.v56e74c9dd0d3 |
| cloudbees-folder | 6.858.v898218f3609d | 6.1107.v31f8955765c8 |
| cobertura | 1.17 | 1.17 |
| code-coverage-api | 4.99.0 | 4.99.0 |
| command-launcher | 107.v773860566e2e | 144.vb_6cb_566c6c04 |
| commons-collections4-api | – | 4.5.0-8.va_d5448ef9011 (new, for cloudbees-bitbucket-branch-source, cucumber-reports, jira) |
| commons-compress-api | 1.26.1-2 | 1.28.0-100.v784338f94806 |
| commons-httpclient3-api | 3.1-3 | 3.1-3 |
| commons-lang3-api | 3.17.0-84.vb_b_938040b_078 | 3.21.0-122.v6a_ea_4fd34049 |
| commons-text-api | 1.11.0-94.v3e1f4a_926e49 | 1.15.0-218.va_61573470393 |
| conditional-buildstep | 1.4.3 | 1.5.0 |
| config-file-provider | 959.vcff671a_4518b_ | 1015.v4567853b_8df9 |
| configuration-as-code | 1700.v6f448841296e | 2151.va_012b_08f3cc4 |
| copyartifact | 722.v0662a_9b_e22a_c | 805.v9d1393350780 |
| coverage | 1.10.0 | 4.3648.v5e77ec1a_a_664 |
| credentials | 1319.v7eb_51b_3a_c97b_ | 1521.v1e4763284417 |
| credentials-binding | 642.v737c34dea_6c2 | 728.v902a_273b_8947 |
| cucumber-reports | 5.8.3 | 5.12.1 |
| cvs | 469.v57a_96d4f6886 | 502.v02d5a_0c6b_9a_3 |
| dark-theme | 336.v02165cd8c2ee | 718.ve3a_e9f46de71 |
| dashboard-view | 2.495.v07e81500c3f2 | 2.569.v5ddb_c9b_a_7264 |
| data-tables-api | 1.13.6-5 | 2.3.8-1647.vb_492e141cc87 |
| dependency-check-jenkins-plugin | 5.5.0 | 5.6.5 |
| deploy | 1.16 | 329.vd9ec45431fb_e |
| description-setter | 1.10 | 264.v1957f215dcd5 |
| disk-usage | 1.0 | 581.vc0d1ca_994d05 |
| display-url-api | 2.204.vf6fddd8a_8b_e9 | 2.226.vff1391f4a_9c4 |
| docker-build-step | 2.12 | 2.14 |
| docker-commons | 445.v6b_646c962a_94 | 477.v289085a_b_6896 |
| docker-java-api | 3.4.0-94.v65ced49b_a_7d5 | 3.7.1-136.v5d70f77a_c3d6 |
| docker-plugin | 1.5 | 1337.v3ca_fd1b_b_25ef |
| docker-workflow | 580.vc0c340686b_54 | 653.v2f2c08eff0ec |
| dtkit-api | 3.0.2 | 3.0.3 |
| durable-task | 568.v8fb_5c57e8417 | 686.v80ff80875b_82 |
| ec2 | 1609.v53b_02a_b_9e52d | 2068.vd80935072db_b_ |
| echarts-api | 5.4.0-7 | 6.1.0-1321.v86c4c5114494 |
| eddsa-api | – | 0.3.0.1-29.v67e9a_1c969b_b_ (new, for atlassian-bitbucket-server-integration, mina-sshd-api-common, subversion, trilead-api) |
| email-ext | 2.105 | 2038.v7b_8817a_499d9 |
| emailext-template | 1.5 | 263.v2fe056038c08 |
| embeddable-build-status | 412.v09da_db_1dee68 | 666.vcb_0de9eb_43d8 |
| emoji-symbols-api | – | 17.0-57.v8d44b_9a_b_d5ea_ (new, for badge) |
| envinject | 2.919.v009a_a_1067cd0 | 2.941.v351a_20c0a_3ca_ |
| envinject-api | 1.199.v3ce31253ed13 | 1.241.vdd714803b_403 |
| extended-choice-parameter | 382.v5697b_32134e8 | 388.ve7b_d0b_920e10 |
| extended-read-permission | 53.v6499940139e5 | 92.v1b_f0c20b_75db_ |
| extensible-choice-parameter | 1.8.1 | 255.vfa_41f46828ef |
| external-monitor-job | 215.v2e88e894db_f8 | 223.vb_fddcf42c9b_3 |
| favorite | 2.4.3 | 2.275.v84e8229f6164 |
| file-operations | 131.v32b_e7824fe95 | 439.vdc9d3b_d74b_d9 |
| file-parameters | 339.v4b_cc83e11455 | 433.va_0b_80359d54d |
| folder-properties | 1.2.1 | 97.v0c61a_c452eb_b_ |
| font-awesome-api | 6.5.1-2 | 7.3.1-1013.v0835a_879ec6d |
| forensics-api | 2.3.0 | 4.1977.v0f55b_7ee93a_4 |
| generic-webhook-trigger | 2.0.1 | 2.5.0 |
| git | 5.2.1 | 5.11.0 |
| git-client | 4.6.0 | 6.7.1 |
| git-parameter | 0.9.19 | 462.463.v496a_59f698e5 |
| git-server | 126.v0d945d8d2b_39 | 137.ve0060b_432302 |
| github | 1.37.3.1 | 1.47.0 |
| github-api | 1.321-468.v6a_9f5f2d5a_7e | 1.330-492.v3941a_032db_2a_ |
| github-branch-source | 1771.v59b_6a_fa_1b_89e | 1988.v87ea_66346560 |
| github-oauth | 597.ve0c3480fcb_d0 | 685.v53b_070455063 |
| github-pullrequest | 0.6.1 | 0.7.5 |
| gitlab-api | 5.6.0-97.v6603a_83f8690 | 6.3.0-133.v302f2e9feb_85 |
| gitlab-branch-source | 692.va_ed303b_62eff | 750.v73c84b_04428f |
| gitlab-oauth | 1.19 | 1.31 |
| gitlab-plugin | 1.7.18 | 1.2169.v80265e3a_2f4d |
| google-oauth-plugin | 1.328.v6ea_0fb_df5f7b_ | 1.346.v712b_a_e0d1e60 |
| gradle | 2.12.0.1 | 2.22.1283.v53b_41fe4cb_d9 |
| greenballs | 1.15.1 | 1.15.1 |
| groovy | 457.v99900cb_85593 | 537.v741a_5a_f1b_581 |
| groovy-postbuild | 228.vcdb_cf7265066 | 335.vf10eb_c1b_5e14 |
| gson-api | – | 2.15.0-212.v085f60a_8093b_ (new, for Office-365-Connector, analysis-model-api, generic-webhook-trigger, git-client, google-oauth-plugin, performance, trilead-api, warnings-ng) |
| h2-api | 11.1.4.199-30.v1c64e772f3a_c | 11.1.4.199-36.vb_ee07e965744 |
| handy-uri-templates-2-api | 2.1.8-22.v77d5b_75e6953 | 2.1.8-38.vcea_5d521d5f3 |
| hashicorp-vault-plugin | 371.v884a_4dd60fb_6 | 384.vda_86ec66c537 |
| hidden-parameter | 138.v2a_c30d04e566 | 562.v8994966553fc |
| htmlpublisher | 1.36 | 429 |
| http_request | 1.18 | 1.659.v1b_9d9e942a_e6 |
| icon-shim | 3.0.0 | 3.0.0 |
| instance-identity | 201.vd2a_b_5a_468a_a_6 | 203.v15e81a_1b_7a_38 |
| ionicons-api | 74.v93d5eb_813d5f | 94.vcc3065403257 |
| ivy | 2.5 | 609.v66779e68503d |
| jackson-annotations2-api | – | 2.23-28.v3db_d0f5f2387 (new, for jackson2-api, jackson3-api) |
| jackson2-api | 2.15.3-363.v82c51b_de9f60 | 2.22.4-449.v4ee9f4ec4123 |
| jackson3-api | – | 3.3.0-106.v7fce5d2b_e547 (new, for analysis-model-api, coverage, data-tables-api, echarts-api, file-operations, forensics-api, junit, pipeline-graph-view, pipeline-utility-steps, theme-manager) |
| jacoco | 3.3.4 | 3.3.7 |
| jakarta-activation-api | 2.1.3-1 | 2.1.4-1 |
| jakarta-mail-api | 2.1.3-1 | 2.1.5-1 |
| jakarta-xml-bind-api | – | 4.0.9-19.v2b_a_5b_44d9a_1c (new, for gitlab-oauth, gitlab-plugin, jackson2-api, jersey3-api, jobConfigHistory) |
| javadoc | 243.vb_b_503b_b_45537 | 412.vfb_3b_0b_829063 |
| javax-activation-api | 1.2.0-7 | 1.2.0-8 |
| javax-mail-api | 1.6.2-10 | 1.6.2-11 |
| jaxb | 2.3.9-1 | 2.3.9-143.v5979df3304e6 |
| jdk-tool | 73.vddf737284550 | 105.v6cc391d48d4c |
| jenkins-design-language | 1.27.5.1 | 1.27.26 |
| jenkins-multijob-plugin | 630.v80676e0dc658 | 682.v4ed91b_52d621 |
| jersey2-api | 2.40-1 | 2.48-180.ve47b_264f849b_ |
| jersey3-api | – | 3.1.11-4.v77818819c2e1 (new, for gitlab-api, gitlab-plugin, jira) |
| jira | 3.12 | 3.23-e6d2843d355d |
| jjwt-api | 0.11.5-112.ve82dfb_224b_a_d | 0.13.0-141.vd58b_a_9592b_6c |
| jnr-posix-api | 3.1.19-1 | 3.2.9-234.vb_cc6781d9b_04 |
| job-dsl | 1.87 | 3752.vb_199526b_20c3 |
| job-import-plugin | 3.6 | 143.145.v48f9a_a_6ff384 |
| jobConfigHistory | 1283.veb_dfb_00b_5ec0 | 1380.v762185b_9a_793 |
| joda-time-api | – | 2.15.1-211.ve499f52b_da_33 (new, for aws-java-sdk-minimal, cucumber-reports, gitlab-plugin, handy-uri-templates-2-api, jira, pipeline-model-api) |
| jquery | 1.12.4-1 | 1.12.4-92.v6a_fca_7ffa_079 |
| jquery-detached | 1.2.1 | 1.2.1 |
| jquery3-api | 3.7.1-1 | 3.7.1-687.v68d468e40b_30 |
| jsch | 0.2.16-86.v42e010d9484b_ | 0.2.16-95.v3eecb_55fa_b_78 |
| json-api | – | 20260814-226.v20f9685d642c (new, for analysis-model-api, configuration-as-code, jackson2-api, jira, warnings-ng) |
| json-path-api | – | 3.0.0-236.v4298487c9d01 (new, for analysis-model-api, azure-sdk, build-timeout, generic-webhook-trigger, oic-auth, token-macro, warnings-ng) |
| jsoup | 1.10.3 | 1.24.1-112.va_e71e68b_60f9 |
| junit | 1265.v65b_14fa_f12f0 | 1458.1460.vd53b_087eeb_2c |
| kubernetes | 4007.v633279962016 | 4560.vc25b_83890c34 |
| kubernetes-cli | 1.12.0 | 1.375.v8001982544ba |
| kubernetes-client-api | 6.4.1-215.v2ed17097a_8e9 | 7.3.1-256.v788a_0b_787114 |
| kubernetes-credentials | 0.10.0 | 207.v492f58828b_ed |
| ldap | 725.v3cb_b_711b_1a_ef | 825.v2fca_37dd5b_cb_ |
| locale | 314.v22ce953dfe9e | 641.v84f22d75fd8b_ |
| localization-support | 1.2 | 1.41.v186a_c1569458 |
| localization-zh-cn | 371.v23851f835d6b_ | 371.v23851f835d6b_ |
| lockable-resources | 1245.vb_05f8a_4e28db_ | 1612.ve6a_40d240718 |
| log-parser | 2.3.4 | 3.0.9 |
| mailer | 470.vc91f60c5d8e2 | 534.v1b_36f5864073 |
| mapdb-api | 1.0.9-40.v58107308b_7a_7 | 1.0.9-44.va_1e1310c9118 |
| mask-passwords | 173.v6a_077a_291eb_5 | 220.v95819055b_265 |
| matrix-auth | 3.2.2 | 3.3 |
| matrix-project | 818.v7eb_e657db_924 | 954.v656d2cf610c4 |
| maven-plugin | 3.23 | 3.28 |
| mercurial | 1260.vdfb_723cdcc81 | 1337.vea_68390dca_5b_ |
| metrics | 4.2.21-451.vd51df8df52ec | 4.2.37-494.v06f9a_939d33a_ |
| mina-sshd-api-common | 2.12.1-101.v85b_e08b_780dd | 2.20.1-199.v8ce76b_c93542 |
| mina-sshd-api-core | 2.12.1-101.v85b_e08b_780dd | 2.20.1-199.v8ce76b_c93542 |
| mina-sshd-api-scp | – | 2.20.1-199.v8ce76b_c93542 (new, for ec2) |
| monitoring | 1.99.0 | 2.9.1 |
| msbuild | 1.31 | 1.47 |
| multiple-scms | 0.8 | 0.8 |
| naginator | 1.421.v85c11e2db_507 | 1.562.ve5f2cfb_04d45 |
| nested-view | 1.33 | 263.v4ce2f3c58778 |
| netty-api | – | 4.2.18.Final-34.v861b_21a_78c0f (new, for aws-java-sdk2-netty-nio-client, azure-sdk) |
| next-build-number | 1.8 | 66.v4b_4762172d53 |
| nimbus-jose-jwt-api | – | 10.11-15.v24b_c5b_fddeb_d (new, for configuration-as-code, oic-auth) |
| node-iterator-api | 55.v3b_77d4032326 | 72.vc90e81737df1 |
| nodejs | 1.6.1 | 1.6.6 |
| nodelabelparameter | 1.12.0 | 851.vd94e5048d321 |
| oauth-credentials | 0.653.v14cf2088e950 | 0.668.vb_431feb_d8a_4e |
| oic-auth | 4.290.v6f5e8da_e98b_2 | 4.737.vb_3d1a_0e7cf0b_ |
| okhttp-api | 4.11.0-172.vda_da_1feeb_c6e | 5.5.0-242.v1482d48d3ea_3 |
| oss-symbols-api | – | 477.v7197b_eb_3d8b_8 (new, for javadoc, maven-plugin, pipeline-maven-api) |
| pam-auth | 1.11 | 1.12 |
| parameter-separator | 87.va_1816d0b_39d1 | 334.v1fc0e534c71d |
| parameterized-scheduler | 262.v00f3d90585cc | 379.v95c73f233a_df |
| parameterized-trigger | 787.v665fcf2a_830b_ | 893.va_383a_9b_a_4c11 |
| performance | 951.v5600a_c6422ed | 1025.ve64297f8ccb_c |
| pipeline-aws | 1.43 | 767.v48d5c10b_1899 |
| pipeline-build-step | 540.vb_e8849e1a_b_d8 | 605.v00486e8f4b_3e |
| pipeline-github | 2.8-159.09e4403bc62f | 2.8-191.cb_1a_07f10b_a_f |
| pipeline-github-lib | 61.v629f2cc41d83 | 65.v203688e7727e |
| pipeline-graph-analysis | 216.vfd8b_ece330ca_ | 254.v0f63a_a_447dca_ |
| pipeline-graph-view | 205.vb_8e3a_b_51f12e | 1053.v9df19e6ceed2 |
| pipeline-groovy-lib | 689.veec561a_dee13 | 822.vc95f70dea_db_7 |
| pipeline-input-step | 477.v339683a_8d55e | 568.v0c9db_2652741 |
| pipeline-maven | 1381.v08b_63fa_30559 | 1760.v9a_a_e6dcb_0444 |
| pipeline-maven-api | 1381.v08b_63fa_30559 | 1760.v9a_a_e6dcb_0444 |
| pipeline-milestone-step | 119.vdfdc43fc3b_9a_ | 152.v6e22b_8cfc66c |
| pipeline-model-api | 2.2150.v4cfd8916915c | 2.2293.v6e7193cec599 |
| pipeline-model-declarative-agent | 1.1.1 | 1.1.1 |
| pipeline-model-definition | 2.2150.v4cfd8916915c | 2.2293.v6e7193cec599 |
| pipeline-model-extensions | 2.2150.v4cfd8916915c | 2.2293.v6e7193cec599 |
| pipeline-multibranch-defaults | 2.1 | 2.1 |
| pipeline-rest-api | 2.34 | 2.41 |
| pipeline-stage-step | 312.v8cd10304c27a_ | 345.va_96187909426 |
| pipeline-stage-tags-metadata | 2.2150.v4cfd8916915c | 2.2293.v6e7193cec599 |
| pipeline-stage-view | 2.34 | 2.41 |
| pipeline-utility-steps | 2.16.0 | 3.810.va_7672d206740 |
| plain-credentials | 182.v468b_97b_9dcb_8 | 199.v9f8e1f741799 |
| plugin-usage-plugin | 4.4 | 418.v308c3c863d25 |
| plugin-util-api | 3.8.0 | 7.1403.vd380b_c42e90c |
| popper-api | 1.16.1-3 | 1.16.1-3 |
| popper2-api | 2.11.6-5 | 2.11.6-5 |
| postbuild-task | 1.9 | 78.v24529f1f5cdb_ |
| postbuildscript | 3.2.0-460.va_fda_0fa_26720 | 3.4.1.821.v08352159216f |
| powershell | 2.1 | 185.v7a_026da_c54ee |
| prism-api | 1.29.0-8 | 1.30.0-830.v51e96b_cd8df4 |
| prometheus | 795.v995762102f28 | 873.v054598e6e84d |
| promoted-builds | 957.vf5b_cee587563 | 1029.v979cc7835e39 |
| publish-over | 0.22 | 242.vf56f6892cb_b_a_ |
| publish-over-ssh | 383.v4eb_4c44da_2dd | 409.v73ca_23a_5b_48e |
| pubsub-light | 1.18 | 1.19 |
| python | 1.3 | 1.3 |
| rebuild | 332.va_1ee476d8f6d | 344.v805899551b_13 |
| resource-disposer | 0.24 | 0.25 |
| robot | 3.5.2 | 6.4.0 |
| role-strategy | 689.v731678c3e0eb_ | 933.veec76415202f |
| run-condition | 1.7 | 276.v97298f3a_cd51 |
| saferestart | 0.7 | 131.v257b_a_e7d1116 |
| saml | 4.429.v9a_781a_61f1da_ | 4.623.v7875d61cd9f5 |
| scm-api | 676.v886669a_199a_a_ | 732.v830c71a_cfed3 |
| script-security | 1369.v9b_98a_4e95b_2d | 1436.1438.v3dc5ef7d16f2 |
| simple-theme-plugin | 160.vb_76454b_67900 | 230.v8b_fd91b_b_800c |
| slack | 684.v833089650554 | 857.v586f3c9318f2 |
| snakeyaml-api | 2.3-123.v13484c65210a_ | 2.7-152.vc672728cf536 |
| snakeyaml-engine-api | – | 3.2-18.v885ed7ff698f (new, for jackson3-api) |
| sonar | 2.17.2 | 2.19.1 |
| sse-gateway | 1.27 | 1.29 |
| ssh | 2.6.1 | 159.v496ca_25e5e82 |
| ssh-agent | 367.vf9076cd4ee21 | 433.v9e73d67c3f74 |
| ssh-credentials | 337.v395d2403ccd4 | 372.va_250881b_08cd |
| ssh-slaves | 2.948.vb_8050d697fec | 3.1097.v868116049892 |
| ssh-steps | 2.0.68.va_d21a_12a_6476 | 2.0.92.vb_a_0583935f9b_ |
| sshd | 3.322.v159e91f6a_550 | 3.384.vc89b_5e138cf9 |
| structs | 325.vcb_307d2a_2782 | 362.va_b_695ef4fdf9 |
| subversion | 1256.vee91953217b_6 | 1351.v86fb_1d6b_e10e |
| theme-manager | 211.vef2a_42c645a_b_ | 369.v7cc1d6d0b_601 |
| thinBackup | 1.18 | 2.1.5 |
| throttle-concurrents | 2.14 | 625.vc8b_e469e9a_b_c |
| timestamper | 1.27 | 1.30 |
| token-macro | 384.vf35b_f26814ec | 477.vd4f0dc3cb_cf1 |
| translation | 1.16 | 1.16 |
| trilead-api | 2.84.86.vf9c960e9b_458 | 2.284.v1974ea_324382 |
| uno-choice | 2.8.1 | 2.8.11 |
| validating-string-parameter | 183.v3748e79b_9737 | 345.v0f4330488a_f6 |
| variant | 60.v7290fc0eb_b_cd | 70.va_d9f17f859e0 |
| view-job-filters | 377.v66f4b_796e5fa_ | 408.vb_ca_5e798e5b_5 |
| warnings-ng | 10.7.0 | 13.10461.v563d8a_cf6a_f8 |
| woodstox-core-api | – | 7.3.0-16.v017f30ed004c (new, for jackson2-api, jackson3-api) |
| workflow-aggregator | 600.vb_57cdd26fdd7 | 608.v67378e9d3db_1 |
| workflow-api | 1291.v51fd2a_625da_7 | 1429.v7a_1b_efb_a_f7c5 |
| workflow-basic-steps | 1058.vcb_fc1e3a_21a_9 | 1129.v60e3c7e6654d |
| workflow-cps | 3837.v305192405b_c0 | 4403.4405.va_b_cdb_b_d0b_89f |
| workflow-cps-global-lib | 609.vd95673f149b_b | 636.v3d2c06d018a_6 |
| workflow-durable-task-step | 1331.vc8c2fed35334 | 1479.v56e587f413a_7 |
| workflow-job | 1326.ve643e00e9220 | 1624.ve973eb_34e031 |
| workflow-multibranch | 770.v1a_d0708dd1f6 | 842.v3a_b_59b_57b_e6e |
| workflow-scm-step | 427.v4ca_6512e7df1 | 487.v41313a_96b_65d |
| workflow-step-api | 639.v6eca_cd8c04a_a_ | 724.v538c2362b_dfb_ |
| workflow-support | 920.v59f71ce16f04 | 1035.v6a_23b_e298a_5d |
| ws-cleanup | 0.46 | 0.49 |
| xunit | 3.1.3 | 3.1.7 |

</details>

---
This report is a plan, not a guarantee: plugins that break on an API change only show it when they are started. Run `jenkins-upgrade dry-run` to start your plugin set on the target version in a throwaway container. If you would rather not do the upgrade alone, keelinfra does Jenkins upgrade checks and upgrades: https://keelinfra.io/jenkins/pricing/
