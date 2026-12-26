---
id: awsscs-l-040
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-governance-6.3
lang: es
title: Agregar hallazgos de cumplimiento en una organización de AWS
summary: Centralice la evidencia de cumplimiento de los recursos y conserve el alcance de cuenta, Región y regla.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: SCS-C03 Domain 6, Security Foundations and Governance
  checked: '2026-12-13'
  expect:
  - Implement a secure and consistent deployment strategy for cloud resources
- url: https://docs.aws.amazon.com/config/latest/developerguide/aggregate-data.html
  title: Aggregating AWS Config data
  checked: '2026-12-13'
  expect:
  - An aggregator is an AWS Config resource type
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
Una empresa manufacturera tiene cuentas de AWS separadas para producción, ingeniería y seguridad. Auditoría interna pregunta si los controles de cifrado requeridos se cumplen en todas las Regiones de producción. Cada cuenta tiene reglas locales de AWS Config, pero los equipos de las cuentas envían distintas hojas de cálculo con marcas de tiempo inconsistentes. El equipo de seguridad necesita una vista central que conserve la cuenta de origen y la Región para que un responsable pueda investigar cada hallazgo.
:::

## Lo que necesita saber

### La agregación centraliza la visibilidad

Un agregador de AWS Config recopila datos de configuración y cumplimiento de cuentas y Regiones de origen en una vista central. Está diseñado para proporcionar visibilidad a nivel de organización o de varias cuentas sin reemplazar el grabador de Config ni las reglas de la cuenta de origen. Las cuentas de origen aún deben registrar los recursos pertinentes y evaluar los controles. La agregación no corrige la falta de registro, no crea una regla en una cuenta de origen ni hace que un recurso sin evaluar cumpla los requisitos.

Un agregador puede usar una configuración de AWS Organizations o fuentes explícitas de cuentas y Regiones. La agregación basada en la organización depende de que se configuren los permisos y la autorización necesarios. Un administrador autorizado puede configurar un agregador de organización para las cuentas miembro. Para las fuentes explícitas, la configuración central identifica las cuentas y Regiones que se incluirán. En cualquiera de los modelos, confirme que esté representado el conjunto de fuentes previsto y que las cuentas recién agregadas se incluyan mediante el método elegido.

Los datos agregados son de solo lectura en el contexto del agregador. Para cambiar una regla de origen, un recurso o una configuración de corrección, actúe en la cuenta de origen con la autorización adecuada. Esta distinción permite la supervisión centralizada y conserva la responsabilidad operativa en la cuenta de la carga de trabajo. Un analista central puede identificar un control que falla y remitirlo al equipo responsable sin asumir silenciosamente el control de sus recursos.

### Conserve las dimensiones al generar informes

El estado de cumplimiento debe examinarse junto con sus dimensiones: regla, tipo de recurso, cuenta, Región y tiempo. El recuento de recursos que no cumplen los requisitos puede aumentar porque la organización agregó cuentas o habilitó el registro, aunque ninguna carga de trabajo existente sea menos segura. Un porcentaje puede mejorar cuando una población fuera del alcance desaparece del denominador. Los buenos informes documentan la población y la definición del control junto con la métrica.

La actualidad de los datos del agregador es importante. Los datos de origen deben registrarse y evaluarse antes de aparecer de forma centralizada. Considere la vista central como un punto de recopilación con un intervalo de propagación, no como una transacción global sincrónica. Si un incidente de seguridad requiere confirmación inmediata, consulte o inspeccione también la cuenta de origen mediante el proceso de respuesta aprobado, además de revisar los hallazgos agregados.

Un panel central es útil para establecer prioridades, pero no demuestra por sí mismo que todas las cuentas estén cubiertas. Compare la lista de fuentes del agregador con el inventario autorizado de cuentas. Compruebe cada Región requerida y el estado del registro de Config. Valide una muestra de hallazgos en las cuentas de origen, especialmente después de cambios en la incorporación o de implementar una regla.

### Combine la agregación con una estrategia de implementación

Un programa de cumplimiento coherente tiene responsabilidades diferenciadas. Un equipo de gobernanza define el control y sus excepciones aceptadas. Los responsables de la plataforma implementan reglas o paquetes de conformidad. Los equipos de las cuentas corrigen los recursos y conservan la evidencia de cambios. El equipo de operaciones de seguridad supervisa los hallazgos y los elementos vencidos. La agregación de AWS Config proporciona la vista compartida de la evidencia, mientras que Organizations y las herramientas de implementación pueden ayudar a establecer la cobertura. Estos mecanismos se complementan, pero resuelven problemas distintos.

Un agregador de organización puede recopilar datos de cuentas administradas mediante AWS Organizations cuando se completa la configuración necesaria. Un administrador delegado puede administrar de forma centralizada los servicios de seguridad pertinentes, sujeto a la configuración específica de cada servicio. No deduzca que habilitar una organización o asignar un administrador delegado haya implementado todas las reglas de Config. Verifique tanto la ruta de recopilación como los controles de evaluación en cada entorno de origen.

## Cómo funciona en la práctica

La empresa manufacturera define la población como las cuentas de producción en las Regiones aprobadas. Compara esa lista con AWS Organizations y su inventario de cuentas. Luego verifica el grabador de Config, la regla de cifrado y el flujo de datos de una cuenta piloto. Después de que el piloto confirma que la cuenta de origen y la Región esperadas aparecen en el agregador central, el equipo amplía la implementación y valida la cobertura final.

Un flujo de revisión puede organizarse de la siguiente manera:

