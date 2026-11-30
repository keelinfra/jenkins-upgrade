# Jenkins upgrade plan: 2.479.3 → 2.580.3

Source: results/2.479.3-top100/plugins-2.479.3.txt · generated 2026-11-30 15:58 UTC by jenkins-upgrade dev

**1 core upgrade**, 105 plugins: 52 to upgrade, 3 new dependencies; 8 with security warnings today.

Jenkins 2.479.3 runs on Java 17, 21; Jenkins 2.580.3 runs on Java 21, 25.

## Security warnings for the running core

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

1. **On 2.479.3, update plugins** (0 changes). Back up `$JENKINS_HOME` first.
2. **Run the controller and every agent on Java 21**, upgrade Jenkins to **2.580.3**, start it, then update plugins (55 changes).

## Needs a decision

| Plugin | Now | After | Why |
|---|---|---|---|
| git-client | 6.2.1 | 6.7.1 | [SECURITY-3614](https://www.jenkins.io/security/advisory/2025-12-10/#SECURITY-3614) fixed by the upgrade<br>[SECURITY-3723](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3723) fixed by the upgrade |
| github | 1.43.0 | 1.47.0 | [SECURITY-3704](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3704) fixed by the upgrade |
| github-branch-source | 1824.v046257273408 | 1988.v87ea_66346560 | [SECURITY-3702](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3702) fixed by the upgrade<br>[SECURITY-3808](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3808) fixed by the upgrade |
| gradle | 2.15 | 2.22.1283.v53b_41fe4cb_d9 | [SECURITY-4028](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-4028) fixed by the upgrade<br>[SECURITY-4075](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4075) fixed by the upgrade |
| ldap | 780.vcb_33c9a_e4332 | 825.v2fca_37dd5b_cb_ | [SECURITY-3654](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3654) fixed by the upgrade<br>[SECURITY-3678](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3678) fixed by the upgrade |
| pipeline-groovy-lib | 752.vdddedf804e72 | 822.vc95f70dea_db_7 | [SECURITY-3727](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3727) fixed by the upgrade<br>[SECURITY-3815](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3815) fixed by the upgrade<br>[SECURITY-3796](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3796) fixed by the upgrade |
| workflow-cps | 4183.v94b_6fd39da_c1 | 4403.4405.va_b_cdb_b_d0b_89f | [SECURITY-3677](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3677) fixed by the upgrade<br>[SECURITY-4152](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4152) fixed by the upgrade |
| workflow-multibranch | 811.vcd33d074c2a_0 | 842.v3a_b_59b_57b_e6e | [SECURITY-3729](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3729) fixed by the upgrade |

<details><summary>Every plugin</summary>

| Plugin | Now | After |
|---|---|---|
| ant | 536.vd42b_474b_74b_f | 536.vd42b_474b_74b_f |
| antisamy-markup-formatter | 173.v680e3a_b_69ff3 | 173.v680e3a_b_69ff3 |
| apache-httpcomponents-client-4-api | 4.5.14-269.vfa_2321039a_83 | 4.5.14-269.vfa_2321039a_83 |
| asm-api | 9.8-135.vb_2239d08ee90 | 9.11.1-226.vff833a_e4c58e |
| authentication-tokens | 1.144.v5ff4a_5ec5c33 | 1.144.v5ff4a_5ec5c33 |
| bootstrap5-api | 5.3.3-2 | 5.3.9-1156.va_4c7fef67c56 |
| bouncycastle-api | 2.30.1.86.2-310.v4655f6742752 | 2.30.1.86.2-310.v4655f6742752 |
| branch-api | 2.1229.ve86b_d02b_5e56 | 2.1303.v9f3b_95dc329d |
| build-timeout | 1.38 | 1.41 |
| caffeine-api | 3.3.1-214.v18eb_56b_34920 | 3.3.1-214.v18eb_56b_34920 |
| checks-api | 370.vb_61a_c57328f3 | 441.v54e82638ca_71 |
| cloudbees-folder | 6.1026.ve06dfa_cf31c3 | 6.1107.v31f8955765c8 |
| command-launcher | 144.vb_6cb_566c6c04 | 144.vb_6cb_566c6c04 |
| commons-lang3-api | 3.21.0-122.v6a_ea_4fd34049 | 3.21.0-122.v6a_ea_4fd34049 |
| commons-text-api | 1.15.0-218.va_61573470393 | 1.15.0-218.va_61573470393 |
| credentials | 1453.v9b_a_29777a_b_fd | 1521.v1e4763284417 |
| credentials-binding | 728.v902a_273b_8947 | 728.v902a_273b_8947 |
| dark-theme | 524.vd675b_22b_30cb_ | 718.ve3a_e9f46de71 |
| display-url-api | 2.226.vff1391f4a_9c4 | 2.226.vff1391f4a_9c4 |
| docker-commons | 457.v0f62a_94f11a_3 | 477.v289085a_b_6896 |
| durable-task | 605.v9a_b_9040c9970 | 686.v80ff80875b_82 |
| echarts-api | 6.0.0-1146.v5c8f3b_8f0573 | 6.1.0-1321.v86c4c5114494 |
| eddsa-api | 0.3.0.1-29.v67e9a_1c969b_b_ | 0.3.0.1-29.v67e9a_1c969b_b_ |
| email-ext | 1933.1935.v276319e3cc47 | 2038.v7b_8817a_499d9 |
| font-awesome-api | 7.0.1-859.v128d3a_efb_6e5 | 7.3.1-1013.v0835a_879ec6d |
| git | 5.7.0 | 5.11.0 |
| git-client | 6.2.1 | 6.7.1 |
| github | 1.43.0 | 1.47.0 |
| github-api | 1.330-492.v3941a_032db_2a_ | 1.330-492.v3941a_032db_2a_ |
| github-branch-source | 1824.v046257273408 | 1988.v87ea_66346560 |
| gradle | 2.15 | 2.22.1283.v53b_41fe4cb_d9 |
| gson-api | 2.13.1-139.v4569c2ef303f | 2.15.0-212.v085f60a_8093b_ |
| instance-identity | 203.v15e81a_1b_7a_38 | 203.v15e81a_1b_7a_38 |
| ionicons-api | 88.va_4187cb_eddf1 | 94.vcc3065403257 |
| jackson-annotations2-api | 2.23-28.v3db_d0f5f2387 | 2.23-28.v3db_d0f5f2387 |
| jackson2-api | 2.21.2-436.v29efdb_7418ff | 2.22.4-449.v4ee9f4ec4123 |
| jackson3-api | – | 3.3.0-106.v7fce5d2b_e547 (new, for echarts-api, junit, theme-manager) |
| jakarta-activation-api | 2.1.4-1 | 2.1.4-1 |
| jakarta-mail-api | 2.1.5-1 | 2.1.5-1 |
| jakarta-xml-bind-api | 4.0.9-19.v2b_a_5b_44d9a_1c | 4.0.9-19.v2b_a_5b_44d9a_1c |
| javadoc | 327.vdfe586651ee0 | 412.vfb_3b_0b_829063 |
| javax-activation-api | 1.2.0-8 | 1.2.0-8 |
| javax-mail-api | 1.6.2-11 | 1.6.2-11 |
| jaxb | 2.3.9-143.v5979df3304e6 | 2.3.9-143.v5979df3304e6 |
| jdk-tool | 105.v6cc391d48d4c | 105.v6cc391d48d4c |
| jjwt-api | 0.13.0-141.vd58b_a_9592b_6c | 0.13.0-141.vd58b_a_9592b_6c |
| joda-time-api | 2.14.0-127.v7d9da_295a_d51 | 2.15.1-211.ve499f52b_da_33 |
| jquery3-api | 3.7.1-594.vb_3864f326cf0 | 3.7.1-687.v68d468e40b_30 |
| jsch | 0.2.16-95.v3eecb_55fa_b_78 | 0.2.16-95.v3eecb_55fa_b_78 |
| json-api | 20250517-153.vc8a_a_d87c0ce3 | 20260814-226.v20f9685d642c |
| json-path-api | 2.9.0-148.v22a_7ffe323ce | 3.0.0-236.v4298487c9d01 |
| jsoup | 1.21.1-52.v96e4041b_60fd | 1.24.1-112.va_e71e68b_60f9 |
| junit | 1361.vfed194a_de34a_ | 1458.1460.vd53b_087eeb_2c |
| ldap | 780.vcb_33c9a_e4332 | 825.v2fca_37dd5b_cb_ |
| mailer | 489.vd4b_25144138f | 534.v1b_36f5864073 |
| matrix-auth | 3.2.10 | 3.3 |
| matrix-project | 849.v0cd64ed7e531 | 954.v656d2cf610c4 |
| metrics | 4.2.32-476.v5042e1c1edd7 | 4.2.37-494.v06f9a_939d33a_ |
| mina-sshd-api-common | 2.20.1-199.v8ce76b_c93542 | 2.20.1-199.v8ce76b_c93542 |
| mina-sshd-api-core | 2.20.1-199.v8ce76b_c93542 | 2.20.1-199.v8ce76b_c93542 |
| okhttp-api | 5.5.0-242.v1482d48d3ea_3 | 5.5.0-242.v1482d48d3ea_3 |
| oss-symbols-api | – | 477.v7197b_eb_3d8b_8 (new, for javadoc) |
| pam-auth | 1.12 | 1.12 |
| pipeline-build-step | 605.v00486e8f4b_3e | 605.v00486e8f4b_3e |
| pipeline-github-lib | 65.v203688e7727e | 65.v203688e7727e |
| pipeline-graph-analysis | 254.v0f63a_a_447dca_ | 254.v0f63a_a_447dca_ |
| pipeline-groovy-lib | 752.vdddedf804e72 | 822.vc95f70dea_db_7 |
| pipeline-input-step | 568.v0c9db_2652741 | 568.v0c9db_2652741 |
| pipeline-milestone-step | 152.v6e22b_8cfc66c | 152.v6e22b_8cfc66c |
| pipeline-model-api | 2.2265.v140e610fe9d5 | 2.2293.v6e7193cec599 |
| pipeline-model-definition | 2.2265.v140e610fe9d5 | 2.2293.v6e7193cec599 |
| pipeline-model-extensions | 2.2265.v140e610fe9d5 | 2.2293.v6e7193cec599 |
| pipeline-rest-api | 2.41 | 2.41 |
| pipeline-stage-step | 345.va_96187909426 | 345.va_96187909426 |
| pipeline-stage-tags-metadata | 2.2265.v140e610fe9d5 | 2.2293.v6e7193cec599 |
| pipeline-stage-view | 2.41 | 2.41 |
| plain-credentials | 199.v9f8e1f741799 | 199.v9f8e1f741799 |
| plugin-util-api | 6.1167.v022176c7e0ca_ | 7.1403.vd380b_c42e90c |
| prism-api | 1.30.0-609.vf0a_df102d9a_f | 1.30.0-830.v51e96b_cd8df4 |
| resource-disposer | 0.25 | 0.25 |
| scm-api | 709.v6c27075a_b_1c7 | 732.v830c71a_cfed3 |
| script-security | 1436.1438.v3dc5ef7d16f2 | 1436.1438.v3dc5ef7d16f2 |
| snakeyaml-api | 2.7-152.vc672728cf536 | 2.7-152.vc672728cf536 |
| snakeyaml-engine-api | – | 3.2-18.v885ed7ff698f (new, for jackson3-api) |
| ssh-credentials | 372.va_250881b_08cd | 372.va_250881b_08cd |
| ssh-slaves | 3.1071.v0d059c7b_c555 | 3.1097.v868116049892 |
| sshd | 3.384.vc89b_5e138cf9 | 3.384.vc89b_5e138cf9 |
| structs | 362.va_b_695ef4fdf9 | 362.va_b_695ef4fdf9 |
| theme-manager | 327.v780d7096ec29 | 369.v7cc1d6d0b_601 |
| timestamper | 1.30 | 1.30 |
| token-macro | 444.v52de7e9c573d | 477.vd4f0dc3cb_cf1 |
| trilead-api | 2.209.v0e69b_c43c245 | 2.284.v1974ea_324382 |
| variant | 70.va_d9f17f859e0 | 70.va_d9f17f859e0 |
| woodstox-core-api | 7.3.0-16.v017f30ed004c | 7.3.0-16.v017f30ed004c |
| workflow-aggregator | 608.v67378e9d3db_1 | 608.v67378e9d3db_1 |
| workflow-api | 1373.v7b_813f10efa_b_ | 1429.v7a_1b_efb_a_f7c5 |
| workflow-basic-steps | 1079.vce64b_a_929c5a_ | 1129.v60e3c7e6654d |
| workflow-cps | 4183.v94b_6fd39da_c1 | 4403.4405.va_b_cdb_b_d0b_89f |
| workflow-durable-task-step | 1479.v56e587f413a_7 | 1479.v56e587f413a_7 |
| workflow-job | 1549.vc8d7f497b_22f | 1624.ve973eb_34e031 |
| workflow-multibranch | 811.vcd33d074c2a_0 | 842.v3a_b_59b_57b_e6e |
| workflow-scm-step | 437.v05a_f66b_e5ef8 | 487.v41313a_96b_65d |
| workflow-step-api | 724.v538c2362b_dfb_ | 724.v538c2362b_dfb_ |
| workflow-support | 976.vb_d9493c2eb_09 | 1035.v6a_23b_e298a_5d |
| ws-cleanup | 0.49 | 0.49 |

</details>

---
This report is a plan, not a guarantee: plugins that break on an API change only show it when they are started. Run `jenkins-upgrade dry-run` to start your plugin set on the target version in a throwaway container. If you would rather not do the upgrade alone, keelinfra does Jenkins upgrade checks and upgrades: https://keelinfra.io/jenkins/pricing/
