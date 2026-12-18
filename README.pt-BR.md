# ARA 1616 · Laboratório de Torque e Alavancas

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1616 demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1616 logo" width="96" align="left">

**Um braço longo e um empurrão pequeno movem uma carga pesada.**

Laboratório de Torque e Alavancas is a local, private Go agent (fulcrum lever beam, accent #818cf8). Interface trilíngue: inglês padrão, português e espanhol no seletor visível EN/PT/ES, preferência salva em `localStorage`.
Everything runs on your machine: no account, no telemetry, no external
network, zero dependencies (standard library only), server bound to
`127.0.0.1:16160`.

<br clear="left">

![Interface](assets/print.png)

## O que faz

Entradas:
- `effortArmM` — Braço de esforço (m), demo 2, range 0.01–100
- `loadArmM` — Braço de carga (m), demo 0.5, range 0.01–100
- `loadMassKg` — Massa da carga (kg), demo 40, range 0.001–100000
- `effortAngleDeg` — Ângulo do esforço (°), demo 90, range 1–179

Saídas:
- `loadTorque` — Torque da carga (N·m)
- `effortForce` — Força de esforço necessária (N)
- `mechanicalAdvantage` — Vantagem mecânica (×)
- `loadForce` — Peso da carga (N)
- `idealEffort` — Esforço ideal a 90° (N)

![Gráfico gerado pelo agente](assets/grafico.svg)

## Exemplo real (demo determinística)

```console
$ ./bin/ara1616 demo
ARA 1616 Torque and Levers Lab — demo (2026-12-18)
  loadTorque = 196.2000 N·m
  effortForce = 98.1000 N
  mechanicalAdvantage = 4.0000 ×
  loadForce = 392.4000 N
  idealEffort = 98.1000 N
```

## Como rodar

```console
./bin/ara1616 demo
./bin/ara1616 calculate exemplo/input.json
./bin/ara1616 grafico assets/grafico.svg
./bin/ara1616 serve   # http://127.0.0.1:16160
./bin/ara1616 --version
```

`--lang en|pt|es` is accepted on the CLI demo heading.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1616","porta":16160}`
- `GET /api/demo` → demo input and values
- `POST /api/calculate` with the JSON inputs above → `{"values":[...]}`

## Testes

```console
make check
```

Tests cover the physics core against known values, input validation,
the trilingual page (same i18n key set in EN/PT/ES, selector and saved
preference), the three linked READMEs, and the deterministic chart diff.

## Privacidade

Local-first: inputs never leave the machine, the server listens only on
`127.0.0.1:16160`, and there are no external requests, CDNs or telemetry.

## Limites honestos

Alavanca rígida e sem peso em equilíbrio; vigas reais flexionam e pivôs têm atrito. Educational model, not a substitute for professional
measurement, engineering sign-off or official guidance.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
