---
id: ghc-l-4.2
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-4.2
lang: es
title: Principios de ingeniería de prompts para precisión y rendimiento
summary: Aplique los principios fundamentales de ingeniería de prompts, como especificidad, descomposición, restricciones positivas, encuadre
  de rol y selección de modelos, para optimizar el rendimiento de Copilot.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/prompt-engineering
  title: Prompt engineering for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - break complex tasks
  - specific requirements
  - positive
- url: https://docs.github.com/en/copilot/concepts/models/overview
  title: Models in GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - model choice
  - low latency
  - complex reasoning
- url: https://docs.github.com/en/copilot/get-started/best-practices
  title: Best practices for using GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - specific persona
  - prompt engineering
  - break down complex tasks
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Un equipo de ingeniería observa que Copilot Chat suele dar explicaciones lentas y extensas o ignora requisitos sutiles de rendimiento y manejo de errores en tareas de migración de bases de datos. Un desarrollador escribe prompts llenos de reglas negativas ("no use bucles lentos, no escriba código desordenado, no omita errores"), mientras que otro usa un modelo de razonamiento pesado para cada comprobación menor de sintaxis, agotando los créditos mensuales de IA al principio del sprint. Usted debe aplicar principios fundamentales de ingeniería de prompts que mejoren tanto la precisión de la salida como la eficiencia de ejecución.
:::

## Lo que necesita saber

### Principios fundamentales de ingeniería de prompts

La ingeniería de prompts es el diseño sistemático de entradas para que GitHub Copilot produzca respuestas precisas, concisas y verificables con el mínimo de reintentos de ida y vuelta (y menos tokens o créditos de IA desperdiciados):

1. **Claridad y especificidad**: Sustituya los adjetivos subjetivos ("rápido", "limpio", "seguro") por criterios de ingeniería concretos ("use búsqueda en diccionario O(1)", "valide entradas con Zod", "devuelva HTTP 422 ante fallo de validación").
2. **Descomposición de tareas (divide y vencerás)**: Los prompts grandes con múltiples objetivos sobrecargan la atención y aumentan las tasas de error. Divida una funcionalidad en etapas secuenciales: diseñar estructuras de datos, generar la lógica central, añadir el manejo de errores en casos límite y después escribir pruebas.
3. **Formulación positiva frente a prohibiciones únicamente negativas**: Indicar a un LLM solo lo que *no* debe hacer ("no use recursión", "no use bibliotecas obsoletas") deja abiertas decenas de opciones no deseadas. Indique en positivo lo que *debe* usar ("implemente de forma iterativa usando una pila y la biblioteca estándar de Python `collections.deque`").
4. **Encuadre de rol y persona**: Asignar una persona técnica enfocada ("Actúe como un DBA sénior de PostgreSQL que revisa esta migración en busca de contención de bloqueos y seguridad sin tiempo de inactividad") orienta a Copilot hacia casos límite, terminología y rigor de revisión propios del dominio.
5. **Formato de salida explícito y puntos de verificación**: Especifique si desea un diff unificado, una lista de verificación numerada, una única función en TypeScript sin prosa o pruebas unitarias listas para pegar, reduciendo el exceso de texto y el desperdicio de tokens.

### Selección del modelo y del esfuerzo adecuados para el rendimiento

En GitHub Copilot, la elección del modelo afecta directamente a la **velocidad, el coste (créditos de IA) y la calidad de la respuesta**:

- **Modelos de baja latencia o ligeros**: Ideales para completaciones en línea, preguntas rápidas de sintaxis, generación de código repetitivo y ediciones directas en un solo archivo donde importa una respuesta inferior al segundo.
- **Modelos de razonamiento complejo**: Ideales para planificación arquitectónica multiarchivo, depuración sutil de concurrencia, auditorías de seguridad o refactorizaciones complejas donde un razonamiento más profundo evita errores costosos.
- **Selección automática de modelos / Copilot Fusion**: Permite que Copilot seleccione o enrute entre modelos automáticamente según las características de la tarea y los modelos permitidos por el administrador, evitando suposiciones manuales y respetando los límites del plan y las políticas.

