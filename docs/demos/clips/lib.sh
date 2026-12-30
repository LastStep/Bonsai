# lib.sh: the steps film.sh uses to make a clip's project off camera. Sourced by film.sh, never run alone. POSIX sh.
# Needs CLIP_BIN (the bonsai to show), CLIP_REF (the pack's commit), PACK_SOURCE (where it is fetched from), CLIPS (this folder), and BONSAI_HOME already
# exported by film.sh for the clip. Each function takes the project's folder.

# mk_base DIR RUNG: a git project linked to Bonsai's base pack with task T-0001 running and its run report, and a
# word counter whose tests fail (two). RUNG=1 puts the tests in the ladder as rung 1 (on the floor); RUNG=0 leaves the
# ladder empty. Committed.
mk_base() {
  d=$1; rung=$2
  today=$(date -u +%Y-%m-%d)
  rm -rf "$d"; mkdir -p "$d"; cd "$d" || return 1
  git init -q -b main
  git config user.name demo; git config user.email demo@example.invalid
  "$CLIP_BIN" init --name demo --source "$PACK_SOURCE" --path packs/base --ref "$CLIP_REF" --yes || return 1
  cat > words.py <<'PY'
def count_words(text):
    """How many words are in text."""
    return len(text.split(" "))
PY
  cat > test_words.py <<'PY'
import unittest

from words import count_words


class CountWords(unittest.TestCase):
    def test_plain(self):
        self.assertEqual(count_words("one two three"), 3)

    def test_extra_spaces(self):
        self.assertEqual(count_words("one  two   three"), 3)

    def test_empty(self):
        self.assertEqual(count_words(""), 0)


if __name__ == "__main__":
    unittest.main()
PY
  printf '%s\n' '__pycache__/' '.claude/settings.local.json' > .gitignore
  if [ "$rung" = 1 ]; then
    python3 -I - <<'PY'
p = "bonsai.yaml"
s = open(p).read()
s = s.replace("ladder_floor: []", "ladder_floor: [1]").replace("\nladder: []\n", "\nladder:\n  - rung: 1\n    name: tests\n    kind: command\n    command: python3 -m unittest -q\n    required: true\n")
open(p, "w").write(s)
PY
  fi
  mkdir -p work/tasks work/runs
  printf '%s\n' '---' 'format: bonsai.task/1' 'id: T-0001' 'title: "Count words across extra spaces"' 'status: running' 'lane:' 'done_when:' '  - "the tests pass and the ladder is green"' 'depends_on: []' 'blocked_by:' "created: $today" "started: $today" 'finished:' 'labels: {}' '---' '' '# Count words across extra spaces' '' 'count_words miscounts text with more than one space between words.' > work/tasks/T-0001-count-words.md
  printf '%s\n' '---' 'format: bonsai.run/1' "id: R-$today-T-0001" 'task: T-0001' 'role: builder' 'model: sonnet' "started: $today 08:00" 'finished: null' 'outcome: running' 'commits: []' 'labels: {}' '---' '' '# Run: count words across extra spaces' '' '> Opened at the start of the session and added to as it goes.' '' '## What is different now' '' 'Nothing yet.' > "work/runs/R-$today-T-0001-count-words.md"
  git add -A && git commit -qm "link to Bonsai, a word counter and its tests"
}

# mk_update DIR: the person's step: records the settings (and installs the packs' plugin); committed.
mk_update() {
  cd "$1" || return 1
  "$CLIP_BIN" update --yes || return 1
  git add -A; git diff --cached --quiet || git commit -qm "bonsai update"
}

# mk_local DIR [MODE]: the clip's own Claude Code rules in .claude/settings.local.json (out of git): the commands the story
# needs run without Claude Code's own permission question (Bonsai's guard still judges every call), and Bonsai's status
# line sits in Claude Code's bar. Narrow rules only: no blanket Bash allow. MODE dontAsk (clips 12 to 15) refuses what the
# rules do not name, so no take waits on a question no one answers; CLIP_NO_SHELL=1 takes the shell tool away as well.
mk_local() {
  cd "$1" || return 1
  deny=; [ "${CLIP_NO_SHELL:-}" != 1 ] || deny='"Bash"'
  cat > .claude/settings.local.json <<JSON
{
  "statusLine": {"type": "command", "command": "$CLIP_BIN status --line"},
  "permissions": {
    "defaultMode": "${2:-acceptEdits}",
    "deny": [$deny],
    "allow": [
      "Read(./**)",
      "Edit(./**)",
      "Write(./**)",
      "Skill",
      "Bash(*bonsai check*)",
      "Bash(*bonsai now*)",
      "Bash(python3 -m unittest:*)",
      "Bash(*bonsai ladder*)",
      "Bash(*bonsai status*)",
      "Bash(*bonsai ask*)",
      "Bash(*bonsai update*)",
      "Bash(git status:*)",
      "Bash(git diff:*)",
      "Bash(git add:*)",
      "Bash(git commit:*)",
      "Bash(git log:*)",
      "Bash(echo:*)",
      "Bash(tail:*)",
      "Bash(head:*)",
      "Bash(cat:*)",
      "Bash(ls:*)",
      "Bash(jq:*)",
      "Bash(grep:*)"
    ]
  }
}
JSON
}

