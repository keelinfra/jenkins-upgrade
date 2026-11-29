#!/bin/sh
# Runs install.sh against release files in DIST, as the release workflow builds them: it
# must install the binary for this host, and must refuse one that does not match
# sha256sums.txt.
#
#   hack/test-install.sh DIST VERSION
set -eu

dist=$(cd "$1" && pwd)
version=$2
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail() { echo "test-install: FAIL: $*" >&2; exit 1; }

sh install.sh --base "file://$dist" --dir "$tmp/bin"
got=$("$tmp/bin/jenkins-upgrade" version)
[ "$got" = "jenkins-upgrade $version" ] || fail "installed binary says '$got'"

# An install from before the rename: the old binary becomes a link to the new one, and
# still runs, saying once on stderr that it was renamed.
mkdir "$tmp/old-bin"
printf '#!/bin/sh\necho jenkins-upgrade-check 0.1.0\n' > "$tmp/old-bin/jenkins-upgrade-check"
chmod 755 "$tmp/old-bin/jenkins-upgrade-check"
sh install.sh --base "file://$dist" --dir "$tmp/old-bin" > "$tmp/out"
[ "$(readlink "$tmp/old-bin/jenkins-upgrade-check")" = jenkins-upgrade ] || fail "the old name is not a link to jenkins-upgrade"
grep -q 'now links to jenkins-upgrade' "$tmp/out" || fail "did not say it linked the old name: $(cat "$tmp/out")"
old=$("$tmp/old-bin/jenkins-upgrade-check" version 2>"$tmp/err")
[ "$old" = "jenkins-upgrade $version" ] || fail "the old name says '$old'"
grep -q 'jenkins-upgrade-check is now called jenkins-upgrade' "$tmp/err" || fail "the old name gave no rename note: $(cat "$tmp/err")"
sh install.sh --base "file://$dist" --dir "$tmp/old-bin" > /dev/null
[ "$(readlink "$tmp/old-bin/jenkins-upgrade-check")" = jenkins-upgrade ] || fail "a second install broke the link"
[ ! -e "$tmp/bin/jenkins-upgrade-check" ] || fail "made an old-name link where there was none"

cp -R "$dist" "$tmp/bad"
for f in "$tmp"/bad/jenkins-upgrade_*; do printf x >>"$f"; done
if sh install.sh --base "file://$tmp/bad" --dir "$tmp/bad-bin" 2>"$tmp/err"; then
    fail "installed a binary that does not match its checksum"
fi
grep -q 'does not match its SHA-256' "$tmp/err" || fail "unexpected error: $(cat "$tmp/err")"
[ ! -e "$tmp/bad-bin/jenkins-upgrade" ] || fail "left a binary behind"
echo "test-install: ok ($got; the old name links to it; a damaged download was refused)"