1. Inventaríe las cuentas de origen, las Regiones requeridas y los tipos de recursos incluidos en el alcance.
2. Seleccione una configuración de fuentes basada en la organización o explícita según la gobernanza de cuentas y la responsabilidad operativa.
3. Configure el agregador en la cuenta de seguridad designada y complete las autorizaciones necesarias.
4. Confirme que cada cuenta de origen registre los elementos de configuración pertinentes y tenga implementada la regla prevista.
5. Inspeccione el cumplimiento agregado por cuenta, Región, regla y recurso; luego compare la población incluida con el inventario.
6. Remita cada hallazgo que requiera acción al responsable de la cuenta de origen, con el identificador del recurso y la marca de tiempo de la evidencia.
7. Investigue los resultados desconocidos o desactualizados en la cuenta de origen antes de informar que se cumple o que hay una infracción.
8. Concilie la cobertura después de crear o cerrar cuentas, ampliar las Regiones o cambiar la referencia de configuración.

El responsable de la cuenta debe corregir el recurso mediante el proceso habitual de cambios. Luego, el equipo de seguridad comprueba que haya un nuevo resultado de evaluación y confirma que se haya propagado al agregador. Si se aprueba una excepción, documente su responsable, alcance, justificación, fecha de vencimiento o revisión y cualquier control compensatorio. No marque el recurso como conforme modificando un panel ni excluyendo la cuenta de manera informal.

| Vista de informes | Ventaja | Limitación que debe tenerse en cuenta |
|---|---|---|
| Consola de Config de la cuenta de origen | Vista directa de las reglas locales y la evaluación de recursos | Requiere acceso a cada cuenta y Región |
| Agregador de Config | Comparación central de cuentas y Regiones | Depende del registro, la evaluación y la configuración de agregación en el origen |
| Hallazgos centrales de Security Hub | Hallazgos consolidados de servicios de seguridad integrados | Los hallazgos dependen de los estándares, controles, integraciones y datos de origen habilitados |
| Exportación a hoja de cálculo | Fácil de adjuntar a un paquete de auditoría estático | Puede quedar desactualizada y perder el contexto del alcance o de las marcas de tiempo |

Use la herramienta cuya evidencia coincida con el requisito. Un agregador es adecuado para los datos de Config. Security Hub organiza hallazgos de servicios y estándares de seguridad compatibles. Pueden complementarse, pero un hallazgo de Security Hub no sustituye automáticamente el resultado de una regla específica de AWS Config. Una hoja de cálculo puede conservar un paquete de un momento determinado, pero solo si registra la hora de exportación, la población de origen, los identificadores de las reglas y los detalles pertinentes del estado.

### Interprete las excepciones y la cobertura incompleta

La ausencia de una cuenta puede ser más grave que un recurso visible que no cumple los requisitos, porque oculta el estado de toda una carga de trabajo. Haga un seguimiento por separado de las excepciones de cobertura y los incumplimientos de controles. Un informe útil tiene al menos tres categorías: evaluado y conforme, evaluado y no conforme, y no evaluado o no disponible. Los valores de estado exactos deben permanecer visibles cuando el producto los exponga, en lugar de agrupar todos los estados en una única tasa de cumplimiento.

Cuando se incorpore una cuenta de origen, espere a que se configure el grabador y se realice la evaluación. Durante ese intervalo, informe que la incorporación está incompleta. Si una Región no se usa, documente el motivo y la regla que determina si se excluye. Si no se registra un tipo de recurso, determine si es irrelevante para el control o si representa una brecha real. Estas decisiones corresponden al diseño del control, no a una interpretación improvisada durante una auditoría.

:::predict El agregador omite una cuenta de producción que aparece en el inventario de la organización. ¿Puede el informe central de cifrado afirmar que la cobertura es completa?
No. Reconcilia la configuración de origen y la autorización, verifica la cobertura del grabador y de las reglas en esa cuenta y Región, y marca el informe como incompleto hasta que lleguen los datos.
:::

:::warning Errores comunes
- **Suponer que el agregador implementa controles.** Verifique que cada cuenta de origen tenga el grabador y la regla o el paquete de conformidad previstos.
- **Tratar un panel central como cobertura completa.** Concilie las cuentas y Regiones de origen con el inventario autorizado.
- **Remitir un hallazgo sin contexto de origen.** Incluya cuenta, Región, regla, identificador del recurso, estado y hora de evaluación.
- **Informar una tasa de cumplimiento sin su denominador.** Indique la población y distinga las evaluaciones faltantes de los resultados conformes.
- **Cambiar una excepción solo en un informe.** Registre la aprobación formal e implemente el alcance aprobado mediante el proceso de control de origen.
:::

:::exam-lens Enfoque del examen
- Explique cómo un agregador de AWS Config centraliza los datos de cuentas y Regiones de origen.
- Distinga la recopilación de datos de la implementación y evaluación de reglas.
- Identifique la necesidad de registro en el origen, cobertura de reglas y autorización.
- Evalúe el cumplimiento de toda la organización con el contexto de cuenta, Región, regla y actualidad de los datos.
- Remita la corrección al responsable del recurso y verifique la evaluación resultante.
:::

## Resumen

- Los agregadores proporcionan visibilidad central de los datos de AWS Config de las cuentas y Regiones de origen.
- La agregación no implementa reglas ni compensa la falta de registro en el origen.
- La cobertura debe conciliarse con un inventario autorizado.
- Al informar sobre el cumplimiento, conserve el estado, el origen, el alcance y las marcas de tiempo.
- Los responsables de las cargas de trabajo corrigen los recursos de origen; los equipos centrales supervisan y verifican.
- Mantenga las evaluaciones incompletas y las excepciones aprobadas diferenciadas de los resultados conformes.
