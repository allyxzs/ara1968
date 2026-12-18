# ara1968 · Middle Eastern Mezze Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Pastas, pães e saladas de mezze, planejados para a mesa toda.**

## O que faz

Planeja uma mesa de mezze em quatro estilos — clássico, levantino, grego e turco — escalando duas pastas, salada, azeitonas, queijo e pães pita para seus convidados e apetite, com orientação para mesas grandes e banquetes.

## Demo (determinística, offline)

```bash
./bin/ara1968 demo
./bin/ara1968 mezze exemplo/mezze.json
```

```json
{
  "style": "classic",
  "guests": 6,
  "dip_one": "hummus",
  "dip_one_g": 360,
  "dip_two": "baba_ghanoush",
  "dip_two_g": 300,
  "salad": "tabbouleh",
  "salad_g": 420,
  "olives_g": 180,
  "cheese": "feta",
  "cheese_g": 240,
  "pita_count": 9,
  "total_g": 2040,
  "warnings": [
    "warm_pita",
    "room_temp_dips"
  ]
}
```

![Captura de tela](assets/print.png)

Gráfico gerado pela própria ferramenta (`./bin/ara1968 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1968 serve        # http://127.0.0.1:19680
./bin/ara1968 --version
make check
```

Depois abra o endereço impresso (só 127.0.0.1). A interface é trilíngue: inglês por padrão, com seletor PT/ES e preferência salva.

## API local

| Endpoint | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1968","porta":19680}` |
| `GET /api/demo` | resultado determinístico da demo |
| `POST /api/mezze` | cálculo principal, corpo JSON como `exemplo/mezze.json` |

Todos os endpoints são JSON local; nada sai da sua máquina.

## Testes

```bash
make check
```

Os testes cobrem os cálculos centrais, validação, determinismo do gráfico, a página trilíngue (mesmas chaves i18n em EN/PT/ES) e os três READMEs.

## Privacidade

Local-first: escuta só em 127.0.0.1, zero dependências, sem CDN, sem telemetria, sem rede externa.

## Limites honestos

Os gramas por convidado supõem o mezze como abertura com pão; como prato principal, escolha banquete. Pastas duram 3–4 dias na geladeira; saladas temperam na hora. Confira alergias a gergelim, castanhas e laticínios com os convidados.

## Licença

MIT © 2026 allyxzs. Parte da família ARA (19xx — Comida, Sabor & Origens).
