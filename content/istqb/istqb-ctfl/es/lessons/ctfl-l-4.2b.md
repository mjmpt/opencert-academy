---
id: ctfl-l-4.2b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: es
title: "Pruebas de tabla de decisión: tablas completas, reducidas, de entrada limitada y de entrada extendida"
summary: "Modela reglas de negocio complejas de múltiples condiciones mediante tablas de decisión de entrada limitada y extendida, elimina reglas inviables, minimiza columnas redundantes, calcula la cobertura sobre reglas factibles y practica con un evaluador interactivo de políticas de caja."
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
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validation glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - validation
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Una colisión silenciosa de promociones durante las compras de temporada
Un equipo de comercio electrónico define tres tickets de promoción separados: los miembros del programa de fidelidad reciben un 10% de descuento, los pedidos de `$100` o más califican para envío gratis y los artículos de oferta relámpago no pueden combinarse con descuentos de miembro. Nadie mapea las tres reglas juntas en un solo lugar. El fin de semana del lanzamiento, un miembro compra `$120` en electrónica de oferta relámpago y recibe tanto el descuento prohibido como envío exprés gratis, erosionando los márgenes hasta que finanzas detiene las promociones. Las tablas de decisión convierten reglas en prosa enredada en una matriz inequívoca que expone cada combinación faltante o en conflicto.
:::

## Cuándo utilizar las pruebas de tabla de decisión (FL-4.2.3)

La partición de equivalencia y el análisis de valores límite destacan en campos y rangos individuales. Sin embargo, el software empresarial combina habitualmente **múltiples condiciones que interactúan** para decidir qué acciones ocurren. Las **pruebas de tabla de decisión** son una técnica de caja negra diseñada específicamente para requisitos donde los resultados dependen de combinaciones de condiciones.

Cada tabla de decisión organiza la lógica en filas y columnas:

- **Filas superiores (condiciones)**: Entradas, indicadores o predicados de negocio evaluados antes de actuar.
- **Filas inferiores (acciones)**: Salidas resultantes, cálculos, permisos o actualizaciones de estado.
- **Columnas (reglas de decisión)**: Cada columna define una combinación única de valores de condición emparejada con las acciones exactas que deben ejecutarse.

Las tablas de decisión también sirven como una poderosa **comprobación de pruebas estáticas** al analizar requisitos: las celdas de acción vacías exponen omisiones, las reglas duplicadas con salidas diferentes exponen contradicciones y las columnas inviables exponen redacciones descuidadas.

### Notación estándar de tablas en CTFL v4.0

| Sección | Símbolo | Significado |
|---|---|---|
| **Condición** | `T` | La condición es verdadera (se cumple) |
| **Condición** | `F` | La condición es falsa (no se cumple) |
| **Condición** | `-` | **Irrelevante** ("no importa"): el valor no afecta el resultado de la acción |
| **Condición** | `N/A` | **Inviable**: la condición no puede cumplirse lógicamente ni aplicarse en esta regla |
| **Acción** | `X` | La acción debe ocurrir |
| **Acción** | *(en blanco)* | La acción **no** debe ocurrir |

Los equipos pueden adoptar símbolos personalizados (como `Y`/`N` o `Sí`/`No`) siempre que la leyenda sea clara y sin ambigüedades.

## Tablas de decisión de entrada limitada frente a entrada extendida

Las tablas de decisión existen en dos estilos estructurales según si las filas contienen estrictamente indicadores booleanos o categorías de múltiples valores:

| Característica | Tabla de decisión de entrada limitada | Tabla de decisión de entrada extendida |
|---|---|---|
| **Valores de condición** | Estrictamente booleanos (`T`, `F`, más `-` o `N/A`) | Múltiples valores (rangos, particiones, códigos discretos como `Gold`, `Silver`, `Guest`) |
| **Valores de acción** | Estrictamente booleanos (`X` o en blanco) | Múltiples valores (p. ej., porcentaje de descuento `0%`, `10%`, `20%`, o nivel de envío `Estándar`, `Exprés`) |
| **Número de reglas en tabla completa** | `2^n` para `n` condiciones booleanas | Producto del número de valores (`k1 * k2 * ... * kn`) |
| **Mejor ajuste** | Indicadores binarios de políticas, filtros de elegibilidad, comprobaciones de acceso | Precios escalonados, tramos fiscales, matrices de envío |

Por ejemplo, una tabla de envío de **entrada extendida** podría codificar una sola fila `Total del pedido` con valores `< $50`, `$50 a $99`, `>= $100` en lugar de tres filas booleanas separadas. Las tablas de entrada extendida se mantienen compactas cuando las entradas representan particiones de equivalencia limpias.

## Ejemplo resuelto: tabla de decisión completa frente a reducida

Considera una regla de caja de comercio electrónico con **tres condiciones booleanas** (`n = 3`), que produce `2^3 = 8` columnas en una **tabla de decisión completa (no minimizada)**:

