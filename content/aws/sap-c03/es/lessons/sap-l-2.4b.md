---
id: sap-l-2.4b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.4
lang: es
title: 'Arquitecturas de cumplimiento para cargas reguladas: marcos, protección de datos y ciclo de vida'
summary: El ámbito de auditoría sigue a los datos regulados dondequiera que aterricen las copias. Macie responde dónde están realmente los datos
  sensibles. Las herramientas centrales compartidas pueden servir ámbitos regulados separados. La retención y la eliminación son controles con
  evidencia, no limpieza doméstica. Las rutas break glass necesitan alarmas y revisión para seguir siendo demostrables.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
  title: What is Amazon Macie (AWS)
  checked: 2026-12-10
  expect:
  - macie
- url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
  title: Amazon Inspector (AWS)
  checked: 2026-12-10
  expect:
  - inspector
- url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
  title: What is Amazon GuardDuty (AWS)
  checked: 2026-12-10
  expect:
  - guardduty
- url: https://docs.aws.amazon.com/detective/latest/adminguide/what-is-detective.html
  title: What is Amazon Detective (AWS)
  checked: 2026-12-10
  expect:
  - detective
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - lifecycle
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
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
Un proveedor de tecnología sanitaria y una procesadora de pagos con tarjeta comparten un equipo de plataforma. Ambas enfrentan auditorías externas, una por tratamiento de datos sanitarios y otra por controles de tarjetas de pago, y ambas guardan datos regulados en las mismas cuentas que datos ordinarios de aplicación. El equipo necesita segregación, descubrimiento de datos sensibles, evidencia de vulnerabilidades y retención que satisfaga dos calendarios de auditoría distintos. Usted necesita una arquitectura de cumplimiento que separe ámbitos regulados sin duplicar toda la plataforma.
:::

## Lo que necesita saber

### Segregación de ámbito para datos regulados

El ámbito de cumplimiento es un límite de arquitectura. Los datos regulados pertenecen a cuentas dedicadas con SCP más estrictas, solo subredes privadas, claves KMS administradas por el cliente por clase de datos, y ninguna base de datos compartida con datos ordinarios. Un entorno de datos de tarjetas y un entorno de datos sanitarios pueden compartir registro central y herramientas de seguridad manteniendo separados los datos de carga, lo que mantiene el ámbito de auditoría pequeño y la evidencia enfocada. El diseño de red apoya el ámbito: los niveles regulados residen en subredes privadas alcanzadas mediante balanceadores y endpoints, con egress controlado por políticas de endpoint e inspección NAT donde se exige. La separación de cuentas por regulación es a menudo la reducción de auditoría más barata disponible.

La asignación de marcos traduce el texto regulatorio en controles que la nube puede imponer. Los requisitos de tarjetas de pago se asignan a MFA, cifrado en tránsito y en reposo, retención de registros, escaneo de vulnerabilidades y evidencia de segmentación de red. Los requisitos de datos sanitarios se asignan a control de acceso, rastros de auditoría, cifrado, controles de integridad y revisiones de acceso de la fuerza laboral. El documento de diseño empareja cada requisito con el mecanismo de AWS, la regla de Config o el control de Security Hub que lo evidencia, y el periodo de retención. Los controles compartidos como el registro central sirven a ambos marcos, mientras los controles específicos de ámbito permanecen en las cuentas reguladas. El examen espera esta disciplina de asignación en lugar de nombrar un marco y detenerse.

La asignación de marcos gana credibilidad cuando los controles compartidos y los específicos de ámbito se distinguen explícitamente. El registro central, la identidad respaldada por MFA y la agregación de Config son controles compartidos cuya evidencia sirve a ambos programas de auditoría, mientras la segregación, el cifrado por conjunto de datos y la cadencia de escaneo difieren por ámbito. Mezclar las dos categorías en una sola lista de controles hace que los equipos apliquen el control más estricto de ámbito en todas partes con coste innecesario, o el control compartido más laxo dentro del ámbito regulado con riesgo de auditoría. Los hallazgos de descubrimiento de datos necesitan un flujo de disposición con el mismo rigor: un hallazgo de Macie en un bucket general o se mueve al ámbito regulado con sus controles, se enmascara o elimina bajo reglas de retención, o se acepta como excepción documentada con responsable, y cada disposición deja evidencia. La cadencia de escaneo de vulnerabilidades también se asigna a expectativas del marco, así que el alcance del escáner es demostrablemente completo para activos en alcance, incluidos contenedores e instancias creados por canalizaciones tras el último inventario manual. La prueba continua de ámbito, la reutilización de controles compartidos y la retención a nivel de conjunto de datos forman juntos la arquitectura de auditoría que ambos reguladores pueden muestrear.

### Servicios de descubrimiento y protección de datos

