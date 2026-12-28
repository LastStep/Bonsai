# Bonsai

Bonsai keeps Claude Code agents inside the lines you draw for a project: it refuses an edit of a file you protect,
logs every step, and holds a session until the project's checks prove the work is done. One Go program, nothing else
to install.

[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/LastStep/Bonsai/ci.yml?label=CI)](https://github.com/LastStep/Bonsai/actions?query=workflow%3ACI)

![A first project in a terminal: bonsai init links it, bonsai check and bonsai status read it, a climb is refused with its next step, and after the person's bonsai update the climb is green](docs/demos/first-project.gif)

## What you get

| Part | What it does for you | Try |
|---|---|---|
| **Formats** | A task, a run report, a log line and a question to you each have one fixed shape, so a person and a program read them the same way | `bonsai check --schema bonsai.task` |
| **Packs** | Roles, lanes, templates and protocols, delivered to Claude Code as plugins at a locked commit | `bonsai update` |
| **The guard** | Judges every edit and shell command an agent makes; it refuses a change to a protected file with the reason, the next step and the rule. Several tasks can run at once, each agent held to its own (from 1.3.0) | `bonsai status` (the paths only a person changes) |
| **Task moves and stop** | A task's status changes by `bonsai task move`, which holds the move rules and logs who made it; a person halts a task's agents with `bonsai stop` (from 1.2.0) | `bonsai task move --help` |
| **The recorder** | Keeps a log of each session in `.bonsai/local/log/`: prompts, tool calls, the guard's decisions | `bonsai logs` |
| **The ladder** | Runs your project's checks, cheapest first, and writes the proof a session needs before it may end | `bonsai ladder --task T-0001` |

Every capability, area by area, with its limits and the open bugs that touch it: [`docs/features.md`](docs/features.md).

## How it works

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/demos/how-it-works-dark.svg">
  <img alt="How it works: an agent's edit or shell command goes to Bonsai's guard, which allows it or refuses it with the reason, the next step and the rule; each decision goes to the log in .bonsai/local/; at the end the ladder climbs the project's checks: red holds a named session, green lets it end with the work proven." src="docs/demos/how-it-works-light.svg">
</picture>

Every refusal names its next step, and whether an agent or a person takes it.

## Install

Three steps: download the release, check it (its SHA-256, then `gh attestation verify`: Bonsai's own release
workflow built it), and run its installer. You need `gh` 2.97 or newer, logged in.

**In one command.** A script in this repository takes the three steps for you, with every check, for the newest
release (or the version you put after it, as `sh get-bonsai.sh 1.0.2`), and runs the installer only once every check
passed. The script itself is main's file as fetched, over HTTPS from GitHub, not pinned to a release and not signed,
so read it before you run it (the archive it downloads is still checked, by its SHA-256 and its attestation). Fetch
it, read it, then run it:

```sh
# Linux and WSL, as yourself (not under sudo)
curl -fsSLO https://raw.githubusercontent.com/LastStep/Bonsai/main/install/get-bonsai.sh
sh get-bonsai.sh
```

```powershell
# Windows, in a normal PowerShell (not as administrator)
curl.exe -fsSLO https://raw.githubusercontent.com/LastStep/Bonsai/main/install/get-bonsai.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\get-bonsai.ps1
```

**Or one line at a time:**

> [!NOTE]
> These lines install 1.2.0. For another release or a pre-release, put its version from the
> [releases page](https://github.com/LastStep/Bonsai/releases) (`1.0.0-rc.1`) in place of `1.2.0` on every line.

<details>
<summary>Linux and WSL</summary>

```bash
cd "$(mktemp -d)"
curl -fsSLO https://github.com/LastStep/Bonsai/releases/download/v1.2.0/bonsai_1.2.0_linux_amd64.tar.gz
curl -fsSLO https://github.com/LastStep/Bonsai/releases/download/v1.2.0/checksums.txt
sha256sum -c --ignore-missing checksums.txt
gh attestation verify bonsai_1.2.0_linux_amd64.tar.gz -R LastStep/Bonsai --signer-workflow LastStep/Bonsai/.github/workflows/release.yml --source-ref refs/tags/v1.2.0 --deny-self-hosted-runners
tar -xzf bonsai_1.2.0_linux_amd64.tar.gz
sh install.sh
```

</details>

<details>
<summary>Windows (PowerShell, not as administrator)</summary>

```powershell
cd (New-Item -ItemType Directory (Join-Path $env:TEMP ("bonsai-" + [guid]::NewGuid())))
curl.exe -fsSLO https://github.com/LastStep/Bonsai/releases/download/v1.2.0/bonsai_1.2.0_windows_amd64.zip
curl.exe -fsSLO https://github.com/LastStep/Bonsai/releases/download/v1.2.0/checksums.txt
(Get-FileHash bonsai_1.2.0_windows_amd64.zip -Algorithm SHA256).Hash -eq ((Select-String -Path checksums.txt -SimpleMatch bonsai_1.2.0_windows_amd64.zip).Line -split ' ')[0]
gh attestation verify bonsai_1.2.0_windows_amd64.zip -R LastStep/Bonsai --signer-workflow LastStep/Bonsai/.github/workflows/release.yml --source-ref refs/tags/v1.2.0 --deny-self-hosted-runners
Expand-Archive bonsai_1.2.0_windows_amd64.zip -DestinationPath . -Force
powershell -NoProfile -ExecutionPolicy Bypass -File .\install.ps1
```

</details>

[`docs/install.md`](docs/install.md) says what each line proves, what to do when one fails, arm64, and the way back.
Bonsai's hook lines run the copy installed in `/usr/local/bin` or `C:\Program Files\Bonsai`, which only an
administrator writes, never one on the `PATH`: an agent cannot swap the program that judges it.

## A first project

From nothing to a first proof. You need `bonsai`, `git` and Claude Code (`bonsai status` names the oldest version
the pack needs). On a new machine, give git your name first: `git config --global user.name "<name>"` and
`git config --global user.email "<email>"`.

1. Make a folder and a repository:

   ```bash
   mkdir demo && cd demo && git init -b main
   ```

2. Link it to Bonsai's own pack, `base`. Its ref is a release tag (`base-v1.4.0`) or a 40-character
   commit; until the tag exists, take `main`'s commit, the first word the first line prints:

   ```bash
   git ls-remote https://github.com/LastStep/Bonsai refs/heads/main
   bonsai init --name demo --source https://github.com/LastStep/Bonsai --path packs/base --ref <commit>
   bonsai init --name demo --source https://github.com/LastStep/Bonsai --path packs/base --ref <commit> --yes
   ```

   The first `init` previews: at a terminal it asks; with none (a script, an agent) it ends refused, `needs-yes`,
   exit 4, writing nothing. With `--yes` it writes `bonsai.yaml` (a comment on every line), a block in `CLAUDE.md`,
   Bonsai's lines in `.claude/settings.json`, and in `.bonsai/` `STATE.md`, the tasks and sessions tables, a
   `.gitignore` and the lock; and, in Bonsai's home (`~/.bonsai`), an empty personal memory index.

3. Look at what you have:

   ```bash
   bonsai check
   bonsai status
   ```

   `check` says `no findings`, with a warning that the `base` plugin cannot be installed yet, and one
   (`config-uncommitted`) that what `init` wrote is not committed: commit it (`git add -A && git commit -m "link
   Bonsai"`) before you climb, since a climb and the stop gate refuse until `bonsai.yaml` is committed. It may also
   print a `Notes` block (releases not read, no install record yet): notes are information, not findings.

4. Open Claude Code in the folder, answer its question about trusting the folder (it starts on "No, exit", which
   quits Claude Code: choose "Yes, I trust this folder"), quit it, then run `bonsai update`.

   > [!NOTE]
   > The trust question is Claude Code's; Bonsai never answers it for you. `update` then lists the `base` plugin as
   > `installed`. Still `waiting`: open Claude Code there once more, quit it, and run `bonsai update` again.
   > A Claude Code session already open in the folder when `init` or `update` installs a pack's plugin loads the
   > pack's skills only after `/reload-plugins` in it, or a fresh start; `update` says so.

5. Open Claude Code there again and ask for something small: a line in `README.md` (step 6's rung passes on it). If Claude Code asks before an edit, that question is
   its own permission setting; Bonsai's guard is a separate check, which judges every edit and shell command and
   writes the session's log in `.bonsai/local/`. When `check` warns that a table lags behind, `bonsai check --write`
   rebuilds it.

6. Prove work with the ladder. In `bonsai.yaml`, replace `ladder_floor: []` and `ladder: []` with a rung (a command
   that checks your project; this one passes once `README.md` holds a line) and its number in the floor:

   ```yaml
   ladder_floor: [1]
   ladder:
     - rung: 1
       name: readme exists
       kind: command
       command: "test -s README.md"
       required: true
       timeout_s: 60
   ```

   Write a task file in `work/tasks/`, named `<id>-<slug>.md` (`T-0001-first-proof.md`). This is the least a first
   task needs; `bonsai check --schema bonsai.task` prints every field and the `base:task` skill has the full template:

   ```markdown
   ---
   format: bonsai.task/1
   id: T-0001
   title: First proof
   status: todo
   lane: null
   done_when:
     - "README.md holds a line"
   depends_on: []
   blocked_by: null
   created: 2026-10-22
   started: null
   finished: null
   labels:
     bonsai.ladder: []
     bonsai.allows: []
     bonsai.wants: []
   ---

   # First proof
   ```

   Start it: in a terminal of your own, `bonsai task move T-0001 running --yes` (from Bonsai 1.2.0, the one way a task's
   status changes).

   Run `bonsai check --write` once more: it clears the warning that the tables lag behind the new task. Commit
   everything (`git add -A && git commit -m "first rung"`: a climb needs a clean tree), then climb:

   ```bash
   bonsai ladder --task T-0001
   ```

   The first climb is refused, `config-looser`: a new rung runs a command, so a person accepts it on this machine
   first. Run `bonsai update`, then the climb again: `GREEN: 1 of 1 rungs green`. `update` heads its output with what
   it recorded: the settings for the checks, looser than the ones accepted before.

   > [!IMPORTANT]
   > Run that `bonsai update` in a terminal of your own. Bonsai refuses it from a Claude Code session, so an agent
   > cannot accept looser checks for itself.

   To have the ladder hold Claude Code to the work, start it with the task named (its `status` must read `running`,
   as the step above leaves it, or the stop gate finds no task to hold): `BONSAI_TASK=T-0001 claude`. Each
   time the session tries to end, its stop gate sends it back with what is missing, until a run report for the task
   is in `work/runs/` (`R-<YYYY-MM-DD>-T-0001.md`; `bonsai check --schema bonsai.run`) and the task's climb is green
   at the commit it ends on, with nothing uncommitted. Claude Code lets a turn end after eight blocks in a row; each
   block is in the log. A session started without `BONSAI_TASK` is not held.

Every command takes `--help`, and every one but `hook` takes `--json`; `bonsai --help --json` prints every command,
flag and exit code as one document.

## A real session

![A Claude Code session in a linked project: the guard refuses an edit of bonsai.yaml with its next step, the stop gate holds the session while the tests are red, Claude fixes the work and the climb goes green](docs/demos/session.gif)

A real Claude Code session, sped up where nothing happens. The full showcase, about three minutes with captions, is
[`docs/demos/showcase.mp4`](docs/demos/showcase.mp4) (GitHub plays it when clicked).

How it was made: a person filmed the [clip set](docs/demos/clips/README.md) in their own terminal on the installed
Bonsai, with `film.sh`, and [`docs/demos/edit.sh`](docs/demos/edit.sh) cuts the clips into this GIF, the first picture
and the showcase.

## What it is not

Bonsai applies no action on its own: a task moves only when someone runs `bonsai task move`, and it never approves,
lands work or starts an agent. It has no daemon, no network service, no terminal UI and no screens of its own: dashboards, notifications and deploys are its users' to build.

## More

- **Packs.** `base` ([`packs/base/`](packs/base/)) is Bonsai's own: its documents' templates and operating skills,
  the walls that keep agents out of files holding keys and logins, and Bonsai's five labels; it carries no code. [`packs/template/`](packs/template/) is a minimal pack to start a new one from. `workflow`, the
  roles, lanes and protocols for a team of agents, lives in
  [`LastStep/bonsai-workflow`](https://github.com/LastStep/bonsai-workflow).
- **Platforms.** Linux (and WSL) and Windows, where CI runs the tests. Releases are also built for macOS, untested
  and with no installer.
- **The old product, 0.4.3**, gets no further releases. Its source is at tag
  [`v0.4.3`](https://github.com/LastStep/Bonsai/tree/v0.4.3), and `brew install LastStep/tap/bonsai` still installs
  it; this Bonsai refuses a workspace 0.4.3 made (`old-workspace`, exit 4) and leaves it as it is.
- **The design:** what Bonsai is for, [`design/one-pager.md`](design/one-pager.md); what it is exactly,
  [`design/bonsai-spec.md`](design/bonsai-spec.md); the formats, [`design/contract.md`](design/contract.md) and
  [`formats/`](formats/); every list the code holds, [`docs/reference/lists.md`](docs/reference/lists.md); what
  changed, [`CHANGELOG.md`](CHANGELOG.md); how work is done here, [`CONTRIBUTING.md`](CONTRIBUTING.md); security
  problems, [`SECURITY.md`](SECURITY.md).

## Licence

[MIT](LICENSE).
