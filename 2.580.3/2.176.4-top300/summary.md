### 2.176.4 → 2.580.3, 300 most installed plugins

| Rehearsal | Image | Jenkins | Plugins | Failed | Causes | Partly loaded | Not downloaded |
|---|---|---|---|---|---|---|---|
| baseline: 2.176.4 | jenkins/jenkins:2.176.4 | started | 304 | 0 | 0 | 0 | 0 |
| as-is: 2.580.3, plugins unchanged | jenkins/jenkins:2.580.3-jdk21 | did not start | 304 | 1 | 1 | 9 | 0 |
| planned: 2.462.3, plugins from plan | jenkins/jenkins:2.462.3-jdk11 | started | 362 | 0 | 0 | 0 | 0 |
| planned: 2.541.3, plugins from plan | jenkins/jenkins:2.541.3-jdk17 | started | 385 | 0 | 0 | 0 | 0 |
| planned: 2.580.3, plugins from plan | jenkins/jenkins:2.580.3-jdk21 | started | 388 | 0 | 0 | 0 | 0 |

- as-is: **ec2 1.50.3** other: Required plugin is disabled: Trilead API Plugin (trilead-api)
- as-is: loaded in part (extensions failed): copyartifact, email-ext, git-server, github, ldap, mailer, scriptler, ssh-slaves, translation
- as-is: the container exited (state: false 5); the log ends: jenkins.InitReactorRunner$1#onTaskFailed: Failed GitLabConnection.migrate — java.lang.NullPointerException: Cannot invoke "com.dabsquared.gitlabjenkins.connection.GitLabConnectionConfig.getConnections()" because "descriptor" is null

