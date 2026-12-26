---
id: awsscs-l-011
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.1
lang: es
title: Crear planes de respuesta y automatización controlada
summary: Convierta los roles de respuesta y las capacidades de servicio en planes documentados, manuales de procedimientos y acciones controladas.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain2.html
  title: 'Content Domain 2: Incident Response'
  checked: '2026-12-13'
  expect:
  - Design and test an incident response plan
- url: https://docs.aws.amazon.com/incident-manager/latest/userguide/runbooks.html
  title: AWS Well-Architected Security Pillar
  checked: '2026-12-13'
  expect:
  - a runbook drives incident response and mitigation
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/OpsCenter.html
  title: AWS official technical documentation
  checked: '2026-12-13'
  expect:
  - automatically create an OpsItem in OpsCenter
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
Una empresa de software opera cargas de trabajo de clientes en 18 cuentas de AWS. Una credencial de implementación comprometida podría afectar varias cuentas; sin embargo, actualmente quienes responden comparten un rol de administrador amplio que rara vez se usa y que no se ha puesto a prueba. El arquitecto de seguridad debe diseñar un plan de respuesta que proporcione acceso oportuno a quienes responden, defina acciones automatizadas seguras y deje un registro auditable.
:::

## Lo que necesita saber

### Separe la coordinación de los permisos

Un plan de respuesta nombra el flujo de trabajo y a las personas involucradas. Por sí mismo, no concede a cada participante acceso ilimitado a todas las cuentas. Para las cuentas miembro creadas mediante AWS Organizations, AWS crea de forma predeterminada un rol de IAM llamado `OrganizationAccountAccessRole`, a menos que se especifique otro nombre. Es posible que las cuentas invitadas no tengan este rol automáticamente. Los enfoques de aprovisionamiento como Control Tower pueden usar un nombre de rol diferente. Nunca dé por sentado que todas las cuentas tienen una ruta de acceso idéntica; inventaríe y pruebe la ruta real.

Use un rol dedicado para quienes responden o un mecanismo aprobado de acceso a incidentes, con permisos ajustados a las tareas. El acceso de lectura para investigar es distinto de la autoridad para aislar un recurso, cambiar un grupo de seguridad, deshabilitar una clave o eliminar un objeto. Siempre que sea práctico, separe la capacidad de investigar de la capacidad de realizar cambios de gran impacto. Limite las políticas de confianza a las entidades principales previstas y las políticas de permisos a las acciones y los recursos necesarios. Mantenga la escalación de emergencia deliberada y registrada.

### Redacte manuales de procedimientos como procesos controlados

Los manuales de procedimientos de Systems Manager Automation definen flujos de trabajo que realizan acciones en nodos administrados u otros tipos de recursos de AWS. Un manual puede facilitar tareas de mantenimiento, implementación o corrección. Incident Manager puede asociar un manual de procedimientos con un plan de respuesta e iniciarlo cuando comienza un incidente. Esto agiliza las tareas rutinarias, pero la automatización amplía el impacto de una suposición incorrecta. Defina las entradas permitidas, valide la identidad del objetivo y use un rol de servicio que tenga solo los permisos necesarios para el flujo de trabajo.

Comience con pasos de solo lectura o reversibles. Un manual de procedimientos podría recopilar metadatos de recursos, etiquetar un recurso para investigarlo o aplicar un control de contención predefinido. Las acciones destructivas, como terminar una instancia, deben requerir una aprobación más estricta o un flujo de trabajo independiente. Registre los identificadores de ejecución, las entradas, los resultados y los errores en el registro del incidente. Incluya una ruta segura ante errores para que una ejecución parcial no haga creer a quienes responden que la contención se completó correctamente.

OpsCenter ofrece un lugar para ver e investigar OpsItems y puede mostrar manuales de procedimientos de Automation para la corrección. Las alarmas de CloudWatch y los eventos de EventBridge pueden crear OpsItems cuando se configuran para ello. Un OpsItem ayuda a canalizar el trabajo operativo; no demuestra que se haya validado un incidente de seguridad. Analice su origen y contexto antes de iniciar una acción de respuesta.

