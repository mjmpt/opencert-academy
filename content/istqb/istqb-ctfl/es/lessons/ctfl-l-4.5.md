---
id: ctfl-l-4.5
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.5]
lang: es
title: "Enfoques de prueba basados en la colaboración: historias de usuario, criterios de aceptación y ATDD"
summary: "Pasa de la detección de defectos a la prevención de defectos mediante la redacción colaborativa de historias de usuario (3Cs e INVEST), clasifica criterios de aceptación orientados a escenarios y a reglas, y deriva casos de prueba ATDD positivos, negativos y no funcionales antes de programar."
origin: ai-draft
sources:
  - url: https://agilemanifesto.org/
    title: "Manifesto for Agile Software Development"
    checked: '2026-12-30'
    expect:
      - working software
      - customer collaboration
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide"
    checked: '2026-12-30'
    expect:
      - Product Backlog
      - Definition of Done
      - Scrum Team
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "Traceability glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - traceability
      - requirements
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Tres roles descubriendo dos significados distintos de "reembolso instantáneo"
Un propietario del producto solicita *"reembolsos instantáneos para pedidos cancelados."* Los desarrolladores interpretan esto como emitir un webhook de reembolso asíncrono en cinco minutos; los testers suponen que los fondos deben aparecer de forma síncrona antes de que se detenga el indicador del botón; atención al cliente espera que también se admitan reembolsos parciales. Escribir pruebas únicamente *después* de programar garantiza retrabajo. Reunir a negocio, desarrollo y pruebas *antes* de la implementación aclara cada regla por adelantado y convierte los ejemplos compartidos directamente en pruebas ejecutables.
:::

## Prevención de defectos mediante la colaboración

Las técnicas de caja negra, caja blanca y basadas en la experiencia se centran principalmente en la **detección de defectos** una vez que existe una especificación o compilación. Los **enfoques de prueba basados en la colaboración** añaden una palanca aún más fuerte: la **prevención de defectos**. Al reunir de forma temprana a representantes de negocio, desarrolladores y testers para aclarar requisitos y redactar ejemplos concretos juntos, los equipos eliminan la ambigüedad antes de que se escriba una sola línea de código defectuoso.

Este cambio se apoya directamente en los principios ágiles de **colaboración con el cliente** y responsabilidad compartida entre el **Scrum Team** y el **Product Backlog**.

## Redacción colaborativa de historias de usuario (FL-4.5.1)

Una **historia de usuario** describe una pieza discreta de funcionalidad valiosa para un usuario o comprador de un sistema. La plantilla ampliamente adoptada captura **quién**, **qué** y **por qué**:

> *"Como [rol], quiero [meta/funcionalidad], para que [valor de negocio resultante para el rol]."*

Por ejemplo: *"Como comprador recurrente, quiero cancelar un pedido no enviado por mí mismo, para poder corregir errores de compra sin esperar a soporte."*

### Las 3Cs de toda historia de usuario

Las **3Cs** de Ron Jeffries recuerdan a los equipos que el ticket escrito nunca constituye el requisito completo:

| C | Significado | Artefacto o actividad práctica |
|---|---|---|
| **Card (Tarjeta)** | El medio conciso que describe la historia | Tarjeta física, nota adhesiva o elemento del Product Backlog en un gestor |
| **Conversation (Conversación)** | Diálogo continuo que explica cómo se usará realmente el software | Refinamiento del backlog, mapeo de ejemplos, lluvia de ideas, mapas mentales (verbal o documentada) |
| **Confirmation (Confirmación)** | Condiciones concretas que demuestran que la historia está completa | **Criterios de aceptación** utilizados para validación y pruebas de aceptación |

La redacción colaborativa de historias emplea frecuentemente técnicas como **lluvia de ideas (brainstorming)** y **mapas mentales (mind mapping)**. Combinar las **tres perspectivas** (los "Tres Amigos": **negocio**, **desarrollo** y **pruebas**) construye un modelo mental compartido donde negocio explica el valor, los desarrolladores evalúan la viabilidad y restricciones límite, y los testers exponen rutas negativas faltantes y brechas de facilidad de prueba.

### Criterios de calidad INVEST

Las buenas historias de usuario cumplen el acrónimo **INVEST** (Bill Wake):

| Letra | Propiedad | Comprobación práctica durante el refinamiento |
|---|---|---|
| **I** | **Independent (Independiente)** | ¿Puede construirse y lanzarse esta historia sin esperar otra historia no iniciada? |
| **N** | **Negotiable (Negociable)** | ¿Describe el resultado sin fijar prematuramente detalles de interfaz o código? |
| **V** | **Valuable (Valiosa)** | ¿Entrega un beneficio claro a un usuario final o comprador? |
| **E** | **Estimable** | ¿Entiende el equipo el alcance lo suficiente como para dimensionar el esfuerzo? |
| **S** | **Small (Pequeña)** | ¿Es suficientemente compacta para completarse en una sola iteración? |
| **T** | **Testable (Comprobable)** | ¿Pueden las partes interesadas explicar claramente cómo verificar si pasa o falla? |

