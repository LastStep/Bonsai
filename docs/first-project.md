# A first project

From nothing to a first proof. You need `bonsai`, `git` and Claude Code (`bonsai status` names the oldest version
the pack needs). On a new machine, give git your name first: `git config --global user.name "<name>"` and
`git config --global user.email "<email>"`.

1. Make a folder and a repository:

   ```bash
   mkdir demo && cd demo && git init -b main
   ```

2. Link it to Bonsai's own pack, `base`, at its newest release tag:

   ```bash
   bonsai init --name demo --source https://github.com/LastStep/Bonsai --path packs/base --ref base-v1.6.0
   ```

   It shows every file and setting it would write, and asks; answer `y`. With no terminal (a script, an agent) it
   writes nothing and exits 4 (`needs-yes`); `--yes` at the end writes without asking. You get `bonsai.yaml` (a comment
   on every line), a block in `CLAUDE.md`, Bonsai's lines in `.claude/settings.json`, and in `.bonsai/` `STATE.md`, the
   tasks and sessions tables, a `.gitignore` and the lock; and, in Bonsai's home (`~/.bonsai`), an empty personal
   memory index.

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

5. Open Claude Code there again and ask for something small: a line in `README.md` (step 6's rung passes on it). If
   Claude Code asks before an edit, that question is its own permission setting; Bonsai's guard is a separate check,
   which judges every edit and shell command and writes the session's log in `.bonsai/local/`. When `check` warns that
   a table lags behind, `bonsai check --write` rebuilds it.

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
   created: 2026-12-30
   started: null
   finished: null
   labels:
     bonsai.ladder: []
     bonsai.allows: []
     bonsai.wants: []
   ---

   # First proof
   ```

   Start it, in a terminal of your own: `bonsai task move T-0001 running --yes`.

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

Next: [everyday use](everyday.md).
