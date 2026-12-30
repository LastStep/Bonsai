# Everyday use

Type these in the project, in a terminal of your own. In Claude Code you can ask for a move or a bug in plain words, and
the agent runs the command; a stop is yours alone.

**Move a task.** Without `--yes` you see what will change first; at a terminal it then asks.

```bash
bonsai task move T-0001 blocked --why "The schema change waits on the director" --yes
bonsai task move T-0001 running --yes
```

This is the one way a status changes: Bonsai refuses an agent's hand edit of the line.

**Run several tasks at once.** This needs a pack with roles, such as `workflow`, which brings a builder, a verifier and
four more. Add it once: the first line below only shows what it would do; the second writes it (`--allow-exec` is your
consent to the hook lines it adds). Then run the two commit lines it prints, and `bonsai update` as in step 4 of
[a first project](first-project.md):

```bash
bonsai pack add --source https://github.com/LastStep/bonsai-workflow --ref v1.4.0
bonsai pack add --source https://github.com/LastStep/bonsai-workflow --ref v1.4.0 --allow-exec --yes
```

Give each task the protected files it may change (`bonsai.allows: ["docs/**"]` in one, `["src/**"]` in the other), set
both running, and ask Claude Code to brief one builder for each:

```bash
bonsai task move T-0002 running --yes
bonsai task move T-0003 running --yes
bonsai agents
```

Of the protected files, each builder may change only its own task's; its log and hours are filed there too. `bonsai
agents` shows who works on what. The session you talk to gets no protected file while several tasks run, and climbs
still go one at a time.

**Stop a task's agents.** From its next step each is refused everything but its report, and reads your words:

```bash
bonsai stop T-0002 --why "wrong approach, wait for me"
bonsai stop --list
bonsai stop --clear T-0002
```

**File a bug,** and close it with the commit that fixed it. `check --write` builds the page of them all, `work/bugs.md`:

```bash
bonsai bug add --title "The page forgets the dark mode switch" --area settings
bonsai bug fix BUG-001 --commit "$(git rev-parse HEAD)"
bonsai bug list
bonsai check --write
```

**Answer a question** an agent filed for you: `bonsai asks` lists them, `bonsai answer <key> --choice A` answers one.

Every command takes `--help`.
