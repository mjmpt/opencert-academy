---
id: ctfl-l-4.2c
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: es
title: "Pruebas de transición de estado: diagramas, tablas de estado y criterios de cobertura"
summary: "Modela ciclos de vida del sistema con estados, eventos, condiciones de guarda y acciones, traduce diagramas de estado a tablas de estado que exponen transiciones inválidas y compara la cobertura de todos los estados, transiciones válidas (0-switch), todas las transiciones y secuencias multi-switch."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un reembolso duplicado provocado por una transición de estado ilegal
Una tienda en línea modela los pedidos pasando de `Borrador` a `Pagado`, `Enviado` y `Entregado`, con una acción de `Cancelar` disponible antes del envío. Durante un tiempo de espera agotado en el móvil, un cliente pulsa **Cancelar** dos veces después de que un trabajador del almacén marca el paquete como `Enviado`. Debido a que la API nunca bloqueó `Cancelar` desde el estado `Enviado`, el sistema emite un reembolso completo mientras el paquete ya va en el camión de reparto. Las pruebas de transición de estado mapean tanto las rutas válidas como los saltos prohibidos para que los fallos de ciclo de vida salgan a la luz antes del lanzamiento.
:::

## Componentes básicos de los modelos de transición de estado (FL-4.2.4)

Muchos componentes de software se comportan de forma distinta según el **historial** y no únicamente según la entrada actual. Una llamada idéntica a `cancel()` tiene éxito en un pedido `Pagado` y debe fallar en un pedido `Entregado`. Las **pruebas de transición de estado** modelan estos comportamientos dependientes del historial usando cuatro conceptos centrales:

- **Estado**: Una condición o modo en el que el sistema permanece a la espera de eventos (p. ej., `Borrador`, `Pagado`, `Enviado`, `Entregado`, `Cancelado`).
- **Evento**: Un desencadenante externo o interno que puede iniciar una transición (p. ej., `pay`, `ship`, `deliver`, `cancel`).
- **Condición de guarda**: Una condición booleana entre corchetes (`[guard]`) que debe evaluarse como verdadera para que se active la transición (p. ej., `[pago aprobado]`, `[stock reservado]`).
- **Acción**: Una operación ejecutada mientras ocurre la transición, escrita después de una barra (`/action`), como `/charge card` o `/send receipt`.

La sintaxis estándar de etiqueta de transición une estos elementos así:

```text
event [guard condition] / action
```

Las condiciones de guarda y las acciones son opcionales; omítelas cuando no existan o no aporten valor al objetivo de prueba. Las transiciones se modelan como cambios **instantáneos** desde un estado de origen hasta un estado de destino.

### Recorrido interactivo del ciclo de vida de un pedido

Recorre las transiciones válidas del ciclo de vida de un pedido de comercio electrónico a continuación:

```oca-walkthrough
{
  "id": "ctfl-l-4-2c-state-flow",
  "mode": "flow",
  "platform": "Máquina de estados del ciclo de vida de un pedido",
  "title": "Estados y transiciones válidos para un pedido de comercio electrónico",
  "caption": "Sigue cómo los eventos, las guardas y las acciones llevan un pedido desde Borrador hasta Entregado o Cancelado.",
  "trademark": "ISTQB es una marca registrada del International Software Testing Qualifications Board. OpenCert Academy es independiente y no está afiliada ni respaldada por ISTQB.",
  "nodes": [
    {"id": "draft", "label": "Borrador", "sub": "Carrito creado"},
    {"id": "paid", "label": "Pagado", "sub": "Fondos autorizados"},
    {"id": "shipped", "label": "Enviado", "sub": "Entregado al transportista"},
    {"id": "delivered", "label": "Entregado", "sub": "Recepción confirmada"},
    {"id": "cancelled", "label": "Cancelado", "sub": "Pedido cerrado"}
  ],
  "steps": [
    {"label": "Borrador -> Pagado", "note": "Evento: submit_payment [tarjeta aprobada] / capture_funds. Mueve el pedido de Borrador a Pagado y fija los precios por línea de artículo.", "activeNodes": ["draft", "paid"]},
    {"label": "Pagado -> Enviado", "note": "Evento: dispatch [inventario preparado] / notify_carrier. Una vez enviado, ya no se permite la cancelación estándar del cliente.", "activeNodes": ["paid", "shipped"]},
    {"label": "Enviado -> Entregado", "note": "Evento: confirm_delivery / close_invoice. Completa el ciclo de vida de cumplimiento hacia adelante.", "activeNodes": ["shipped", "delivered"]},
    {"label": "Borrador -> Cancelado", "note": "Evento: cancel / release_cart. Los borradores impagos abandonados o retirados terminan de forma limpia sin requerir reembolso.", "activeNodes": ["draft", "cancelled"]},
    {"label": "Pagado -> Cancelado", "note": "Evento: cancel [antes de la recogida] / issue_refund. Revierte el pago y repone el inventario cuando se activa antes del despacho.", "activeNodes": ["paid", "cancelled"]}
  ]
}
```

