---
id: cc-l-2.1
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-2.1
lang: es
title: Planificación de gobierno, riesgo y cumplimiento (GRC)
summary: 'Cómo una organización planifica el gobierno, el riesgo y el cumplimiento como un solo programa: definir roles y alcance, elegir un marco, relacionar los requisitos legales y contractuales con los controles, evaluar las brechas y registrar las evidencias para las auditorías.'
sources:
- url: https://www.nist.gov/cyberframework
  title: Cybersecurity Framework (NIST)
  checked: 2026-11-24
  expect:
  - cybersecurity framework
- url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
  title: SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)
  checked: 2026-11-24
  expect:
  - risk assessments
---

:::brief Un nuevo asistente de AI activa una revisión GRC entre áreas
Una farmacia en línea de tamaño mediano enfrenta tres exigencias en el mismo trimestre. Un regulador anuncia una inspección sobre cómo se protegen las recetas de los pacientes. El procesador de pagos con tarjeta envía su formulario anual de cumplimiento. Y la junta, tras leer sobre una filtración de un competidor, pregunta: "¿Cómo sabemos que somos lo bastante seguros?" Hoy, seguridad, legal y TI llevan cada uno sus propias hojas de cálculo, y el mismo control se describe de tres maneras distintas. Al nuevo analista de GRC se le pide planificar un solo programa que responda a las tres exigencias.
:::

## Integrar gobernanza, riesgo y cumplimiento en las operaciones

### Qué significa GRC

**GRC** significa **gobierno, riesgo y cumplimiento** (en inglés, *governance, risk and compliance*). Las tres partes se planifican juntas porque dependen unas de otras:

- **Gobierno**: la dirección marca el rumbo, los roles, las políticas y la forma en que se toman las decisiones.
- **Gestión de riesgos**: la organización identifica, evalúa y trata los riesgos dentro de su apetito.
- **Cumplimiento**: la organización cumple sus obligaciones derivadas de leyes, regulaciones, contratos y sus propias políticas, y puede **demostrarlo**.

Sin gobierno, nadie es responsable de las decisiones de riesgo. Sin gestión de riesgos, el cumplimiento se convierte en marcar casillas que puede dejar pasar amenazas reales. Sin cumplimiento, la organización puede enfrentar multas, pérdida de contratos o demandas aunque sea bastante segura.

### Paso 1: alcance y roles

Un plan de GRC empieza por definir:

- **Alcance**: qué unidades de negocio, sistemas, ubicaciones y datos forman parte del programa. La farmacia podría empezar por la tienda en línea, la base de datos de recetas y el flujo de pagos.
- **Roles**: quién es **responsable de rendir cuentas** (a menudo un ejecutivo senior), quién dirige el programa (el CISO o el responsable de GRC), quién **es dueño** de cada riesgo y control, y quién hace la revisión independiente (auditoría interna).
- **Órganos de gobierno**: un comité directivo o un comité de riesgos que se reúna con regularidad y tome decisiones.

Una matriz **RACI** sencilla (responsable, que rinde cuentas, consultado, informado) ayuda a dejar claros los roles.

### Paso 2: obligaciones

El siguiente paso es una lista de todo lo que la organización debe cumplir:

- **Leyes y regulaciones**: ley de protección de datos, normas sobre información de salud, plazos de notificación de brechas.
- **Contratos y estándares del sector**: el estándar de seguridad de datos de la industria de tarjetas de pago, contratos con clientes que incluyen cláusulas de seguridad.
- **Políticas internas**: las reglas propias de la organización, que también son obligaciones una vez aprobadas.

Cada obligación se divide en **requisitos**, como "cifrar los datos de recetas en reposo" o "notificar las brechas dentro del plazo legal".

### Paso 3: elegir un marco y un conjunto de controles

En lugar de construir controles por separado para cada obligación, la organización elige un **marco** y un **conjunto común de controles**:

- El **Marco de Ciberseguridad de NIST** ofrece una estructura de resultados bajo Gobernar, Identificar, Proteger, Detectar, Responder y Recuperar.
- Un catálogo de controles, como el Anexo A de la ISO/IEC 27001 o el NIST SP 800-53, ofrece controles específicos.

Cada requisito se **relaciona** con uno o más controles. Un solo control a menudo satisface muchas obligaciones. Por ejemplo, "MFA para todo acceso remoto" puede cumplir a la vez el estándar de tarjetas, las normas de salud y un contrato con un cliente. Esta es la principal ganancia de eficiencia del GRC: **probar una vez, cumplir muchas veces**.

### Paso 4: evaluar riesgos y brechas

- Una **evaluación de riesgos** identifica los riesgos más importantes para priorizarlos.
- Una **evaluación de brechas** compara el estado actual de cada control con el objetivo. Los controles pueden faltar, estar parcialmente implementados o existir sin documentarse.

Los resultados pasan a un **registro de riesgos** y a un **plan de remediación** con responsables y fechas.

### Paso 5: monitorear, registrar evidencias e informar