Combinar prompts concisos y bien acotados con un modelo adecuado reduce el consumo de tokens por turno, acelera las respuestas y optimiza las asignaciones mensuales de créditos de IA en todo el equipo.

| Principio | Hábito de prompt débil | Práctica de prompt diseñado | Beneficio de rendimiento y calidad |
| --- | --- | --- | --- |
| Especificidad | "Optimice esta consulta de base de datos" | "Elimine la consulta N+1 uniendo `orders` e `items` con un índice en `order_id`" | SQL directo y preciso sin conjeturas |
| Descomposición | "Construya autenticación completa, RBAC e interfaz de auditoría" | Paso 1: middleware de sesión → Paso 2: guardia RBAC → Paso 3: pruebas unitarias | Menos alucinaciones; incrementos comprobables |
| Formulación positiva | "No use API de DOM inseguras ni JS antiguo" | "Use `textContent` y módulos ES2022 con tipos estrictos de TypeScript" | Implementación objetivo sin ambigüedad |
| Encuadre de rol | "Revise esta migración" | "Actúe como DBA de PostgreSQL buscando riesgos de bloqueo de tablas durante despliegues sin inactividad" | Detecta riesgos de bloqueo y relleno de inmediato |
| Restricciones de salida | Pregunta abierta sin restricciones | "Devuelva solo un diff unificado y 3 comandos de verificación con viñetas" | Respuesta más corta, menor uso de tokens y créditos |

## Cómo funciona en la práctica

Aplique estos cinco principios juntos para diseñar un prompt de alto rendimiento destinado a revisar y optimizar un script de relleno de base de datos.

En lugar de un prompt negativo vago ("No bloquee tablas de producción ni haga esto lento"), redacte un prompt estructurado con persona, restricciones positivas, alcance descompuesto y formato de salida compacto:

```text
Act as a senior PostgreSQL engineer focused on zero-downtime production migrations.

Task: Refactor #file:migrations/2026_backfill_invoices.sql to backfill `tenant_uuid` on the 40M-row `invoices` table safely.

Requirements:
1. Update rows in batches of 5,000 ordered by primary key `id`, committing between batches.
2. Add a `CONCURRENTLY` index creation statement for `idx_invoices_tenant_uuid` outside any transaction block.
3. Include a brief 100ms sleep between batches to limit replication lag.

Output format:
- Provide the updated SQL script in one code block.
- Follow with a 3-bullet verification checklist (lock impact, idempotency, rollback plan).
```

Compruebe por qué funciona bien en todas las métricas:

- **Precisión en una sola pasada**: Las especificaciones positivas (`batches of 5,000`, `CONCURRENTLY`, pausa de `100ms`) eliminan 3 o 4 turnos de aclaración posteriores.
- **Respuesta dimensionada correctamente**: Pedir un bloque SQL más 3 viñetas mantiene compacta la salida del modelo, ahorrando tiempo de lectura y presupuesto de tokens.
- **Seguimiento iterativo**: Una vez que el script SQL es correcto, el paso 2 del flujo descompuesto pide a Copilot que escriba una pequeña consulta de verificación de idempotencia o un envoltorio de ensayo en lugar de comprimirlo todo en un solo prompt.

Por último, guarde los prompts recurrentes diseñados en `.github/prompts/*.prompt.md` para que todo el equipo reutilice plantillas refinadas en lugar de reinventar la redacción del prompt en cada ticket. Combinar un rol claro, restricciones objetivo positivas, pasos descompuestos y un formato de salida explícito reduce habitualmente los turnos de seguimiento a la mitad, mejora la precisión en migraciones complejas y reserva los créditos mensuales de IA para tareas de depuración más difíciles. Al evaluar si un prompt funcionó bien, compruebe si Copilot cumplió todas las restricciones en la primera pasada sin inventar abstracciones no solicitadas ni infringir las convenciones del repositorio.

### Verificar la calidad del prompt comprobando las restricciones solicitadas

