# Generic JS/TS/Vue copy-scanner corpus

Synthetic fixtures for the five generic JS copy rules migrated from the legacy
regex scanners:

- `jsx_text` — user-facing text in JSX/TSX elements and Vue template text nodes.
- `jsx_attribute` — copy-like JSX/Vue attributes (`title`, `aria-label`, ...).
- `js_string_assignment` — string assigned to a copy-like variable name.
- `js_dialog` — string passed to `alert`/`confirm`/`prompt`.
- `js_toast_message` — string passed to `message`/`toast`/`notification`/`notify` helpers.

Markers follow the same convention as `testdata/corpus`, with JSX comments
`{/* want: <kind> */}` allowed on JSX lines and `<!-- want: <kind> -->` on Vue
template lines. Lines without markers must produce zero findings from these
five rule families.

Known intentional improvement over the legacy regex scanner: a JSX attribute
whose value contains an apostrophe (for example `title="It's fine"`) is not
reported; the legacy regex split the value at the apostrophe and reported a
bogus partial string (`It`).

More generally, strings containing quote characters that the legacy regex cut
short (for example `'has "quote" inside'` reported only as `has `) are parsed
whole by the AST engine and are not reported as truncated copy.

JSX/Vue static text runs adjacent to expressions/interpolations are reported
individually (`<p>Hello {name}</p>` reports `Hello`; `<p>{name} saves</p>`
reports `saves`; `<p>Hello {name} and welcome</p>` reports `Hello` and
`and welcome`), and JSX in `.js` files parsed through the JSX grammar fallback
applies the same generic JSX rules as `.jsx`.