### Aborde explícitamente el alcance entre varias cuentas

Si quienes responden trabajan en varias cuentas, documente la cuenta central, el rol de destino, la relación de confianza y el destino de los registros. El rol que AWS Organizations crea automáticamente es un punto de partida para algunas rutas de creación de cuentas, no una arquitectura universal para incidentes. Es posible que las cuentas miembro invitadas a una organización y las aprovisionadas mediante otros mecanismos requieran una configuración independiente. Pruebe las cuentas nuevas durante la incorporación y el aprovisionamiento de cuentas.

Los permisos del rol deben reflejar la decisión de respuesta. Un investigador central puede necesitar consultar hallazgos y registros en varias cuentas. Quien responde por una carga de trabajo puede necesitar modificar un control de red en una sola cuenta. Si un equipo utiliza una ruta de acceso de emergencia, documente los criterios de activación, la notificación, la supervisión y la revisión posterior al uso. Evite incorporar claves de acceso de larga duración en un manual de procedimientos o copiar credenciales en los tickets de incidentes.

### Mantenga a las personas al frente de las decisiones trascendentes

La automatización es más adecuada para pasos con entradas estables y consecuencias predecibles. Una respuesta ante una instancia de prueba expuesta puede automatizarse de forma segura después de comprobar una etiqueta y el límite de la cuenta. Aislar una base de datos de producción compartida o revocar una credencial utilizada por muchos servicios puede requerir una decisión humana. El plan debe indicar qué se puede ejecutar automáticamente, qué requiere aprobación y cómo pueden quienes responden detener o revertir el flujo de trabajo.

## Cómo funciona en la práctica

La empresa define tres capacidades de respuesta. La primera es un rol de investigación de solo lectura para las personas autorizadas de respuesta de seguridad. La segunda es un rol de contención de alcance limitado para un conjunto reducido de acciones reversibles de red y credenciales. La tercera es un rol de emergencia que requiere la aprobación del comandante del incidente y genera una notificación inmediata. El inventario de cuentas registra qué ruta de aprovisionamiento creó cada cuenta miembro y qué rol de respuesta contiene.

Ante la sospecha de que una carga de trabajo de EC2 está comprometida, quien responde abre el incidente y confirma la cuenta, la Región, el ID de instancia y el propietario. Un manual de procedimientos valida que el objetivo pertenezca a una cuenta aprobada y tenga la etiqueta de entorno esperada. Recopila metadatos de la instancia, registra la configuración actual del grupo de seguridad y solicita la aprobación del comandante del incidente antes de asociar el grupo de seguridad de cuarentena. Luego, el flujo de trabajo confirma la nueva asociación e informa el resultado. Si la validación falla, se detiene sin modificar el recurso.

Un esquema simplificado de documento de Automation podría verse así. Los documentos de producción requieren un documento válido según el esquema y un rol de servicio configurado explícitamente; este esquema muestra el flujo de control, no un documento completo listo para implementar.

```yaml
parameters:
  InstanceId:
    type: String
  IncidentId:
    type: String
mainSteps:
  - name: ValidateTarget
    action: aws:executeAwsApi
  - name: CaptureCurrentControls
    action: aws:executeAwsApi
  - name: AwaitApprovedContainment
    action: aws:approve
  - name: ApplyQuarantineControl
    action: aws:executeAwsApi
  - name: ConfirmIsolation
    action: aws:executeAwsApi
```

La persona responsable del flujo de trabajo prueba los casos de denegación y error, no solo la ruta exitosa. El objetivo podría estar en una Región no admitida, tener una etiqueta inesperada o ya estar aislado. El rol de servicio debe estar autorizado para cada acción de API, y quien inicia el flujo de trabajo debe estar autorizado para iniciar ese documento. Así se evita conceder permisos amplios a una persona solo porque la automatización los necesita.

