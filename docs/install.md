<picture>
  <source media="(prefers-color-scheme: dark)" srcset="brand/bonsai-logo-dark.svg">
  <img alt="Bonsai" src="brand/bonsai-logo-light.svg" height="40">
</picture>

# Installing Bonsai

<!-- docs/install.md: how a person installs Bonsai 1.3.0 on each side, what each line proves, what to do when one
fails, the way out, and how to check an installed copy. The two install blocks below are held byte for byte to the one
table Bonsai writes its install lines from (internal/engine/release.go, releaseLines) by the test
internal/selfcheck/install_test.go: change a line there and here in the same commit. For a newer release, Bonsai
itself gives the same seven lines with that release's number: `bonsai status --full --json`, `bonsai_release.lines`.
"In one command" names the scripts install/get-bonsai.sh and install/get-bonsai.ps1, fetched from main's raw files,
which make the same checks (install/get_bonsai_test.go holds them). -->


Bonsai is one program, `bonsai`, installed once per release on each side: Linux (and WSL) and Windows. You type the
install lines yourself, one at a time; Bonsai never installs or updates itself, and an agent hands you these lines but
never runs them. Each side takes seven lines. The first four download the release and check its fingerprint; the fifth
checks that GitHub built it from Bonsai's own release workflow; only then are the files unpacked and the installer run.

## What you need

- **Linux and WSL:** `curl`, `sha256sum`, `tar` and `sh`, and `sudo` for the installed place, `/usr/local/bin/bonsai`.
- **Windows:** PowerShell 5.1 (the one Windows ships) and `curl.exe` (in Windows 10 and later). The installer asks
  one Windows question to write to `C:\Program Files\Bonsai`.
- **Both sides:** GitHub's command line, `gh`, **version 2.97 or newer**, logged in (`gh auth login`; `gh --version`
  names the version). The fifth line needs it: `--signer-workflow` came in 2.51 and `--source-ref` in 2.68, and 2.97
  fixed GHSA-mm27-mwq9-fr5g, where a lookalike workflow name could pass the check.
- `gh`, like `sh` and `tar`, is found on the PATH, so the one that runs is the first the PATH names: `which -a gh` (on
  Windows, `where.exe gh`) should name the system's own `gh` first.

## In one command

Two scripts in this repository make the same checks as the lines below, in the same order, and stop at the first
that fails: `install/get-bonsai.sh` for Linux and WSL, `install/get-bonsai.ps1` for Windows. Each takes the newest
release, or the version you give it; checks the archive's SHA-256 against `checksums.txt`; runs the same
`gh attestation verify`; and only then runs the release's own installer. They need what the lines need, above, `gh`
2.97 or newer and logged in among it, and have no option that skips a check. The script itself is what you trust:
main's file as fetched, over HTTPS from GitHub, not pinned to a release and not signed, so read it before you run it
(the archive it downloads is still checked, by its SHA-256 and its attestation). Fetch the script, read it, then run
it. The Windows one refuses an elevated PowerShell, as the Linux one refuses `sudo`.

Linux and WSL, as yourself (not under `sudo`):

```sh
curl -fsSLO https://raw.githubusercontent.com/LastStep/Bonsai/main/install/get-bonsai.sh
sh get-bonsai.sh
```

Windows, in a normal PowerShell (not as administrator):

```powershell
curl.exe -fsSLO https://raw.githubusercontent.com/LastStep/Bonsai/main/install/get-bonsai.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\get-bonsai.ps1
```

For one release, put its version after the script: `sh get-bonsai.sh 1.2.0`, or `-Version 1.2.0` after
`.\get-bonsai.ps1`; that is also the way back to the release you had. Each script works in a new temporary folder,
prints its path and leaves it for you to read. A refusal is one sentence and its next step, and nothing is installed
unless every check passed.

## Install on Linux and WSL

In a terminal, one line at a time:

```bash
cd "$(mktemp -d)"
curl -fsSLO https://github.com/LastStep/Bonsai/releases/download/v1.3.0/bonsai_1.3.0_linux_amd64.tar.gz
curl -fsSLO https://github.com/LastStep/Bonsai/releases/download/v1.3.0/checksums.txt
sha256sum -c --ignore-missing checksums.txt
gh attestation verify bonsai_1.3.0_linux_amd64.tar.gz -R LastStep/Bonsai --signer-workflow LastStep/Bonsai/.github/workflows/release.yml --source-ref refs/tags/v1.3.0 --deny-self-hosted-runners
tar -xzf bonsai_1.3.0_linux_amd64.tar.gz
sh install.sh
```