- **C1**: ¿El cliente es **miembro de fidelidad**?
- **C2**: ¿El pedido contiene un **artículo peligroso o de gran tamaño**?
- **C3**: ¿El subtotal del pedido es **`>= $100`**?

Reglas de negocio:
1. Los artículos peligrosos o de gran tamaño **nunca** reciben envío gratis ni descuentos exprés (se aplica tarifa de envío; el descuento de fidelidad del 10% sigue aplicándose a miembros elegibles).
2. Los pedidos no peligrosos **>= $100** reciben **envío gratis**.
3. Los miembros de fidelidad reciben un **10% de descuento** sin importar el subtotal.

### Tabla de decisión completa de entrada limitada (8 reglas)

| Condición / Acción | R1 | R2 | R3 | R4 | R5 | R6 | R7 | R8 |
|---|---|---|---|---|---|---|---|---|
| **C1: ¿Miembro de fidelidad?** | T | T | T | T | F | F | F | F |
| **C2: ¿Peligroso/gran tamaño?** | T | T | F | F | T | T | F | F |
| **C3: ¿Subtotal >= $100?** | T | F | T | F | T | F | T | F |
| **A1: Aplicar 10% de descuento** | X | X | X | X | | | | |
| **A2: Otorgar envío gratis** | | | X | | | | X | |
| **A3: Cobrar envío estándar** | X | X | | X | X | X | | X |

Observa con atención los pares de columnas cuyos resultados coinciden de forma idéntica:

- **R1 y R2** aplican ambas `A1` y `A3` independientemente de C3 (`T` o `F`). Se fusionan en una sola regla con `C3 = -`.
- **R5 y R6** aplican ambas solo `A3` independientemente de C3 (`T` o `F`). Se fusionan en una sola regla con `C3 = -`.

### Tabla de decisión reducida o minimizada (6 reglas)

| Condición / Acción | R1+2 | R3 | R4 | R5+6 | R7 | R8 |
|---|---|---|---|---|---|---|
| **C1: ¿Miembro de fidelidad?** | T | T | T | F | F | F |
| **C2: ¿Peligroso/gran tamaño?** | T | F | F | T | F | F |
| **C3: ¿Subtotal >= $100?** | `-` | T | F | `-` | T | F |
| **A1: Aplicar 10% de descuento** | X | X | X | | | |
| **A2: Otorgar envío gratis** | | X | | | X | |
| **A3: Cobrar envío estándar** | X | | X | X | | X |

Fusionar columnas donde una condición no afecta el resultado reduce los casos de prueba de **8 a 6** sin perder completitud lógica. (Los algoritmos formales de minimización algebraica están fuera del alcance del programa CTFL v4.0, por lo que en el examen fusionarás pares evidentes visualmente).

### Manejo de combinaciones inviables

Ahora supón que agregamos una regla de dominio a una funcionalidad de caja **diferente**: *"Una cuenta de invitado no puede tener un nivel de miembro de fidelidad."* Si C1 es `¿Usuario autenticado?` y C2 es `¿Nivel de fidelidad activo?`, la combinación `(C1 = F, C2 = T)` es **lógicamente imposible** (una regla **inviable**).

- Marca la celda de condición inviable con `N/A` o **elimina la columna completa** al construir el conjunto ejecutable de pruebas.
- Las columnas inviables **deben excluirse** del denominador de cobertura porque ninguna entrada de prueba válida puede ejercitarlas nunca.

:::predict Una tabla de políticas comienza con 4 condiciones booleanas (`2^4 = 16` columnas completas). El análisis revela que 4 columnas son lógicamente inviables (combinaciones imposibles). ¿Cuál es la puntuación de cobertura si tu conjunto de pruebas ejercita 9 columnas factibles distintas?
La cobertura cuenta **únicamente columnas factibles** en el denominador: `16-4 = 12` columnas factibles. Por lo tanto, la cobertura es `9 / 12 * 100 = 75%` (no `9 / 16 = 56.25%`).
:::

## Cálculo de cobertura y crecimiento exponencial

En las pruebas de tabla de decisión, los **elementos de cobertura** son las columnas que contienen combinaciones **factibles** de condiciones:

```text
Cobertura de Tabla de Decisión (%) = (Columnas factibles ejercitadas / Total de columnas factibles) * 100
```

Alcanzar el **100% de cobertura** significa ejecutar al menos un caso de prueba para cada columna factible (ya sea en la tabla factible completa o en su forma reducida correctamente).

Una limitación práctica requiere atención: la tabla completa crece **exponencialmente** con el número de condiciones booleanas (`2^n`).

| Condiciones booleanas (`n`) | Columnas de tabla completa (`2^n`) | Mitigación práctica |
|---|---|---|
| 3 | 8 | Probar todas las columnas factibles directamente |
| 4 | 16 | Eliminar reglas inviables; contraer condiciones irrelevantes |
| 6 | 64 | Minimizar de forma agresiva y priorizar reglas de alto riesgo |
| 10 | 1,024 | Dividir en subtablas independientes o aplicar selección basada en riesgos |

