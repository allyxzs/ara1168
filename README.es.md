<p align="center"><img src="assets/demo.gif" alt="Demostración de ARA 1168" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo de ARA 1168" width="120"></p>

# ARA 1168 — Apoyo a Cuidadores

**Mapea la carga del cuidador, comparte lo que se puede compartir y protege las pausas: como capas de nube, el cuidado se aligera cuando se reparte.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1168/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1168 es una ayuda práctica y local de planificación para quien cuida a alguien. A partir de las horas que informas, tu sueño, tus pausas reales, la lista de tareas (marcando lo delegable) y la red de apoyo (quién puede ofrecer cuántas horas):

- Calcula un **índice de carga transparente (0–100)** — horas de cuidado, déficit de sueño, pausas faltantes y cuidado en solitario — con bandas ligera / moderada / pesada / sobrecarga
- Mapea las **tareas delegables** y las asigna a las ayudas sin superar la disponibilidad de nadie
- Muestra **horas de alivio y cobertura** de la carga delegable, además del índice proyectado tras el alivio
- Crea un **plan diario de pausas** (una al día, una más larga el domingo) y próximos pasos amables
- Interfaz trilingüe **EN (predeterminado) / PT / ES** con selector visible y preferencia guardada, en un panel lavanda de nubes
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1168](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutarlo

Go, solo biblioteca estándar: cero dependencias.

```bash
./bin/ara1168 demo
./bin/ara1168 plan exemplo/semana.json
./bin/ara1168 grafico assets/grafico.svg
./bin/ara1168 serve   # http://127.0.0.1:11680
make check
```

## Demo determinista

```text
ARA 1168 — Caregiver Support (demo, 2026-12-17, fictional data)
Caregiver: Marina (fictional)
Load score: 56/100 (heavy) -> projected 33/100 after relief
Tasks 42.0h · delegable 18.0h · network 13.0h · relief 13.0h (72.2% of delegable) · break deficit 4
Assignments:
- House cleaning                   -> Paulo              5.0h
- Groceries and pharmacy           -> Ana                4.0h
- Transport to appointments        -> Community group    3.0h
- Paperwork and calls              -> Paulo              1.0h
```

(Datos ficticios, fecha de referencia fija 2026-12-17, totalmente sin conexión.)

## Ejemplo de entrada

Mira [`exemplo/semana.json`](exemplo/semana.json): cuidador, horas por semana, sueño, pausas, tareas con marca `delegable` y la red de apoyo con `hours_available`.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1168","porta":11680}` |
| GET | `/api/demo` | plan de la demo determinista |
| POST | `/api/plan` | crea el plan de alivio desde el JSON del ejemplo |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

Las pruebas cubren el índice y las bandas, la capacidad de las asignaciones, la validación, la API y la página trilingüe (mismo conjunto de claves i18n en EN/PT/ES, selector, `localStorage`, EN predeterminado), además de los tres README enlazándose entre sí.

## Privacidad

Funciona solo en `127.0.0.1:11680`, sin conexión, sin telemetría, sin CDN y sin nube. Lo que escribes sobre tu semana nunca sale de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Esto es **solo una ayuda práctica de planificación**. **No sustituye** a profesionales de salud, médicos o de apoyo psicosocial, ni el diagnóstico, el tratamiento o el apoyo en crisis, y el índice es una heurística simple y transparente, no una evaluación clínica. Si te sientes abrumado, inseguro o incapaz de seguir cuidando, busca ayuda profesional o servicios locales de apoyo: pedir ayuda es parte del cuidado.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