El equipo también configura un evento para crear un OpsItem para una alarma seleccionada, con una clave de deduplicación que evita crear copias repetidas del mismo problema operativo. El OpsItem incluye el identificador del hallazgo, el ARN del recurso y un enlace al manual de procedimientos. El analista aún debe confirmar si el evento es malicioso y si se justifica la contención. Distinguir entre el enrutamiento de señales y la declaración de un incidente evita que una alarma ruidosa active una acción disruptiva.

### Compare los patrones de ejecución de respuestas

| Patrón | Uso adecuado | Control principal |
|---|---|---|
| Paso manual documentado | Acción poco frecuente que requiere contexto o criterio | Responsabilidad del rol y lista de comprobación |
| Manual de procedimientos de Automation aprobado | Acción repetible con un objetivo definido | Validación de entradas, privilegio mínimo, aprobación |
| Corrección automática | Acción estable y de bajo riesgo con condiciones confiables | Salvaguardas, idempotencia, supervisión, reversión probada |
| Acceso de emergencia | Acción excepcional fuera de los permisos rutinarios | Criterios de activación, registro, notificación, revisión |

:::predict La cuenta de pagos nueva tiene una ruta de aprovisionamiento desconocida y ningún rol de respuesta probado. ¿Debe el procedimiento intentar la contención allí?
No. La persona a cargo del incidente debe detenerse antes del paso que modifica recursos, confirmar la identidad de la cuenta y la ruta de acceso aprobada para responder, y usar el rol de investigación de solo lectura para determinar el alcance. El inventario de cuentas debe indicar cómo se creó la cuenta y qué rol está configurado realmente. Si el procedimiento no puede validar el destino y a quien lo ejecuta, debe detenerse sin cambiar recursos. Después, el equipo puede aprovisionar o aprobar el rol correcto, probar su relación de confianza y sus permisos, y reanudar el trabajo bajo el mando del incidente con un registro de ejecución.
:::

:::warning Errores comunes
- **Suponer que `OrganizationAccountAccessRole` existe en todas partes.** Es posible que las cuentas invitadas y las aprovisionadas de otra manera no lo reciban. Inventaríe los métodos de creación de cuentas y pruebe el acceso.
- **Conceder permisos de administrador a un manual de procedimientos.** Su rol de servicio debe abarcar únicamente las acciones y los recursos que requiere el flujo de trabajo.
- **Automatizar a partir de una alarma no validada.** Una señal puede estar desactualizada, duplicada o ser inocua. Valide el objetivo y el contexto del incidente antes de aplicar correcciones disruptivas.
- **Tratar un OpsItem como un veredicto sobre el incidente.** OpsCenter organiza el trabajo operativo. La clasificación humana o la lógica definida debe establecer la respuesta de seguridad.
- **Ignorar los errores parciales.** Confirme el estado resultante del recurso y haga visibles los errores en el registro del incidente.
:::

:::exam-lens Enfoque del examen
- Distinga la coordinación de respuestas de la autorización de IAM.
- Seleccione un manual de procedimientos cuando la corrección sea repetible y se puedan limitar sus entradas y permisos.
- Identifique las diferencias de aprovisionamiento de cuentas que afectan el acceso de quienes responden entre cuentas.
- Equilibre la corrección automática con la aprobación para las acciones de gran impacto.
:::

## Resumen

- Pruebe el acceso de quienes responden en cada cuenta y Región donde se espere una respuesta.
- Limite los roles de las personas y los roles de servicio de Automation a sus responsabilidades respectivas.
- Valide las entradas del manual de procedimientos y el estado resultante antes de informar que la contención se completó correctamente.
- Enrute las señales operativas a quienes responden sin tratar cada señal como un incidente confirmado.
- Reserve las acciones de gran impacto para decisiones y controles de auditoría explícitos.
