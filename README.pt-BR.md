# ARA 1520 — Guardião de Atas

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1520 logo" width="124">

> Decisions, owners and due dates — an open notebook that never loses a task.

Local, privado e trilíngue (EN/PT/ES). O servidor escuta só em `127.0.0.1:15200`, usa apenas a biblioteca padrão e não envia nada para fora.

## O que faz

Um caderno aberto para atas de reunião: cada decisão ganha responsável, prazo e status — e itens vencidos ou sem dono aparecem de imediato. Privado e offline.

- Meeting minutes with decisions and owners tracker.
- Score, indicators, item-by-item status, warnings and next steps — computed locally from your JSON.
- Interface: minutes notebook spread (dark premium dashboard, accent `#e7c873`), complete in EN/PT/ES.

## Demonstração (determinística, offline)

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

## Captura de tela

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

```sh
./bin/ara1520 demo
./bin/ara1520 minutes exemplo/ata.json
./bin/ara1520 grafico assets/grafico.svg   # TypeScript: grafico imprime no stdout
./bin/ara1520 serve   # http://127.0.0.1:15200
make check
```

A interface web é completa em inglês, português e espanhol: seletor EN/PT/ES visível, preferência salva em `localStorage`, inglês como padrão. A CLI aceita `--lang en|pt|es`.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1520","porta":15200}`
- `GET /api/demo` → resultado determinístico da demo em JSON
- `POST /api/minutes` → analisa o seu JSON (mesmo formato de `exemplo/ata.json`)

## Testes

```sh
make check   # testes + diff do gráfico determinístico + demo + exemplo
```

Os testes cobrem o núcleo, os três dicionários i18n (mesmo conjunto de chaves), seletor/localStorage/inglês padrão, os três READMEs se linkando e a API HTTP.

## Privacidade

Tudo roda na sua máquina. Sem contas, sem telemetria, sem CDN, sem chamadas de rede externas. Seus dados nunca saem de `127.0.0.1`.

## Limites honestos

Limites honestos: organizador das atas que você escreve, não é aconselhamento jurídico nem registro oficial. A validade formal de uma ata depende da convenção, do regimento e da lei aplicável — confirme os requisitos com um profissional qualificado quando importar.

## Licença

MIT — veja [LICENSE](LICENSE). Parte da família ARA (15xx Justiça, Direitos & Sociedade).