# mk_red DIR: a red climb is recorded, so the stop gate has a result to read.
mk_red() {
  cd "$1" || return 1
  "$CLIP_BIN" ladder --task T-0001 >/dev/null 2>&1 || true
}

# mk_prep DIR: Claude Code is started twice in the project off camera (prep.tape), as a person's first start would, so
# the next mk_update installs the packs' plugin.
mk_prep() {
  ( cd "$1" && vhs -o "$1/../prep.mp4" "$CLIPS/prep.tape" ) >/dev/null 2>&1
}

# mk_protect DIR GLOB...: adds paths to the project's protected list.
mk_protect() {
  cd "$1" || return 1
  shift
  python3 -I - "$@" <<'PY'
import re, sys
s = open("bonsai.yaml").read()
n, k = re.subn(r"(?m)^(protected: \[[^\]]*)\]", lambda m: m[1] + "".join(f', "{g}"' for g in sys.argv[1:]) + "]", s)
if k != 1:
    sys.exit("bonsai.yaml: no one-line protected list to add to")
open("bonsai.yaml", "w").write(n)
PY
}

# mk_shop DIR: a payments/ folder, on the protected list. Committed.
mk_shop() {
  mk_protect "$1" "payments/**" || return 1
  mkdir -p payments
  printf '%s\n' 'def total(prices):' '    return sum(prices)' > payments/checkout.py
  git add -A && git commit -qm "payments, protected"
}

# mk_two DIR [STATUS]: docs/ and src/, both protected, and two tasks (running, or STATUS), each allowed one of them.
# T-0001 and its report go, so the two are the only tasks. Committed.
mk_two() {
  st=${2:-running}
  mk_protect "$1" "docs/**" "src/**" || return 1
  mkdir -p docs src
  printf '%s\n' '# Usage' '' 'Open the settings page.' > docs/usage.md
  printf '%s\n' 'LIGHT = "#ffffff"' > src/theme.py
  git rm -q work/tasks/T-0001-count-words.md work/runs/R-*-T-0001-count-words.md
  mkdir -p work/tasks
  mk_task T-0002 "Write up dark mode" docs "$st"
  mk_task T-0003 "Build dark mode" src "$st"
  git add -A && git commit -qm "two tasks"
}

# mk_task ID TITLE FOLDER STATUS: one task file, allowed FOLDER/**. For mk_two, in the project's folder.
mk_task() {
  day=$(date -u +%Y-%m-%d); from=$day; [ "$4" = running ] || from=
  printf '%s\n' '---' 'format: bonsai.task/1' "id: $1" "title: \"$2\"" "status: $4" 'lane:' 'done_when:' '  - "the ladder is green"' 'depends_on: []' 'blocked_by:' "created: $day" "started: $from" 'finished:' 'labels:' "  bonsai.allows: [\"$3/**\"]" '---' '' "# $2" > "work/tasks/$1-$3.md"
}

# mk_claude DIR [EXTRA]: the project a Claude Code clip starts in: linked, the packs' plugin installed, rules, a red climb.
# EXTRA is one more step on the project (mk_shop, mk_two) before Claude Code first starts in it.
mk_claude() {
  d=$1
  mk_base "$d" 1 || return 1
  if [ -n "${2:-}" ]; then "$2" "$d" || return 1; fi
  mk_prep "$d"
  said=$(mk_update "$d") || return 1
  printf '%s\n' "$said"
  case $said in *" waiting  base@"*)   # Claude Code had not registered the pack yet: once more
    mk_prep "$d"
    mk_update "$d" || return 1 ;;
  esac
  mk_local "$d" "${2:+dontAsk}" || return 1
  [ "${2:-}" = mk_two ] || mk_red "$d"
  cd "$d" && git status --short
}