The fourth line must print `OK`; the fifth, `Verification succeeded`. The last ends with Bonsai's fingerprint, the
`bonsai` programs the PATH finds (`/usr/local/bin/bonsai` alone) and `bonsai 1.3.0 (commit ...)`. On an arm64
machine, write `arm64` for `amd64` in the archive's name, on every line that names it.

## Install on Windows

In a normal PowerShell (not as administrator), one line at a time:

```powershell
cd (New-Item -ItemType Directory (Join-Path $env:TEMP ("bonsai-" + [guid]::NewGuid())))
curl.exe -fsSLO https://github.com/LastStep/Bonsai/releases/download/v1.3.0/bonsai_1.3.0_windows_amd64.zip
curl.exe -fsSLO https://github.com/LastStep/Bonsai/releases/download/v1.3.0/checksums.txt
(Get-FileHash bonsai_1.3.0_windows_amd64.zip -Algorithm SHA256).Hash -eq ((Select-String -Path checksums.txt -SimpleMatch bonsai_1.3.0_windows_amd64.zip).Line -split ' ')[0]
gh attestation verify bonsai_1.3.0_windows_amd64.zip -R LastStep/Bonsai --signer-workflow LastStep/Bonsai/.github/workflows/release.yml --source-ref refs/tags/v1.3.0 --deny-self-hosted-runners
Expand-Archive bonsai_1.3.0_windows_amd64.zip -DestinationPath . -Force
powershell -NoProfile -ExecutionPolicy Bypass -File .\install.ps1
```

The fourth line must print `True`; the fifth, `Verification succeeded` (PowerShell may show a stray character before
it). The last line brings one Windows question, "Do you want to allow this app to make changes to your device?":
choose Yes. It ends with the fingerprint, the `bonsai` programs Windows finds (`C:\Program Files\Bonsai\bonsai.exe`
first) and `bonsai 1.3.0 (commit ...)`. On an arm64 machine, write `arm64` for `amd64` in the archive's name.

## What each line proves

1. A new, empty folder of its own, so no file already there is unpacked or run.
2. The release's archive, downloaded from Bonsai's releases on GitHub over HTTPS (`-f`: a failed download stops
   there, with no file).
3. The release's list of fingerprints, `checksums.txt`, from the same release.
4. The archive is the one the release lists: its SHA-256 matches the line for it in `checksums.txt`. Alone, this
   proves the two files agree, not who made them.