Observa la señal de alerta integrada en **Testable (Comprobable)**: si las partes interesadas no pueden describir cómo probar una historia, esta suele ser **poco clara**, **carecer de valor real para el usuario** o indicar que la parte interesada necesita orientación en pruebas para formular comprobaciones concretas.

:::predict Un elemento del Product Backlog dice: "Actualizar la capa de caché de la base de datos para mejorar la escalabilidad." ¿Qué propiedades INVEST son más débiles?
Falla en **Valuable (Valiosa)** (no declara ningún beneficio de usuario o de negocio vinculado a un rol) y en **Testable (Comprobable)** ("mejorar la escalabilidad" no tiene un umbral medible de aprobación/fallo). También puede fallar en **Small (Pequeña)** y **Estimable** a menos que se acote a un objetivo específico de latencia o rendimiento.
:::

## Formatos de criterios de aceptación (FL-4.5.2)

Los **criterios de aceptación** definen las condiciones exactas que debe cumplir la implementación de una historia de usuario para ser aceptada por las partes interesadas. En términos de pruebas, representan las **condiciones de prueba** derivadas de la fase de **Conversación** de la historia.

Los criterios de aceptación cumplen cinco propósitos concretos:

1. **Definir el alcance**: Aclaran qué queda dentro de la historia y qué pertenece a un ticket posterior.
2. **Construir consenso entre partes interesadas**: Alinean a negocio, desarrolladores y testers en un único objetivo inequívoco.
3. **Cubrir escenarios positivos y negativos**: Capturan los flujos principales esperados junto con el manejo de errores y reglas de rechazo.
4. **Impulsar las pruebas de aceptación**: Proporcionan la base directa para las pruebas de aceptación de historias de usuario y ATDD.
5. **Permitir planificación y estimación precisas**: Revelan complejidad oculta antes del compromiso del sprint.

### Formatos orientados a escenarios frente a orientados a reglas

Los equipos suelen documentar los criterios de aceptación en uno de estos dos estilos estándar (aunque cualquier formato personalizado claro e inequívoco es aceptable):

| Formato | Estructura | Mejor ajuste | Ejemplo (cancelación de pedido en autoservicio) |
|---|---|---|---|
| **Orientado a escenarios** *(p. ej., Given/When/Then o Dado/Cuando/Entonces en BDD)* | `Given` (Dado) [precondición/contexto], `When` (Cuando) [acción/evento], `Then` (Entonces) [resultado esperado] | Flujos de usuario, comportamiento dependiente del estado, automatización BDD ejecutable | **Dado** que un pedido está en estado `Pagado` y no enviado, **Cuando** el cliente pulsa `Cancelar pedido`, **Entonces** el estado pasa a `Cancelado` y se encola un reembolso completo |
| **Orientado a reglas** *(lista con viñetas o tabla entrada-salida)* | Reglas de verificación en viñetas o matriz compacta condición/salida | Reglas de validación, fórmulas de negocio, tablas de parámetros, reglas de múltiples campos | Solo los pedidos en estado `Borrador` o `Pagado` pueden cancelarse; los pedidos `Enviado` o `Entregado` devuelven un mensaje que dirige al usuario a Devoluciones |

Los equipos suelen mezclar ambos formatos en una sola historia: una lista concisa orientada a reglas para los límites de política más dos o tres escenarios Given/When/Then (Dado/Cuando/Entonces) para los flujos principales de extremo a extremo.

## Desarrollo Guiado por Pruebas de Aceptación (ATDD) (FL-4.5.3)

**ATDD** es una práctica colaborativa **orientada a pruebas primero (test-first)** en la que miembros del equipo con diferentes perspectivas (clientes/negocio, desarrolladores y testers) crean casos de prueba de aceptación **antes de implementar la historia de usuario**.

### El flujo de trabajo ATDD paso a paso

1. **Taller de especificación**: Negocio, desarrolladores y testers analizan la historia de usuario y redactan o refinan juntos sus criterios de aceptación. Las reglas faltantes, contradicciones y redacciones vagas se resuelven de inmediato durante esta conversación.
2. **Crear casos de prueba (ejemplos)**: Todo el equipo (o el tester individualmente) convierte los criterios de aceptación en **casos de prueba** concretos, a menudo llamados **ejemplos**, porque en ATDD el ejemplo y la prueba son el mismo artefacto. Las técnicas clásicas (EP, BVA, tablas de decisión, transiciones de estado y predicción de errores) ayudan a seleccionar valores precisos sin exceso.
3. **Ordenar los casos de prueba estratégicamente**:
   - Comienza con casos de prueba **positivos** que confirmen el comportamiento normal sin errores.
   - Agrega casos de prueba **negativos** que verifiquen rechazos, estados inválidos, permisos y fallos de límite.
   - Agrega comprobaciones **no funcionales** de calidad cuando sea relevante (por ejemplo, límites de tiempo de respuesta, accesibilidad o reglas de usabilidad).