El cumplimiento debe demostrarse, no solo afirmarse. El programa:

- Recoge **evidencias** de cada control: capturas de pantalla, exportaciones de configuración, registros, políticas firmadas, registros de capacitación.
- Realice **pruebas de controles** según un calendario, a cargo de los responsables de cada control o de auditoría interna.
- Informe **métricas** a la dirección, como el porcentaje de controles eficaces y el número de riesgos altos abiertos.
- Se prepara para **auditorías externas** y evaluaciones, como la inspección de un regulador.

### Mejora continua

Las amenazas, las leyes y el negocio cambian. Un programa de GRC tiene un ciclo anual: revisar el alcance y las obligaciones, actualizar la evaluación de riesgos, volver a probar los controles e informar. Los eventos importantes, como un producto nuevo o un incidente, activan una revisión adicional.

### La IA y el GRC

Las nuevas regulaciones de IA y las preguntas de los clientes sobre el uso de la IA son obligaciones nuevas. Un plan de GRC las agrega como cualquier otra: enumerar los requisitos, relacionarlos con controles (una política de uso de la IA, un inventario de modelos, revisión humana), evaluar las brechas y recoger evidencias.

### Riesgo de terceros

Los proveedores y los proveedores de nube también generan obligaciones y riesgos. Un programa de GRC incluye evaluaciones de proveedores antes de firmar contratos, cláusulas de seguridad y revisiones periódicas de los proveedores críticos.

## Gestionar excepciones, responsables y evidencias de cumplimiento

El plan del analista de GRC:

```text
Alcance (año 1): tienda en línea, BD de recetas, flujo de pagos, mesa de ayuda
Roles: CEO responsable de rendir cuentas; el CISO dirige el programa; los dueños de
       sistemas son dueños de los controles; auditoría interna prueba dos veces al año;
       el comité de riesgos se reúne cada mes
Registro de obligaciones:
  - Normas de datos de salud (regulador)      -> 18 requisitos
  - Estándar de la industria de tarjetas (procesador) -> 40 requisitos
  - Ley de protección de datos                -> 12 requisitos
  - Cláusulas de contratos con clientes       -> 9 requisitos
Conjunto común de controles: 65 controles relacionados con NIST CSF 2.0
  Ejemplo: C-12 "MFA en todo acceso remoto y administrativo"
           satisface 6 requisitos de 3 obligaciones
Evaluación de brechas: 41 implementados, 15 parciales, 9 faltantes
Remediación: 24 elementos, con responsables y fechas, seguidos cada mes
Evidencias: repositorio compartido por control, actualizado cada trimestre
```

### Responder las tres exigencias

Para el regulador, el analista exporta los controles relacionados con las normas de datos de salud junto con sus evidencias. Para el procesador de pagos, el mismo repositorio produce el formulario del estándar de tarjetas. Para la junta, un panel de una página muestra los controles eficaces, los cinco riesgos principales y el avance de la remediación. Tres exigencias, un solo conjunto de controles.

### Qué cambió para los equipos

Antes, el equipo de TI respondía tres veces al año la misma pregunta sobre cifrado, en tres formatos distintos. Ahora mantiene un solo elemento de evidencia para el control C-07 y lo actualiza cada trimestre. El tiempo ahorrado se dedica a corregir los 15 controles parciales.

:::predict Una empresa supera su auditoría anual, pero una herramienta de AI no aprobada filtra datos de clientes. ¿Qué brecha ilustra?
El cumplimiento verifica una línea base en un momento dado, no la protección integral frente a riesgos emergentes ni herramientas no autorizadas.
:::

:::warning No equiparar listas de cumplimiento con seguridad completa
- **Tratar el cumplimiento como seguridad.** Aprobar una auditoría no significa que la organización esté a salvo de las amenazas que enfrenta.
- **Hojas de cálculo separadas para cada obligación**, lo que repite trabajo y genera respuestas contradictorias.
- **No tener responsables nombrados** para los controles y los riesgos.
- **Recoger evidencias solo antes de las auditorías**, lo que las vuelve obsoletas y estresantes.
- **Olvidar los contratos** al listar las obligaciones.
:::

:::exam-lens Separar la supervisión de gobernanza de la ejecución diaria
- Explicar cómo se relacionan el gobierno, la gestión de riesgos y el cumplimiento.
- Describir los pasos para planificar un programa de GRC: alcance y roles, obligaciones, marco y controles, evaluación, monitoreo.
- Explicar la relación de controles y por qué un solo control puede satisfacer muchos requisitos.
- Reconocer el papel de las evidencias, las pruebas y los informes en el cumplimiento.

Puntos clave:

- El GRC une el gobierno, la gestión de riesgos y el cumplimiento en un solo programa.
- Empiece por el alcance, los roles y una lista de obligaciones.
- Relacione los requisitos con un conjunto común de controles basado en un marco.
- Evalúa riesgos y brechas, y luego remedia con responsables y fechas.
- Mantenga las evidencias al día, pruebe los controles e informe a la dirección.
:::
