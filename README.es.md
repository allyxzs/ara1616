# ARA 1616 · Laboratorio de Torque y Palancas

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1616 demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1616 logo" width="96" align="left">

**Un brazo largo y un empuje pequeño mueven una carga pesada.**

Laboratorio de Torque y Palancas is a local, private Go agent (fulcrum lever beam, accent #818cf8). Interfaz trilingüe: inglés por defecto, portugués y español en el selector visible EN/PT/ES, preferencia guardada en `localStorage`.
Everything runs on your machine: no account, no telemetry, no external
network, zero dependencies (standard library only), server bound to
`127.0.0.1:16160`.

<br clear="left">

![Interfaz](assets/print.png)

## Qué hace

Entradas:
- `effortArmM` — Brazo de esfuerzo (m), demo 2, range 0.01–100
- `loadArmM` — Brazo de carga (m), demo 0.5, range 0.01–100
- `loadMassKg` — Masa de la carga (kg), demo 40, range 0.001–100000
- `effortAngleDeg` — Ángulo del esfuerzo (°), demo 90, range 1–179

Salidas:
- `loadTorque` — Torque de la carga (N·m)
- `effortForce` — Fuerza de esfuerzo necesaria (N)
- `mechanicalAdvantage` — Ventaja mecánica (×)
- `loadForce` — Peso de la carga (N)
- `idealEffort` — Esfuerzo ideal a 90° (N)

![Gráfico generado por el agente](assets/grafico.svg)

## Ejemplo real (demo determinística)

```console
$ ./bin/ara1616 demo
ARA 1616 Torque and Levers Lab — demo (2026-12-18)
  loadTorque = 196.2000 N·m
  effortForce = 98.1000 N
  mechanicalAdvantage = 4.0000 ×
  loadForce = 392.4000 N
  idealEffort = 98.1000 N
```

## Cómo ejecutarlo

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

## Pruebas

```console
make check
```

Tests cover the physics core against known values, input validation,
the trilingual page (same i18n key set in EN/PT/ES, selector and saved
preference), the three linked READMEs, and the deterministic chart diff.

## Privacidad

Local-first: inputs never leave the machine, the server listens only on
`127.0.0.1:16160`, and there are no external requests, CDNs or telemetry.

## Límites honestos

Palanca rígida y sin peso en equilibrio; las vigas reales se flexionan y los pivotes tienen fricción. Educational model, not a substitute for professional
measurement, engineering sign-off or official guidance.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
