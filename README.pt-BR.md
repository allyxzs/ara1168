<p align="center"><img src="assets/demo.gif" alt="Demonstração do ARA 1168" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 1168" width="120"></p>

# ARA 1168 — Apoio de Cuidadores

**Mapeie a carga do cuidador, compartilhe o que pode ser compartilhado e proteja as pausas — como camadas de nuvem, o cuidado fica mais leve quando se espalha.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1168/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1168 é um apoio prático e local de planejamento para quem cuida de alguém. A partir das horas que você informa, do seu sono, das pausas reais, da lista de tarefas (marcando o que é delegável) e da rede de apoio (quem pode oferecer quantas horas), ele:

- Calcula um **índice de carga transparente (0–100)** — horas de cuidado, déficit de sono, pausas faltando e cuidado solo — com faixas leve / moderada / pesada / sobrecarga
- Mapeia as **tarefas delegáveis** e as atribui aos ajudantes sem passar da disponibilidade de ninguém
- Mostra **horas de alívio e cobertura** da carga delegável, além do índice projetado após o alívio
- Monta um **plano diário de pausas** (uma por dia, uma mais longa no domingo) e próximos passos gentis
- Interface trilíngue **EN (padrão) / PT / ES** com seletor visível e preferência salva, num painel lavanda de nuvens
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1168](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Go, só biblioteca padrão — zero dependências.

```bash
./bin/ara1168 demo
./bin/ara1168 plan exemplo/semana.json
./bin/ara1168 grafico assets/grafico.svg
./bin/ara1168 serve   # http://127.0.0.1:11680
make check
```

## Demo determinística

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

(Dados fictícios, data de referência fixa 2026-12-17, totalmente offline.)

## Exemplo de entrada

Veja [`exemplo/semana.json`](exemplo/semana.json): cuidador, horas por semana, sono, pausas, tarefas com marcação `delegable` e a rede de apoio com `hours_available`.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1168","porta":11680}` |
| GET | `/api/demo` | plano da demo determinística |
| POST | `/api/plan` | monta o plano de alívio a partir do JSON do exemplo |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

Os testes cobrem índice e faixas, capacidade das atribuições, validação, a API e a página trilíngue (mesmo conjunto de chaves i18n em EN/PT/ES, seletor, `localStorage`, EN padrão), além dos três READMEs se linkando.

## Privacidade

Roda só em `127.0.0.1:11680`, offline, sem telemetria, sem CDN e sem nuvem. O que você digita sobre a sua semana nunca sai da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Isto é **apenas um apoio prático de planejamento**. Ele **não substitui** profissionais de saúde, médicos ou de apoio psicossocial, diagnóstico, tratamento ou suporte em crise, e o índice é uma heurística simples e transparente, não uma avaliação clínica. Se você se sentir sobrecarregado, inseguro ou incapaz de continuar cuidando, busque ajuda profissional ou serviços locais de apoio — pedir ajuda faz parte do cuidado.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
