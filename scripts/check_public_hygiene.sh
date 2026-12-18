#!/usr/bin/env bash
# Public-release hygiene gate. The redaction tests intentionally contain
# synthetic secret-shaped fixtures; everywhere else these shapes are release blockers.
set -euo pipefail

secret_pattern='sk-proj-[A-Za-z0-9]|sk-ant-[A-Za-z0-9]|ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|BEGIN [A-Z ]*PRIVATE KEY'
secret_files=$( (git grep --untracked -l -E "$secret_pattern" -- . || true) | grep -Ev '(_test\.go|phase0/test_phase0\.py)$' || true)
if [ -n "$secret_files" ]; then
  echo "secret-shaped material outside approved test fixtures:" >&2
  echo "$secret_files" >&2
  exit 1
fi

personal_pattern='/Users/johnwang|file:///Users|苹果健康|指纹自动化|magpie-muse|Bevel|ai_proxy|EventHorizon|heat_service|云梯|Mac终端计划|LouApp|暗网|openkodo|commandcode-plan'
personal_files=$( (git grep --untracked -l -E "$personal_pattern" -- . || true) | grep -v '^scripts/check_public_hygiene.sh$' || true)
if [ -n "$personal_files" ]; then
  echo "personal paths or private project names found:" >&2
  echo "$personal_files" >&2
  exit 1
fi

if git ls-files -co --exclude-standard | grep -E '(^|/)last_real_eval\.json$' >/dev/null; then
  echo "real-session eval artifacts must not be tracked" >&2
  exit 1
fi

# Check raw Git identities, not .mailmap aliases. Include the entire message:
# squash merges can copy co-author trailers into an otherwise clean commit.
# Only report object IDs/field names on failure; never echo a rejected identity.
python3 - "$personal_pattern" "$secret_pattern" <<'PY'
import re
import subprocess
import sys


def git(*args):
    return subprocess.check_output(['git', *args]).decode('utf-8', 'replace')


blocked = re.compile('|'.join(sys.argv[1:]), re.I)
address = re.compile(r'[\w.+-]+@[\w.-]+\.[a-z]{2,}', re.I)
private = re.compile(r'(?:[0-9]+\+)?[\w.-]+@users\.noreply\.github\.com', re.I)


def check(oid, field, text):
    if blocked.search(text) or any(not private.fullmatch(mail) for mail in address.findall(text)):
        raise SystemExit(f'public hygiene: {oid[:12]}: review {field}')


def identity(oid, field, name, email):
    if (name, email) == ('GitHub', 'noreply@github.com'):
        return
    check(oid, field, name)
    if not private.fullmatch(email) or name.lower() != email.split('@')[0].split('+')[-1].lower():
        # Existing GitHub rebases used the account display name. Pin the
        # exception to these existing objects, never to a name or a new tip.
        if field == 'committer' and oid in historical:
            return
        raise SystemExit(f'public hygiene: {oid[:12]}: use a public handle and matching GitHub noreply for {field}')


historical = set()
baseline = 'bebdafabe48cbffaa721bf1216eb64e79cd24520'
objects = git('rev-list', 'HEAD').splitlines()
if baseline in objects:
    historical.update(git('rev-list', '-4', '--first-parent', baseline).splitlines())
for oid in objects:
    author, ae, committer, ce, message = git('show', '-s', '--format=%an%x00%ae%x00%cn%x00%ce%x00%B', oid).split('\0', 4)
    identity(oid, 'author', author, ae)
    identity(oid, 'committer', committer, ce)
    check(oid, 'commit message', message)
    for line in message.splitlines():
        if re.match(r'^\s*(co-authored-by|signed-off-by|reviewed-by|ack(?:ed)?-by)\s*:', line, re.I):
            pair = re.fullmatch(r'\s*([^<>]+?)\s*<([^<>]+)>\s*', line.split(':', 1)[1])
            if not pair:
                raise SystemExit(f'public hygiene: {oid[:12]}: malformed identity trailer')
            identity(oid, 'trailer', *pair.groups())
for row in git('for-each-ref', '--format=%(objectname)%00%(objecttype)%00%(taggername)%00%(taggeremail:trim)', 'refs/tags').splitlines():
    oid, kind, name, email = row.split('\0')
    if kind == 'tag':
        identity(oid, 'tagger', name, email)
        check(oid, 'tag message', git('cat-file', 'tag', oid).partition('\n\n')[2])
PY

echo "public hygiene: clean"
