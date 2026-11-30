### 2.73.3 → 2.580.3, 100 most installed plugins

| Rehearsal | Image | Jenkins | Plugins | Failed | Causes | Partly loaded | Not downloaded |
|---|---|---|---|---|---|---|---|
| baseline: 2.73.3 | jenkins/jenkins:2.73.3 | started | 108 | 0 | 0 | 0 | 0 |
| as-is: 2.580.3, plugins unchanged | jenkins/jenkins:2.580.3-jdk21 | started | 108 | 0 | 0 | 6 | 0 |
| planned: 2.346.3, plugins from plan | jenkins/jenkins:2.346.3-jdk11 | started | 134 | 0 | 0 | 0 | 0 |
| planned: 2.541.3, plugins from plan | jenkins/jenkins:2.541.3-jdk17 | started | 151 | 0 | 0 | 0 | 0 |
| planned: 2.580.3, plugins from plan | jenkins/jenkins:2.580.3-jdk21 | started | 152 | 0 | 0 | 0 | 0 |

- as-is: loaded in part (extensions failed): email-ext, git-server, github, ldap, mailer, ssh-slaves
- planned 2.346.3: Java 11 because gradle needs Java 11 or newer

