# ascard

A self-hosted reference page for any BGP Autonomous System. Fetches live data from RIPEstat and DNS — overview, whois, announced prefixes with RPKI status, peers, and reverse DNS.

## Getting started

**Step 1 — clone the repo**

```bash
git clone https://github.com/r2unit/ascard.git
```

or with the GitHub CLI:

```bash
gh repo clone r2unit/ascard
```

**Step 2 — build and run**

```bash
docker build -t ascard .
docker run -p 8080:8080 -e ASN=AS209131 ascard
```

or with compose:

```bash
docker compose up --build
```

The page is served on [http://localhost:8080]([http://localhost:8080](https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=PL8dZXjD8meS_WZzEKSReIBPLzKaW3HboH&index=1)).