4. **Mantener el alcance ajustado y sin redundancias**: Expresa las pruebas en lenguaje natural comprensible para todas las partes interesadas (precondiciones, entradas, postcondiciones). Cada característica de la historia de usuario debe estar cubierta, **ninguna prueba debe exceder el alcance de la historia** y **no debe haber dos pruebas verificando exactamente la misma característica de manera redundante**.
5. **Implementar y automatizar**: Cuando se capturan en un formato de marco de automatización de pruebas (como Gherkin/Cucumber o especificaciones tabulares), los desarrolladores escriben juntos el código de producción y el código de conexión de automatización. Las pruebas de aceptación se convierten en **requisitos ejecutables** que mantienen trazabilidad viva entre las reglas de negocio y el software en funcionamiento.

### Ejemplo práctico de ATDD: canje de cupones en comercio electrónico

**Historia de usuario**: *"Como comprador autenticado, quiero aplicar un código promocional porcentual en caja, para recibir un descuento elegible sobre el subtotal de mi pedido."*

**Criterios de aceptación orientados a reglas**:
- Los códigos activos válidos reducen el subtotal de artículos (sin incluir el envío) para carritos de al menos `$50.00`.
- Los códigos caducados o carritos inferiores a `$50.00` se rechazan con un motivo claro y dejan los totales sin cambios.
- Solo aplica un código promocional por pedido.
- La validación responde en un máximo de 500 ms bajo carga normal.

**Casos de prueba ATDD derivados (ordenados positivo -> negativo -> no funcional)**:

| ID | Tipo | Técnica aplicada | Dado (precondición) | Cuando (entrada/acción) | Entonces (postcondición/esperado) |
|---|---|---|---|---|---|
| **AT-1** | Positivo | EP (válida) | Usuario autenticado, subtotal `$100.00`, código activo del 10% `SAVE10` | Aplica `SAVE10` | Se muestra descuento de `$10.00`; el subtotal pasa a `$90.00`; el envío no cambia |
| **AT-2** | Positivo (borde) | BVA de 2 valores | Usuario autenticado, subtotal exacto de `$50.00`, `SAVE10` activo | Aplica `SAVE10` | Se muestra descuento de `$5.00`; el subtotal pasa a `$45.00` |
| **AT-3** | Negativo | BVA de 2 valores | Usuario autenticado, subtotal `$49.99`, `SAVE10` activo | Aplica `SAVE10` | Rechazado con mensaje de gasto mínimo; el total permanece en `$49.99` |
| **AT-4** | Negativo | EP (inválida) | Usuario autenticado, subtotal `$100.00`, código caducado `OLD20` | Aplica `OLD20` | Rechazado con mensaje de código caducado; el descuento permanece en `$0.00` |
| **AT-5** | Negativo | Regla / predicción de errores | Usuario autenticado, carrito de `$100.00` con `SAVE10` ya aplicado | Intenta aplicar el segundo código `BONUS5` | Rechazado o solicita regla de reemplazo; nunca acumula ambos descuentos |
| **AT-6** | No funcional | Comprobación de desempeño | Usuario autenticado, carrito de `$100.00`, `SAVE10` activo | Envía el código promocional | La respuesta del descuento se muestra en un máximo de `500 ms` |

Observa con qué limpieza este ejemplo cumple cada regla de ATDD: las partes interesadas pueden leer cada fila sin esfuerzo, la precisión de caja negra (`$50.00` frente a `$49.99`) evita errores por desplazamiento en uno antes de programar, ninguna prueba duplica otra regla y nada se sale de la historia del cupón (por ejemplo, los reembolsos de tarjetas regalo quedan fuera para una historia distinta).

:::warning Evita convertir los talleres de ATDD en guiones frágiles de clics de interfaz
Redacta las pruebas de aceptación en torno al **comportamiento de negocio** (precondiciones, entradas, postcondiciones esperadas), no con selectores CSS frágiles ni coordenadas de píxeles. Acoplar requisitos ejecutables al diseño visual de bajo nivel provoca un enorme esfuerzo de mantenimiento cada vez que se mueve un botón.
:::

:::exam-lens Trampas del examen CTFL v4.0 para el Capítulo 4.5
- **Prevención de defectos frente a detección de defectos**: Los enfoques basados en la colaboración se centran en **prevenir defectos** mediante entendimiento compartido, a diferencia de las técnicas puramente orientadas a la detección.
- **3Cs**: **Card (Tarjeta)**, **Conversation (Conversación)**, **Confirmation (Confirmación)**. Los criterios de aceptación constituyen la **Confirmación**.
- **INVEST**: **Independent, Negotiable, Valuable, Estimable, Small, Testable**.
- **Formatos de criterios de aceptación**: **Orientado a escenarios** (`Given/When/Then` o `Dado/Cuando/Entonces`) frente a **Orientado a reglas** (viñetas o mapeo tabular entrada-salida).
- **Orden e higiene en ATDD**: Primero taller de especificación -> pruebas **positivas**, luego **negativas** y después **no funcionales**. Sin duplicados y sin alcance más allá de la historia de usuario.
:::
