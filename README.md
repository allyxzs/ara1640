# ARA 1640 · Astronomy-Chemistry Bridge

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Starlight is a barcode of elements.

## What it does

Explains spectroscopy and elements in stars: from stellar temperature, a spectral line, radial velocity and metallicity it computes the Doppler shift, observed wavelength, Wien peak of the star's glow and a metal-fraction proxy.

Interface: spectrum fingerprint lines · accent `#818cf8` · Go · trilingual EN/PT/ES (English default, selector + saved preference).

## Demo (deterministic, offline)

Input: `star_temp_k=5800`, `wavelength_nm=656.3`, `velocity_km_s=120`, `metallicity_dex=-0.2`

| | |
|---|---|
| Wien peak (nm) | 499.6552 |
| Doppler shift (nm) | 0.2627 |
| Observed wavelength (nm) | 656.5627 |
| Spectral-class index | 5.8 |
| Metal-fraction proxy | 70 |

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run

```sh
./bin/ara1640 demo
./bin/ara1640 analyze exemplo/entrada.json
./bin/ara1640 grafico assets/grafico.svg
./bin/ara1640 serve   # http://127.0.0.1:16400
./bin/ara1640 --version
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1640","porta":16400}`
- `GET /api/demo`
- `POST /api/analyze` with a JSON body like `exemplo/entrada.json`

## Tests

`make check` runs the full test suite (including trilingual checks), regenerates the chart and diffs it, and runs the demo and the main command on the example.

## Privacy

Local and private: the server binds only to `127.0.0.1:16400`, no external network, no CDN, no telemetry, zero dependencies (standard library only).

## Honest limits

Educational tool with the simplifications stated in the interface. It does not replace a teacher, laboratory manual or professional judgement. Non-relativistic Doppler and blackbody approximations for teaching; real spectra need calibrated instruments and line lists.

## License

MIT © 2026 allyxzs
