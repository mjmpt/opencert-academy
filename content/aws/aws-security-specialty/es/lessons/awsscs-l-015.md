---
id: awsscs-l-015
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.2
lang: es
title: Coordine las acciones ante incidentes desde la clasificación inicial hasta la recuperación
summary: Convierta una alerta de seguridad en la nube en una respuesta autorizada y de alcance definido, con pruebas y restauración verificada
  del servicio.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/operations.html
  title: Operations, Security Pillar
  checked: '2026-12-13'
  expect:
  - Operations is the core of performing incident response
  - these phases do not necessarily happen sequentially
- url: https://docs.aws.amazon.com/security-ir/latest/userguide/recover.html
  title: Recover, AWS Security Incident Response User Guide
  checked: '2026-12-13'
  expect:
  - restore systems to normal operation
  - AWS Security Incident Response does not directly help with recovery of systems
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
Una empresa de software sanitario recibe varias alertas de seguridad relacionadas en dos cuentas de AWS. Una alerta se refiere a un acceso inusual a un bucket de almacenamiento, mientras que otra informa de un nuevo recurso de cómputo en una Región desconocida. El comandante de respuesta necesita que los equipos contengan el daño inmediato, determinen el alcance, preserven las pruebas y restablezcan el servicio sin dar por sentado que cada acción sigue una secuencia fija.
:::

## Lo que necesita saber

### Use las fases de respuesta como modelo de trabajo

AWS describe las operaciones de respuesta a incidentes mediante las fases de detección, análisis, contención, erradicación y recuperación. La detección identifica un posible evento. El análisis determina si se trata de un incidente y evalúa su alcance. La contención limita el impacto. La erradicación elimina los recursos o artefactos no autorizados y aborda las causas. La recuperación restablece los sistemas a un estado seguro conocido y los supervisa para verificar que la amenaza no regrese. Estas fases ayudan a los equipos a razonar sobre el trabajo, pero no son una lista rígida de pasos que siempre se completan una sola vez y en orden.

Por ejemplo, durante la recuperación, nuevas pruebas pueden revelar que otra cuenta está afectada. El equipo vuelve al análisis y la contención. Si la actividad destructiva sigue en curso, es posible que haya que aplicar una primera medida de contención antes de conocer todo el alcance. El comandante debe indicar qué se sabe, qué sigue siendo incierto y por qué una acción requiere atención inmediata. Así se evita presentar una suposición como una conclusión y, al mismo tiempo, se permite que el equipo de respuesta reduzca el riesgo inmediato.

### Determine el alcance y preserve las pruebas útiles

Cree una cronología del caso que incluya el origen de la alerta, las horas de los eventos, la cuenta, la Región, la identidad principal, los identificadores de los recursos y las acciones realizadas. Distinga la hora del evento de la hora de detección. Un hallazgo tardío puede llegar después de que un atacante ya se haya desplazado a otro recurso. Use CloudTrail, los registros del servicio, la telemetría de red, el historial de configuración y los registros de la aplicación que cubran las cuentas y el intervalo pertinentes. Compruebe si cada fuente estaba habilitada y si sus datos se conservaron. Si el registro no está disponible, indique esa limitación en vez de inferir que el evento no ocurrió.

Amplíe el alcance más allá del recurso mencionado en la alerta. Identifique las identidades, rutas de red, almacenes de datos, instantáneas, imágenes y recursos relacionados que haya creado la misma identidad principal. Busque en las cuentas y Regiones a las que puedan llegar las credenciales o el mecanismo de implementación. Los responsables de cada cuenta pueden conocer dependencias que un equipo central no alcanza a ver.

La preservación debe ser proporcional al incidente. Conserve los registros, hallazgos, políticas de recursos y configuraciones pertinentes antes de realizar cambios que los sobrescriban. Restrinja el acceso a las pruebas y registre quién es su custodio. Siga los procesos internos legales, de privacidad y normativos cuando pueda haber datos confidenciales involucrados. Un servicio en la nube o un equipo de soporte puede ofrecer orientación dentro de los límites de su servicio, pero el cliente sigue siendo responsable de decidir qué pruebas conservar y de implementar las medidas correctivas.

### Elija la contención según el impacto y la reversibilidad

