---
id: ctfl-l-4.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.4]
lang: es
title: "Técnicas de prueba basadas en la experiencia: predicción de errores, pruebas exploratorias y listas de comprobación"
summary: "Distingue la predicción de errores y los ataques de fallos, ejecuta pruebas exploratorias estructuradas basadas en sesiones mediante cartas de prueba y sesiones de cierre (debriefs), y diseña listas de comprobación concisas y de alto valor que complementen las pruebas formales de caja negra y caja blanca."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/defect
    title: "Defect glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - defect
  - url: https://csrc.nist.gov/glossary/term/penetration_testing
    title: "Penetration testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - penetration testing
      - security
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief El fallo que ninguna especificación mencionó jamás
Una herramienta de carga de documentos supera cada partición de equivalencia, valor límite y prueba unitaria de ramas. Minutos después del lanzamiento beta, un ingeniero de QA experimentado arrastra un PDF de cero bytes llamado `Q4 report (final)%.pdf` al cargador, pierde la conexión Wi-Fi a mitad de camino y vuelve a conectarse. La barra de progreso se congela permanentemente en el 99% y bloquea la carpeta de borradores del usuario. Las especificaciones formales rara vez enumeran redes móviles inestables o nombres de archivo con codificación porcentual; las técnicas basadas en la experiencia los detectan de forma deliberada.
:::

## Panorama de las técnicas basadas en la experiencia

Las **técnicas de prueba basadas en la experiencia** aprovechan el conocimiento del dominio, la intuición, la conciencia histórica de defectos y las habilidades investigativas del tester para diseñar y ejecutar pruebas. No reemplazan las técnicas de caja negra ni de caja blanca; las **complementan** al exponer modos de fallo inesperados que los modelos sistemáticos y las comprobaciones de estructura del código pasan por alto.

| Técnica | Mecanismo central | Nivel de estructura | Fortaleza principal | Limitación clave |
|---|---|---|---|---|
| **Predicción de errores** | Anticipar equivocaciones probables y construir **ataques de fallos** dirigidos | Bajo (o guiado por listas mediante taxonomías de fallos) | Alcanza rápidamente trampas clásicas de programación y grupos históricos de fallos | Fuertemente ligada al recuerdo personal de fallos previos |
| **Pruebas exploratorias** | Diseñar, ejecutar y evaluar pruebas de forma **simultánea** mientras se aprende | Bajo a moderado (mayor cuando se **basan en sesiones** con cartas de prueba) | Ideales ante especificaciones escasas, cambios rápidos o plazos ajustados | Más difíciles de reproducir de forma idéntica; dependen de la habilidad del tester |
| **Pruebas basadas en listas de comprobación** | Recorrer una lista curada de condiciones o preguntas de prueba basadas en la experiencia | Moderado | Pautas repetibles sin guiones detallados lentos | Riesgo de obsolescencia, extensión excesiva o profundidad desigual si son demasiado vagas |

## Predicción de errores y ataques de fallos (FL-4.4.1)

La **predicción de errores** anticipa dónde es más probable que aparezcan errores, defectos y fallos a partir de tres fuentes principales de conocimiento:

1. **Cómo funcionó la aplicación en el pasado** (áreas con regresiones recurrentes o módulos heredados frágiles).
2. **Tipos de errores que cometen comúnmente los desarrolladores** (bucles desplazados en uno, desreferencias nulas, supuestos de zona horaria, comprobaciones de autorización faltantes).
3. **Fallos observados en aplicaciones similares** (incidentes de la industria, peculiaridades de navegadores, reintentos de webhooks de pago, condiciones de carrera en escrituras concurrentes).

### Categorías comunes de ataques de fallos

El programa de estudios CTFL v4.0 destaca seis categorías recurrentes donde las pruebas de predicción de errores suelen exponer defectos:

| Categoría | Ejemplos clásicos para explorar |
|---|---|
| **Entrada** | Entrada válida rechazada erróneamente, cadenas vacías, parámetros obligatorios faltantes, Unicode o emoji inesperados, espacios iniciales/finales |
| **Salida** | Redondeo decimal truncado, codificación de caracteres rota, formato de fecha de configuración regional erróneo, resumen en caché obsoleto |
| **Lógica** | Caso `else`/predeterminado faltante, condición booleana invertida, operador equivocado (`&&` frente a `||`), comprobación de estado omitida |
| **Cálculo** | División por cero, desbordamiento de enteros, desviación de precisión en punto flotante (`0.1 + 0.2`), operando incorrecto en fórmula fiscal |
| **Interfaces** | Discrepancia en cantidad/tipo de parámetros, argumentos invertidos, token de API caducado, mal manejo de reintentos HTTP `429` o tiempo agotado |
| **Datos** | Valor predeterminado no inicializado, clave primaria duplicada, clave foránea huérfana, migración corrupta de nulo a cero |

