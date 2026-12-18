# ARA 1528 · Construtor de Checklist de Testamento

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Só lacre o envelope depois de conferir cada item.

## O que faz

Monta um checklist de preparação de testamento a partir do inventário de bens por categoria, cobertura de documentos, beneficiários nomeados e vontades (tutor, inventariante, digital, funeral), com nota de prontidão.

Requer apenas o runtime Go; zero dependências, só biblioteca padrão. O servidor escuta em 127.0.0.1:15280 e não faz requisições externas.

![Interface](assets/print.png)

## Demo (determinística, dados fictícios)

```bash
./bin/ara1528 demo
./bin/ara1528 checklist exemplo/testamento.json
```

![Gráfico gerado pelo próprio código](assets/grafico.svg)

## Como rodar

```bash
make check
./bin/ara1528 serve   # http://127.0.0.1:15280
```

The web interface is complete in English, Portuguese and Spanish, with a visible EN/PT/ES selector, saved preference (localStorage) and English by default.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1528","porta":15280}`
- `GET /api/demo`
- `POST /api/checklist` with the JSON shape of `exemplo/testamento.json`

## Testes

```bash
make check
```

Tests cover the core calculation, the three languages (same i18n key set in EN/PT/ES, selector, saved preference) and that the three READMEs exist and link each other. `make check` also diffs `assets/grafico.svg` against a fresh `grafico` run.

## Privacidade

Local and private by design: binds only to `127.0.0.1:15280`, no account, no cloud, no telemetry, no CDN. Your family and legal planning data never leaves your machine.

## Limites honestos

Este checklist prepara você para um profissional; não é um testamento nem aconselhamento jurídico. Um testamento válido precisa seguir as formalidades locais e deve ser redigido ou revisado por advogado qualificado e, quando exigido, cartório.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
