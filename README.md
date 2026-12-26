<a href="https://keelinfra.io/jenkins/upgrade-matrix/">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/readme/hero-dark.svg">
    <img alt="jenkins-upgrade: every LTS line since 2.60.3, upgraded to 2.580.2 in a rehearsal with the 300 most installed plugins. Replacing only the core, 12 lines do not start and 12 start with plugins failing, 13.6% of reporting controllers; going through the planned stops, 38 of 38 load every plugin." src=".github/readme/hero-light.svg" width="100%">
  </picture>
</a>

<p align="center">
  <a href="https://github.com/keelinfra/jenkins-upgrade/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/keelinfra/jenkins-upgrade/ci.yml?branch=main&style=flat-square&label=CI&labelColor=0b2239"></a>
  <a href="https://github.com/keelinfra/jenkins-upgrade/tree/matrix"><img alt="Upgrade matrix" src="https://img.shields.io/github/actions/workflow/status/keelinfra/jenkins-upgrade/experiment.yml?style=flat-square&label=upgrade%20matrix&labelColor=0b2239"></a>
  <a href="https://github.com/keelinfra/jenkins-upgrade/releases"><img alt="Release" src="https://img.shields.io/github/v/release/keelinfra/jenkins-upgrade?style=flat-square&label=release&labelColor=0b2239&color=b06d10"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/keelinfra/jenkins-upgrade?style=flat-square&labelColor=0b2239&color=b06d10"></a>
  <a href="LICENSE"><img alt="License: Apache-2.0" src="https://img.shields.io/badge/license-Apache--2.0-b06d10?style=flat-square&labelColor=0b2239"></a>
</p>

<p align="center">
  <a href="https://keelinfra.io/jenkins/upgrade-matrix/"><b>The matrix</b></a> &nbsp;·&nbsp;
  <a href="#use-it-with-an-ai-agent"><b>For AI agents</b></a> &nbsp;·&nbsp;
  <a href="#rehearse-your-own-controller"><b>Rehearse yours</b></a> &nbsp;·&nbsp;
  <a href="#upgrade-a-little-every-week"><b>Every week</b></a> &nbsp;·&nbsp;
  <a href="#check-the-plugins-you-run-today"><b>Check plugins</b></a> &nbsp;·&nbsp;
  <a href="#install"><b>Install</b></a> &nbsp;·&nbsp;
  <a href="#quick-start"><b>Quick start</b></a>
</p>

<br>

