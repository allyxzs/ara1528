# ARA 1528 · Constructor de Lista para Testamento

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Sella el sobre solo después de revisar cada punto.

## Qué hace

Crea una lista de preparación de testamento desde el inventario de bienes por categoría, cobertura de documentos, beneficiarios nombrados y deseos (tutor, albacea, digital, funeral), con nota de preparación.

Requiere solo el runtime Go; cero dependencias, solo biblioteca estándar. El servidor escucha en 127.0.0.1:15280 y no hace peticiones externas.

![Interfaz](assets/print.png)

## Demo (determinista, datos ficticios)

```bash
./bin/ara1528 demo
./bin/ara1528 checklist exemplo/testamento.json
```

![Gráfico generado por el propio código](assets/grafico.svg)

## Cómo ejecutarlo

```bash
make check
./bin/ara1528 serve   # http://127.0.0.1:15280
```

The web interface is complete in English, Portuguese and Spanish, with a visible EN/PT/ES selector, saved preference (localStorage) and English by default.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1528","porta":15280}`
- `GET /api/demo`
- `POST /api/checklist` with the JSON shape of `exemplo/testamento.json`

## Pruebas

```bash
make check
```

Tests cover the core calculation, the three languages (same i18n key set in EN/PT/ES, selector, saved preference) and that the three READMEs exist and link each other. `make check` also diffs `assets/grafico.svg` against a fresh `grafico` run.

## Privacidad

Local and private by design: binds only to `127.0.0.1:15280`, no account, no cloud, no telemetry, no CDN. Your family and legal planning data never leaves your machine.

## Límites honestos

Esta lista te prepara para un profesional; no es un testamento ni asesoramiento legal. Un testamento válido debe seguir las formalidades locales y ser redactado o revisado por un abogado calificado y, cuando se requiera, notario.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
