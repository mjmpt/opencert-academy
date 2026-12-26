---
id: awsscs-l-013
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.2
lang: es
title: Contener e investigar una instancia de EC2 potencialmente comprometida
summary: Clasifique un hallazgo de EC2, aísle la carga de trabajo mientras preserva las pruebas y decida cuándo reconstruirla.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/guardduty/latest/ug/compromised-ec2.html
  title: Remediating a potentially compromised Amazon EC2 instance
  checked: '2026-12-13'
  expect:
  - Isolate the potentially compromised Amazon EC2 instance
  - existing tracked connections won't be terminated
- url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/operations.html
  title: Operations, Security Pillar
  checked: '2026-12-13'
  expect:
  - Minimize and limit the scope of the security event
  - Restore systems to known safe state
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
Un servicio regional de pagos recibe un hallazgo de alta gravedad de GuardDuty que indica que un host de aplicación de EC2 se comunica con una dirección maliciosa conocida. La instancia gestiona solicitudes de clientes, por lo que detenerla puede interrumpir transacciones, pero dejar sin cambios su acceso a la red puede causar más daños. El responsable del incidente debe contener el host, preservar las opciones de investigación y elegir una vía de recuperación confiable.
:::

## Lo que necesita saber

### Trate un hallazgo como una pista para la investigación

Un hallazgo de GuardDuty identifica un comportamiento sospechoso e incluye detalles sobre los recursos y la actividad. Por sí solo, no constituye una cronología completa del incidente ni demuestra cuál fue el punto de entrada del atacante. Empiece por registrar el ID, el tipo y la gravedad del hallazgo, las horas de primera y última observación, la cuenta y la región afectadas, el ID de la instancia, los detalles de red y los principales asociados. Conserve los detalles originales del hallazgo con el registro del caso para que los responsables posteriores puedan comparar la señal inicial con lo que descubran.

Interprete el hallazgo en el contexto de la carga de trabajo. Compruebe quién es el propietario, cuál es la función comercial, el historial de implementaciones, las ventanas de mantenimiento y los destinos salientes esperados. Compare la actividad sospechosa con los eventos de CloudTrail, los registros de flujo de VPC, los registros de la aplicación y la telemetría del host que su equipo ya conserva. Estas fuentes responden a preguntas distintas. CloudTrail registra la actividad de la API de AWS compatible. Los registros de flujo describen metadatos del tráfico IP. Los registros de la aplicación y del host pueden explicar el comportamiento de los procesos y las solicitudes. La ausencia de un registro no demuestra que una acción no haya ocurrido, especialmente si el registro no estaba habilitado o no se conservó durante el período pertinente.

La gravedad de GuardDuty ayuda a priorizar la respuesta, pero el equipo aún debe evaluar el impacto y el alcance. Un hallazgo de alta gravedad requiere una corrección urgente. Un hallazgo de gravedad media puede ser sospechoso y requiere investigación. No reduzca la urgencia solo porque el propietario de la aplicación reconoce el nombre de la instancia. Confirme si el proceso, el destino y la hora observados son esperados. Si ningún propietario puede validar el comportamiento, trate el recurso como potencialmente comprometido mientras recopila datos.

### Aísle sin destruir las pruebas

La contención limita la capacidad de un atacante para afectar otros recursos. En una instancia de EC2, un grupo de seguridad de aislamiento dedicado puede restringir el tráfico entrante y saliente a las rutas de investigación aprobadas. Revise todos los grupos de seguridad asociados y elimine los grupos habituales después de asociar el grupo de aislamiento. Una regla amplia, como todos los protocolos a `0.0.0.0/0`, anula el aislamiento. Defina las direcciones permitidas de los investigadores y cualquier ruta de administración necesaria antes de aplicar el cambio.

Los cambios en los grupos de seguridad afectan el tráfico nuevo, pero no terminan las conexiones existentes con seguimiento de estado. Este detalle importa cuando la actividad sospechosa usa una conexión ya establecida. La documentación de AWS describe las listas de control de acceso de red como un control adicional posible para bloquear conexiones sospechosas existentes, pero los cambios en estas listas afectan a las subredes y pueden interrumpir cargas de trabajo no relacionadas. Úselas solo después de determinar el impacto en la subred y los indicadores pertinentes. Registre los controles de red originales para que la recuperación sea deliberada y no se base en conjeturas.

