# Jenkins upgrade plan: 2.479.3 → 2.580.3

Source: results/2.479.3-top300/plugins-2.479.3.txt · generated 2026-11-30 16:00 UTC by jenkins-upgrade dev

**1 core upgrade**, 321 plugins: 119 to upgrade, 18 new dependencies; 22 with security warnings today, 3 still with warnings after the upgrade, 33 deprecated.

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
2. **Run the controller and every agent on Java 21**, upgrade Jenkins to **2.580.3**, start it, then update plugins (137 changes).

## Needs a decision

| Plugin | Now | After | Why |
|---|---|---|---|
| Parameterized-Remote-Trigger | 3.2.3 | 3.2.3 | [SECURITY-3768](https://www.jenkins.io/security/advisory/2026-08-05/#SECURITY-3768) **no fix yet**<br>[SECURITY-3800](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3800) **no fix yet** |
| active-directory | 2.40 | 2.971.v653d8b_6e5548 | [SECURITY-3659](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3659) fixed by the upgrade<br>[SECURITY-3651](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3651) fixed by the upgrade |
| blueocean | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean) |
| blueocean-bitbucket-pipeline | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-bitbucket-pipeline) |
| blueocean-commons | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-commons) |
| blueocean-config | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-config) |
| blueocean-core-js | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-core-js) |
| blueocean-dashboard | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-dashboard) |
| blueocean-events | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-events) |
| blueocean-git-pipeline | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-git-pipeline) |
| blueocean-github-pipeline | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-github-pipeline) |
| blueocean-i18n | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-i18n) |
| blueocean-jira | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-jira) |
| blueocean-jwt | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-jwt) |
| blueocean-personalization | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-personalization) |
| blueocean-pipeline-api-impl | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-pipeline-api-impl) |
| blueocean-pipeline-editor | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-pipeline-editor) |
| blueocean-pipeline-scm-api | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-pipeline-scm-api) |
| blueocean-rest | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-rest) |
| blueocean-rest-impl | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-rest-impl) |
| blueocean-web | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/blueocean-web) |
| bootstrap4-api | 4.6.0-6 | 4.6.0-6 | [deprecated](https://plugins.jenkins.io/bootstrap4-api) |
| cobertura | 1.17 | 1.17 | [deprecated](https://plugins.jenkins.io/cobertura) |
| code-coverage-api | 4.99.0 | 4.99.0 | [deprecated](https://plugins.jenkins.io/code-coverage-api) |
| configuration-as-code | 1963.v24e046127a_3f | 2151.va_012b_08f3cc4 | [SECURITY-4429](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4429) fixed by the upgrade |
| coverage | 2.2941.v08df75b_767f1 | 4.3648.v5e77ec1a_a_664 | [SECURITY-3611](https://www.jenkins.io/security/advisory/2025-12-10/#SECURITY-3611) fixed by the upgrade<br>[SECURITY-4118](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-4118) fixed by the upgrade |
| docker-build-step | 2.12 | 2.14 | [SECURITY-3200](https://www.jenkins.io/security/advisory/2024-03-06/#SECURITY-3200) fixed by the upgrade |
| extended-choice-parameter | 388.ve7b_d0b_920e10 | 388.ve7b_d0b_920e10 | [SECURITY-1350](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-1350) **no fix yet**<br>[SECURITY-1351](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-1351) **no fix yet**<br>[SECURITY-2232](https://www.jenkins.io/security/advisory/2022-03-15/#SECURITY-2232) **no fix yet**<br>[SECURITY-2617-extended-choice-parameter](https://www.jenkins.io/security/advisory/2022-04-12/#SECURITY-2617) **no fix yet**<br>[deprecated](https://github.com/jenkinsci/extended-choice-parameter-plugin?tab=readme-ov-file#end-of-life) |
| git-client | 6.2.1 | 6.7.1 | [SECURITY-3614](https://www.jenkins.io/security/advisory/2025-12-10/#SECURITY-3614) fixed by the upgrade<br>[SECURITY-3723](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3723) fixed by the upgrade |
| github | 1.43.0 | 1.47.0 | [SECURITY-3704](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3704) fixed by the upgrade |
| github-branch-source | 1824.v046257273408 | 1988.v87ea_66346560 | [SECURITY-3702](https://www.jenkins.io/security/advisory/2026-04-29/#SECURITY-3702) fixed by the upgrade<br>[SECURITY-3808](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3808) fixed by the upgrade |
| gitlab-plugin | 1.9.8 | 1.2169.v80265e3a_2f4d | [SECURITY-4097](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4097) fixed by the upgrade<br>[SECURITY-3851](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3851) fixed by the upgrade |
| gradle | 2.15 | 2.22.1283.v53b_41fe4cb_d9 | [SECURITY-4028](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-4028) fixed by the upgrade<br>[SECURITY-4075](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4075) fixed by the upgrade |
| icon-shim | 3.0.0 | 3.0.0 | [deprecated](https://plugins.jenkins.io/icon-shim) |
| jacoco | 3.3.7 | 3.3.7 | [deprecated](https://plugins.jenkins.io/jacoco) |
| jenkins-design-language | 1.27.26 | 1.27.26 | [deprecated](https://plugins.jenkins.io/jenkins-design-language) |
| jenkins-multijob-plugin | 682.v4ed91b_52d621 | 682.v4ed91b_52d621 | [deprecated](https://plugins.jenkins.io/jenkins-multijob-plugin) |
| jobConfigHistory | 1356.ve360da_6c523a_ | 1380.v762185b_9a_793 | [SECURITY-3742](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3742) fixed by the upgrade<br>[SECURITY-4098](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4098) fixed by the upgrade |
| jquery-detached | 1.2.1 | 1.2.1 | [deprecated](https://plugins.jenkins.io/jquery-detached) |
| ldap | 780.vcb_33c9a_e4332 | 825.v2fca_37dd5b_cb_ | [SECURITY-3654](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3654) fixed by the upgrade<br>[SECURITY-3678](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3678) fixed by the upgrade |
| multiple-scms | 0.8 | 0.8 | [deprecated](https://plugins.jenkins.io/multiple-scms) |
| performance | 980.vf4df84f69474 | 1025.ve64297f8ccb_c | [SECURITY-4026](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4026) fixed by the upgrade<br>[SECURITY-4285](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4285) fixed by the upgrade |
| pipeline-groovy-lib | 752.vdddedf804e72 | 822.vc95f70dea_db_7 | [SECURITY-3727](https://www.jenkins.io/security/advisory/2026-05-27/#SECURITY-3727) fixed by the upgrade<br>[SECURITY-3815](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-3815) fixed by the upgrade<br>[SECURITY-3796](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3796) fixed by the upgrade |
| pipeline-model-declarative-agent | 1.1.1 | 1.1.1 | [deprecated](https://plugins.jenkins.io/pipeline-model-declarative-agent) |
| popper-api | 1.16.1-3 | 1.16.1-3 | [deprecated](https://plugins.jenkins.io/popper-api) |
| popper2-api | 2.11.6-5 | 2.11.6-5 | [deprecated](https://plugins.jenkins.io/popper2-api) |
| saml | 4.569.vcff838e19ed1 | 4.623.v7875d61cd9f5 | [SECURITY-3613](https://www.jenkins.io/security/advisory/2025-10-29/#SECURITY-3613) fixed by the upgrade<br>[SECURITY-4065](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4065) fixed by the upgrade |
| ssh | 158.ve2a_e90fb_7319 | 159.v496ca_25e5e82 | [SECURITY-2093](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2093) **no fix yet**<br>[SECURITY-2315](https://www.jenkins.io/security/advisory/2022-05-17/#SECURITY-2315) **no fix yet** |
| subversion | 1292.ve8cf25770ee3 | 1351.v86fb_1d6b_e10e | [SECURITY-4342](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4342) fixed by the upgrade |
| thinBackup | 2.1.3 | 2.1.5 | [SECURITY-4099](https://www.jenkins.io/security/advisory/2026-09-02/#SECURITY-4099) fixed by the upgrade |
| warnings-ng | 12.9783.ve1cb_9f060738 | 13.10461.v563d8a_cf6a_f8 | [SECURITY-3937](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3937) fixed by the upgrade<br>[SECURITY-4325](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4325) fixed by the upgrade |
| workflow-cps | 4183.v94b_6fd39da_c1 | 4403.4405.va_b_cdb_b_d0b_89f | [SECURITY-3677](https://www.jenkins.io/security/advisory/2026-06-24/#SECURITY-3677) fixed by the upgrade<br>[SECURITY-4152](https://www.jenkins.io/security/advisory/2026-11-25/#SECURITY-4152) fixed by the upgrade |
| workflow-cps-global-lib | 636.v3d2c06d018a_6 | 636.v3d2c06d018a_6 | [deprecated](https://plugins.jenkins.io/workflow-cps-global-lib) |
| workflow-multibranch | 811.vcd33d074c2a_0 | 842.v3a_b_59b_57b_e6e | [SECURITY-3729](https://www.jenkins.io/security/advisory/2026-09-16/#SECURITY-3729) fixed by the upgrade |

<details><summary>Every plugin</summary>

| Plugin | Now | After |
|---|---|---|
| Office-365-Connector | 5.4.0 | 5.4.0 |
| Parameterized-Remote-Trigger | 3.2.3 | 3.2.3 |
| active-directory | 2.40 | 2.971.v653d8b_6e5548 |
| allure-jenkins-plugin | 2.37.0 | 3.0.0 |
| analysis-model-api | 13.9.0-909.v97dd3a_07c53e | 14.21.0-1046.vb_feb_1256ee9f |
| ansible | 524.v9fa_a_4c989224 | 635.v34b_48e979c86 |
| ansicolor | 1.0.6 | 542.v03d235fee02d |
| ant | 536.vd42b_474b_74b_f | 536.vd42b_474b_74b_f |
| antisamy-markup-formatter | 173.v680e3a_b_69ff3 | 173.v680e3a_b_69ff3 |
| apache-httpcomponents-client-4-api | 4.5.14-269.vfa_2321039a_83 | 4.5.14-269.vfa_2321039a_83 |
| apache-httpcomponents-client-5-api | 5.5-150.veb_76e719855b_ | 5.6.5-210.vb_95c2c3fa_6c7 |
| artifactory | 4.0.8 | 4.0.8 |
| asm-api | 9.8-135.vb_2239d08ee90 | 9.11.1-226.vff833a_e4c58e |
| audit-trail | 395.vce180b_359a_b_5 | 472.vb_51e5934ec50 |
| auth-commons | – | 4.v3a_81b_3693e3d (new, for role-strategy) |
| authentication-tokens | 1.144.v5ff4a_5ec5c33 | 1.144.v5ff4a_5ec5c33 |
| authorize-project | 534.v2f208c45e11c | 534.v2f208c45e11c |
| aws-credentials | 265.v8422a_f384cd9 | 265.v8422a_f384cd9 |
| aws-java-sdk | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-api-gateway | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-autoscaling | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-cloudformation | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-cloudfront | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-cloudwatch | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-codebuild | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-codedeploy | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-ec2 | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-ecr | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-ecs | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-efs | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-elasticbeanstalk | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-elasticloadbalancingv2 | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-iam | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-kinesis | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-lambda | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-logs | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-minimal | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-organizations | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-secretsmanager | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-sns | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-sqs | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk-ssm | 1.12.780-480.v4a_0819121a_9e | 1.12.780-480.v4a_0819121a_9e |
| aws-java-sdk2-apigateway | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-cloudformation | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-cloudfront | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-codedeploy | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-core | 2.56.0-80.v7a_7cdf2f4dc8 | 2.56.0-80.v7a_7cdf2f4dc8 |
| aws-java-sdk2-ec2 | 2.56.0-80.v7a_7cdf2f4dc8 | 2.56.0-80.v7a_7cdf2f4dc8 |
| aws-java-sdk2-ecr | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-elasticbeanstalk | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-elasticloadbalancingv2 | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-iam | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-lambda | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-netty-nio-client | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-organizations | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-s3 | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| aws-java-sdk2-sns | – | 2.56.0-80.v7a_7cdf2f4dc8 (new, for pipeline-aws) |
| azure-sdk | 299.v3996878fe83a_ | 299.v3996878fe83a_ |
| badge | 2.8 | 3.615.vb_ed967ca_b_e93 |
| basic-branch-build-strategies | 228.v68c089762a_db_ | 317.v85b_331d6cc42 |
| bitbucket | 322.v882c6a_b_82c52 | 322.v882c6a_b_82c52 |
| blueocean | 1.27.26 | 1.27.26 |
| blueocean-autofavorite | 1.2.5 | 1.2.5 |
| blueocean-bitbucket-pipeline | 1.27.26 | 1.27.26 |
| blueocean-commons | 1.27.26 | 1.27.26 |
| blueocean-config | 1.27.26 | 1.27.26 |
| blueocean-core-js | 1.27.26 | 1.27.26 |
| blueocean-dashboard | 1.27.26 | 1.27.26 |
| blueocean-display-url | 2.4.4 | 2.4.4 |
| blueocean-events | 1.27.26 | 1.27.26 |
| blueocean-git-pipeline | 1.27.26 | 1.27.26 |
| blueocean-github-pipeline | 1.27.26 | 1.27.26 |
| blueocean-i18n | 1.27.26 | 1.27.26 |
| blueocean-jira | 1.27.26 | 1.27.26 |
| blueocean-jwt | 1.27.26 | 1.27.26 |
| blueocean-personalization | 1.27.26 | 1.27.26 |
| blueocean-pipeline-api-impl | 1.27.26 | 1.27.26 |
| blueocean-pipeline-editor | 1.27.26 | 1.27.26 |
| blueocean-pipeline-scm-api | 1.27.26 | 1.27.26 |
| blueocean-rest | 1.27.26 | 1.27.26 |
| blueocean-rest-impl | 1.27.26 | 1.27.26 |
| blueocean-web | 1.27.26 | 1.27.26 |
| bootstrap4-api | 4.6.0-6 | 4.6.0-6 |
| bootstrap5-api | 5.3.3-2 | 5.3.9-1156.va_4c7fef67c56 |
| bouncycastle-api | 2.30.1.86.2-310.v4655f6742752 | 2.30.1.86.2-310.v4655f6742752 |
| branch-api | 2.1229.ve86b_d02b_5e56 | 2.1303.v9f3b_95dc329d |
| build-blocker-plugin | 171.ve0716a_f69636 | 177.ve433d85b_3fd7 |
| build-monitor-plugin | 1.14-973.ve458d62e7c4f | 1176.vfd8241782a_0a_ |
| build-name-setter | 2.5.1 | 2.5.1 |
| build-pipeline-plugin | 2.0.2 | 2.2.0 |
| build-timeout | 1.38 | 1.41 |
| build-timestamp | 1.1.1 | 1.1.1 |
| build-token-root | 365.v717f8685a_09e | 365.v717f8685a_09e |
| build-user-vars-plugin | 214.va_eed2ed849ca_ | 214.va_eed2ed849ca_ |
| build-with-parameters | 124.v5669a_3d71b_e6 | 124.v5669a_3d71b_e6 |
| built-on-column | 122.vf10eb_02ea_660 | 122.vf10eb_02ea_660 |
| caffeine-api | 3.3.1-214.v18eb_56b_34920 | 3.3.1-214.v18eb_56b_34920 |
| checks-api | 370.vb_61a_c57328f3 | 441.v54e82638ca_71 |
| cloud-stats | 423.v63f017a_f582c | 423.v63f017a_f582c |
| cloudbees-bitbucket-branch-source | 936.4.3 | 937.4.0 |
| cloudbees-disk-usage-simple | 274.v5e87a_f798201 | 275.v56e74c9dd0d3 |
| cloudbees-folder | 6.1026.ve06dfa_cf31c3 | 6.1107.v31f8955765c8 |
| cobertura | 1.17 | 1.17 |
| code-coverage-api | 4.99.0 | 4.99.0 |
| command-launcher | 144.vb_6cb_566c6c04 | 144.vb_6cb_566c6c04 |
| commons-collections4-api | 4.5.0-8.va_d5448ef9011 | 4.5.0-8.va_d5448ef9011 |
| commons-compress-api | 1.26.1-2 | 1.28.0-100.v784338f94806 |
| commons-httpclient3-api | 3.1-3 | 3.1-3 |
| commons-lang3-api | 3.21.0-122.v6a_ea_4fd34049 | 3.21.0-122.v6a_ea_4fd34049 |
| commons-text-api | 1.15.0-218.va_61573470393 | 1.15.0-218.va_61573470393 |
| conditional-buildstep | 1.5.0 | 1.5.0 |
| config-file-provider | 988.v0461fcc2b_9d1 | 1015.v4567853b_8df9 |
| configuration-as-code | 1963.v24e046127a_3f | 2151.va_012b_08f3cc4 |
| copyartifact | 795.ve8e151429b_27 | 805.v9d1393350780 |
| coverage | 2.2941.v08df75b_767f1 | 4.3648.v5e77ec1a_a_664 |
| credentials | 1453.v9b_a_29777a_b_fd | 1521.v1e4763284417 |
| credentials-binding | 728.v902a_273b_8947 | 728.v902a_273b_8947 |
| cvs | 502.v02d5a_0c6b_9a_3 | 502.v02d5a_0c6b_9a_3 |
| dark-theme | 524.vd675b_22b_30cb_ | 718.ve3a_e9f46de71 |
| dashboard-view | 2.558.v96b_901978e47 | 2.569.v5ddb_c9b_a_7264 |
| data-tables-api | 2.3.4-1400.vb_1e3e3c4dfc8 | 2.3.8-1647.vb_492e141cc87 |
| display-url-api | 2.226.vff1391f4a_9c4 | 2.226.vff1391f4a_9c4 |
| docker-build-step | 2.12 | 2.14 |
| docker-commons | 457.v0f62a_94f11a_3 | 477.v289085a_b_6896 |
| docker-java-api | 3.7.1-136.v5d70f77a_c3d6 | 3.7.1-136.v5d70f77a_c3d6 |
| docker-plugin | 1274.vc0203fdf2e74 | 1337.v3ca_fd1b_b_25ef |
| docker-workflow | 647.vf474049b_b_303 | 653.v2f2c08eff0ec |
| dtkit-api | 3.0.3 | 3.0.3 |
| durable-task | 605.v9a_b_9040c9970 | 686.v80ff80875b_82 |
| ec2 | 2068.vd80935072db_b_ | 2068.vd80935072db_b_ |
| echarts-api | 6.0.0-1146.v5c8f3b_8f0573 | 6.1.0-1321.v86c4c5114494 |
| eddsa-api | 0.3.0.1-29.v67e9a_1c969b_b_ | 0.3.0.1-29.v67e9a_1c969b_b_ |
| email-ext | 1933.1935.v276319e3cc47 | 2038.v7b_8817a_499d9 |
| emailext-template | 263.v2fe056038c08 | 263.v2fe056038c08 |
| embeddable-build-status | 548.v5653c6e28c41 | 666.vcb_0de9eb_43d8 |
| emoji-symbols-api | 16.0-26.v9818ff7423f0 | 17.0-57.v8d44b_9a_b_d5ea_ |
| envinject | 2.926.v69c9b_3896a_96 | 2.941.v351a_20c0a_3ca_ |
| envinject-api | 1.241.vdd714803b_403 | 1.241.vdd714803b_403 |
| extended-choice-parameter | 388.ve7b_d0b_920e10 | 388.ve7b_d0b_920e10 |
| extended-read-permission | 61.vf24570ff3b_e9 | 92.v1b_f0c20b_75db_ |
| extensible-choice-parameter | 255.vfa_41f46828ef | 255.vfa_41f46828ef |
| external-monitor-job | 223.vb_fddcf42c9b_3 | 223.vb_fddcf42c9b_3 |
| favorite | 2.253.v9b_413168133b_ | 2.275.v84e8229f6164 |
| file-parameters | 433.va_0b_80359d54d | 433.va_0b_80359d54d |
| flatpickr-api | 4.6.13-18.vcf5f6a_5b_8468 | 4.6.13-32.v60a_51029c136 |
| font-awesome-api | 7.0.1-859.v128d3a_efb_6e5 | 7.3.1-1013.v0835a_879ec6d |
| forensics-api | 3.1754.v2a_6613b_77002 | 4.1977.v0f55b_7ee93a_4 |
| generic-webhook-trigger | 2.5.0 | 2.5.0 |
| git | 5.7.0 | 5.11.0 |
| git-client | 6.2.1 | 6.7.1 |
| git-parameter | 462.463.v496a_59f698e5 | 462.463.v496a_59f698e5 |
| git-server | 137.ve0060b_432302 | 137.ve0060b_432302 |
| github | 1.43.0 | 1.47.0 |
| github-api | 1.330-492.v3941a_032db_2a_ | 1.330-492.v3941a_032db_2a_ |
| github-branch-source | 1824.v046257273408 | 1988.v87ea_66346560 |
| github-oauth | 685.v53b_070455063 | 685.v53b_070455063 |
| github-pullrequest | 0.7.5 | 0.7.5 |
| gitlab-api | 5.6.0-100.v83f8f4b_f1129 | 6.3.0-133.v302f2e9feb_85 |
| gitlab-branch-source | 723.v090f23d3cc49 | 750.v73c84b_04428f |
| gitlab-oauth | 1.22 | 1.31 |
| gitlab-plugin | 1.9.8 | 1.2169.v80265e3a_2f4d |
| google-oauth-plugin | 1.335.ve6de40e2db_18 | 1.346.v712b_a_e0d1e60 |
| gradle | 2.15 | 2.22.1283.v53b_41fe4cb_d9 |
| groovy | 537.v741a_5a_f1b_581 | 537.v741a_5a_f1b_581 |
| groovy-postbuild | 310.v0c5b_924e439f | 335.vf10eb_c1b_5e14 |
| gson-api | 2.13.1-139.v4569c2ef303f | 2.15.0-212.v085f60a_8093b_ |
| h2-api | 11.1.4.199-36.vb_ee07e965744 | 11.1.4.199-36.vb_ee07e965744 |
| handy-uri-templates-2-api | 2.1.8-38.vcea_5d521d5f3 | 2.1.8-38.vcea_5d521d5f3 |
| hashicorp-vault-plugin | 384.vda_86ec66c537 | 384.vda_86ec66c537 |
| htmlpublisher | 429 | 429 |
| http_request | 1.659.v1b_9d9e942a_e6 | 1.659.v1b_9d9e942a_e6 |
| icon-shim | 3.0.0 | 3.0.0 |
| instance-identity | 203.v15e81a_1b_7a_38 | 203.v15e81a_1b_7a_38 |
| ionicons-api | 88.va_4187cb_eddf1 | 94.vcc3065403257 |
| ivy | 609.v66779e68503d | 609.v66779e68503d |
| jackson-annotations2-api | 2.23-28.v3db_d0f5f2387 | 2.23-28.v3db_d0f5f2387 |
| jackson2-api | 2.21.2-436.v29efdb_7418ff | 2.22.4-449.v4ee9f4ec4123 |
| jackson3-api | – | 3.3.0-106.v7fce5d2b_e547 (new, for analysis-model-api, coverage, data-tables-api, echarts-api, forensics-api, junit, pipeline-graph-view, pipeline-utility-steps, theme-manager) |
| jacoco | 3.3.7 | 3.3.7 |
| jakarta-activation-api | 2.1.4-1 | 2.1.4-1 |
| jakarta-mail-api | 2.1.5-1 | 2.1.5-1 |
| jakarta-xml-bind-api | 4.0.9-19.v2b_a_5b_44d9a_1c | 4.0.9-19.v2b_a_5b_44d9a_1c |
| javadoc | 327.vdfe586651ee0 | 412.vfb_3b_0b_829063 |
| javax-activation-api | 1.2.0-8 | 1.2.0-8 |
| javax-mail-api | 1.6.2-11 | 1.6.2-11 |
| jaxb | 2.3.9-143.v5979df3304e6 | 2.3.9-143.v5979df3304e6 |
| jdk-tool | 105.v6cc391d48d4c | 105.v6cc391d48d4c |
| jenkins-design-language | 1.27.26 | 1.27.26 |
| jenkins-multijob-plugin | 682.v4ed91b_52d621 | 682.v4ed91b_52d621 |
| jersey2-api | 2.48-180.ve47b_264f849b_ | 2.48-180.ve47b_264f849b_ |
| jersey3-api | – | 3.1.11-4.v77818819c2e1 (new, for gitlab-api, gitlab-plugin, jira) |
| jira | 3.17 | 3.23-e6d2843d355d |
| jjwt-api | 0.13.0-141.vd58b_a_9592b_6c | 0.13.0-141.vd58b_a_9592b_6c |
| jnr-posix-api | 3.1.20-138.vdb_9db_a_39182f | 3.2.9-234.vb_cc6781d9b_04 |
| job-dsl | 3752.vb_199526b_20c3 | 3752.vb_199526b_20c3 |
| job-import-plugin | 143.145.v48f9a_a_6ff384 | 143.145.v48f9a_a_6ff384 |
| jobConfigHistory | 1356.ve360da_6c523a_ | 1380.v762185b_9a_793 |
| joda-time-api | 2.14.0-127.v7d9da_295a_d51 | 2.15.1-211.ve499f52b_da_33 |
| jquery | 1.12.4-92.v6a_fca_7ffa_079 | 1.12.4-92.v6a_fca_7ffa_079 |
| jquery-detached | 1.2.1 | 1.2.1 |
| jquery3-api | 3.7.1-594.vb_3864f326cf0 | 3.7.1-687.v68d468e40b_30 |
| jsch | 0.2.16-95.v3eecb_55fa_b_78 | 0.2.16-95.v3eecb_55fa_b_78 |
| json-api | 20250517-153.vc8a_a_d87c0ce3 | 20260814-226.v20f9685d642c |
| json-path-api | 2.9.0-148.v22a_7ffe323ce | 3.0.0-236.v4298487c9d01 |
| jsoup | 1.21.1-52.v96e4041b_60fd | 1.24.1-112.va_e71e68b_60f9 |
| junit | 1361.vfed194a_de34a_ | 1458.1460.vd53b_087eeb_2c |
| kubernetes | 4358.vcfd9c5a_0a_f51 | 4560.vc25b_83890c34 |
| kubernetes-cli | 1.375.v8001982544ba | 1.375.v8001982544ba |
| kubernetes-client-api | 7.3.1-256.v788a_0b_787114 | 7.3.1-256.v788a_0b_787114 |
| kubernetes-credentials | 203.v85b_9836a_f44b_ | 207.v492f58828b_ed |
| ldap | 780.vcb_33c9a_e4332 | 825.v2fca_37dd5b_cb_ |
| locale | 587.v7b_843928a_719 | 641.v84f22d75fd8b_ |
| localization-support | 1.41.v186a_c1569458 | 1.41.v186a_c1569458 |
| localization-zh-cn | 371.v23851f835d6b_ | 371.v23851f835d6b_ |
| lockable-resources | 1469.v52dff5a_80e32 | 1612.ve6a_40d240718 |
| log-parser | 2.4.2 | 3.0.9 |
| mailer | 489.vd4b_25144138f | 534.v1b_36f5864073 |
| mapdb-api | 1.0.9-44.va_1e1310c9118 | 1.0.9-44.va_1e1310c9118 |
| mask-passwords | 220.v95819055b_265 | 220.v95819055b_265 |
| matrix-auth | 3.2.10 | 3.3 |
| matrix-project | 849.v0cd64ed7e531 | 954.v656d2cf610c4 |
| maven-plugin | 3.28 | 3.28 |
| mercurial | 1337.vea_68390dca_5b_ | 1337.vea_68390dca_5b_ |
| metrics | 4.2.32-476.v5042e1c1edd7 | 4.2.37-494.v06f9a_939d33a_ |
| mina-sshd-api-common | 2.20.1-199.v8ce76b_c93542 | 2.20.1-199.v8ce76b_c93542 |
| mina-sshd-api-core | 2.20.1-199.v8ce76b_c93542 | 2.20.1-199.v8ce76b_c93542 |
| mina-sshd-api-scp | 2.20.1-199.v8ce76b_c93542 | 2.20.1-199.v8ce76b_c93542 |
| monitoring | 2.9.1 | 2.9.1 |
| msbuild | 1.44 | 1.47 |
| multiple-scms | 0.8 | 0.8 |
| naginator | 1.528.v1e74cb_5cb_14d | 1.562.ve5f2cfb_04d45 |
| netty-api | 4.2.18.Final-34.v861b_21a_78c0f | 4.2.18.Final-34.v861b_21a_78c0f |
| nimbus-jose-jwt-api | – | 10.11-15.v24b_c5b_fddeb_d (new, for configuration-as-code) |
| node-iterator-api | 72.vc90e81737df1 | 72.vc90e81737df1 |
| nodejs | 1.6.6 | 1.6.6 |
| nodelabelparameter | 759.vb_b_e95db_f3251 | 851.vd94e5048d321 |
| oauth-credentials | 0.668.vb_431feb_d8a_4e | 0.668.vb_431feb_d8a_4e |
| okhttp-api | 5.5.0-242.v1482d48d3ea_3 | 5.5.0-242.v1482d48d3ea_3 |
| oss-symbols-api | 388.v1e168e8f0d76 | 477.v7197b_eb_3d8b_8 |
| pam-auth | 1.12 | 1.12 |
| parameterized-scheduler | 378.va_234d1c44456 | 379.v95c73f233a_df |
| parameterized-trigger | 893.va_383a_9b_a_4c11 | 893.va_383a_9b_a_4c11 |
| performance | 980.vf4df84f69474 | 1025.ve64297f8ccb_c |
| pipeline-aws | 751.v34a_8f1c5f312 | 767.v48d5c10b_1899 |
| pipeline-build-step | 605.v00486e8f4b_3e | 605.v00486e8f4b_3e |
| pipeline-github | 2.8-162.382498405fdc | 2.8-191.cb_1a_07f10b_a_f |
| pipeline-github-lib | 65.v203688e7727e | 65.v203688e7727e |
| pipeline-graph-analysis | 254.v0f63a_a_447dca_ | 254.v0f63a_a_447dca_ |
| pipeline-graph-view | 628.va_6f6a_1d12848 | 1053.v9df19e6ceed2 |
| pipeline-groovy-lib | 752.vdddedf804e72 | 822.vc95f70dea_db_7 |
| pipeline-input-step | 568.v0c9db_2652741 | 568.v0c9db_2652741 |
| pipeline-maven | 1554.v292f3d3479e6 | 1760.v9a_a_e6dcb_0444 |
| pipeline-maven-api | 1554.v292f3d3479e6 | 1760.v9a_a_e6dcb_0444 |
| pipeline-milestone-step | 152.v6e22b_8cfc66c | 152.v6e22b_8cfc66c |
| pipeline-model-api | 2.2265.v140e610fe9d5 | 2.2293.v6e7193cec599 |
| pipeline-model-declarative-agent | 1.1.1 | 1.1.1 |
| pipeline-model-definition | 2.2265.v140e610fe9d5 | 2.2293.v6e7193cec599 |
| pipeline-model-extensions | 2.2265.v140e610fe9d5 | 2.2293.v6e7193cec599 |
| pipeline-rest-api | 2.41 | 2.41 |
| pipeline-stage-step | 345.va_96187909426 | 345.va_96187909426 |
| pipeline-stage-tags-metadata | 2.2265.v140e610fe9d5 | 2.2293.v6e7193cec599 |
| pipeline-stage-view | 2.41 | 2.41 |
| pipeline-utility-steps | 2.18.0 | 3.810.va_7672d206740 |
| plain-credentials | 199.v9f8e1f741799 | 199.v9f8e1f741799 |
| plugin-util-api | 6.1167.v022176c7e0ca_ | 7.1403.vd380b_c42e90c |
| popper-api | 1.16.1-3 | 1.16.1-3 |
| popper2-api | 2.11.6-5 | 2.11.6-5 |
| postbuild-task | 78.v24529f1f5cdb_ | 78.v24529f1f5cdb_ |
| postbuildscript | 3.4.1.821.v08352159216f | 3.4.1.821.v08352159216f |
| powershell | 2.3 | 185.v7a_026da_c54ee |
| prism-api | 1.30.0-609.vf0a_df102d9a_f | 1.30.0-830.v51e96b_cd8df4 |
| prometheus | 860.v532442b_44e9a_ | 873.v054598e6e84d |
| publish-over | 242.vf56f6892cb_b_a_ | 242.vf56f6892cb_b_a_ |
| publish-over-ssh | 409.v73ca_23a_5b_48e | 409.v73ca_23a_5b_48e |
| pubsub-light | 1.19 | 1.19 |
| rebuild | 344.v805899551b_13 | 344.v805899551b_13 |
| resource-disposer | 0.25 | 0.25 |
| role-strategy | 867.vd09254229f9b_ | 933.veec76415202f |
| run-condition | 276.v97298f3a_cd51 | 276.v97298f3a_cd51 |
| saferestart | 131.v257b_a_e7d1116 | 131.v257b_a_e7d1116 |
| saml | 4.569.vcff838e19ed1 | 4.623.v7875d61cd9f5 |
| scm-api | 709.v6c27075a_b_1c7 | 732.v830c71a_cfed3 |
| script-security | 1436.1438.v3dc5ef7d16f2 | 1436.1438.v3dc5ef7d16f2 |
| simple-theme-plugin | 230.v8b_fd91b_b_800c | 230.v8b_fd91b_b_800c |
| slack | 795.v4b_9705b_e6d47 | 857.v586f3c9318f2 |
| snakeyaml-api | 2.7-152.vc672728cf536 | 2.7-152.vc672728cf536 |
| snakeyaml-engine-api | – | 3.2-18.v885ed7ff698f (new, for jackson3-api) |
| sonar | 2.19.1 | 2.19.1 |
| sse-gateway | 1.29 | 1.29 |
| ssh | 158.ve2a_e90fb_7319 | 159.v496ca_25e5e82 |
| ssh-agent | 433.v9e73d67c3f74 | 433.v9e73d67c3f74 |
| ssh-credentials | 372.va_250881b_08cd | 372.va_250881b_08cd |
| ssh-slaves | 3.1071.v0d059c7b_c555 | 3.1097.v868116049892 |
| ssh-steps | 2.0.92.vb_a_0583935f9b_ | 2.0.92.vb_a_0583935f9b_ |
| sshd | 3.384.vc89b_5e138cf9 | 3.384.vc89b_5e138cf9 |
| structs | 362.va_b_695ef4fdf9 | 362.va_b_695ef4fdf9 |
| subversion | 1292.ve8cf25770ee3 | 1351.v86fb_1d6b_e10e |
| theme-manager | 327.v780d7096ec29 | 369.v7cc1d6d0b_601 |
| thinBackup | 2.1.3 | 2.1.5 |
| throttle-concurrents | 625.vc8b_e469e9a_b_c | 625.vc8b_e469e9a_b_c |
| timestamper | 1.30 | 1.30 |
| token-macro | 444.v52de7e9c573d | 477.vd4f0dc3cb_cf1 |
| trilead-api | 2.209.v0e69b_c43c245 | 2.284.v1974ea_324382 |
| uno-choice | 2.8.6 | 2.8.11 |
| variant | 70.va_d9f17f859e0 | 70.va_d9f17f859e0 |
| view-job-filters | 408.vb_ca_5e798e5b_5 | 408.vb_ca_5e798e5b_5 |
| warnings-ng | 12.9783.ve1cb_9f060738 | 13.10461.v563d8a_cf6a_f8 |
| woodstox-core-api | 7.3.0-16.v017f30ed004c | 7.3.0-16.v017f30ed004c |
| workflow-aggregator | 608.v67378e9d3db_1 | 608.v67378e9d3db_1 |
| workflow-api | 1373.v7b_813f10efa_b_ | 1429.v7a_1b_efb_a_f7c5 |
| workflow-basic-steps | 1079.vce64b_a_929c5a_ | 1129.v60e3c7e6654d |
| workflow-cps | 4183.v94b_6fd39da_c1 | 4403.4405.va_b_cdb_b_d0b_89f |
| workflow-cps-global-lib | 636.v3d2c06d018a_6 | 636.v3d2c06d018a_6 |
| workflow-durable-task-step | 1479.v56e587f413a_7 | 1479.v56e587f413a_7 |
| workflow-job | 1549.vc8d7f497b_22f | 1624.ve973eb_34e031 |
| workflow-multibranch | 811.vcd33d074c2a_0 | 842.v3a_b_59b_57b_e6e |
| workflow-scm-step | 437.v05a_f66b_e5ef8 | 487.v41313a_96b_65d |
| workflow-step-api | 724.v538c2362b_dfb_ | 724.v538c2362b_dfb_ |
| workflow-support | 976.vb_d9493c2eb_09 | 1035.v6a_23b_e298a_5d |
| ws-cleanup | 0.49 | 0.49 |
| xunit | 3.1.7 | 3.1.7 |

</details>

---
This report is a plan, not a guarantee: plugins that break on an API change only show it when they are started. Run `jenkins-upgrade dry-run` to start your plugin set on the target version in a throwaway container. If you would rather not do the upgrade alone, keelinfra does Jenkins upgrade checks and upgrades: https://keelinfra.io/jenkins/pricing/
