<h1>
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/bonsai-logo-dark.svg">
  <img alt="Bonsai" src="docs/brand/bonsai-logo-light.svg" height="80">
</picture>
</h1>

**Guardrails for your coding agents.** Bonsai keeps Claude Code inside the lines you draw for a project. It stops
edits you never allowed, logs what each agent does, and holds a session on a task until your own checks prove the work.

[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/LastStep/Bonsai/ci.yml?label=CI)](https://github.com/LastStep/Bonsai/actions?query=workflow%3ACI)

[Install](#install) · [Start](#start) · [Everyday use](docs/everyday.md) · [Everything it does](docs/features.md) ·
[For agents](#if-you-are-an-agent)

![Claude Code says a fix is done. Bonsai sends it back, because the last run of the tests is red. The agent commits, runs the checks, and they turn green.](docs/demos/not-done.gif)

*The agent says it is done. The tests are red, so Bonsai sends it back until they are green.*

## How it works

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/demos/how-it-works-dark.svg">
  <img alt="Bonsai's five layers around the agents in a project. Packs: your roles, templates and rules load into every session. Tasks: each agent gets a task, and only the guarded files that task allows. Guard: every edit and command is judged first; a refusal says why, and what to do next. Ladder: your own checks run on the work; on red, a session on a task is sent back. Records: who did what, when and why, kept for the next session to read." src="docs/demos/how-it-works-light.svg">
</picture>

It is one Go program with nothing else to install. It runs when Claude Code calls it or when you type it, and the log
stays on your machine.

## Install

You need `gh` 2.97 or newer, logged in. The script downloads the newest release, checks its SHA-256 and that GitHub
built it from Bonsai's own workflow, and only then runs its installer. Fetch it, read it, run it:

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

[`docs/install.md`](docs/install.md) has the same steps one line at a time, what each one proves, how to
[upgrade](docs/install.md#upgrading), and the way back.

## Start

In a project of yours, in a terminal of your own. `init` shows every file and setting it would write, then asks:

```bash
bonsai init --name my-project --source https://github.com/LastStep/Bonsai --path packs/base --ref base-v1.5.0
git add -A && git commit -m "link Bonsai"
```

Open Claude Code there once, trust the folder, quit it, and run `bonsai update`. Now draw your first line: add what
agents must leave alone to the `protected` list in `bonsai.yaml`, and commit it.

```yaml
protected: [".claude/**", "bonsai.yaml", ".bonsai/lock.json", "payments/**"]
```

From then on an agent's edit there is refused, unless its running task allows it:

![Asked to add a card fee in payments/checkout.py, Claude Code tries the edit. Bonsai refuses it: the file is on the protected list, and the running task does not allow it.](docs/demos/refused.gif)

[A first project](docs/first-project.md) walks from an empty folder to a task and its first proof.

## What you type

| Command | What it does |
|---|---|
| `bonsai status` | Show where the project stands |
| `bonsai task move T-0002 running` | Move a task; the rules are checked, and the move is logged |
| `bonsai ladder --task T-0002` | Run your checks on the work, and record the proof |
| `bonsai agents` | Show who is working on what |
| `bonsai stop T-0002 --why "wrong approach"` | Stop a task's agents at their next step |
| `bonsai asks` | Show the questions agents have for you |
| `bonsai bug add --title "..."` | File a bug, as one file in the project |

In Claude Code you can ask for most of these in plain words. [Everyday use](docs/everyday.md) shows each one.

**Stop an agent mid-work.** Its next step is refused, with your reason:

![An agent writes one file after another. In the terminal below, a person runs bonsai stop with a reason. The agent's next file is refused, and the refusal quotes that reason.](docs/demos/stop.gif)

**Run several at once.** Two agents get the same request here, and each may change only its own task's files:

![Two Claude Code sessions side by side, one on a docs task and one on a code task, get the same request. Each changes its own file and is refused the other's.](docs/demos/two-tasks.gif)

*The clips are real sessions: waits are shortened, and Claude Code's header is covered.*

## If you are an agent

- **In a project linked to Bonsai** (it holds a `bonsai.yaml`), open the skill `base:operating-bonsai` before any
  `bonsai` command, and `base:operating-setup` before you link, update or edit `bonsai.yaml`. Not loaded? Read them
  here:
  [`operating-bonsai`](packs/base/skills/operating-bonsai/SKILL.md),
  [`operating-setup`](packs/base/skills/operating-setup/SKILL.md).
- **`bonsai --help --json`** prints every command, flag and exit code as one document. Every command but `hook` takes
  `--json`; `bonsai check --schema bonsai.task` prints a format's fields.
- **A refusal is an instruction:** its `next` says what to do (`do`) and whether you or a person does it (`who`).
- **Say who you are** when you write: `bonsai task move T-0001 verify --by builder@T-0001 --yes`.
- **Leave to the person** installing Bonsai, `--allow-exec`, `bonsai unlink`, `bonsai stop`, `bonsai settings set`,
  `bonsai labels attach`, and any change that takes a pack or a check away: hand them the lines.
- **To change Bonsai itself,** read [`CLAUDE.md`](CLAUDE.md) first.

## What it is not

Bonsai applies no action on its own: a task moves only when someone runs `bonsai task move`, and it never approves,
lands work or starts an agent. It has no daemon, no network service, no terminal UI and no screens of its own:
dashboards, notifications and deploys are its users' to build.

## More

- **Packs.** `base` ([`packs/base/`](packs/base/)) is Bonsai's own: its documents' templates and operating skills,
  a standard for comments in code, the walls that keep agents out of files holding keys and logins, and Bonsai's five
  labels; it carries no code. [`packs/template/`](packs/template/) is a minimal pack to start a new one from.
  `workflow`, the roles, lanes and protocols for a team of agents, lives in
  [`LastStep/bonsai-workflow`](https://github.com/LastStep/bonsai-workflow).
- **Platforms.** Linux (and WSL) and Windows, where CI runs the tests. Releases are also built for macOS, untested
  and with no installer.
- **The design:** what Bonsai is for, [`design/one-pager.md`](design/one-pager.md); what it is exactly,
  [`design/bonsai-spec.md`](design/bonsai-spec.md); the formats, [`design/contract.md`](design/contract.md) and
  [`formats/`](formats/); every list the code holds, [`docs/reference/lists.md`](docs/reference/lists.md); what
  changed, [`CHANGELOG.md`](CHANGELOG.md); how work is done here, [`CONTRIBUTING.md`](CONTRIBUTING.md); security
  problems, [`SECURITY.md`](SECURITY.md).

## Licence

[MIT](LICENSE).
