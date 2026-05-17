---
title: CLI reference
description: Every srs subcommand, its arguments, flags, and exit codes.
---

This page documents every `srs` subcommand. Run `srs --help` or
`srs <command> --help` at any time for the same information in your terminal.

## Synopsis

```sh
srs [command] [flags]
```

Invoked with **no command**, `srs` launches the interactive [deck
picker](#interactive-picker).

## Exit codes

Every command returns one of three exit codes:

| Code | Meaning |
| ---- | ------- |
| `0`  | Success |
| `1`  | Runtime error (e.g. a deck that does not exist, a file that already exists) |
| `2`  | Usage error (wrong number of arguments, an invalid flag value) |

## `srs review`

Review a deck of flashcards.

```sh
srs review [deck]
```

- With a **deck name**, the review session starts immediately for that deck.
- With **no argument**, `srs review` launches the [deck picker](#interactive-picker),
  exactly like running `srs` on its own.

The deck name is resolved against the decks root (see
[configuration](/srs-tui/reference/configuration/)).

## `srs new`

Create a new card in an existing deck and open it in your editor.

```sh
srs new <deck> <name>
```

| Argument | Description |
| -------- | ----------- |
| `<deck>` | Name of the deck to add the card to. The deck **must already exist** — `srs new` never creates decks. |
| `<name>` | Name for the new card file. It is slugified into a filesystem-safe `.md` filename. |

| Flag | Default | Description |
| ---- | ------- | ----------- |
| `--cloze` | `false` | Create a [cloze-deletion card](/srs-tui/reference/card-format/#cloze-cards) instead of a basic card. |
| `--decks-root <dir>` | config / XDG default | Override the decks root directory for this invocation. |

If the deck does not exist, `srs new` exits with code `1` and suggests the
closest matching deck, or points you at `srs deck create`.

The card is opened in the editor named by the `editor.command` config setting,
falling back to `$EDITOR`, then `vi`.

## `srs init`

Scaffold the default `config.toml` and the decks directory.

```sh
srs init [--force]
```

| Flag | Default | Description |
| ---- | ------- | ----------- |
| `--force` | `false` | Overwrite an existing `config.toml`. Without it, `srs init` refuses to clobber a config that already exists and exits with code `1`. |

`srs init` writes a commented `config.toml` to the config directory and creates
the decks root directory. It prints the path of each item it created.

## `srs decks`

List deck names, one per line, sorted alphabetically.

```sh
srs decks [--decks-root <dir>]
```

`srs decks` is a backward-compatible alias for [`srs deck list`](#srs-deck-list).

| Flag | Default | Description |
| ---- | ------- | ----------- |
| `--decks-root <dir>` | config / XDG default | Override the decks root directory. |

## `srs deck`

Parent command grouping deck-management subcommands. Run it with no
subcommand to see its help.

### `srs deck create`

Create a new deck directory under the decks root.

```sh
srs deck create <name> [--decks-root <dir>]
```

| Argument | Description |
| -------- | ----------- |
| `<name>` | Name for the deck. It is slugified into a filesystem-safe directory name, which is then printed on success. |

| Flag | Default | Description |
| ---- | ------- | ----------- |
| `--decks-root <dir>` | config / XDG default | Override the decks root directory. |

Exits with code `1` if the deck directory already exists, and code `2` if the
name has no usable characters.

### `srs deck list`

List deck names, one per line, sorted alphabetically.

```sh
srs deck list [--decks-root <dir>]
```

| Flag | Default | Description |
| ---- | ------- | ----------- |
| `--decks-root <dir>` | config / XDG default | Override the decks root directory. |

## `srs version`

Print version, commit, and build-date information.

```sh
srs version [--format <text|json>]
```

| Flag | Default | Description |
| ---- | ------- | ----------- |
| `--format <text\|json>` | `text` | Output format. `text` prints human-readable lines; `json` prints a single JSON object. Any other value is a usage error (exit code `2`). |

## Interactive picker

Running `srs` or `srs review` with no deck argument opens the deck picker, a
TUI that lists every deck with its due-card count. Keybindings:

| Key | Action |
| --- | ------ |
| `j` / `k` | Move the selection down / up |
| `Enter` | Open the highlighted deck for review |
| `N` | Create a new deck |
| `n` | Create a new card in the highlighted deck |
| `q` | Quit |

## Review session keybindings

Inside a review session:

| Key | Action |
| --- | ------ |
| `Space` / `Enter` | Flip the card to reveal its back |
| `1`–`4` | Rate the card — `1` Again, `2` Hard, `3` Good, `4` Easy (only while the back is showing) |
| `e` | Open the current card in your editor |
| `u` | Undo the last rating |
| `s` | Skip the current card (re-queued at the end of the session) |
| `?` | Toggle the keybinding help overlay |
| `q` | Quit (asks for confirmation if a rating is in progress) |

See the [scheduling reference](/srs-tui/reference/scheduling/) for what each
rating does to a card's schedule.
