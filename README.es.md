# ara1968 · Middle Eastern Mezze Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Cremas, panes y ensaladas de mezze, planificados para toda la mesa.**

## Qué hace

Planifica una mesa de mezze en cuatro estilos — clásico, levantino, griego y turco — escalando dos cremas, ensalada, aceitunas, queso y panes pita para tus invitados y apetito, con guía para mesas grandes y banquetes.

## Demo (determinista, sin conexión)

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

![Captura de pantalla](assets/print.png)

Gráfico generado por la propia herramienta (`./bin/ara1968 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1968 serve        # http://127.0.0.1:19680
./bin/ara1968 --version
make check
```

Luego abre la dirección impresa (solo 127.0.0.1). La interfaz es trilingüe: inglés por defecto, con selector PT/ES y preferencia guardada.

## API local

| Endpoint | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1968","porta":19680}` |
| `GET /api/demo` | resultado determinista de la demo |
| `POST /api/mezze` | cálculo principal, cuerpo JSON como `exemplo/mezze.json` |

Todos los endpoints son JSON local; nada sale de tu máquina.

## Pruebas

```bash
make check
```

Las pruebas cubren los cálculos centrales, validación, determinismo del gráfico, la página trilingüe (mismas claves i18n en EN/PT/ES) y los tres README.

## Privacidad

Local-first: escucha solo en 127.0.0.1, cero dependencias, sin CDN, sin telemetría, sin red externa.

## Límites honestos

Los gramos por invitado suponen el mezze como apertura con pan; como plato principal, elige banquete. Las cremas duran 3–4 días en la nevera; las ensaladas se aliñan al momento. Revisa alergias al sésamo, frutos secos y lácteos con tus invitados.

## Licencia

MIT © 2026 allyxzs. Parte de la familia ARA (19xx — Comida, Sabor y Orígenes).