Amazon Macie usa aprendizaje automático y coincidencia de patrones para descubrir datos sensibles como información personal y números de tarjetas de pago en S3, informando hallazgos por bucket y objeto. Responde dónde se ubican realmente los datos regulados, que con frecuencia es más amplio de lo que el diseño supuso. AWS Config y Security Hub siguen entonces el estado de protección de esos buckets, como ajustes de cifrado y acceso público. Inspector aporta evidencia de vulnerabilidades para instancias e imágenes de contenedor, que los programas de auditoría exigen con una cadencia. Detective apoya la investigación correlacionando hallazgos de GuardDuty, logs de flujo VPC y eventos de CloudTrail cuando un incidente toca el ámbito regulado.

La protección de datos se extiende al ciclo de vida. S3 Object Lock admite necesidades de retención y obligación legal de conservación, las reglas de ciclo de vida caducan datos cuyo periodo de retención terminó, y los planes de copia bajo AWS Backup copian snapshots regulados solo a bóvedas y Regions aprobadas. La eliminación también es un acto de cumplimiento: caducar datos en programación, destrucción criptográfica destruyendo una clave KMS dedicada donde el diseño lo admite, y registrar la eliminación en el rastro de evidencia. Descubrir, proteger, supervisar y caducar son los cuatro verbos que un diseño de datos regulados debe cubrir, y cada uno se asigna a servicios y evidencia nombrados.

### Evidencia continua en lugar de proyectos de temporada de auditoría

Las auditorías externas muestrean evidencia a lo largo de un periodo, así que los controles deben operar continuamente y retener prueba. Las puntuaciones estándar de Security Hub muestran tendencia con el tiempo, el historial de Config muestra el estado de configuración en cualquier fecha muestreada, y CloudTrail en el archivo de registros preserva evidencia de API más allá de la ventana. Las evaluaciones de Audit Manager mantienen la evidencia de controles organizada entre auditorías, y los registros de cambio de la canalización vinculan despliegues con aprobaciones. Las revisiones trimestrales de acceso mediante salidas de Identity Center e informes de acceso sin uso de Access Analyzer aportan la evidencia de acceso de la fuerza laboral que piden tanto auditorías sanitarias como de pagos.

Los modos de fallo operativos son previsibles. Datos regulados que entran en un bucket de propósito general derrotan la segregación de cuentas hasta que Macie los halla, razón por la cual el descubrimiento corre continuamente en lugar de en tiempo de auditoría. Las rutas de acceso de emergencia que eluden MFA crean huecos indemostrables, así que el acceso break glass se guarda en bóveda, se alarma y se revisa tras su uso. El acceso de proveedores y soporte a cuentas reguladas necesita conjuntos de permisos limitados con caducidad. El diseño profesional de cumplimiento trata la preparación para auditoría como un subproducto de la arquitectura diaria: ámbito segregado, evidencia central inmutable, descubrimiento continuo y excepciones caducables.

## Cómo funciona en la práctica

Segregue cuentas reguladas, ejecute descubrimiento con Macie sobre buckets de datos, y mantenga actualizada la evidencia de vulnerabilidades de Inspector. El bloque de comandos activa Macie para la cuenta para que los hallazgos de descubrimiento alimenten la revisión de cumplimiento.

```bash
aws macie2 enable-macie --status ENABLED --region us-east-1
aws macie2 get-macie-session --region us-east-1
```

Paso 1: mueva conjuntos regulados de datos a cuentas dedicadas con red solo privada, claves KMS por clase y SCP de restricción de Region. Mantenga el registro central, la agregación de Config y Security Hub en la cuenta de seguridad sirviendo ambos ámbitos.

Paso 2: active Macie en las cuentas reguladas y revise buckets con hallazgos de datos sensibles. Remedie ubicaciones inesperadas moviendo datos al ámbito o eliminándolos bajo reglas de retención, y repita el descubrimiento en una programación.

Paso 3: active Inspector para escaneo de EC2 e imágenes de contenedor, enrute hallazgos a Security Hub, y fije fechas límite de remediación que satisfagan la cadencia de auditoría de cada marco.

Paso 4: aplique políticas de ciclo de vida y Object Lock por conjunto de datos con retención alineada con el requisito aplicable más estricto, pruebe una restauración desde la bóveda regulada, y ensamble evidencia de Audit Manager para un control muestreado de cada marco.

### Comparación

| Necesidad de control | Ejemplo de asignación para datos sanitarios | Ejemplo de asignación para tarjetas de pago |
| --- | --- | --- |
| Control de acceso y MFA | Revisiones de acceso de la fuerza laboral e identidades únicas | MFA para acceso administrativo y remoto |
| Cifrado | En reposo con claves administradas, en tránsito con TLS | Criptografía fuerte para datos de cuenta almacenados y transmitidos |
| Registro de auditoría | Registros de actividad del sistema de información retenidos | Logs retenidos y revisados para sistemas en alcance |
| Tratamiento de vulnerabilidades | Análisis de riesgos y evidencia de parcheo | Evidencia de escaneo trimestral interno y externo |
| Ciclo de vida de datos | Procedimientos de retención y eliminación | Límites de retención y prueba de eliminación segura |

