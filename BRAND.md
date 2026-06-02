# BRAND

Brand and design guidelines for `AS209131.net`.

## Identity

- **Legal name**: Lorenzo Karel trading as Nerdpitch
- **ASN**: AS209131
- **Domain**: AS209131.net
- **Tone**: technical, plain, factual. No marketing fluff.

## Design Philosophy

The page is a reference card for the network, not a product site. It mirrors
the style of `bgp.tools` and the RIPE database: dense, readable, monospace
where it matters, no decoration that does not carry information.

Rules:

- No logos, no hero images, no gradients, no animations.
- No frameworks. Plain HTML and a single small `<style>` block.
- System fonts only (`-apple-system`, `Segoe UI`, `Roboto`, `sans-serif`)
  with `ui-monospace, SFMono-Regular, Menlo, monospace` for data.
- One column, max width around 800px, left aligned, generous line height.
- Black on white. One muted grey for secondary text. One accent colour
  used only for links (default browser blue is fine).
- Borders are 1px solid light grey. No shadows, no rounded corners beyond
  what looks natural (0 to 4px max).

## Page Structure

Single page, top to bottom:

### 1. Header
Plain text title and subtitle. No nav.

```
AS209131
Lorenzo Karel trading as Nerdpitch
```

### 2. Overview block
Static facts about the AS.

- ASN
- Holder
- Country
- RIR (RIPE)
- Registration date
- Contact (role/abuse email)

### 3. Whois block
Live `whois` style output pulled from RIPE. Rendered in monospace inside a
bordered block. Source attribution underneath: "Source: RIPE NCC".

### 4. Prefixes block
Announced prefixes (IPv4 and IPv6) pulled from `bgp.tools` or RIPEstat.
Simple two column list: prefix, description. Source attribution below.

### 5. Peers / Upstreams block
Observed peers and upstreams from `bgp.tools` / RIPEstat. List of ASNs
with their holder names. Source attribution below.

### 6. Looking Glass / External links
Plain bullet list of links:

- bgp.tools entry
- RIPEstat entry
- PeeringDB entry
- RIPE database object

### 7. Footer
One line. Contact email and last-updated timestamp.

## Data Sources

All data blocks should be live where reasonable. Acceptable approaches:

- Server-side fetch on page render with short cache (5-15 min).
- Static build step that refreshes data on a cron and commits output.

APIs to use:

- RIPEstat Data API: `https://stat.ripe.net/data/`
  - `as-overview`, `whois`, `announced-prefixes`, `asn-neighbours`
- bgp.tools: `https://bgp.tools/` (respect their usage policy and User-Agent
  requirement, set a contact email in the UA string).
- PeeringDB API for peering info if needed.

Each block must show its source and the timestamp of the data.

## Typography and Spacing

- Base font size: 16px.
- Line height: 1.5.
- Headings: same family as body, slightly larger and bold. No uppercase.
  - h1: 1.6rem
  - h2: 1.15rem
- Block spacing: 1.5rem between sections.
- Data blocks: monospace, 14px, 1.4 line height, 0.75rem padding,
  1px solid #ddd border, white background.

## Colour

| Token       | Value     | Use                       |
|-------------|-----------|---------------------------|
| Text        | `#111`    | Body text                 |
| Muted       | `#666`    | Sources, timestamps       |
| Border      | `#ddd`    | Block borders, separators |
| Background  | `#fff`    | Page background           |
| Link        | `#0645ad` | Links (visited slightly darker) |

No dark mode required. If added later, invert with `prefers-color-scheme`
and keep the same flat treatment.

## Accessibility

- Semantic HTML: `header`, `main`, `section`, `footer`.
- Each section has a real `h2`.
- Sufficient contrast (text on white passes WCAG AA).
- All links have meaningful text, no "click here".
- Page must be usable with JS disabled (data rendered server-side or at
  build time).

## Voice

- Third person, neutral.
- State facts. No "welcome to my network".
- Example header copy:

  > AS209131 is operated by Lorenzo Karel, trading as Nerdpitch.
  > It is registered with RIPE NCC.

## Don'ts

- No cookie banners (no tracking, no cookies).
- No analytics scripts.
- No external fonts, no CDNs for assets.
- No social media icons.
- No emojis.

## Example layout (ASCII sketch)

```
-----------------------------------------------------
 AS209131
 Lorenzo Karel trading as Nerdpitch
-----------------------------------------------------

 Overview
 ┌─────────────────────────────────────────────────┐
 │ ASN          AS209131                           │
 │ Holder       Lorenzo Karel (Nerdpitch)          │
 │ RIR          RIPE NCC                           │
 │ Country      NL                                 │
 │ Registered   2026-xx-xx                         │
 │ Contact      noc@as209131.net                   │
 └─────────────────────────────────────────────────┘

 Whois
 ┌─────────────────────────────────────────────────┐
 │ aut-num:   AS209131                             │
 │ as-name:   NERDPITCH                            │
 │ org:       ORG-xxxx-RIPE                        │
 │ ...                                             │
 └─────────────────────────────────────────────────┘
 Source: RIPE NCC — updated 2026-06-02 12:00 UTC

 Prefixes
 ...

 Peers
 ...

 Links
 - bgp.tools/as/209131
 - stat.ripe.net/AS209131
 - peeringdb.com/asn/209131

-----------------------------------------------------
 noc@as209131.net — last updated 2026-06-02 12:00 UTC
```
