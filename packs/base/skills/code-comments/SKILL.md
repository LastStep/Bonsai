---
name: code-comments
description: "The standard for comments in code: a comment says only what the code cannot show (why it is so, a limit from outside, a trap), in one or two lines, with a good and a bad example of each. Open it before you write, change or review code in any language, and before you rely on what a comment says."
---

<!-- skills/code-comments/SKILL.md: base's standard for comments in code, loaded as base:code-comments; no template,
so no fields table. Its frontmatter fields are documented in base's README.md ("Skill files"). -->

# Comments in code

**A comment never says what a function does.** Its name, its types and its tests say that. Agents read a comment,
believe it and skip the function, and the comment may be wrong or have drifted from the code.

## Writing one

Write a comment only for what the code cannot show: why it is so, a limit from outside, or a trap. Keep it to one or
two lines, beside the line it is about.

**Why it is so.** Bad, it repeats the code and carries a task id:

```python
# T-0042: sort the rows by id
rows.sort(key=lambda row: row.id)
```

Good:

```python
# The export is compared byte for byte with the last one, and the database returns rows in any order.
rows.sort(key=lambda row: row.id)
```

**A limit from outside.** Bad, the name already says it:

```python
# The maximum number of addresses per call
MAX_ADDRESSES_PER_CALL = 50
```

Good:

```python
# The mail service refuses the whole call above 50.
MAX_ADDRESSES_PER_CALL = 50
```

**A trap.** Bad, it warns and does not say of what:

```python
# Careful with the order here!
writer.close()
report = read_file(path)
```

Good:

```python
# The last lines reach the file only on close: read it earlier and they are missing, with no error.
writer.close()
report = read_file(path)
```

- **If a function needs explaining, rename it or split it.** If a claim matters, make it a test.
- **No long file header** that retells the file, and **no task or bug ids**.
- **No private details** (names, projects, servers, paths) in code, comments or test data.

## Reading one

- **A comment is a hint, never evidence.** Read the function before you rely on it, and cite code, not comments.
- **When a comment and its code disagree, report it.** Either may be the wrong one.

## Changing code that has them

In the code you are changing, bring its comments to this standard. Leave the rest of the file alone.

## What this does not cover

- A format or a pack that asks for comments: YAML keys, pack files, templates.
- Licence headers, and generated files.
- Lines a tool reads, such as `//go:build` or `eslint-disable`.

A project's own written rule wins over this standard.
