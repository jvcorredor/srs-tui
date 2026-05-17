---
title: Scheduling reference
description: How FSRS schedules your reviews — the rating scale and card state lifecycle.
---

`srs` decides when to show you each card using **FSRS** — the Free Spaced
Repetition Scheduler. This page explains what FSRS does, what the four ratings
mean, and how a card moves through its lifecycle.

## What FSRS does

FSRS is a modern, evidence-based spaced-repetition algorithm. After each review
it takes the card's current scheduling state and the rating you gave, and
computes:

- a new **due date** — when the card should next appear,
- a new **stability** — how durable the memory now is,
- a new **difficulty** — how hard this particular card is for you, and
- a new **state** in the card lifecycle.

The goal is to show you each card at the moment you are about to forget it:
often enough that you don't lose it, rarely enough that you don't waste time.
As a card's stability grows, its intervals stretch out — days, then weeks,
then months.

`srs` uses the default FSRS parameters from the
[`go-fsrs`](https://github.com/open-spaced-repetition/go-fsrs) library. The
scheduling state lives in each card's
[frontmatter](/srs-tui/reference/card-format/#frontmatter-schema) and is
rewritten after every rating.

## The rating scale

While reviewing, you reveal a card's answer and then grade your recall on a
**1–4 scale**:

| Key | Rating | Meaning |
| --- | ------ | ------- |
| `1` | Again  | You failed to recall the card. It lapses and comes back soon. |
| `2` | Hard   | You recalled it, but with difficulty. The next interval grows only a little. |
| `3` | Good   | You recalled it correctly. The interval grows normally. |
| `4` | Easy   | You recalled it effortlessly. The interval grows the most. |

Before you rate a card, `srs` shows an **interval preview** next to each
rating — the date the card would next be due for each of the four choices —
so you can see the consequences of your grade.

## Card state lifecycle

Every review item carries an FSRS **state** describing where it is in its
learning journey:

| State | Meaning |
| ----- | ------- |
| `new` | The card has never been reviewed. |
| `learning` | The card was recently introduced and is still in its initial learning phase. |
| `review` | The card has graduated and is being maintained with spaced repetition. |
| `relearning` | The card lapsed after a failed review and is being re-learned. |

A typical card moves through these states like this:

```text
        first reviews            graduates
 new ───────────────▶ learning ───────────▶ review
                         ▲                    │
                         │   rated "Again"    │
                    relearning ◀──────────────┘
```

- A **new** card enters a queue (subject to the
  [`new_per_day`](/srs-tui/reference/configuration/#review) budget) and becomes
  **learning** on its first review.
- Once it is recalled reliably it graduates to **review**, where intervals
  stretch out over days, weeks, and months.
- If you rate a review card **Again**, it *lapses*: its `lapses` counter
  increments and it drops into **relearning** until it is back on track, then
  returns to **review**.

A card with no `state` in its frontmatter is treated as **new**.

## What counts as due

When `srs` builds a review queue for a deck, it includes:

- every card whose state is **new** (up to the daily new-card budget), and
- every card whose `due` date is at or before now.

For [cloze cards](/srs-tui/reference/card-format/#cloze-cards), each cloze
group is scheduled independently — one group can be due while another is not.

Cards that are not yet due are simply skipped; run `srs` again later and they
will appear once their due date arrives.