Dividir una tabla gigante en tablas más pequeñas y cohesivas (por ejemplo, reglas de precios separadas de reglas de envío) mantiene el mantenimiento de pruebas realista conservando una sólida cobertura.

## Laboratorio interactivo: evaluar reglas de política de descuentos y envío en caja

Usa el evaluador de políticas a continuación para simular cómo las reglas de negocio que interactúan producen decisiones **ALLOW** o **DENY** (mediante evaluación **deny-overrides**, donde cualquier regla explícita `DENY` activada prevalece sobre una regla `ALLOW` y las solicitudes no coincidentes reciben un `DENY` implícito). Marca o desmarca las casillas para que cada solicitud de compra coincida con su decisión esperada.

```oca-lab
{
  "id": "ctfl-l-4-2b-decision-policy",
  "type": "policy",
  "title": "Evaluador de reglas de decisión de descuentos y envío en caja",
  "prompt": "Configura las reglas para que los miembros de fidelidad reciban descuentos y envío gratis en pedidos estándar, los pedidos grandes de invitados obtengan envío gratis y tanto los artículos peligrosos como los descuentos de fidelidad para invitados queden bloqueados.",
  "trademark": "ISTQB es una marca registrada del International Software Testing Qualifications Board. OpenCert Academy es independiente y no está afiliada ni respaldada por ISTQB.",
  "rules": [
    {
      "id": "r1-member-discount",
      "effect": "ALLOW",
      "subject": "loyalty_member",
      "action": "apply:Discount10",
      "resource": "Cart*",
      "enabled": true
    },
    {
      "id": "r2-member-free-ship",
      "effect": "ALLOW",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "enabled": false
    },
    {
      "id": "r3-guest-large-free-ship",
      "effect": "ALLOW",
      "subject": "guest_over100",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "enabled": false
    },
    {
      "id": "r4-block-hazardous-free",
      "effect": "DENY",
      "subject": "*",
      "action": "ship:FreeStandard",
      "resource": "CartHazardous",
      "enabled": false
    },
    {
      "id": "r5-legacy-guest-discount",
      "effect": "ALLOW",
      "subject": "guest_over100",
      "action": "apply:Discount10",
      "resource": "Cart*",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Miembro de fidelidad compra carrito estándar (10% de descuento)",
      "subject": "loyalty_member",
      "action": "apply:Discount10",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "La regla activa de fidelidad r1 otorga el 10% de descuento para miembros."
    },
    {
      "label": "Miembro de fidelidad envía carrito estándar >= $100 (envío gratis)",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "Activa r2 para que los pedidos de fidelidad elegibles reciban envío estándar gratis."
    },
    {
      "label": "Invitado compra carrito estándar >= $100 (envío gratis)",
      "subject": "guest_over100",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "Activa r3 para otorgar envío estándar gratis a los carritos de invitados que cumplan el monto."
    },
    {
      "label": "Miembro de fidelidad solicita envío gratis en carrito peligroso",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartHazardous",
      "expect": "DENY",
      "explain": "Activa r4 para que la regla explícita DENY prevalezca sobre los beneficios de envío en artículos peligrosos."
    },
    {
      "label": "Invitado solicita 10% de descuento de fidelidad en carrito estándar",
      "subject": "guest_over100",
      "action": "apply:Discount10",
      "resource": "CartStandard",
      "expect": "DENY",
      "explain": "Desactiva la regla heredada mal configurada r5 para que los invitados no puedan reclamar descuentos de miembro."
    }
  ]
}
```

Observa cómo una regla explícita `DENY` para carritos peligrosos bloquea limpiamente el envío gratis incluso cuando una regla `ALLOW` coincide con el nivel del cliente. Esto refleja cómo los motores de políticas reales codifican filas de excepción en tablas de decisión reducidas.

:::warning No reduzcas reglas que difieran en efectos secundarios
Antes de fusionar dos columnas, verifica que **cada una de las filas de acción** coincida en ambas columnas, incluidos registros de auditoría, notificaciones o mensajes de error. Fusionar columnas que comparten un valor de retorno principal pero difieren en una alerta por correo electrónico oculta un defecto silenciosamente.
:::

:::exam-lens Trampas de tablas de decisión en CTFL v4.0 FL-4.2.3
- El tamaño de la tabla completa para `n` condiciones booleanas es **`2^n`**. Verifica dos veces la aritmética antes de restar columnas inviables.
- **Excluye las reglas inviables** del denominador de cobertura y comprueba si una regla contraída `-` representa dos columnas fusionadas al verificar qué casos de prueba corresponden a qué reglas.
- Distingue **entrada limitada** (`T`/`F`, `X`/en blanco) de **entrada extendida** (particiones de múltiples valores, rangos o resultados con nombre).
- Recuerda que las tablas de decisión sobresalen para **encontrar brechas y contradicciones en requisitos**, lo que las hace útiles tanto en revisiones estáticas como en el diseño dinámico de pruebas.
:::
