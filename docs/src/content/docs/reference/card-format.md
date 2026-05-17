---
title: Card format reference
description: The Markdown card file format — frontmatter schema and copy-paste templates.
---

An `srs` card is a plain Markdown file: a YAML frontmatter block followed by
content. Cards are the atomic unit of study, and they are yours to edit, diff,
and version-control. Every `.md` file inside a deck directory is parsed as a
card; files without frontmatter or without an `id` are skipped.

## Frontmatter schema

The frontmatter block is delimited by `---` lines. These fields describe the
card itself:

| Field | Type | Description |
| ----- | ---- | ----------- |
| `schema` | integer | Frontmatter schema version. Currently `1`. |
| `id` | string | Unique card identifier (a UUID v7). A file with no `id` is not treated as a card. |
| `type` | string | `basic` or `cloze`. |
| `created` | string | Creation timestamp, RFC 3339 format. |
| `tags` | list of strings | Optional free-form tags. |

The remaining fields hold FSRS [scheduling state](/srs-tui/reference/scheduling/).
They are written by `srs` after each review — you normally never edit them by
hand:

| Field | Type | Description |
| ----- | ---- | ----------- |
| `state` | string | FSRS state: `new`, `learning`, `review`, or `relearning`. |
| `due` | string | When the card is next due, RFC 3339 format. |
| `stability` | float | FSRS stability — how durable the memory is. |
| `difficulty` | float | FSRS difficulty — how hard the card is for you. |
| `reps` | integer | Total number of times the card has been reviewed. |
| `lapses` | integer | Number of times the card has been forgotten. |

A freshly created card has no scheduling fields; they appear after its first
review. A card with no `state` is treated as `new`.

## Basic cards

A basic card is a question on the front and an answer on the back, written as
`## Front` and `## Back` sections.

Create one with [`srs new <deck> <name>`](/srs-tui/reference/cli/#srs-new), or
copy this template into a `.md` file inside a deck directory:

```markdown
---
schema: 1
id: 0192f8a0-1c2d-7e3f-8a9b-0c1d2e3f4a5b
type: basic
created: 2026-01-01T09:00:00Z
tags: []
---

## Front

What is the capital of France?

## Back

Paris
```

Each card needs a unique `id`. The simplest way to get a valid card with a
fresh `id` is to let `srs new` create the file for you and then fill in the
Front and Back sections in your editor.

## Cloze cards

A cloze card is a fill-in-the-blank card. Instead of `## Front` / `## Back`
sections, the body is a single passage with one or more **cloze deletions**.

Create one with [`srs new <deck> <name> --cloze`](/srs-tui/reference/cli/#srs-new),
or copy this template:

```markdown
---
schema: 1
id: 0192f8a0-2d3e-7f4a-9b0c-1d2e3f4a5b6c
type: cloze
created: 2026-01-01T09:00:00Z
tags: []
---

The capital of {{c1::France}} is {{c2::Paris}}.
```

### Cloze deletion syntax

A cloze deletion is written `{{cN::answer}}`, where `N` is a group number:

```text
{{c1::answer}}
{{c1::answer::hint}}
```

- `{{c1::Paris}}` — hides "Paris" when the `c1` group is reviewed.
- `{{c1::Paris::a city}}` — same, but shows "a city" as a hint.

Deletions that share the same number belong to the same **cloze group** and
are hidden together. Each distinct group (`c1`, `c2`, …) is scheduled as an
independent review item with its own FSRS state, stored under the `clozes`
key in the frontmatter. A single cloze card with three groups therefore
produces three separate things to review.
