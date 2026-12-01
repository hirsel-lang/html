# hirsel.ai/html

An HTML builder for Hirsel that writes into a buffer you own and picks the escaping from
the type of each argument. The package is `hirsel.ai/html@1`: pure Hirsel,
`authority: []`, and it depends on `std@1` only.

## A board row

Before, with a writer that takes tag and attribute names as strings:

```hirsel
let mut id = string.new()
string.push_u64(mut id, ticket.id)
let mut select = string.from("$_sel = ")
string.push(mut select, id)
datastar.attr(mut h, "class", "ticket")
datastar.attr(mut h, "data-ticket", id)
datastar.attr(mut h, "data-on:click", select)
datastar.open(mut h, "strong")
datastar.text(mut h, "#")
datastar.text(mut h, id)
datastar.text(mut h, " ")
datastar.text(mut h, ticket.title)
datastar.close(mut h)
```

Two `String`s are built per row, the expression is a `String` like any other, and nothing
stops `open` without `close`.

After:

```hirsel
const TICKET: html.Name = option.unwrap(html.name("ticket"))
const CLICK: html.Name = option.unwrap(html.name("click"))

fn row(mut h: html.Writer, t: Ticket) {
    html.div(mut h, fn(mut a) {
        html.class(mut a, "ticket")
        html.data_u64(mut a, TICKET, t.id)
        html.on(mut a, CLICK, fn(mut e) {
            html.js(mut e, b"$_sel = ")
            html.js_u64(mut e, t.id)
        })
    }, fn(mut c) {
        html.strong(mut c, html.plain, fn(mut s) {
            html.text(mut s, "#")
            html.text_u64(mut s, t.id)
            html.text(mut s, " ")
            html.text(mut s, t.title)
        })
    })
}
```

```html
<div class="ticket" data-ticket="17" data-on:click="$_sel = 17"><strong>#17 Fix &lt;login&gt;</strong></div>
```

No `String` is built. The id is formatted straight into the buffer, the title is escaped
straight into it, and `div` writes its own end tag.

### Why one function per element

The same row with one `html.el` function and a closed enum of tags:

```hirsel
fn row(mut h: html.Writer, t: Ticket) {
    html.el(mut h, Div, fn(mut a) {
        html.class(mut a, "ticket")
        html.data_u64(mut a, TICKET, t.id)
        html.on(mut a, CLICK, fn(mut e) {
            html.js(mut e, b"$_sel = ")
            html.js_u64(mut e, t.id)
        })
    }, fn(mut c) {
        html.el(mut c, Strong, html.plain, fn(mut s) {
            html.text(mut s, "#")
            html.text_u64(mut s, t.id)
            html.text(mut s, " ")
            html.text(mut s, t.title)
        })
    })
}
```

Both are closed sets with no free-form tag string. The library uses one function per
element because:

- The call reads as the tag. `html.el(mut c, Strong, ...)` puts the one word that matters
  third.
- A void element has no children parameter. `html.br(mut h, html.plain)` cannot be given
  content. With an enum, `Br` needs a second function or a run-time refusal.
- Elements that are not like the others get their own signature: `html.textarea` takes its
  text, `html.script` takes static bytes, `html.link` takes a resource URL.

## Writing

```hirsel
let mut out: Bytes = list.new()
html.render(mut out, fn(mut h) {
    row(mut h, ticket)
})?
```

`html.render` appends a fragment to `out`. `html.document` appends a whole page: the
doctype, `<html lang>`, a `<head>` that starts with the charset and the title, and a
`<body>`. Both return `Result[(), html.Error]`. When any call inside is refused, the
result is that `Error` and `out` is back at its entry length.

Every child-taking element is `html.<tag>(mut h, attrs, children)`. `attrs` and `children`
are scoped functions; `html.plain` is the attribute list that adds nothing and
`html.empty` the content that adds nothing. Most elements also have
`html.<tag>_text(mut h, attrs, text)`. Void elements are `html.<tag>(mut h, attrs)`.

Attributes are written before content by construction: an `Attrs` exists only inside the
`attrs` function.

`html.markup(body)` renders a fragment into a sealed `Markup`, and `html.splice` appends
one unchanged. That is the only way to write bytes that are not escaped, and a `Markup`
is only ever made by this library's own writers.

## What each type means