Las decisiones de contención equilibran el daño en curso, la disponibilidad del servicio, la necesidad de pruebas y la facilidad para revertir la acción. Algunos ejemplos son aislar una instancia, revocar una sesión de rol, denegar el acceso a un bucket, deshabilitar una clave o bloquear una ruta de red. La acción adecuada depende del recurso y de las capacidades actuales del atacante. Una política de denegación total puede detener rápidamente a una identidad principal, pero también interrumpir cargas de trabajo legítimas. Un grupo de seguridad restrictivo puede bloquear nuevas rutas de red mientras sigue activa una conexión existente con seguimiento de estado.

Prepare estos controles antes de un incidente. Mantenga separado el acceso de emergencia, pruebe que el equipo de respuesta pueda acceder a las cuentas necesarias y defina quién puede autorizar acciones de gran impacto. Una acción de emergencia debe especificar los recursos afectados y el efecto previsto en el negocio. Registre la autoridad que la aprobó y el resultado. Si se usa automatización, especifique claramente la selección del objetivo y pruébela en un entorno seguro. Un comodín demasiado amplio puede convertir la afectación de un recurso en una interrupción generalizada.

### Separe la erradicación de la restauración

La erradicación elimina la amenaza y corrige la debilidad que la hizo posible. Puede implicar eliminar recursos no autorizados, revocar credenciales, aplicar parches a software vulnerable, reforzar políticas de confianza o sustituir un sistema comprometido. Preserve las pruebas necesarias antes de eliminar nada. Si se desconoce la causa raíz, no declare que la erradicación ha finalizado basándose únicamente en que un comando se ejecutó correctamente o en que un análisis no encontró problemas.

La recuperación restablece el servicio desde un estado de confianza y verifica tanto la seguridad como la disponibilidad. Considere si conviene crear una nueva imagen del sistema, sustituirlo mediante una base de referencia conocida, restaurar los datos o avanzar a través de una implementación corregida. Pruebe el servicio restaurado y sus controles de seguridad. Confirme que el registro esté activo y que la supervisión pueda detectar el regreso del comportamiento original. Una respuesta correcta del sistema de supervisión de un endpoint no demuestra que el atacante ya no pueda usar otra credencial o recurso.

| Decisión | Pregunta que debe resolver | Pruebas que debe registrar |
|---|---|---|
| Analizar | ¿Esta actividad no está autorizada y qué otros elementos están dentro del alcance? | Hallazgo, cronología de eventos, identidades y recursos afectados |
| Contener | ¿Qué acción detiene el daño con un impacto aceptable? | Objetivo, cambio, aprobación, resultado de validación |
| Erradicar | ¿Qué acceso o artefacto no autorizado debe eliminarse? | Causa raíz, pruebas de limpieza, incertidumbre restante |
| Recuperar | ¿Puede restablecerse un servicio de confianza de forma segura? | Origen de la compilación o restauración, comprobaciones funcionales, estado de supervisión |
| Revisar | ¿Qué control o proceso falló y quién se encargará de corregirlo? | Acción correctiva, responsable, fecha límite, resultado de la nueva prueba |

### Concluya con un seguimiento asignado

El trabajo posterior al incidente convierte las observaciones de la respuesta en mejoras concretas. Identifique la deficiencia de detección, la debilidad del control de acceso, la limitación del registro o la falta de claridad sobre las responsabilidades que retrasó la respuesta. Asigne cada acción a un responsable, con una fecha de finalización y un método para verificar la corrección. Actualice los manuales de procedimientos y practique los pasos modificados. Una retrospectiva no debe exponer credenciales ni datos personales innecesarios; debe conservar suficientes detalles técnicos para que la organización mejore sus controles y su tiempo de respuesta.

## Cómo funciona en la práctica

La alerta del bucket muestra lecturas inusuales realizadas mediante un rol asumido. Otra detección informa de una nueva instancia en una Región distinta. El comandante abre un único registro del incidente y crea dos líneas de trabajo: identidad y acceso a los datos, e investigación del recurso de cómputo. Primero, el equipo de identidad valida la clave de acceso y el emisor de la sesión. El equipo de plataforma comprueba si la nueva instancia procede de una implementación aprobada. Ningún equipo da por sentado que la coincidencia de las horas demuestra que una alerta causó la otra.

El comandante pide al responsable del almacenamiento que aplique una restricción de acceso específica y preserve la política original del bucket y los registros de CloudTrail pertinentes. Tras confirmar que el rol no es necesario para una tarea crítica en curso, el equipo de identidad revoca las sesiones actuales asociadas a él. El equipo de plataforma aísla la instancia desconocida y registra sus conexiones de red originales. Estas son acciones de contención. Todavía no determinan cómo quedaron expuestas las credenciales ni si se copió algún dato.