El aislamiento no es lo mismo que la erradicación. Evite terminar una instancia de inmediato si el equipo de respuesta puede necesitar pruebas volátiles o si la función del host no está clara. Preserve la instancia y su almacenamiento asociado según el plan de respuesta a incidentes. Capture las instantáneas o los datos forenses pertinentes mediante procedimientos aprobados, registre quién realizó cada acción y proteja las copias contra modificaciones. No examine ni ejecute archivos desconocidos en una estación de trabajo administrativa común.

### Decida si reparar o reemplazar

Después del aislamiento, determine qué representa el hallazgo. Identifique el proceso o la conexión sospechosos, la vía de acceso inicial, el software afectado, las credenciales disponibles para la carga de trabajo y cualquier otro recurso contactado. El análisis de malware puede aportar pruebas, pero un análisis limpio no demuestra que el sistema sea seguro. Valide la imagen, la configuración de inicio, el rol de la instancia, los datos de usuario y los artefactos de implementación. Busque hallazgos relacionados en otras instancias y cuentas, porque una imagen vulnerable compartida o una credencial robada pueden afectar a toda una flota.

Si el equipo puede identificar y eliminar la causa con confianza, puede corregir la carga de trabajo y validarla antes de restaurar el servicio. Si no se puede identificar y detener con certeza la actividad no autorizada, AWS recomienda terminar la instancia comprometida y reemplazarla según sea necesario. El reemplazo debe provenir de una imagen confiable y una definición de infraestructura aprobada. Cambie las credenciales a las que la instancia pudiera acceder y revise los permisos del rol para eliminar accesos innecesarios. Volver a conectar la instancia anterior a producción porque supera una comprobación de estado no demuestra que se haya eliminado la persistencia.

### Incluya la continuidad del servicio en el plan de respuesta

Cuando el tiempo lo permita, el responsable de la respuesta debe coordinarse con el propietario del servicio antes de aplicar la contención. Determine si un balanceador de carga puede dejar de enviar tráfico al host de forma gradual, si hay capacidad disponible en otros lugares y si depende de él alguna base de datos o cola. Si una amenaza activa está causando daños continuos, la contención puede tener prioridad sobre la aprobación normal de cambios. Documente quién aceptó el impacto en la disponibilidad y qué procedimiento de emergencia autorizó la acción.

| Acción | Efecto de seguridad | Consideración operativa |
|---|---|---|
| Grupo de seguridad restrictivo | Bloquea el tráfico nuevo fuera de las autorizaciones explícitas | Las conexiones existentes con seguimiento de estado pueden continuar |
| Regla de lista de control de acceso de red | Puede bloquear el tráfico de la subred, incluidos los flujos establecidos | Se aplica en el límite de la subred y puede afectar a los recursos asociados |
| Detener la instancia | Detiene la ejecución de la carga de trabajo | Se pierde el estado de los procesos activos y puede interrumpirse el servicio |
| Reemplazar desde una imagen confiable | Restaura a partir de una configuración de referencia conocida | Requiere validar la imagen, la configuración y el manejo de datos |

## Cómo funciona en la práctica

Un equipo de respuesta recibe un hallazgo de EC2 en la cuenta de producción. Primero, el analista de guardia confirma la cuenta y la región, registra el JSON del hallazgo e identifica al propietario de la instancia. El equipo revisa el sistema de implementación y confirma que la instancia es un nodo de aplicación, no un host de análisis de malware aprobado recientemente. Los registros de flujo muestran conexiones salientes repetidas a una dirección inesperada. CloudTrail no muestra cambios recientes en la política del rol de la instancia, pero esto no descarta que la aplicación esté comprometida.

El responsable del incidente revisa el grupo de servicio y pide al propietario del servicio que deje de enviar tráfico al nodo a través del balanceador de carga. Ya se preparó un grupo de aislamiento dedicado con una ruta restringida desde la subred forense. El operador asocia ese grupo, elimina todos los demás y registra la configuración anterior y la posterior. Los responsables verifican que las nuevas conexiones de prueba estén bloqueadas. Evalúan por separado si queda alguna conexión existente y aplican un bloqueo de lista de control de acceso de red de alcance limitado si así lo exige el plan de respuesta al incidente. Evitan cambiar las reglas de toda la subred sin revisar los demás hosts.