Cuando Copilot devuelva un cambio de migración, compruebe si la salida sigue las instrucciones específicas en lugar de juzgarla por la seguridad de su redacción. Para el backfill, revise el tamaño de los lotes, el orden estable, los límites de las transacciones, la ubicación de la sentencia del índice y la pausa entre lotes. Después revise por separado los elementos de verificación solicitados: que una respuesta mencione el rollback en una lista de comprobación no significa que haya implementado un backfill idempotente. Si falta un requisito, pida una aclaración acotada en vez de aceptar un resumen atractivo pero incompleto.

El modelo y el nivel de esfuerzo seleccionados forman parte de la configuración de la tarea, no son evidencia de que el resultado sea correcto. Un modelo más rápido puede servir para una comprobación sintáctica acotada; una revisión de migración más compleja puede justificar una opción de razonamiento más potente, si el administrador la permite. En ambos casos, adapte las restricciones de salida al trabajo y use las convenciones del repositorio como contexto. Mida el éxito comprobando si el artefacto generado satisface los requisitos indicados y supera la revisión y verificación del equipo, no mediante una afirmación general de que la redacción del prompt garantiza la precisión en el primer intento.

:::predict Un prompt para una migración dice «hazlo rápido y seguro», pero la tarea consiste en un backfill de 40 millones de filas y la respuesta no incluye lotes ni detalles de rollback. ¿Qué cambios en el prompt permiten verificar la salida solicitada sin añadir trabajo innecesario?

**Respuesta:** Indique el tamaño concreto del lote, el orden, el comportamiento de las transacciones o los commits y el formato de salida requerido; divida la implementación y la verificación en etapas. Pida las comprobaciones específicas que necesita el equipo, como el impacto en bloqueos, la idempotencia y el rollback, en lugar de depender de adjetivos vagos.
:::

:::warning Errores comunes
- **Usar solo instrucciones negativas ("no use X")**: Indicar a un LLM qué evitar sin indicarle qué usar abre paso a antipatrones alternativos y desperdicia tokens.
- **Gastar modelos de razonamiento costosos en preguntas triviales de formato o sintaxis**: Reserve los modelos de razonamiento pesado para planificación, depuración multiarchivo y arquitectura; use selección automática o modelos más rápidos para programación rutinaria.
- **Pedir cinco entregables en un solo prompt enorme**: Combinar diseño de esquemas, código de API, marcado de frontend y pruebas en un único turno degrada la atención sobre cada pieza individual.
- **Dejar el formato de salida sin restricciones**: Sin guía de formato, las respuestas de chat suelen incluir tutoriales repetitivos redundantes que inflan el uso de tokens y ocultan el código clave.
- **Ignorar la reutilización de prompts en equipo**: Resolver una vez un problema complejo de prompting en un chat privado sin guardarlo en `.github/prompts/` obliga a los compañeros a repetir créditos de prueba y error.
:::

:::exam-lens Enfoque del examen
- Aplique los **principios fundamentales de ingeniería de prompts**: claridad y especificidad, descomposición en tareas más pequeñas, formulación positiva de instrucciones, encuadre de rol/persona y restricciones explícitas de salida.
- Comprenda cómo la **selección de modelos** (baja latencia frente a razonamiento complejo frente a Auto/Copilot Fusion) equilibra velocidad de respuesta, precisión y consumo de créditos de IA.
- Reconozca por qué diseñar prompts concisos y de alta señal reduce los viajes de ida y vuelta y mejora la precisión en la primera pasada.
:::

## Resumen

- Una ingeniería de prompts eficaz sustituye los deseos vagos y las reglas únicamente negativas por requisitos específicos formulados en positivo y formatos de salida claros.
- Descomponer tareas complejas de ingeniería en pasos secuenciales evita la sobrecarga de contexto y produce código más fiable.
- El encuadre de rol orienta a Copilot hacia prioridades específicas del dominio, como la seguridad ante bloqueos en bases de datos o el endurecimiento de la seguridad.
- Ajustar la complejidad de la tarea al modelo adecuado (baja latencia, razonamiento o Auto) optimiza tanto la latencia como la eficiencia de los créditos de IA.
