---
title: Configuration reference
description: Every setting in config.toml, with default values and accepted ranges.
---

`srs` is configured through a single TOML file. Every setting is optional —
any key you omit keeps its default value, and if the file is missing entirely
`srs` runs on built-in defaults.

## Location

The config file lives at:

```text
$XDG_CONFIG_HOME/srs/config.toml
```

When `$XDG_CONFIG_HOME` is unset, it defaults to `~/.config`, so the usual
path is `~/.config/srs/config.toml`.

Run [`srs init`](/srs-tui/reference/cli/#srs-init) to scaffold a commented
`config.toml` with every setting present and commented out.

## Settings

### `[paths]`

| Key | Type | Default | Description |
| --- | ---- | ------- | ----------- |
| `decks_root` | string | `$XDG_DATA_HOME/srs/decks` | Directory that holds your deck folders. A leading `~` is expanded to your home directory. |

When `$XDG_DATA_HOME` is unset it defaults to `~/.local/share`, so the default
decks root is `~/.local/share/srs/decks`.

### `[review]`

| Key | Type | Default | Description |
| --- | ---- | ------- | ----------- |
| `new_per_day` | integer | `20` | Daily ceiling on how many `new` cards enter a review queue. Must be non-negative — a negative value is a configuration error. Due review cards are never capped. |

The new-card budget is counted per local-calendar day: if you have already
reviewed some new cards today, only the remainder of the budget is admitted to
the next queue.

### `[editor]`

| Key | Type | Default | Description |
| --- | ---- | ------- | ----------- |
| `command` | string | `""` | Editor used to open cards (`srs new`, and `e` in a review session). When empty, `srs` falls back to the `$EDITOR` environment variable, and then to `vi`. |

### `[render]`

| Key | Type | Default | Description |
| --- | ---- | ------- | ----------- |
| `style` | string | `"auto"` | Markdown rendering theme for card content. One of `auto`, `dark`, `light`, `notty`, or `pink`. An unrecognized value logs a warning and falls back to `auto`. |

## Example

A complete `config.toml` with non-default values:

```toml
[paths]
decks_root = "~/cards"

[review]
new_per_day = 30

[editor]
command = "nvim"

[render]
style = "dark"
```

## Validation

`srs` validates the config every time it loads:

- **Unknown keys** produce a warning on standard error but do not stop `srs`.
- **`render.style`** with an unrecognized value produces a warning and falls
  back to `auto`.
- **`review.new_per_day`** below zero is a fatal configuration error
  (exit code `2`).