| Argument | Type | Written as |
|---|---|---|
| Text | `String` | `&`, `<`, `>` as references, LF as `&#10;`, CR as `&#13;`, U+0000 as U+FFFD |
| Attribute value | `String` | as text, and `"` as `&quot;` |
| Number | `u64`, `i64` | decimal, straight into the buffer |
| SVG number | `f64` | shortest decimal that reads back, no exponent, straight into the buffer |
| Boolean attribute | `bool` | present or absent |
| Enumerated attribute | an enum (`InputType`, `Method`, `Target`, ...) | its keyword |
| Attribute or event name | `html.Name` from `html.name` | checked `[A-Za-z_][A-Za-z0-9_.-]*`, at most 48 bytes |
| Id | `html.Id` from `html.id` | checked `[A-Za-z][A-Za-z0-9_.:-]*` |
| URL (`href`, `src`, `action`, `formaction`, `poster`, `cite`) | `html.SafeUrl` from `html.url` | relative, or `http`, `https`, `mailto`, `tel` |
| Script, style or frame URL | `html.ResourceUrl` from `html.asset` | static; `/path` or `https://host/...` |
| Code (`html.js`, `html.css`, `html.script`, `html.style_block`) | `FrozenBytes` | as given, after a check |

`html.name`, `html.id`, `html.url` and `html.asset` return `Option`. None of the types they
return has another constructor.

`html.name` is a function a constant can call, so a name is checked when the package is
built:

```hirsel
const TICKET: html.Name = option.unwrap(html.name("ticket"))
```

### URLs

`html.url` refuses control characters, backslashes, surrounding whitespace, any scheme
but the four above, `http:` or `https:` without `//host`, and `&` before the first `/`,
`?` or `#`.

A URL with a run-time part is a base and typed parts, each percent-encoded:

```hirsel
html.a(mut h, fn(mut a) {
    html.href_with(mut a, TICKETS, fn(mut u) {
        html.segment_u64(mut u, t.id)
        html.query(mut u, TAB, tab)
    })
}, ...)
```

A segment that is empty, `.` or `..` is refused, and so is a segment after a query.

### Datastar expressions

An expression is static code plus typed values:

```hirsel
html.on(mut a, CLICK, fn(mut e) {
    html.js(mut e, b"@post('/assign?to=")
    html.js_uri(mut e, name)
    html.js(mut e, b"')")
})
```

`html.js` takes `FrozenBytes`, which is what a `b"..."` literal is, so passing a `String`
is a type error. `html.js_str` writes a value as a JavaScript string literal, or as the
body of one the static code opened. Quotes, backslash, backtick, `&`, `<`, `>`, `$`, `@`,
control characters, U+2028 and U+2029 are written as `\uXXXX`, so the value means the same
to the HTML parser, to Datastar and to the JavaScript engine. `html.js_u64`, `html.js_i64`
and `html.js_bool` write numbers and booleans.

`html.js` follows the static code through strings. A backtick or a `/` outside a string
is refused, since a template, a regular expression or a comment would hide what follows.
An expression that ends inside a string is refused.

`html.ds`, `html.ds_key` and `html.signal` write the other Datastar attributes. `html.data`
refuses a name Datastar would read as a plugin, so `data-on-click` cannot be reached
through it.

## SVG

Inline SVG is the module `html.svg`, written into the same `html.Writer`:

```hirsel
const IMG: html.Name = option.unwrap(html.name("img"))

fn spark(mut h: html.Writer, values: List[f64]) {
    html.svg.svg(mut h, fn(mut a) {
        html.svg.view_box(mut a, 0.0, 0.0, 100.0, 40.0)
        html.role(mut a, IMG)
    }, fn(mut c) {
        html.svg.title_text(mut c, html.plain, "Latency, last runs")
        html.svg.line(mut c, fn(mut a) {
            html.svg.num(mut a, X1, 0.0)
            html.svg.num(mut a, Y1, 40.0)
            html.svg.num(mut a, X2, 100.0)
            html.svg.num(mut a, Y2, 40.0)
            html.svg.paint(mut a, Stroke, CurrentColor)
        }, html.empty)
        html.svg.polyline(mut c, fn(mut a) {
            html.svg.points(mut a, fn(mut p) {
                let mut x: f64 = 0.0
                for v in values {
                    html.svg.point(mut p, x, 40.0 - v)
                    x += 10.0
                }
            })
            html.svg.paint(mut a, Fill, NoPaint)
            html.svg.paint(mut a, Stroke, Rgb(18, 113, 204))
            html.svg.num(mut a, StrokeWidth, 1.5)
        }, html.empty)
    })
}
```

