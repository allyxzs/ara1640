# ARA 1640 · Ponte Astronomia–Química

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> A luz das estrelas é um código de barras de elementos.

## O que faz

Explica espectroscopia e elementos nas estrelas: a partir da temperatura estelar, uma linha espectral, velocidade radial e metalicidade, calcula o desvio Doppler, o comprimento de onda observado, o pico de Wien do brilho da estrela e um proxy de fração de metais.

Interface: spectrum fingerprint lines · acento `#818cf8` · Go · trilíngue EN/PT/ES (inglês padrão, seletor + preferência salva).

## Demo (determinística, offline)

Entrada: `star_temp_k=5800`, `wavelength_nm=656.3`, `velocity_km_s=120`, `metallicity_dex=-0.2`

| | |
|---|---|
| Pico de Wien (nm) | 499.6552 |
| Desvio Doppler (nm) | 0.2627 |
| Comprimento observado (nm) | 656.5627 |
| Índice de classe espectral | 5.8 |
| Fração de metais aprox. | 70 |

## Print

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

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

## Testes

`make check` roda a suíte completa (incluindo checagens trilíngues), regenera o gráfico e faz diff, e roda a demo e o comando principal no exemplo.

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:16400`, sem rede externa, sem CDN, sem telemetria, zero dependências (só biblioteca padrão).

## Limites honestos

Ferramenta educacional com as simplificações declaradas na interface. Não substitui professor, manual de laboratório nem julgamento profissional. Aproximações não relativísticas de Doppler e corpo negro para ensino; espectros reais exigem instrumentos calibrados e listas de linhas.

## Licença

MIT © 2026 allyxzs