El equipo preserva el almacenamiento y los registros de diagnóstico pertinentes, y luego examina la instancia mediante el flujo de trabajo forense aprobado. Los investigadores encuentran un componente vulnerable de la aplicación y pruebas de ejecución no autorizada. Como no pueden confirmar que el host esté libre de persistencia, no lo devuelven al grupo. Cambian el secreto accesible mediante el rol, aplican parches a la aplicación, crean un reemplazo a partir de la imagen mantenida y lo implementan mediante la canalización habitual. El propietario valida el comportamiento de la aplicación y la telemetría de seguridad antes de restablecer el tráfico.

Un registro útil del caso documenta la acción, el actor, la marca de tiempo, el recurso objetivo, el motivo y el resultado. Por ejemplo:

```text
14:08Z hallazgo registrado: ID del hallazgo de GuardDuty e ID de instancia
14:16Z nodo drenado por el responsable del servicio; capacidad del grupo confirmada
14:21Z grupo de seguridad de aislamiento adjuntado; grupos ordinarios eliminados
14:25Z nueva prueba de conexión externa denegada
14:31Z solicitud de instantánea forense aprobada según el procedimiento de incidentes
```

Mantenga la cronología objetiva. Marque las hipótesis como tales. Si falla un cambio en el grupo de seguridad, deténgase y compruebe la instancia y la región objetivo en vez de repetir el comando en un conjunto más amplio de recursos. Una acción de contención equivocada puede causar otra interrupción y confundir las pruebas.

:::predict El hallazgo de GuardDuty señala un host que atiende a clientes, y la instancia podría contener pruebas necesarias para la investigación. ¿Debe quien responde terminarla para detener la comunicación?
Primero debe usar el control de contención aprobado para limitar el acceso de red del host, y registrar la identidad de la instancia, los controles actuales, el hallazgo y las marcas de tiempo. Terminarla eliminaría un recurso activo antes de que el equipo decida qué pruebas necesita. Quien dirige el incidente debe coordinar el impacto en el servicio y preservar los datos mediante el procedimiento aprobado. Después, la investigación puede evaluar la actividad y decidir si es más seguro usar un reemplazo limpio. Verifique la contención en la configuración del recurso y la telemetría pertinente, y mantenga el despliegue de reemplazo separado del host sospechoso.
:::

:::warning Errores comunes
- **Terminar el host antes de evaluar las necesidades de preservación de pruebas.** Preserve los datos mediante el procedimiento aprobado y luego decida si es más seguro reemplazarlo.
- **Dejar asociado otro grupo de seguridad permisivo.** Verifique la lista completa de asociaciones después de aplicar el grupo de aislamiento.
- **Suponer que el grupo de seguridad cierra todos los flujos activos.** Puede que las conexiones existentes con seguimiento de estado continúen; cuando sea necesario, considere la opción documentada de la lista de control de acceso de red.
- **Tratar un análisis de malware satisfactorio como prueba de que el sistema está limpio.** Correlacione las pruebas del host, el historial de imágenes, las credenciales y los recursos relacionados.
- **Restaurar el host original después de una comprobación básica de estado.** Reconstrúyalo cuando persistan las dudas sobre la persistencia o la causa raíz.
- **Olvidar las dependencias de la carga de trabajo.** Libere capacidad y coordine el impacto en el servicio mientras avanza la contención.
:::

:::exam-lens Enfoque del examen
- Use el contexto del hallazgo y la telemetría relacionada para evaluar si la actividad es esperada.
- Seleccione un aislamiento de red que limite el tráfico nuevo y tenga en cuenta las conexiones existentes.
- Preserve las pruebas y registre las acciones de respuesta antes de aplicar medidas correctivas destructivas.
- Reemplace una instancia cuando no sea posible identificar y detener de forma confiable la actividad no autorizada.
- Valide el reemplazo y el servicio antes de declarar completa la recuperación.
:::

## Resumen

- Un hallazgo de GuardDuty es una pista para la investigación y la contención.
- Los grupos de seguridad restrictivos bloquean el tráfico nuevo, mientras que las conexiones con seguimiento de estado pueden seguir activas.
- El aislamiento, la preservación de pruebas, la erradicación y la recuperación son decisiones distintas.
- Un reemplazo conocido como confiable es más seguro cuando no se puede confiar en el host comprometido.
- Coordine la disponibilidad de la carga de trabajo y mantenga un registro del incidente con marcas de tiempo.