```html
<svg viewBox="0 0 100 40" role="img"><title>Latency, last runs</title><line x1="0" y1="40" x2="100" y2="40" stroke="currentColor"></line><polyline points="0,28 10,9.5 20,31.75" fill="none" stroke="#1271cc" stroke-width="1.5"></polyline></svg>
```

Elements, each `html.svg.<name>(mut h, attrs, children)`: `svg`, `g`, `defs`, `symbol`,
`use`, `marker`, `clip_path`, `linear_gradient`, `radial_gradient`, `stop`, `path`, `line`,
`polyline`, `polygon`, `rect`, `circle`, `ellipse`, `text`, `tspan`, `title`, `desc` and
`foreign_object`. `text`, `tspan`, `title` and `desc` also have a `_text` form. A link
inside a drawing is `html.a`, which is an SVG `a` there, and its `href` is an
`html.SafeUrl` as everywhere else. `html.class`, `html.set_id`, `html.data`, `html.aria`,
`html.role` and `html.style` work on SVG elements unchanged.

Attributes:

| Call | Writes |
|---|---|
| `num(which, x)`, `percent(which, x)` | `x`, `y`, `x1`, `y1`, `x2`, `y2`, `cx`, `cy`, `r`, `rx`, `ry`, `dx`, `dy`, `width`, `height`, `fx`, `fy`, `fr`, `refX`, `refY`, `markerWidth`, `markerHeight`, `offset`, `opacity`, `fill-opacity`, `stroke-opacity`, `stop-opacity`, `stroke-width`, `stroke-miterlimit`, `stroke-dashoffset`, `font-size`, `pathLength`, `textLength` |
| `view_box`, `preserve_aspect_ratio` | `viewBox`, `preserveAspectRatio` |
| `d` with `move_to`, `line_to`, `curve_to`, `quad_to`, `arc_to`, `close` | path data, absolute commands |
| `points`, `dasharray` with `point`, `number` | `points`, `stroke-dasharray` |
| `transform`, `gradient_transform` with `translate`, `scale`, `rotate`, `rotate_about`, `matrix` | `transform`, `gradientTransform` |
| `paint(which, v)`, `paint_server(which, id)` | `fill`, `stroke`, `stop-color` |
| `reference(which, id)` | `marker-start`, `marker-mid`, `marker-end`, `clip-path` as `url(#id)` |
| `href_id(id)` | `href="#id"` |
| `linecap`, `linejoin`, `fill_rule`, `anchor`, `baseline`, `vector_effect`, `units`, `marker_units`, `spread`, `orient` | `stroke-linecap`, `stroke-linejoin`, `fill-rule`, `text-anchor`, `dominant-baseline`, `vector-effect`, `gradientUnits`, `clipPathUnits`, `markerUnits`, `spreadMethod`, `orient` |

A number is an `f64`, written straight into the buffer as the shortest decimal that reads
back to it, with no exponent: `-2.5`, `0.1`, `1000000000000000000000`. A paint is `none`,
`currentColor`, `Rgb`, a color keyword or a custom property held in an `html.Name`, or a
gradient named by an `html.Id`. No attribute of this module takes a `String`, so none can
hold `url(` or `javascript:` from a value.

What is written follows the foreign content rules of the HTML Standard:

- **End tags.** Every element is written `<path ...></path>`, never `<path ... />`. A
  parser honours `/>` inside `<svg>` only (13.2.6.5); anywhere else it ignores the `/`
  and the element stays open (13.2.5.40). An explicit end tag reads the same in both, and
  it is what the fragment serialization algorithm writes (13.3).
- **Names.** `viewBox`, `clipPath`, `linearGradient`, `foreignObject`, `refX` and the
  other mixed-case names are written in the spelling the parser restores them to
  (13.2.6.5 for elements, 13.2.6.1 "adjust SVG attributes"), so the same bytes also read
  correctly as XML.
- **Text.** `title` and `text` hold ordinary escaped text. Inside `<svg>` a `title` is
  not RCDATA (13.2.6.2), and `html.text` writes no `<`, so no CDATA section can start.
