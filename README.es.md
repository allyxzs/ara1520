# ARA 1520 — Guardián de Actas

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1520 logo" width="124">

> Decisions, owners and due dates — an open notebook that never loses a task.

Local, privado y trilingüe (EN/PT/ES). El servidor escucha solo en `127.0.0.1:15200`, usa solo la biblioteca estándar y no envía nada fuera.

## Qué hace

Un cuaderno abierto para actas de reunión: cada decisión tiene responsable, plazo y estado — y los elementos vencidos o sin dueño se ven al instante. Privado y sin conexión.

- Meeting minutes with decisions and owners tracker.
- Score, indicators, item-by-item status, warnings and next steps — computed locally from your JSON.
- Interface: minutes notebook spread (dark premium dashboard, accent `#e7c873`), complete in EN/PT/ES.

## Demostración (determinista, sin conexión)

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

## Captura de pantalla

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutar

```sh
./bin/ara1520 demo
./bin/ara1520 minutes exemplo/ata.json
./bin/ara1520 grafico assets/grafico.svg   # TypeScript: grafico imprime en stdout
./bin/ara1520 serve   # http://127.0.0.1:15200
make check
```

La interfaz web es completa en inglés, portugués y español: selector EN/PT/ES visible, preferencia guardada en `localStorage`, inglés por defecto. La CLI acepta `--lang en|pt|es`.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1520","porta":15200}`
- `GET /api/demo` → resultado determinista de la demo en JSON
- `POST /api/minutes` → analiza tu JSON (mismo formato que `exemplo/ata.json`)

## Pruebas

```sh
make check   # pruebas + diff del gráfico determinista + demo + ejemplo
```

Las pruebas cubren el núcleo, los tres diccionarios i18n (mismo conjunto de claves), selector/localStorage/inglés por defecto, los tres README enlazándose y la API HTTP.

## Privacidad

Todo se ejecuta en tu máquina. Sin cuentas, sin telemetría, sin CDN, sin llamadas de red externas. Tus datos nunca salen de `127.0.0.1`.

## Límites honestos

Límites honestos: organizador de las actas que escribes, no es asesoramiento jurídico ni registro oficial. La validez formal de un acta depende de los estatutos, el reglamento y la ley aplicable — confirma los requisitos con un profesional cualificado cuando importe.

## Licencia

MIT — ver [LICENSE](LICENSE). Parte de la familia ARA (15xx Justicia, Derechos y Sociedad).