Tested upgrade paths for Jenkins: the last release of every LTS line since 2.60.3, upgraded
to the current LTS in a rehearsal, with what broke and the stops that work. Read the
[upgrade matrix](https://keelinfra.io/jenkins/upgrade-matrix/), hand its data to the AI agent
that is doing your upgrade, or run the CLI to rehearse your own controller.

## The upgrade matrix

We upgraded a controller with the 300 most installed plugins from the last release of every
LTS line since 2.60.3 to 2.580.2 (2026-10-31).

| | Replacing only the war, package or image | Going through the planned stops |
| --- | --- | --- |
| **Jenkins does not start** | 12 of 38 lines | none |
| **Starts, some plugins fail** | 12 more | none |
| **Every plugin loads** | 14, from 2.401.3 on | **all 38** |

13.6% of the controllers that report usage are on the 24 lines where the core-only upgrade
breaks. From 2.346.3 or older it fails even with network access: 2.580.x no longer ships the
plugins that were split out of core, and Jenkins does not download them when it starts. The
2.580.1 run on 2026-10-21 came out the same.

- The table and what it means: [keelinfra.io/jenkins/upgrade-matrix](https://keelinfra.io/jenkins/upgrade-matrix/)
- The plan and summary for every row: the [matrix branch](https://github.com/keelinfra/jenkins-upgrade/tree/matrix)
- The data: [`2.580.2/matrix.json`](https://raw.githubusercontent.com/keelinfra/jenkins-upgrade/matrix/2.580.2/matrix.json)

The "Upgrade matrix" workflow runs it again from every LTS line whenever a new LTS is out.

> [!NOTE]
> Upgrading an old controller is rarely one step. Jenkins 2.346.3 cannot go straight
> to today's LTS: no Java version runs both, so the controller and every agent have
> to change Java on the way, and the plugin versions you can install depend on the
> core you are on at each stop. Plugins that break on an API change (the move to
> Jakarta EE 9 in 2.475, for example) do not show it in any metadata: they fail when
> Jenkins starts.

## Use it with an AI agent

`matrix.json` has one row per starting line and plugin count (`top`: 100 or 300). In a row:

- `from` is the starting release, the last of its LTS line.
- `asIs` is what happened when only the core was replaced: `started`, and the plugins in
  `brokenNames`.
- `stops` is the tested path, in order. Each stop has the `core` to upgrade to and the `java`
  it ran on. Use `java`, not `planJava`: `java` is what the rehearsal needed, and it is newer
  where a plugin required it (from 2.150.3 or older, the gradle plugin needs Java 11 at the
  2.346.3 stop, where the plan alone says Java 8).

A prompt you can give the agent:

```text
Upgrade my Jenkins controller from <current version> to 2.580.2. Use the tested path in
https://raw.githubusercontent.com/keelinfra/jenkins-upgrade/matrix/2.580.2/matrix.json:
take the row with "top": 300 whose "from" is the last release of my LTS line, and go through
its "stops" in order. Before the first stop, back up JENKINS_HOME and update every plugin on the
current version. At each stop, switch the controller and every agent to the stop's "java",
upgrade the core to the stop's "core", start Jenkins, check that every plugin loaded, and
update every plugin before going on to the next stop.
```

The row is a reference for a typical controller. If yours is on an earlier release of the
line, or runs plugins outside the 300 most installed, rehearse your own plugin list with the
CLI below. Agents that cannot move to a newer Java (AIX, Solaris, HP-UX, old Linux) can stay
connected with [Agent8](https://github.com/keelinfra/agent8).

## Rehearse your own controller

`jenkins-upgrade` covers the whole upgrade:

1. **plan** works out the path (the Java version and the core for each stop), the
   plugin versions for each step including new dependencies, and what the update
   center already knows is wrong: security warnings today and after the upgrade,
   deprecated plugins, plugins no longer distributed, and agents that cannot follow
   (for example Solaris, HP-UX or old AIX agents that have no new enough Java).
   With `--runbook` it also writes the commands for the upgrade and the rollback,
   for a Debian or RPM package, a war or the Docker image.
2. **dry-run** starts the target Jenkins in a throwaway Docker container, with no
   network and no executors, with your plugin set and, with `--home`, a copy of your
   configuration: jobs, folders, nodes, credentials and settings, without build
   records. It reports what failed, grouped by cause, why, and what to do: a plugin
   that needs a newer core or Java, a missing or too old dependency, a plugin built
   for the pre-Jakarta servlet API, the jobs that would disappear and the plugin
   they need, the settings Jenkins could no longer read.

   With `--home` it also checks your pipelines, without running any. From the last
   successful build of each Pipeline job it takes what that build ran: the
   Jenkinsfile, the scripts it loaded, the shared library code and the steps it
   executed. Jenkins already keeps all of it in the build record, so there is no Git
   checkout and no credential. On the target version, every script must still
   compile and every step must still exist. A pipeline that fails either check
   worked before the upgrade and would break after it, for example a step whose
   plugin is gone or a class a library imports that a plugin removed.
3. **verify** checks the real controller right after the upgrade against a
   snapshot from before (plugins, jobs and folders, agents, settings) and says GO or
   ROLL BACK, and why.

## Upgrade a little, every week

Upgrades go wrong when they are rare: a year of plugin releases and three LTS lines in one
jump. The matrix above shows it: replacing only the core breaks on the old lines and is clean
from 2.401.3 on. `next` keeps a controller close to the current LTS, one rehearsed step at a
time:

```sh
jenkins-upgrade next --home /var/lib/jenkins -o next.md --runbook runbook.md --install deb
```

<img alt="jenkins-upgrade next on a Jenkins 2.541.3 controller with 84 plugins and 3 pipelines: it picks the step to 2.555.3 with 14 plugin updates, starts it offline in a throwaway container, and says GO: 84 of 84 plugins loaded, 3 of 3 jobs came back, 3 pipelines compile and find their steps, switch from Java 17 to 21 first, fixes the warnings of 2 plugins. Then the report and runbook files." src=".github/readme/next.gif" width="100%">

<sub>A real run on a test controller: 13 seconds with the plugins and the Jenkins image already downloaded. The GIF shortens the wait while Jenkins starts.</sub>

It reads the core and plugins from JENKINS_HOME (or a copy or backup of it), picks the next
small step, and rehearses it with your configuration and pipelines in a throwaway container:

- **Plugins first.** Any plugin with a newer release the running core can load: the step
  updates plugins and leaves the core alone.
- **Then the core, one LTS line at a time.** Plugins current: the step moves to the newest
  release of your LTS line, or else to the newest release of the next line. It never skips a
  line, and says how far behind the newest LTS you are and which Java the step needs.

The report starts with **GO** (exit 0), **NO GO** (exit 1, with what failed and what to do),
or **UP TO DATE**. With `-o`, the terminal gets the short version shown above. On GO, `--runbook` has the commands for that one step: back up, update,
start in quiet mode, verify, and restore the backup if verify says ROLL BACK. Next week it
picks the step after it.

Run it on a schedule, wherever Docker can read JENKINS_HOME or a backup of it. The pipeline
check needs the build records too: each job's last successful `build.xml` and
`workflow-completed` directory (logs and archived artifacts are not read). From a backup
without them, `next` still rehearses plugins and configuration, and says the pipelines were
not checked.

- [`examples/weekly/jenkins-upgrade-next.service`](examples/weekly/jenkins-upgrade-next.service)
  and [`.timer`](examples/weekly/jenkins-upgrade-next.timer): a systemd timer on the controller
  host, every Monday morning.
- [`examples/weekly/Jenkinsfile`](examples/weekly/Jenkinsfile): a weekly job in Jenkins itself,
  on an agent with Docker that can read your newest backup. A NO GO fails the build, so your
  usual notifications tell you.

## How the upgrade stays safe for users

The runbook follows the same method for every install type:

- Rehearse on a copy until it is clean. Nothing reaches users or other systems.
- In the window, Jenkins stops taking new builds and waits for running ones to
  finish (quiet down), so nothing is killed. Then it stops and is backed up.
- The new version starts in quiet mode: an init script from `jenkins-upgrade
  probe --quiet` keeps builds from starting and records what loaded and what did not.
- `verify` says GO or ROLL BACK. On GO you cancel quiet mode and users are back.
  On ROLL BACK you restore the backup and the old version; since no build ran on the
  new version, nothing is lost.

Downtime is the time to stop, back up, start and verify. Open-source Jenkins cannot
be upgraded with no downtime at all: two controllers cannot share one JENKINS_HOME.

## Install

On Linux or macOS (amd64 or arm64):

```sh
curl -fsSL https://github.com/keelinfra/jenkins-upgrade/releases/latest/download/install.sh | sh
```

It downloads the binary for your system from the latest release, checks it against
the release's `sha256sums.txt`, and installs it in `/usr/local/bin`, or `~/.local/bin`
when that is not writable. `sh -s -- --dir DIR --version 0.2.0` chooses the place and
the release. On Windows, download `jenkins-upgrade_windows_amd64.exe` from the
[releases](https://github.com/keelinfra/jenkins-upgrade/releases). It is one
static binary with no dependencies; `dry-run` also needs Docker. With Go 1.24 or newer,
`go install github.com/keelinfra/jenkins-upgrade/cmd/jenkins-upgrade@latest`
works too.

## Quick start

Get your plugin list. In **Manage Jenkins → Script Console** run:

```groovy
Jenkins.instance.pluginManager.plugins.sort{it.shortName}.each{println "${it.shortName}:${it.version}"}
```

Save the output as `plugins.txt`, then:

```sh
jenkins-upgrade plan --plugins-file plugins.txt --core 2.426.3 --to lts \
  -o plan.md --json plan.json --runbook runbook.md --install deb
jenkins-upgrade dry-run --plan plan.json --home /path/to/jenkins_home -o rehearsal.md   # needs Docker
```

Or let it read the controller (GET requests only, see below):

```sh
export JENKINS_TOKEN=...   # an API token, ideally of a read-only user
jenkins-upgrade collect --url https://jenkins.example.com --user me -o snapshot.json
jenkins-upgrade plan --snapshot snapshot.json --to lts -o plan.md --json plan.json
```

`collect` also records each agent's OS and Java version, so the plan can say which
agents will not reconnect after the upgrade. The Java version comes from the Versions
Node Monitors plugin (`versioncolumn`) when it is installed, and otherwise from each
online agent's System Information page, which needs Overall/Administer.

## Check the plugins you run today

Not upgrading yet? `check` looks at the plugin list as it is, with no upgrade:

```sh
jenkins-upgrade check --plugins-file plugins.txt --core 2.426.3 -o check.md
jenkins-upgrade check --snapshot snapshot.json --fail-on security,deprecated   # exits 1, for a CI job
```

The report has three parts:

- **Fix first**: security advisories that affect the installed version, and the release that
  fixes them: one your core can load, one that needs a core upgrade, or none.
- **Replace or remove**: deprecated and withdrawn plugins, what replaces each, and which
  installed plugins still need it.
- **Keep an eye on**: plugins up for adoption, without a release in two years
  (`--stale-years`), or with a health score of 60 or less.

Jenkins shows the warnings, deprecations and adoption notices on its installed plugins page,
one plugin at a time (and the health score since 2.516). It does not say what replaces a
deprecated plugin. [`replacements/replacements.json`](replacements/replacements.json) does, for
50 plugins, each entry with its source; add your own with `--replacements`. On the update center
of 2026-11-29, 51 of the 300 most installed plugins were deprecated, up for adoption, or had a
security warning no release fixes. Corrections and new entries are welcome as pull requests.

## What it reads, what it sends

<details>
<summary>GET requests only to the controller, public update center data, and a container with no network</summary>

- `collect` and `verify` send GET requests to the controller (core version and job
  names, plugins, agents; without `versioncolumn`, one more per online agent for its
  Java; after an upgrade, one per agent that did not come back, for its connection
  log) and refuse any other method. They write nothing to the
  controller and need no plugin on it. The token is read from `JENKINS_TOKEN` so it
  stays out of shell history.
- `plan`, `check` and `next` download public data from the Jenkins update center
  (`updates.jenkins.io`): plugin releases, security warnings, deprecations, adoption
  labels and health scores. They send nothing about your controller.
- `next` also reads the list of Jenkins releases from
  `repo.jenkins-ci.org`, to know the LTS releases, and reads JENKINS_HOME's files without
  changing them; it rehearses the step as `dry-run` does.
- `dry-run` and `download` fetch the plugin files from the update center and check
  their SHA-256 (plugins the update center no longer lists come from its archive,
  which has no checksum). `dry-run` starts `jenkins/jenkins:<version>-jdk<N>` with
  `--network none`. With `--home`, the configuration files of JENKINS_HOME, including
  `secret.key` and `secrets/` so credentials still decrypt, are copied into the
  container (no image is built); the container and its work directory are removed
  afterwards unless you pass `--keep`. For the pipeline check it reads one build of
  each Pipeline job, its last successful one, and takes only the scripts in
  `build.xml`, the step names from its flow nodes and the shared library code in
  `libs/`. It copies nothing else: no build logs, artifacts or parameters. `--no-pipelines` skips
  the check.
- The probe script writes one file, `jenkins-upgrade-probe.json`, into
  JENKINS_HOME. With `--quiet` it also puts Jenkins into quiet mode; nothing else.

</details>

## Limits

- A plugin that loads can still break at run time: a step that behaves differently,
  a UI page, an integration. The rehearsal tells you what fails at startup, and which
  pipelines would no longer compile or find their steps. It does not run them.
- The pipeline check looks up the steps that each job's last successful build ran.
  A step in a branch that build did not take is compiled, not looked up.
- Private plugins (not on the update center) are listed but not rehearsed.
- The rehearsal has no network, so whatever a plugin does with an outside system
  (an SCM, a cloud, an LDAP server) is not exercised.
- `verify` compares job names four folder levels deep.

## Commands

<details>
<summary>All commands and flags, and the script behind the matrix</summary>

```
jenkins-upgrade collect  --url URL --user USER [-o snapshot.json]
jenkins-upgrade next     (--home JENKINS_HOME | --snapshot snapshot.json | --plugins-file FILE --core VERSION)
                         [--no-rehearse] [--plan-out plan.json] [--runbook runbook.md --install deb|rpm|war|docker]
jenkins-upgrade check    (--snapshot snapshot.json | --plugins-file FILE --core VERSION) [--fail-on KINDS]
                         [--stale-years N] [--replacements FILE] [--json check.json]
jenkins-upgrade plan     (--snapshot snapshot.json | --plugins-file FILE --core VERSION) [--to lts]
                         [--runbook runbook.md --install deb|rpm|war|docker]
jenkins-upgrade dry-run  (--plan plan.json [--step N] | --plugins-file FILE --core VERSION [--resolve] [--from VERSION]) [--home DIR]
jenkins-upgrade download --plan plan.json [--step N] --dir DIR
jenkins-upgrade probe    [--quiet]
jenkins-upgrade verify   --before before.json --url URL --user USER [--plan plan.json] [--core VERSION]
                         [--home JENKINS_HOME] [--log FILE]
jenkins-upgrade resolve  --core VERSION (--plugins-file FILE | --names a,b | --top-plugins CSV --top N)
```

`hack/experiment.sh` rehearses a typical controller (the most installed plugins
from the Jenkins usage statistics) going from an older version to the current LTS:
once with only the core swapped, and at every stop of the plan. The "Upgrade matrix"
workflow runs it from the last release of every LTS line since 2.60.3 whenever a new
LTS is out, and publishes the table to the
[matrix branch](https://github.com/keelinfra/jenkins-upgrade/tree/matrix).

</details>

## Status and get involved

jenkins-upgrade is new (0.x): commands and report formats may still change. It gets free
security updates until at least 31 December 2031.

An upgrade that went differently from the matrix, a plugin the rehearsal missed, or a bug in the
CLI: [open an issue](https://github.com/keelinfra/jenkins-upgrade/issues), where the answer
helps the next person too. Pull requests are welcome. Security problems go to
[SECURITY.md](SECURITY.md).

## License

Apache-2.0

<br>

<p align="center">
  <a href="https://keelinfra.io"><img alt="keelinfra" src="https://raw.githubusercontent.com/keelinfra/.github/main/assets/logo.svg" width="28"></a>
  <br>
  <sub>
    Part of <a href="https://keelinfra.io"><b>keelinfra</b></a>: tested, open-source builds for CI that can't upgrade yet.<br>
    <a href="https://github.com/keelinfra/agent8">Agent8 for Jenkins</a> &nbsp;·&nbsp;
    <a href="https://github.com/keelinfra/jenkins-extended-security">Extended Security for Jenkins 2.541.x</a> &nbsp;·&nbsp;
    <a href="https://github.com/keelinfra/aix-runner">AIX Runner for GitLab</a>
  </sub>
</p>