5. The archive was built by Bonsai's release workflow (`.github/workflows/release.yml`) in its repository,
   `LastStep/Bonsai`, for this version's tag (`refs/tags/v1.3.0`), on GitHub's own machines (with
   `--deny-self-hosted-runners`, a record made on anyone's own machine fails). It runs before unpacking because the
   installer is inside the archive and runs with administrator rights or your password: nothing from the archive runs
   before its origin is checked.
6. The archive unpacked: the program and its installer side by side.
7. The installer: it puts the program in its one installed place, checking that the copy is the file it checked,
   writes Bonsai's record of the install, and lists every `bonsai` the PATH finds, so a second copy in front of it
   shows.

## When a line fails

Stop at the first line that does not do what this page says, and run nothing after it: send what it printed to
whoever looks after your setup (or the project's issues). Nothing from the archive has run before line 7.

- **A download prints nothing and does not end** (`curl` here shows no progress, so a silent wait looks like this): one
  of GitHub's addresses may not be answering. Press Ctrl+C and run the line again; `curl` often gets another address.
  With `--connect-timeout 10` after `curl`, it gives up on an address that does not answer. If the script's own
  download keeps hanging, fetch it through `gh` instead, then read it and run it as above (on Windows, in PowerShell,
  the same line with `get-bonsai.ps1` in both places):

  ```sh
  gh api -H "Accept: application/vnd.github.raw" repos/LastStep/Bonsai/contents/install/get-bonsai.sh > get-bonsai.sh
  ```

- **Line 2 or 3 fails:** the release, or that file in it, is not there yet (a release waiting for approval, or one
  whose run failed), or the network failed. Try again later.
- **Line 4 prints anything else** (`FAILED`, or `False`): the archive does not match its release's list. Do not go on.
- **Line 5 fails:** an exit code of 1 means the archive's origin did not match (another repository or workflow, another
  tag, a machine of anyone's own), or it has no record at all: do not go on. An exit code of 4 means `gh` is not logged
  in: run `gh auth login`, then line 5 again. An error naming a flag means `gh` is older than 2.97: update it, then
  line 5 again.
- **Line 7 fails:** the installer says why and what to do next; do that, or send what it printed.

## The way out

**Linux and WSL.** While a project relies on Bonsai's guard, never remove the installed program
(`sh install.sh --remove`): with no `bonsai` there, every edit and shell command in that project's Claude Code
sessions is refused. Go back to the build you had before instead. Before you install, keep a copy of it and note the
fingerprint the second line prints:

```bash
cp /usr/local/bin/bonsai ~/bonsai-previous
sha256sum ~/bonsai-previous
```

To go back, put the copy in place; the second line must print the fingerprint you noted:

```bash
sudo install -o root -g root -m 0755 ~/bonsai-previous /usr/local/bin/bonsai
sha256sum /usr/local/bin/bonsai
```

After it, `bonsai check` reports that the installed program is not the one Bonsai's install record names: expected,
and cleared by the next install through the installer. Where no project relies on the guard, `sh install.sh --remove`,
from the folder the archive was unpacked in, takes the program and its record out.

**Windows.** If you chose No at the Windows question, run the last line again and choose Yes. To take Bonsai out, in
the same window (one more question):

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\install.ps1 -Remove
```

If that fails too, in a PowerShell opened as administrator, then take `C:\Program Files\Bonsai` out of the system
`Path` (System Properties, Environment Variables):

```powershell
Remove-Item -Recurse -LiteralPath 'C:\Program Files\Bonsai'
```

## Checking an installed copy

Every program in a release is signed the same way, so you can check the installed copy at any time, not only while
installing. On Linux and WSL:

```bash
gh attestation verify /usr/local/bin/bonsai -R LastStep/Bonsai --signer-workflow LastStep/Bonsai/.github/workflows/release.yml --deny-self-hosted-runners
```

On Windows:

```powershell
gh attestation verify 'C:\Program Files\Bonsai\bonsai.exe' -R LastStep/Bonsai --signer-workflow LastStep/Bonsai/.github/workflows/release.yml --deny-self-hosted-runners
```

Each prints `Verification succeeded` and exits 0 for a program Bonsai's release workflow built. `bonsai --version`
names the version and commit; `bonsai check` says when the installed program is not the one the install record names.

## Upgrading

`bonsai status --full` reads Bonsai's newest release (at most once a day); from then on `bonsai check` warns of a newer
one (`bonsai-newer`), and `bonsai status --full --json` gives both sides' seven lines for it, in `bonsai_release.lines`.

Before you start, let every agent finish or end it, and read the entry of each release after yours in
[`CHANGELOG.md`](../CHANGELOG.md) (from 1.2.0 on, its "What changes when you install it"). The program's rules hold in
every linked project as soon as it is installed; the packs, moved project by project, hold the text that teaches agents
to use them.

1. **The program,** on each side you use: [the one command](#in-one-command), or the seven lines. `bonsai --version`
   names the new one.
2. **The packs,** in each project's main checkout, on its base branch, in a terminal of your own:

   ```bash
   bonsai pack outdated
   bonsai pack set --all
   ```

   The first lists each pack's version beside its newest release. The second shows every change and asks; after your
   `y` it prints two commit lines to run. A pack set to a commit or a branch is left as it is and named: move it by its
   tag, as `bonsai pack set base@base-v1.5.0`. If no pack was behind, `bonsai update` alone records the new Bonsai in
   the project's lock: answer `y` if it asks, and commit.
3. **The plugins,** in each project's main checkout, on each machine that has one:

   ```bash
   bonsai update
   bonsai check
   ```

   `waiting` means Claude Code has not yet seen the new version: open Claude Code in the project, quit it, and run
   `bonsai update` again. A Claude Code session already open takes the new skills only after `/reload-plugins` or a
   fresh start. The old plugin source stays registered; Bonsai prints the line that removes it.
4. **CI,** if the project has the workflow from the skill `base:ci`: move its three pins (`BONSAI_VERSION`,
   `BONSAI_FILE`, `BONSAI_SHA256`) together, the last from the release's `checksums.txt`.

**Back to the release you had:** with no agent running and at most one task `running`, install it by its version, then
set each pack back in each project, and commit:

```bash
sh get-bonsai.sh 1.2.0
bonsai pack set base@base-v1.4.0 --downgrade
bonsai pack set workflow@v1.3.0 --downgrade
```

From 1.2.0 on, a release's entry in the changelog has its own "The way back", with the versions to go back to.
