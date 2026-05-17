---
title: Design
description: How srs-tui is structured — packages, data flow, and on-disk file layout.
---

This page documents the internal architecture of `srs-tui`: how the codebase
is organized, how a review session moves data through the system, and where
files live on disk. It is aimed at contributors and anyone curious about how
the pieces fit together.

## Architecture overview

`srs-tui` is a single Go binary. Execution flows from a thin entry point down
through a CLI layer into a set of focused `internal` packages:

```
cmd/srs/main.go        # process entry point — delegates to the CLI
        │
        ▼
internal/cli           # cobra commands; wires everything together
        │
        ├── internal/tui      # Bubble Tea interfaces (review, picker, card form)
        ├── internal/deck     # deck discovery + review-queue assembly
        ├── internal/card     # Markdown card file model (parse / render)
        ├── internal/store    # JSONL review log + atomic card rewrites
        ├── internal/fsrs     # scheduling — wraps the go-fsrs library
        ├── internal/config   # TOML configuration loading
        ├── internal/paths    # XDG base-directory resolution
        ├── internal/slug     # name → filesystem-safe identifier
        └── internal/version  # build/version metadata
```

The design keeps each package single-purpose, so the CLI is the only layer
that knows about all of them. The `cli` package owns orchestration; every
other package can be understood — and tested — in isolation.

## Packages

| Package | Responsibility |
|---------|----------------|
| `cmd/srs` | Minimal `main` that calls `cli.Execute()` and exits with its status code. |
| `internal/cli` | Defines the cobra commands (`review`, `new`, `init`, `deck`, `decks`, `version`) and the glue that connects the TUI, storage, and scheduler. |
| `internal/tui` | Bubble Tea models: the review session, the deck picker, and the card-creation form. |
| `internal/deck` | Discovers decks on disk and builds shuffled, due-aware review queues from their card files. |
| `internal/card` | The Markdown card model — parses and renders files with YAML frontmatter plus `## Front` / `## Back` sections. |
| `internal/store` | Per-deck persistence: appends review events to a JSONL log and rewrites card files atomically. |
| `internal/fsrs` | Scheduling logic. A thin, domain-specific wrapper around the `go-fsrs` library that turns a card state plus a rating into the next state. |
| `internal/config` | Loads optional settings from `config.toml`; returns built-in defaults when keys or the file are absent. |
| `internal/paths` | Resolves XDG base directories (`config`, `data`, `state`) with sensible fallbacks. |
| `internal/slug` | Normalizes human-readable names into filesystem-safe identifiers; shared by the CLI and TUI. |
| `internal/version` | Resolves the binary's version/commit/date from ldflags, build info, or sentinel defaults. |

## Data flow: a review session

A `srs review` invocation moves data through the packages in a clear sequence:

1. **Resolve the deck.** `cli` consults `config` (decks root) and `paths` to
   locate the deck directory, falling back to the `tui` deck picker when no
   deck is named.
2. **Build the queue.** `deck.BuildQueue` walks the deck directory, hands each
   `.md` file to `card` for parsing, filters by due date and the daily
   new-card ceiling, and shuffles the survivors into a `[]ReviewItem`.
3. **Run the TUI.** `cli` starts the `tui` review model, which presents each
   item through its three-state lifecycle: **Front → Back → Rate**. On the
   Back state it shows interval previews computed by `fsrs`.
4. **Score the card.** When the user presses a rating key (1–4), `fsrs`
   converts the card's current state plus the rating into the next scheduling
   state (due date, stability, difficulty, lapses).
5. **Persist.** `store` appends a `LogEntry` to the deck's JSONL review log
   and atomically rewrites the card's Markdown file with the updated
   frontmatter, so a crash never leaves a card half-written.
6. **Repeat** until the queue is exhausted, then the TUI shows a session
   summary and exits.

Card creation (`srs new` or the TUI card form) follows a shorter path: `slug`
normalizes the name, `card` renders a fresh Markdown file, and `store` writes
it into the deck directory.

## Card file format

Each card is a standalone Markdown file: a YAML frontmatter block carrying
metadata and scheduling state, followed by `## Front` and `## Back` content
sections. The frontmatter holds the card ID, type (`basic` or `cloze`),
creation timestamp, optional tags, and the FSRS fields (`state`, `due`,
`stability`, `difficulty`, `reps`, `lapses`). Cloze cards track scheduling
state per deletion group (`c1`, `c2`, …) rather than for the card as a whole.

Because cards are plain Markdown, they can be edited in any editor, diffed,
and kept under version control — the application only owns the frontmatter.

## File layout on disk

`srs-tui` follows the XDG Base Directory specification. The `paths` package
resolves these locations, falling back to the conventional `~/.config`,
`~/.local/share`, and `~/.local/state` directories when the environment
variables are unset.

```
$XDG_DATA_HOME/srs/decks/          # Decks root — directories of .md card files
$XDG_CONFIG_HOME/srs/config.toml   # Application configuration (all keys optional)
$XDG_STATE_HOME/srs/<deck>.jsonl   # Per-deck append-only review logs
```

- **Decks root** — each immediate subdirectory is one deck; every `.md` file
  inside it is a card.
- **`config.toml`** — optional. Sets the decks root, the daily new-card
  ceiling, the external editor command, and the TUI render style. Any omitted
  key keeps its default.
- **Review logs** — one JSON Lines file per deck, keyed by a slug derived from
  the deck directory name. Each line is one review event recording the
  timestamp, card ID, rating, and the card's scheduling state before and
  after the rating.

## Related reading

- [CONTEXT.md](https://github.com/jvcorredor/srs-tui/blob/main/CONTEXT.md) —
  the canonical glossary of domain terms (Deck, Card, Review, Rating, …).
- [Architecture Decision Records](https://github.com/jvcorredor/srs-tui/tree/main/docs/adr)
  — the rationale behind specific design choices.
