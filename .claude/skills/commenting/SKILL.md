---
name: commenting
description: Commenting rules for this project. Use whenever writing or editing code (HTML, CSS) to decide whether a comment belongs.
---

# Commenting

Keep comments light. Clear names do most of the explaining.

## Comment only when the code can't say it

Add a comment when a reader can't work out the *why* from the code alone:

- Non-obvious behavior or protocol quirks.
- Workarounds, and the bug or constraint that forced them.
- Surprising choices that look wrong but are deliberate.
- Invariants or ordering that would break silently if changed.

## Don't comment

- What the code already says (`// increment counter`, `// Home renders the home page`).
- Restating a function name or signature in prose.
- Section banners, change logs, or commented-out code.
- TODOs without a concrete reason or owner.

## Prefer renaming over explaining

If a comment is needed to explain *what* something is, rename it instead:
a variable, function, or extracted helper with a precise name beats a comment.

## Style

- One line where possible. Full sentences, no filler.
- Explain why, not what.