### Predicción de errores estructurada mediante ataques de fallos

Los **ataques de fallos** convierten la intuición improvisada en una práctica repetible. Los testers crean o adoptan una **lista escrita de errores, defectos y fallos plausibles** construida a partir de:

- Experiencia de pruebas personal y del equipo
- Registros históricos de defectos e informes posteriores a incidentes en producción
- Conocimiento público de fallos comunes (por ejemplo, patrones de seguridad de OWASP durante pruebas de penetración y revisiones de seguridad)

Para cada entrada de la lista de fallos, el tester diseña casos de prueba dirigidos destinados a provocar ese error específico o exponer el fallo correspondiente. Por ejemplo, un ataque de fallos contra un selector de fechas prueba sistemáticamente el 29 de febrero en años bisiestos y no bisiestos, los saltos del horario de verano y los cambios de medianoche UTC.

:::predict Un equipo observa repetidamente errores en producción causados por cachés del navegador obsoletas tras los despliegues. ¿Cómo convertiría ese historial en un ataque de fallos?
Agrega un elemento concreto de ataque de invalidación de caché a la lista de fallos del equipo (por ejemplo: *"Carga la aplicación antes del despliegue, despliega un cambio incompatible en la carga útil de la API y luego envía el formulario sin recargar de forma forzada"*). Cada lanzamiento importante ejecuta ese ataque explícitamente, convirtiendo lecciones pasadas en prevención estructurada.
:::

## Pruebas exploratorias y pruebas basadas en sesiones (FL-4.4.2)

En las **pruebas exploratorias**, el tester **diseña, ejecuta y evalúa pruebas de manera simultánea** mientras aprende activamente cómo se comporta el software. En lugar de seguir guiones rígidos paso a paso, cada observación orienta el siguiente experimento. Un tester podría intentar cargar un archivo CSV grande, notar un indicador de vista previa lento e investigar de inmediato cancelar a mitad de carga o abrir una segunda pestaña del navegador sobre el mismo registro.

Las pruebas exploratorias aportan el máximo valor cuando:

- Las especificaciones son **inexistentes, incompletas o cambian rápidamente**
- Las pruebas operan bajo **fuerte presión de tiempo**
- Los equipos desean **complementar conjuntos formales con guiones** mediante investigación humana fresca

Su eficacia depende en gran medida de **testers experimentados** que combinan conocimiento del dominio con pensamiento analítico sólido, curiosidad y creatividad. Los testers suelen entretejer técnicas formales dentro de las sesiones exploratorias (por ejemplo, identificar un campo entero y aplicar comprobaciones de valores límite sobre la marcha).

### Estructuración del descubrimiento mediante pruebas basadas en sesiones

La exploración sin límites puede perder el enfoque o dejar a las partes interesadas sin saber qué se cubrió. Las **pruebas basadas en sesiones** añaden una estructura ligera sin sacrificar la adaptabilidad:

1. **Carta de prueba (test charter)**: Una declaración concisa de misión que define **objetivos de prueba** claros (tratados como condiciones de prueba de alto nivel).
2. **Caja de tiempo (time box)**: Una duración fija (normalmente de 45 a 90 minutos) que protege la concentración sin interrupciones.
3. **Hoja de sesión de prueba**: Notas ligeras que registran los pasos explorados, elementos de cobertura ejercitados, preguntas abiertas, defectos encontrados y distribución del tiempo.
4. **Reunión de cierre (debriefing)**: Una breve conversación posterior a la sesión donde el tester comparte hallazgos, riesgos e ideas de seguimiento con las partes interesadas (como desarrolladores o el propietario del producto).

| Elemento de la carta | Ejemplo concreto (módulo de cupones en caja) |
|---|---|
| **Objetivo / alcance** | Campo de código promocional y recálculo del subtotal del carrito en web móvil |
| **Recursos / herramientas** | Dos cuentas de prueba (invitado, fidelidad), códigos caducados/válidos/acumulables, limitación de red |
| **Misión / propósito** | Descubrir errores de redondeo, fallos de doble envío y mensajes de rechazo poco claros al aplicar o quitar códigos promocionales |
| **Caja de tiempo** | 60 minutos (más 10 minutos de debriefing con el desarrollador de caja) |