## Diagramas de estado frente a tablas de estado

Un **diagrama de estado** ofrece a las partes interesadas una vista visual rápida de las rutas válidas. Su punto ciego es lo que *no* dibuja: las transiciones prohibidas resultan fáciles de pasar por alto porque no aparecen como flechas.

Una **tabla de estado** es la representación tabular equivalente. Sus **filas** representan estados actuales, sus **columnas** representan eventos (incluidas variantes de guarda cuando corresponda) y sus **celdas** muestran el estado destino y las acciones resultantes. De forma crucial, **las celdas vacías revelan explícitamente las transiciones inválidas** que deben rechazarse o ignorarse de manera controlada.

| Estado actual \ Evento | `submit_payment` | `dispatch` | `confirm_delivery` | `cancel` |
|---|---|---|---|---|
| **Borrador** | Pagado / `capture_funds` | *(inválida)* | *(inválida)* | Cancelado / `release_cart` |
| **Pagado** | *(inválida)* | Enviado / `notify_carrier` | *(inválida)* | Cancelado / `issue_refund` |
| **Enviado** | *(inválida)* | *(inválida)* | Entregado / `close_invoice` | *(inválida)* |
| **Entregado** | *(inválida)* | *(inválida)* | *(inválida)* | *(inválida)* |
| **Cancelado** | *(inválida)* | *(inválida)* | *(inválida)* | *(inválida)* |

Observa con qué rapidez la tabla de estado expone el recuento de casos:

- **Total de estados**: `5` (`Borrador`, `Pagado`, `Enviado`, `Entregado`, `Cancelado`).
- **Transiciones válidas**: `5` celdas ocupadas (`Borrador->Pagado`, `Borrador->Cancelado`, `Pagado->Enviado`, `Pagado->Cancelado`, `Enviado->Entregado`).
- **Transiciones inválidas**: `15` celdas vacías (`5 * 4 = 20` celdas totales menos `5` celdas válidas).

Un caso de prueba derivado de un modelo de estado suele redactarse como una **secuencia de eventos** que parte de un estado inicial y comprueba los estados y acciones resultantes en cada paso. Un solo caso de prueba ejercita normalmente múltiples transiciones en secuencia (por ejemplo, `Borrador -> Pagado -> Enviado -> Entregado` cubre 3 transiciones válidas en un único flujo de extremo a extremo).

:::warning Prueba únicamente una transición inválida por caso de prueba
Al comprobar transiciones inválidas, incluye **solo un** intento de evento inválido en cada caso de prueba. Si encadenas dos intentos inválidos y el primero provoca un bloqueo o deja el pedido en un estado corrupto, es posible que nunca sepas si la segunda validación funciona. Aislar las transiciones inválidas previene el **enmascaramiento de defectos**, donde un defecto oculta a otro.
:::

## Comparación de criterios de cobertura

CTFL v4.0 se centra en tres criterios formales de cobertura ordenados de menor a mayor rigor:

| Criterio de cobertura | Elementos de cobertura | Fórmula | Fortaleza y uso típico |
|---|---|---|---|
| **Cobertura de todos los estados** | Cada estado distinto | `(Estados visitados / Total de estados) * 100` | **Más débil**: puede visitar todos los estados omitiendo flechas válidas |
| **Cobertura de transiciones válidas** *(0-switch)* | Cada transición válida individual | `(Transiciones válidas ejercitadas / Total de transiciones válidas) * 100` | **La más usada**: garantiza un 100% de cobertura de todos los estados |
| **Cobertura de todas las transiciones** | Cada celda de la tabla de estado (válidas + inválidas) | `((Válidas + inválidas intentadas) / Total de celdas de la tabla) * 100` | **La más fuerte de las tres**: garantiza tanto todos los estados como todas las transiciones válidas; línea base para software crítico para la misión o la seguridad |