Durante el análisis, los investigadores descubren que un proceso de compilación escribió una credencial temporal en un artefacto de diagnóstico compartido. Revisan el historial de acceso al artefacto, identifican otros roles disponibles para esa canalización y buscan actividad de API relacionada. La instancia desconocida no forma parte de la misma secuencia de acceso, por lo que los equipos la documentan como un evento separado y validan quién es su responsable antes de eliminarla. Así se evita que una relación plausible pero sin pruebas provoque una acción destructiva.

Para erradicar la amenaza, el responsable elimina el artefacto, corrige el resultado de la compilación, rota cualquier clave de larga duración que haya quedado expuesta y restringe las relaciones de confianza y los permisos del rol. El equipo sustituye la instancia desconocida por una implementación validada solo después de recopilar las pruebas necesarias. Para la recuperación, prueban la canalización con una sesión nueva, confirman que el acceso al bucket se ajusta al uso aprobado y vigilan si se repiten accesos desde el origen sospechoso. El comandante registra las comprobaciones de recuperación y mantiene la supervisión durante el periodo definido en el plan del incidente.

La revisión final identifica acciones asignadas: impedir la creación de artefactos que contengan credenciales, generar alertas ante el uso de roles no aprobado y practicar la revocación de sesiones. Cada acción tiene un responsable, una fecha límite y una nueva prueba. Cierre el caso después de confirmar que las amenazas están contenidas, las pruebas se han conservado y los riesgos sin resolver tienen un responsable asignado.

:::predict Una alerta muestra acceso inusual a un bucket y otra informa de nuevo cómputo en una región desconocida. ¿A qué fase de respuesta debe dar prioridad quien dirige el incidente?
Debe dirigir el análisis inmediato y la contención específica en paralelo, según el riesgo que presente cada recurso. El equipo debe preservar los registros de acceso pertinentes, confirmar quién es responsable del cómputo y de la cuenta, y restringir la actividad claramente no autorizada con controles reversibles. No debe esperar a tener un inventario completo para reducir el daño activo. A la vez, quienes responden deben evitar cambios amplios en el bucket o la cuenta hasta entender las dependencias legítimas. Las pruebas nuevas pueden hacer que el equipo vuelva al análisis, así que registre las decisiones, las personas responsables y las marcas de tiempo en el registro del incidente.
:::

:::warning Errores comunes
- **Tratar las fases como una secuencia de una sola dirección.** Vuelva al análisis cuando nuevas pruebas cambien el alcance.
- **Suponer que el recurso mencionado en la alerta abarca todo el incidente.** Rastree las identidades y la actividad de API relacionada en las cuentas y Regiones pertinentes.
- **Esperar a tener certeza mientras continúa el daño activo.** Aplique una medida de contención proporcional y reversible, y documente su fundamento.
- **Borrar la configuración antes de preservarla.** Conserve la política original, el estado del recurso y los registros de eventos necesarios para el análisis.
- **Considerar una comprobación del servicio como prueba de que la recuperación es segura.** Valide también la causa raíz, los controles de identidad, el registro y la supervisión de amenazas.
- **Cerrar el caso con conclusiones imprecisas.** Asigne acciones correctivas específicas, responsables, fechas y criterios para repetir las pruebas.
:::

:::exam-lens Enfoque del examen
- Aplique la detección, el análisis, la contención, la erradicación y la recuperación a un incidente cambiante.
- Equilibre la rapidez de la contención con las pruebas, la disponibilidad y la reversibilidad.
- Correlacione los hallazgos con el historial de identidades, recursos y eventos para evaluar el alcance.
- Restaure desde un estado seguro conocido y verifique que la amenaza no regrese.
- Convierta los hallazgos del incidente en mejoras de control asignadas y comprobables.
:::

## Resumen

- Las fases de respuesta a incidentes orientan el trabajo, pero pueden solaparse o repetirse.
- Determine el alcance de las identidades, los recursos, las Regiones y el acceso a los datos mediante telemetría conservada.
- Elija la contención según el recurso y la amenaza, y registre su impacto operativo.
- La erradicación elimina la causa; la recuperación verifica que el servicio esté en un estado de confianza.
- Concluya con mejoras asignadas y un método para probar cada una.