:::predict Un hallazgo de Macie detecta un número de tarjeta de pago en un bucket de uso general. El bucket está cifrado y no tiene acceso público. ¿Cuál es la siguiente medida de cumplimiento?
Trata el hallazgo como un problema de ubicación de datos fuera del alcance previsto, aunque estén habilitados el cifrado y los controles de privacidad. Identifica a la persona responsable del conjunto de datos, determina si el objeto debe trasladarse a la cuenta regulada dedicada o eliminarse conforme a la política de conservación, y registra la decisión con una persona responsable y una fecha límite. Repite la detección tras la corrección y conserva el resultado como evidencia. El cifrado reduce la exposición, pero no restablece la separación entre cuentas ni reduce el alcance de la auditoría. Verifica también que las copias de seguridad y las réplicas sigan las mismas reglas de ubicación aprobadas. Después, actualiza el inventario de datos para que los análisis futuros puedan confirmar el límite previsto.
:::

```oca-lab
{
  "id": "sap-c03-macie-data-disposition",
  "type": "branch",
  "title": "Resuelve la ubicación de los datos sensibles y demuestra el límite regulado",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Macie encuentra un número de tarjeta de pago en un bucket de S3 de uso general. El bucket está cifrado y no tiene acceso público. ¿Qué debería hacer a continuación la persona responsable de los datos?",
      "choices": [
        {
          "label": "Considera suficientes el cifrado y el bloqueo del acceso público y cierra el hallazgo como conforme.",
          "verdict": "avoid",
          "outcome": "El objeto sensible sigue en una cuenta y un bucket fuera del límite regulado previsto.",
          "explain": "El cifrado y los controles de acceso público reducen la exposición, pero no resuelven la ubicación de los datos ni el alcance de la auditoría. Identifica a la persona responsable y decide si la política exige trasladar o eliminar el objeto."
        },
        {
          "label": "Identifica a la persona responsable del conjunto de datos, elige entre trasladarlo o eliminarlo según la política y registra la decisión y la fecha límite.",
          "verdict": "best",
          "outcome": "El hallazgo tiene una decisión atribuible que incorpora el objeto al alcance aprobado o lo elimina conforme a las reglas de conservación.",
          "explain": "Macie identifica dónde existen datos sensibles; la persona responsable debe aplicar la decisión sobre conservación y límites de cuenta. Registra la decisión para poder verificar la corrección.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "El objeto se ha trasladado o eliminado. ¿Qué evidencia debería revisar la persona responsable del cumplimiento antes de cerrar el hallazgo?",
      "choices": [
        {
          "label": "Repite la detección y verifica que las copias de seguridad y las réplicas cumplan las mismas reglas aprobadas de ubicación y conservación.",
          "verdict": "best",
          "outcome": "La persona responsable verifica que el hallazgo original esté resuelto y que las copias no mantengan la misma brecha de alcance.",
          "explain": "La resolución está incompleta si una copia de seguridad o una réplica todavía ubica los datos fuera del límite aprobado. Conserva el resultado de la detección posterior y la evidencia de ubicación de las copias."
        },
        {
          "label": "Cierra el hallazgo en cuanto el objeto principal deje de aparecer en el bucket original.",
          "verdict": "avoid",
          "outcome": "El equipo podría pasar por alto copias conservadas o carecer de pruebas de que la decisión final cumplió la política.",
          "explain": "La vista de un solo objeto no demuestra que la detección esté libre de hallazgos en todas las copias ni que se haya registrado la medida de conservación requerida. Verifica la decisión y conserva la evidencia antes de cerrar."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Mezclar datos regulados y ordinarios en buckets compartidos, lo que expande el ámbito de auditoría a todo.
- Ejecutar el descubrimiento de datos una vez antes de una auditoría y perder datos sensibles que llegan después.
- Tratar un informe de escaneo de vulnerabilidades como remediación, con hallazgos envejeciendo más allá de plazos de auditoría.
- Mantener copias de seguridad y réplicas fuera de las Regions aprobadas mientras el principal permanece en alcance.
- Usar el acceso break glass rutinariamente sin alarma ni revisión tras el uso.
:::

:::exam-lens Enfoque del examen
- Segregue datos regulados en cuentas dedicadas con controles preventivos más estrictos.
- Asigne cada requisito de marco a un mecanismo, un control detectivo y evidencia retenida.
- Ejecute el descubrimiento con Macie continuamente y remedie datos sensibles fuera de alcance.
- Gobierne retención, Object Lock, copias de seguridad y eliminación segura por conjunto de datos.
- Mantenga la evidencia continua para que las auditorías muestreen historial en lugar de activar proyectos.
:::

## Resumen

- El ámbito de auditoría sigue a los datos regulados dondequiera que aterricen las copias.
- Macie responde dónde están realmente los datos sensibles.
- Las herramientas centrales compartidas pueden servir ámbitos regulados separados.
- La retención y la eliminación son controles con evidencia, no limpieza doméstica.
- Las rutas break glass necesitan alarmas y revisión para seguir siendo demostrables.
