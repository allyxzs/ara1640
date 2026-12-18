# ARA 1640 · Puente Astronomía–Química

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> La luz de las estrellas es un código de barras de elementos.

## Qué hace

Explica la espectroscopía y los elementos en las estrellas: desde la temperatura estelar, una línea espectral, velocidad radial y metalicidad, calcula el desplazamiento Doppler, la longitud de onda observada, el pico de Wien del brillo estelar y un proxy de fracción de metales.

Interfaz: spectrum fingerprint lines · acento `#818cf8` · Go · trilingüe EN/PT/ES (inglés por defecto, selector + preferencia guardada).

## Demo (determinista, sin conexión)

Entrada: `star_temp_k=5800`, `wavelength_nm=656.3`, `velocity_km_s=120`, `metallicity_dex=-0.2`

| | |
|---|---|
| Pico de Wien (nm) | 499.6552 |
| Desplazamiento Doppler (nm) | 0.2627 |
| Longitud observada (nm) | 656.5627 |
| Índice de clase espectral | 5.8 |
| Fracción de metales aprox. | 70 |

## Captura

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutar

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

## Pruebas

`make check` ejecuta la suite completa (incluidas comprobaciones trilingües), regenera el gráfico y lo compara, y ejecuta la demo y el comando principal en el ejemplo.

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:16400`, sin red externa, sin CDN, sin telemetría, cero dependencias (solo biblioteca estándar).

## Límites honestos

Herramienta educativa con las simplificaciones declaradas en la interfaz. No sustituye a un profesor, manual de laboratorio ni juicio profesional. Aproximaciones no relativistas de Doppler y cuerpo negro para enseñar; los espectros reales exigen instrumentos calibrados y listas de líneas.

## Licencia

MIT © 2026 allyxzs
