# standupgen

[![Go Version](https://img.shields.io/badge/go-1.26.1-00ADD8?logo=go)](https://go.dev/)
[![WASM Demo](https://img.shields.io/badge/runtime-WASM-c779d0)](./wasm)
[![Tests](https://img.shields.io/badge/tests-go%20test%20.%2F...-2ea44f)](./)

`standupgen` is a Go-powered stand-up update generator for people who need to sound structured, productive, and vaguely in control while reality is doing something else.

It produces delightfully useless yet strangely plausible daily stand-up sentences.
Because apparently "I stared at the legacy service until it blinked" is not always considered acceptable corporate communication.

## What This Is

This project generates fake stand-up updates with different tones, including:

- `corporate`
- `serious`
- `sincere`
- `surreal`
- `evasive`

The important architectural rule is simple:

- mode IDs are stable and always in English
- language is independent from mode
- generated content is localized
- output labels are localized

So yes, the command is `-mode evasive` even if the output itself is in Italian.
That is not a bug.
That is what happens when identifiers are treated like identifiers instead of mood boards.

## Why

Because stand-up meetings are a social ritual.
Sometimes a useful one.
Sometimes an expensive weather report.

`standupgen` does not improve engineering culture.
It does, however, generate polished nonsense quickly and consistently.
This is still a measurable outcome.

## Features

- Go implementation with embedded assets via `go:embed`
- localized catalogs with explicit fallback behavior
- stable internal mode IDs
- localized output labels such as `Yesterday`, `Today`, and `Blockers`
- CLI interface
- WebAssembly demo with a browser UI

## CLI Usage

Run it like this:

```bash
go run . -lang it -mode evasive
go run . -lang en -mode corporate
```

You can also list available languages and modes:

```bash
go run . -list-langs
go run . -lang en -list-modes
```

Other useful flags:

```bash
go run . -lang en -mode surreal -format slack
go run . -lang it -mode sincere -seed 42
go run . -lang en -mode corporate -n 3
```

## Example Output

Plain:

```text
Yesterday: I aligned the context for the current task.
Today: I will continue with the integration work.
Blockers: Nothing particularly relevant.
```

Slack-style:

```text
🧾 *Yesterday*: I aligned the context for the current task.
🔧 *Today*: I will continue with the integration work.
🚧 *Blockers*: Nothing particularly relevant.
```

## WebAssembly Demo

There is also a browser version under [`wasm/`](./wasm).

If GitHub Pages is enabled for the repository, the demo is expected to be available at:

[`https://lucasepe.github.io/standupgen/`](https://lucasepe.github.io/standupgen/)

It includes:

- language selection
- mode selection
- optional seed pinning for reproducible nonsense
- HTML card rendering for the generated stand-up

To build and run the demo locally:

```bash
./scripts/run_wasm_demo.sh
```

Screenshot:

![standupgen WASM UI](docs/wasm-ui.png)

That script will:

1. build the WASM binary
2. copy the Go runtime support file `wasm_exec.js`
3. prepare the static demo files
4. start a local HTTP server
5. open your browser

Because if you are going to generate fake updates in the browser, you might as well do it with ceremony.

## Project Structure

```text
.
├── cmd/                # CLI wiring and flag parsing
├── internal/catalog/   # localized catalogs and fallback logic
├── internal/generator/ # stand-up sentence generation
├── internal/output/    # output rendering
├── wasm/               # browser app
└── scripts/            # helper scripts
```

## Localization Model

Assets live under:

```text
internal/catalog/assets/locales/<lang>/
```

Each locale contains:

- `meta.json`
- one JSON file per mode

Fallback rules are intentionally boring and explicit:

- if a language does not exist, fallback to the default language
- if a mode file is missing in a language, fallback to that mode in the default language
- if a file exists but is invalid, fail loudly

In other words:

- missing data gets fallback
- broken data gets consequences

This is generally a healthier policy than silently pretending everything is fine.

## Contributing Translations

New languages are welcome.
Bad translations are also welcome, but only briefly.

If you want to add a locale, create a new directory here:

```text
internal/catalog/assets/locales/<lang>/
```

For example:

```text
internal/catalog/assets/locales/fr/
```

Then add:

- `meta.json`
- `corporate.json`
- `serious.json`
- `sincere.json`
- `surreal.json`
- `evasive.json`

### `meta.json`

`meta.json` must contain:

- `language_name`
- `modes`
- `labels`

Example:

```json
{
  "language_name": "English",
  "modes": {
    "corporate": "corporate",
    "serious": "serious",
    "sincere": "sincere",
    "surreal": "surreal",
    "evasive": "evasive"
  },
  "labels": {
    "yesterday": "Yesterday",
    "today": "Today",
    "blockers": "Blockers"
  }
}
```

Important:

- keep mode IDs stable and in English
- do not invent localized mode IDs
- localize the generated content and output labels, not the identifiers

### Mode Files

Each mode file keeps the same schema:

- `yesterday_start`
- `yesterday_subject`
- `yesterday_object`
- `today_start`
- `today_action`
- `today_object`
- `blocker_start`
- `blockers`

The content should sound natural in the target language, but still fit the tone of the mode.
If your `surreal` translation sounds like a tax filing notice, that is probably a miss.

### Translation Guidelines

- Keep the tone distinct across modes.
- Prefer natural phrasing over literal translation.
- Keep the labels short enough to work in CLI and browser UI.
- If a locale is incomplete, missing mode files will fallback to the default language.
- If a locale file is invalid, the app will fail instead of guessing what you meant.

That last point is intentional.
Hope is not a parsing strategy.

## Contributing

Issues and pull requests are welcome.

Useful contributions include:

- new locales
- better phrasing inside existing modes
- UI improvements for the WASM demo
- tests for fallback behavior and rendering
- documentation improvements

Before opening a PR, a very demanding robot politely asks that you run:

```bash
go test ./...
```

If you are changing the browser demo, also run:

```bash
./scripts/run_wasm_demo.sh
```

Then check that the page loads, mode selection works, and the output is not visually embarrassing on a narrow screen.

## Development

Run tests:

```bash
go test ./...
```

Build the CLI:

```bash
go build .
```

Build the WASM target manually:

```bash
GOOS=js GOARCH=wasm go build -o wasm/dist/app.wasm ./wasm
```

## Tone Disclaimer

**This project is obviously playful**.
If your team communication is already honest, concise, and useful, you may not need it.

If your team communication is a theater production disguised as process, this tool may feel uncomfortably accurate.
