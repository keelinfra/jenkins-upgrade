### 2.361.4 → 2.580.3, 300 most installed plugins

| Rehearsal | Image | Jenkins | Plugins | Failed | Causes | Partly loaded | Not downloaded |
|---|---|---|---|---|---|---|---|
| baseline: 2.361.4 | jenkins/jenkins:2.361.4-jdk11 | started | 300 | 0 | 0 | 1 | 0 |
| as-is: 2.580.3, plugins unchanged | jenkins/jenkins:2.580.3-jdk21 | started | 300 | 0 | 0 | 1 | 0 |
| planned: 2.541.3, plugins from plan | jenkins/jenkins:2.541.3-jdk17 | started | 342 | 0 | 0 | 0 | 0 |
| planned: 2.580.3, plugins from plan | jenkins/jenkins:2.580.3-jdk21 | started | 343 | 0 | 0 | 0 | 0 |

- baseline: loaded in part (extensions failed): blueocean-rest-impl
- as-is: loaded in part (extensions failed): blueocean-rest-impl

