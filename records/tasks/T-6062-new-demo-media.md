---
format: bonsai.task/1   # fields: bonsai check --schema bonsai.task; how to fill: skill base:task
id: T-6062
title: "New GIFs, images and demo videos of today's Bonsai, for the README and the director's portfolio website"
status: running
lane: null
done_when:
  - "the README's GIFs, images and showcase video show the current release: a task moved, two tasks at once, a stop and a bug among them"
  - "a set of the same media is cut for the director's portfolio website, in the sizes and lengths they choose"
  - "the director has looked at both sets and said yes"
depends_on: [T-6058, T-6060, T-6061]
blocked_by: null
created: 2026-12-30
started: 2026-12-30
finished: null
labels:
  bonsai.ladder: []
  bonsai.allows: []
  bonsai.wants: []
  bonsai.priority: next
---

# New GIFs, images and demo videos of today's Bonsai, for the README and the director's portfolio website

## Context

The director, 30 Dec: "Once we are done with everything here, in the end, remind me that we need to have new GIFs and images and
the demo videos. These will be useful for the readme as well as like my showcase portfolio website." **Remind them when T-6058
closes.** Today's media were filmed on 1.0.0-rc.1: `docs/demos/` (the clip set and `film.sh` in `clips/`, `edit.sh` cuts them).

## Scope

`docs/demos/`, the README's media, and a set for the website, handed over as files.

## Out of scope

The website itself.

## Notes

- **The demo video first** (the director, 30 Dec): it shows the whole of Bonsai in motion graphics, not a filmed terminal.

- The person films in their own terminal; an agent writes the script of the clips and cuts them. Ask first what the website
  needs (length, sizes, sound, captions).
- **30 Dec, the session closed:** the next one starts fresh with logo and demo ideas (the director). What was tried, liked and turned
  down: `records/memory/M-logo-and-film-taste.md`. The logo joined this task that day.