### Cálculo de cobertura resuelto en la tabla de pedidos

Supón que un equipo ejecuta **dos** casos de prueba comenzando en `Borrador`:

- **TC1**: `submit_payment` -> `dispatch` -> `confirm_delivery` (visita `Borrador`, `Pagado`, `Enviado`, `Entregado`; cubre 3 transiciones válidas).
- **TC2**: `cancel` (visita `Borrador`, `Cancelado`; cubre 1 transición válida: `Borrador->Cancelado`).

Ahora mide cada criterio:

1. **Cobertura de todos los estados**: Visita `{Borrador, Pagado, Enviado, Entregado, Cancelado}` = `5 / 5 * 100 = 100%`.
2. **Cobertura de transiciones válidas (0-switch)**: Cubre `4` de `5` transiciones válidas (omitió `Pagado->Cancelado`). Cobertura = `4 / 5 * 100 = 80%`.
3. **Cobertura de todas las transiciones**: Cubre `4` válidas + `0` inválidas = `4 / 20 * 100 = 20%`.

Para elevar la **cobertura de transiciones válidas al 100%**, agrega **TC3**: `submit_payment` -> `cancel` (`Borrador->Pagado->Cancelado`), ejercitando la transición faltante `Pagado->Cancelado`. Al agregar TC3 se alcanza `5 / 5 = 100%` de transiciones válidas y `5 / 20 = 25%` de todas las transiciones. Alcanzar el **100% de todas las transiciones** requiere además intentar cada una de las 15 celdas vacías (normalmente un caso de prueba negativo aislado por celda inválida, confirmando un mensaje de error y verificando que el pedido permanezca en su estado anterior).

:::predict ¿Por qué la cobertura 0-switch (transiciones válidas) es estrictamente más fuerte que la cobertura de todos los estados?
Toda transición válida entra o sale de estados. Para alcanzar un 100% de cobertura de transiciones válidas en un modelo conectado, tus pruebas deben recorrer cada una de las flechas, lo que inevitablemente visita cada estado al menos una vez. Lo inverso es falso, como muestran TC1 + TC2 arriba: se visitaron los 5 estados mientras la ruta crítica de reembolso `Pagado->Cancelado` permaneció sin probar.
:::

### Más allá de 0-switch: breve nota sobre secuencias 1-switch

En la literatura más amplia de pruebas (y más allá de los tres criterios centrales evaluados en CTFL v4.0), **0-switch** se refiere a probar transiciones válidas individuales (`A -> B`), mientras que **1-switch** prueba **pares válidos de transiciones consecutivas** (`A -> B -> C`). Probar secuencias 1-switch detecta defectos sutiles de estado residual, como un pedido que pasa por `Borrador -> Pagado -> Cancelado` y no limpia una marca de cupón cuando inicia una nueva compra. En el examen CTFL v4.0, recuerda que **la cobertura de transiciones válidas equivale a la cobertura 0-switch** y enfoca tus cálculos en los tres criterios del programa: todos los estados, transiciones válidas y todas las transiciones.

## Consejo práctico: vigila las flechas duplicadas dependientes de guarda

Cuando dos transiciones comparten el mismo estado de origen y el mismo nombre de evento pero llevan **guardas mutuamente excluyentes** (por ejemplo, `submit_payment [tarjeta válida]` -> `Pagado` y `submit_payment [tarjeta rechazada]` -> `PagoFallido`), trátalas como **dos transiciones válidas separadas** tanto en tu diagrama como en tu tabla de estado. Divide el encabezado de columna o enumera explícitamente cada condición de guarda para que ninguna rama desaparezca al contar la cobertura.

:::exam-lens Comprobaciones del examen CTFL v4.0 para FL-4.2.4
- Memoriza la sintaxis estándar: **`event [guard] / action`**.
- Los **diagramas de estado** ocultan visualmente las transiciones inválidas; las **tablas de estado** las exponen explícitamente como celdas vacías.
- **Evita el enmascaramiento de defectos** probando **una transición inválida por caso de prueba** (no saltos inválidos encadenados).
- Recuerda la jerarquía: **100% de todas las transiciones** implica **100% de transiciones válidas (0-switch)**, lo cual implica **100% de todos los estados**.
- Verifica siempre si una pregunta pide el **número mínimo de casos de prueba** (secuencias de eventos que parten del estado inicial) frente al **total de elementos de cobertura** (estados o transiciones).
:::