- **HTML inside.** The content of `foreign_object`, `title` and `desc` is HTML again (an
  HTML integration point, 13.2.6): write it with `html.div` and the rest.

## What has no API

- Event handler attributes (`onclick` and the rest), `srcdoc`, `http-equiv`.
- `<object>`, `<embed>`, `<base>`, `<applet>`, `<frame>`, `<math>`, `<template>`,
  `<noscript>`, `<plaintext>`.
- In SVG: `<script>`, `<style>`, `<animate>`, `<animateMotion>`, `<animateTransform>` and
  `<set>` (an animation can set `href` or an event attribute from a value), `<image>`,
  `<feImage>` and filters, and `xlink:href`.
- Raw markup from a `String`. There is no `raw`.
- `data-attr` and JSON signal attributes, which set other attributes from data.
- A tag or an attribute name from an unchecked string.

## Output

A render writes no CR and no LF, so the output can go on one SSE `data:` line unchanged.
`<pre>` and `<textarea>` write `&#10;` after the start tag, because a parser drops one
line break there. `<script>` and `<style>` bodies are static, one line, and are refused
when they hold `</script`, `</style` or `<!--`. A `style` attribute is static declarations
and numbers, and is refused when it holds `url(`, `@import`, `expression(`, `<` or `\`.

## Residual risks

- **Static is a convention at one point.** Code positions take `FrozenBytes`. A literal
  and a constant are `FrozenBytes`; so is the result of `bytebuf.freeze` on bytes built at
  run time. Hirsel has no type for "a literal", so nothing stops
  `html.js(mut e, bytebuf.freeze(take built))`. Passing a `String` does not compile, and a
  `freeze` call next to `html.js`, `html.css`, `html.script`, `html.style_block` or
  `html.asset` is what a review looks for.
- **Static code is trusted as written.** The check on `html.js` keeps values in their
  place. It does not judge what the code does.
- **Nesting is not checked.** `html.p` inside `html.p`, or a `div` in a `head`, is written
  as asked and a parser will move it. This changes layout, not what is text and what is
  code.
- **An HTML element inside SVG ends the drawing.** `html.div`, `html.p`, `html.span` and
  the other elements a parser breaks out of foreign content for (13.2.6.5) belong inside
  `html.svg.foreign_object`. Written directly inside `html.svg.g` they close the `<svg>`
  and are laid out as HTML after it. This changes layout, not what is text and what is
  code.
- **An SVG number that is not finite is written, not refused.** NaN and the infinities
  are written `NaN`, `inf` and `-inf`. A browser reads the attribute as invalid and
  ignores it.
- **Duplicate attributes are not checked.** A parser keeps the first. `html.iframe` writes
  `src` first for that reason.
- **The Datastar plugin list is a snapshot of Datastar 1.** `html.data` refuses the names
  that release reads as plugins. A later release with a new plugin name needs a new
  release of this package.
- **`mailto:` and `tel:` URLs are checked for scheme only.**
- **A safe URL is safe to navigate to, not safe to trust.** `https://evil.example/` is a
  `SafeUrl`. An open redirect is the caller's concern.

## Laws

`hirsel test .` runs six laws in `laws.hirsel`. Their oracles are written in the law file
from the specifications, not taken from the library.

1. A payload in any context changes no tag and no attribute name, and decodes to itself.
   The oracle is an HTML tokenizer written from the WHATWG states, with the tree
   builder's rules for foreign content, so a payload inside `<svg>` is read as a browser
   reads it there.
2. A value in an expression stays one string literal that denotes the value. The oracle is
   a string literal scanner written from ECMA-262.
3. A `SafeUrl` has an allowed scheme as a browser reads it and as `std.uri` reads it, and
   appended parts decode back to their input without touching the scheme, the origin or
   another part. A hand-written list of `javascript:` spellings is refused.
4. No render writes CR or LF.
5. A table of exact bytes derived by hand, one row per escaping rule and per refusal.
6. A document built from a seeded SVG tree reads back as the same elements in the same
   namespaces with the same attributes and values, and every name is already in the case
   the parser gives it. The oracle is the same tokenizer and tree builder; the expected
   names and numbers are written out in the law.

Laws 1 to 4 run over an injection corpus and over seeded random payloads.

## License

MIT.
