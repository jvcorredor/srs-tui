# 3. Cards have no name; `srs new` is an interactive create flow

Date: 2026-05-17

## Status

Accepted

Supersedes the card-naming half of [ADR 0001](0001-auto-slugify-names.md).
Reaffirms [ADR 0002](0002-srs-new-requires-existing-deck.md).

## Context

`srs new <deck> <name>` forced the user to invent a `<name>` for every card.
But a **Card** has no name. The name is never stored in the card body and
never shown during a **Review** — it exists only to become the card's filename
on disk. A user typing `srs new spanish ser-vs-estar` is inventing a label that
no part of the application will ever display back. The TUI carried the same
friction: the card-creation form opened with a required "Name" field.

There is a second problem in the command shape itself. Because the name is
purely a filename, dropping it would leave `srs new <deck>` — and `srs new
spanish` reads like a command that creates a *deck* called "spanish," not a
card inside it. The whole `srs new <deck> <name>` shape is friction with no
payoff: one argument the user should not supply, and another that misleads.

This is worth recording because the change is hard to reverse (it is a CLI
contract change and removes a shipped feature), surprising without context
(decks have readable names but cards are bare UUIDs), and the result of a real
trade-off — readable card filenames versus zero-friction card creation.

## Decision

A **Card** has no name. Its identity is its `id`, a UUID v7 already generated
for every card, and its filename on disk is derived directly from that id:
`<id>.md`. Nothing about creating a card asks the user to name it.

UUID v7 is time-ordered — its leading bits are a millisecond timestamp — so
`<id>.md` filenames still sort in rough creation order. A plain directory
listing of a deck stays chronologically meaningful even though the filenames
are no longer human-readable.

`srs new` takes no arguments at all. It launches the deck picker in a **create
mode**: the user picks an existing **Deck** or creates one, then authors a
**Card** through the TUI form. Any positional argument is rejected with a
usage error.

`srs new` still never creates a deck as a side effect. Deck creation continues
to happen only through the picker's existing `N` keybinding — the explicit,
deliberate path established by ADR 0002. Removing the `<deck>` argument removes
the *last* way `srs new` could have turned free text into a directory, so the
guarantee of ADR 0002 is now structural rather than enforced by a lookup.

Decks keep their names. A deck is still a human-named, slugified directory; the
slugify rule of ADR 0001 stands unchanged for decks. Only cards lose naming.

## Consequences

- Creating a card asks only for content — tags, front/back or cloze body — and
  never for a name. The TUI form drops its "Name" field and filename preview.
- Card filenames on disk are bare UUIDs (`01924d8e-....md`), not readable
  slugs. Contributors should not try to "fix" this; the ADR is the explanation.
- Because UUID v7 is time-ordered, `<id>.md` files still sort by creation time
  in a directory listing, so the loss of readable names does not also lose
  chronological order.
- This is a **behaviour change**. `srs new <deck> <name>` no longer works;
  scripts must drop both arguments. `srs new` is now interactive only.
- Card identity is the `id`, so it survives independently of the filename and
  cannot collide — two cards created in the same millisecond still get distinct
  UUID v7 values.
- The card-naming half of ADR 0001 (slugifying a user-supplied *card* name) no
  longer applies — there is no card name to slugify. Its deck-naming half is
  untouched.
