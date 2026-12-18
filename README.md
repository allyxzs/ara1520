# ARA 1520 — Meeting Minutes Keeper

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1520 logo" width="124">

> Decisions, owners and due dates — an open notebook that never loses a task.

Local, private and trilingual (EN/PT/ES). The server binds only to `127.0.0.1:15200`, uses only the standard library, and sends nothing anywhere.

## What it does

An open notebook for meeting minutes: every decision gets an owner, a due date and a status — and overdue or unassigned items surface at a glance. Private and offline.

- Meeting minutes with decisions and owners tracker.
- Score, indicators, item-by-item status, warnings and next steps — computed locally from your JSON.
- Interface: minutes notebook spread (dark premium dashboard, accent `#e7c873`), complete in EN/PT/ES.

## Demo (deterministic, offline)

Input: [`exemplo/ata.json`](exemplo/ata.json) — fixed fictional data, reference date fixed, fully offline.

```json
{
  "agent": "ara1520",
  "score": 25,
  "metrics": [
    {
      "label": "total",
      "value": 5
    },
    {
      "label": "done",
      "value": 2
    },
    {
      "label": "open",
      "value": 3
    },
    {
      "label": "overdue",
      "value": 1
    },
    {
      "label": "owners",
      "value": 4
    },
    {
      "label": "completion",
      "value": 40
    }
  ],
  "items": [
    {
      "title": "Approve elevator maintenance contract",
      "detail": "Ana · 2026-12-20",
      "status": "done_s",
      "value": 100
    },
    {
      "title": "Publish updated pool rules",
      "detail": "Bruno · 2026-12-10",
      "status": "done_s",
      "value": 100
    },
    {
      "title": "Get three quotes for facade painting",
      "detail": "Carla · 2026-12-12",
      "status": "overdue_s",
      "value": 20
    },
    {
      "title": "Schedule annual assembly",
      "detail": "Diego · 2027-01-15",
      "status": "open_s",
      "value": 50
    },
    {
      "title": "Review garage camera coverage",
      "detail": "— · —",
      "status": "unassigned",
      "value": 10
    }
  ],
  "warnings": [
    "overdue_open",
    "no_owner",
    "no_due"
  ],
  "steps": [
    "assign_owners",
    "set_due_dates",
    "review_overdue",
    "share_minutes"
  ]
}
```

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## How to run

```sh
./bin/ara1520 demo
./bin/ara1520 minutes exemplo/ata.json
./bin/ara1520 grafico assets/grafico.svg   # TypeScript: grafico prints to stdout
./bin/ara1520 serve   # http://127.0.0.1:15200
make check
```

The web interface is complete in English, Portuguese and Spanish: visible EN/PT/ES selector, preference saved in `localStorage`, English by default. CLI accepts `--lang en|pt|es`.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1520","porta":15200}`
- `GET /api/demo` → deterministic demo result as JSON
- `POST /api/minutes` → analyze your JSON (same shape as `exemplo/ata.json`)

## Tests

```sh
make check   # tests + deterministic chart diff + demo + example
```

Tests cover the core logic, the three i18n dictionaries (same key set), the selector/localStorage/English default, the three READMEs linking to each other, and the HTTP API.

## Privacy

Everything runs on your machine. No accounts, no telemetry, no CDN, no external network calls. Your data never leaves `127.0.0.1`.

## Honest limits

Honest limits: an organizer for minutes you write, not legal advice and not an official record. Formal validity of minutes depends on your bylaws, internal rules and applicable law — confirm requirements with a qualified professional when it matters.

## License

MIT — see [LICENSE](LICENSE). Part of the ARA family (15xx Justice, Rights & Society).