Las pruebas basadas en sesiones ofrecen a los gerentes informes transparentes de progreso mientras permiten que los testers capacitados persigan anomalías en cuanto aparecen.

:::warning No confundas las pruebas exploratorias con hacer clics al azar
Hacer clics al azar carece de carta de prueba, ciclo de aprendizaje, notas y reunión de cierre. Las **pruebas exploratorias** eficaces son investigación disciplinada basada en hipótesis, guiada por un objetivo de prueba claro y con descubrimientos registrados.
:::

## Pruebas basadas en listas de comprobación (FL-4.4.3)

En las **pruebas basadas en listas de comprobación**, los testers diseñan, implementan y ejecutan pruebas cubriendo **condiciones de prueba extraídas de una lista de comprobación**. Estas listas condensan conocimiento adquirido con esfuerzo sobre lo que importa a los usuarios, lo que falla con frecuencia o qué heurísticas de calidad aplican a funcionalidades similares (por ejemplo, heurísticas de usabilidad o comprobaciones de accesibilidad).

Las listas de comprobación respaldan pruebas tanto **funcionales** como **no funcionales**:

- **Lista de comprobación de validación de formularios**: *"¿Al recortar espacios en blanco se conservan las entradas válidas? ¿Los mensajes de error son accesibles con teclado?"*
- **Lista de comprobación de seguridad de lanzamiento**: *"¿Cada endpoint autenticado devuelve `403` al acceder con el ID de recurso de otro inquilino (tenant)?"*
- **Lista de comprobación de usabilidad**: *"¿Muestra la interfaz pasos claros de recuperación cuando falla una acción destructiva?"*

### Reglas para redactar listas de comprobación eficaces

Las listas de comprobación bien elaboradas siguen una disciplina editorial clara:

- **Redacta los elementos como preguntas directas** que puedan comprobarse de forma independiente e inequívoca (evita recordatorios vagos como *"Probar seguridad"*).
- **Excluye comprobaciones automatizadas**: No desperdicies la atención humana en reglas que los linters de CI o las pruebas automatizadas ya verifican de manera confiable.
- **Excluye criterios de entrada y salida**: Mantén las compuertas de preparación en los planes de prueba, no dentro de las listas de comprobación de condiciones de prueba.
- **Mantén los elementos concisos y actualizados**: Retira elementos que dejen de detectar defectos una vez que los equipos interioricen el hábito y agrega elementos que capturen defectos recientes de alta severidad.
- **Evita la saturación de la lista**: Las listas excesivamente largas provocan fatiga y lectura superficial; divídelas por área funcional o nivel de riesgo.

### El equilibrio entre variabilidad y repetibilidad

Cuando no existen casos de prueba detallados con guion, las listas de comprobación ofrecen orientación práctica y consistencia base entre testers. Sin embargo, las **listas de comprobación de alto nivel invitan a la interpretación**: dos testers que ejecuten el mismo elemento (*"Comprobar comportamiento del estado vacío"*) pueden probar entradas y flujos de usuario diferentes.

- **Ventaja**: Una mayor variedad de exploración suele producir una **cobertura general de defectos más amplia** en el equipo.
- **Desventaja**: **Menor repetibilidad** y menor comparabilidad idéntica paso a paso entre ciclos de lanzamiento.

Si el cumplimiento legal o las normas de auditoría exigen una ejecución idéntica a nivel de pasos en cada ocasión, combina las listas de comprobación con casos formales con guion.

:::exam-lens Reconocer técnicas basadas en la experiencia en CTFL v4.0 FL-4.4
- **Diseño, ejecución y evaluación simultáneos** -> **Pruebas exploratorias**.
- **Caja de tiempo + carta de prueba + hoja de sesión + reunión de cierre (debriefing)** -> **Pruebas basadas en sesiones**.
- **Anticipar errores/defectos comunes + listas curadas de fallos** -> **Predicción de errores / ataques de fallos**.
- **Preguntas directas comprobables, depuración regular, sin elementos automatizados ni criterios de entrada/salida, mayor variabilidad de cobertura** -> **Pruebas basadas en listas de comprobación**.
- Recuerda: **ninguna** de estas técnicas reemplaza los métodos de caja negra o caja blanca en contextos regulados; complementan los enfoques formales y destacan cuando las especificaciones son incompletas o los plazos son ajustados.
:::
