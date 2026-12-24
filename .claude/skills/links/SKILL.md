---
name: links
description: Source of truth for site content: name, description, socials, email, current and previous roles, personal projects. Use whenever relavant_links.json changes, when asked to add/change/remove any of that content, or when rendering it anywhere on the site.
---

# Site content

`relavant_links.json` (project root) holds all profile data: name, description, socials,
email, current role, previous roles, and projects. Never hardcode any of it in Go or
templ code.

## How it loads

`content.Load` (`internal/content/content.go`) reads and parses the file on every request
to `/`, so edits show up on the next page load without a restart. The path defaults to
`relavant_links.json` and can be overridden with the `CONTENT_FILE` env var.

Unknown fields are rejected, so a typo in a key returns a 500 with the parse error logged.

## Changing content

Edit `relavant_links.json` only. No code change is needed for edits to existing fields.

## Adding a new kind of content

1. Add the field to `relavant_links.json`.
2. Add the matching field to `content.Profile` (or a new type) with a `json` tag.
3. Render it in the template from the `profile` value.
4. Run `make generate` and `go vet ./...`.

## Rendering

Use the components in `internal/views/content.templ` (`externalLink`, `contactLinks`,
`roleLine`).

- External links open in a new tab with `target="_blank" rel="noopener noreferrer"`.
- The email is only rendered through `obfuscatedEmailLink` (HTML entities). Never put
  the plain address in markup.
