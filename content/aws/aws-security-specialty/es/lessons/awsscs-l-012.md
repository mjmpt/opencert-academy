---
id: awsscs-l-012
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.1
lang: es
title: Practique y valide el plan de respuesta
summary: Use ejercicios y comprobaciones medibles para detectar brechas en la comunicación, el acceso y los procedimientos de respuesta.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain2.html
  title: 'Content Domain 2: Incident Response'
  checked: '2026-12-13'
  expect:
  - Recommend procedures to test and validate the effectiveness of an incident response plan
- url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/operations.html
  title: AWS Well-Architected Security Pillar
  checked: '2026-12-13'
  expect:
  - The phases should serve as guidance when you respond
- url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/aspects-of-aws-incident-response.html
  title: AWS official technical documentation
  checked: '2026-12-13'
  expect:
  - Post-incident activity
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
Una plataforma minorista tiene un plan de respuesta por escrito y un procedimiento operativo de cuarentena, pero ninguno se ha puesto a prueba desde que un nuevo servicio de pago se trasladó a una cuenta separada. Durante una auditoría, el personal de respuesta descubre que el procedimiento operativo usa una etiqueta de recurso obsoleta y que el equipo de aplicaciones no tiene un contacto de recuperación. El gerente de seguridad necesita un programa de ejercicios que revele estos fallos sin interrumpir el tráfico de los clientes.
:::

## Lo que necesita saber

### Los ejercicios ponen a prueba todo el sistema de respuesta

Un plan de respuesta a incidentes solo es eficaz si las personas pueden seguirlo con los procesos y la tecnología disponibles. Los ejercicios de mesa ponen a prueba las decisiones, la asignación de responsabilidades y la comunicación. Las simulaciones técnicas ponen a prueba las rutas de alertas, el acceso, las herramientas y el comportamiento del sistema. Un ejercicio controlado puede revelar dependencias ocultas que una revisión del documento no detectaría. El objetivo del examen de AWS incluye explícitamente recomendar procedimientos para probar y validar la eficacia del plan.

Elija el alcance del ejercicio de acuerdo con la pregunta que se va a probar. En un ejercicio de mesa se podría preguntar cómo responderían los equipos ante una credencial comprometida en una cuenta de desarrollo. En un día de pruebas técnicas se podría generar un hallazgo de prueba inocuo y confirmar que llega a la cola de guardia. Un experimento controlado de inyección de fallos puede poner a prueba el comportamiento de resiliencia, pero no constituye automáticamente un ejercicio de respuesta a incidentes de seguridad. Defina el objetivo de aprendizaje y relacione la actividad con los procedimientos de respuesta antes de seleccionar una herramienta.

### Establezca límites de seguridad

Un ejercicio útil es controlado, autorizado y observable. Defina las cuentas, las regiones, los recursos, los participantes, las condiciones de inicio y finalización, y quién tiene autoridad para abortarlo. Use un entorno que no sea de producción cuando el objetivo pueda probarse allí. Si es necesario realizar un ejercicio en producción, seleccione una acción de bajo riesgo y acuerde una ruta de reversión con el propietario del servicio. No genere malware real ni exponga credenciales de producción para simular una amenaza.

AWS Fault Injection Service puede ejecutar experimentos controlados que inyectan fallos en cargas de trabajo de AWS para ayudar a revelar debilidades. Está diseñado para experimentos con objetivos y condiciones definidos. No sustituye la práctica de respuesta a incidentes por parte de las personas, y no debe usarse un experimento para causar daños incontrolados. Resilience Hub puede ayudar a evaluar la resiliencia de las aplicaciones en función de objetivos y ofrecer recomendaciones. Estos servicios se ocupan de las pruebas y la evaluación de resiliencia; el plan de respuesta aún requiere un ejercicio del equipo que compruebe las decisiones, el acceso, la escalación y la gestión de evidencias.

### Defina resultados medibles

Antes del ejercicio, anote las observaciones esperadas. Algunos ejemplos son: el evento aparece en la cola central, se identifica la cuenta correcta, el responsable de guardia confirma la recepción dentro del plazo interno, el investigador puede recuperar los registros necesarios y el comandante del incidente se comunica con el propietario de la carga de trabajo. Use objetivos internos en lugar de inventar tiempos de respuesta universales de AWS. Registre los tiempos reales y las dependencias que falten.

Un ejercicio debe probar tanto las rutas de éxito como las de fallo. Es posible que una alerta simulada no llegue a la cuenta central. Un responsable de respuesta podría tener acceso de lectura, pero carecer del permiso necesario para realizar el paso de contención aprobado. El propietario de una aplicación podría no estar disponible. Estos son hallazgos valiosos. El facilitador debe mantener la actividad dentro del alcance y detenerla si surge un problema real en el servicio.

### Convierta los hallazgos en cambios

Concluya el ejercicio con una breve sesión de análisis. Separe las observaciones de las suposiciones e identifique las causas raíz, como una lista de contactos sin actualizar, una relación de confianza de roles que falte, una regla de eventos que no funcione o una autoridad de aprobación poco clara. Asigne cada acción a una persona responsable y una fecha límite. Vuelva a probar las correcciones importantes. Haber realizado un ejercicio una vez no valida el plan de forma permanente; los cambios organizativos y técnicos pueden invalidar sus supuestos.

## Cómo funciona en la práctica

La plataforma minorista elige un ejercicio de mesa y una comprobación técnica limitada. El ejercicio de mesa aborda una credencial expuesta en una canalización de implementación de prueba. Participan el comandante del incidente, el equipo de seguridad en la nube, el propietario del servicio de pago, el equipo de operaciones y el equipo de comunicaciones. El facilitador presenta los datos de forma gradual: una llamada inusual a la API, una segunda cuenta afectada y una dependencia de un rol de implementación compartido. Los participantes deben indicar qué saben, qué necesitan preservar y quién puede autorizar la contención.

La comprobación técnica usa un evento sintético en una cuenta que no es de producción. El equipo verifica que el evento llegue a la cola central, incluya los identificadores de cuenta y recurso, y envíe una notificación a la rotación correcta. El responsable de respuesta asume el rol de solo lectura aprobado, localiza los registros pertinentes y abre el procedimiento operativo aprobado previamente. No se ejecuta ninguna operación destructiva. El responsable del ejercicio registra el tiempo transcurrido y cualquier denegación de acceso, mientras que el propietario del servicio confirma que se puede restaurar el recurso de prueba.

Una carta de prueba puede usar una lista de comprobación breve:

```text
Objetivo: verificar el traspaso de detección a respuesta y el acceso a evidencias
Alcance: cuenta no productiva, una carga de prueba etiquetada y una región
Inicio: la persona facilitadora emite el evento sintético
Criterios de aprobación: evento encaminado, responsable identificado y acceso a registros confirmado
Detención: impacto real en clientes, incumplimiento del alcance o cambio inesperado de recursos
Evidencia: marcas de tiempo, ID de evento, resultado de acceso y registro de decisión
Seguimiento: responsable identificado y fecha límite para cada brecha
```

Después del ejercicio, el equipo descubre que la alerta llegó a la cola correcta, pero la notificación se envió a una persona que ya no trabaja allí. La asunción del rol funcionó, mientras que la consulta del registro de prueba falló porque la nueva cuenta no estaba incluida en la política de acceso al archivo. El facilitador registra estos casos como hallazgos separados. El propietario de la plataforma actualiza la rotación; el equipo de registro central actualiza la política y la revisa. Una segunda comprobación confirma ambos cambios. La prueba no necesitó una intrusión real ni una concesión amplia de permisos para detectar debilidades significativas.

Si el equipo usa Fault Injection Service, define por separado los objetivos, las acciones, las condiciones de detención y la supervisión del experimento. El experimento puede probar si una aplicación cumple las expectativas de resiliencia ante un fallo controlado. No debe describirse como prueba de que los investigadores de seguridad pueden clasificar un hallazgo, preservar evidencias o coordinar un incidente. La organización puede programar ambas actividades porque responden a preguntas distintas.

### Compare los tipos de ejercicio

| Ejercicio | Evidencia más sólida | Limitación habitual |
|---|---|---|
| Revisión de documentos | Exhaustividad del plan y referencias actualizadas | No demuestra que una persona pueda ejecutarlo |
| Ejercicio de mesa | Decisiones, roles, escalación y comunicación | No demuestra que los permisos o las integraciones funcionen |
| Simulacro de alerta sintética | Enrutamiento, confirmación de recepción, acceso a registros y herramientas | No reproduce toda la presión de un incidente real |
| Experimento controlado de fallos | Comportamiento de la carga de trabajo ante un fallo definido | Por sí solo, no valida los procedimientos de investigación de seguridad |

:::predict El servicio de pagos cambió de cuenta, pero el procedimiento aún selecciona la etiqueta antigua del recurso y no hay un contacto de recuperación. ¿Qué debe revelar primero el ejercicio?
El ejercicio debe verificar el límite de la cuenta, la selección del destino y la vía de escalamiento humano antes de cualquier acción de contención. Use una simulación controlada o de mesa con un recurso de prueba inocuo. Pida a quien opera que identifique la cuenta y el recurso previstos, y observe si la validación rechaza la etiqueta obsoleta y deriva el error a una persona responsable disponible. Registre cuánto se tarda en detectar la discrepancia, quién puede aprobar una corrección y si la responsabilidad de recuperación está clara. Actualice el procedimiento y el mapa de contactos, y repita el mismo escenario para confirmar la corrección. Revisar el documento por sí solo no demostraría que quienes responden pueden llegar a la cuenta correcta ni recuperar el servicio.
:::

```oca-lab
{
  "id": "awsscs-012-exercise-branch",
  "type": "branch",
  "title": "Ejercicio de migración de cuenta",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El servicio de pagos está en una cuenta nueva. El procedimiento de cuarentena todavía selecciona una etiqueta antigua y falta el contacto de recuperación. ¿Qué debe probar primero quien dirige el ejercicio?",
      "choices": [
        {
          "label": "Confirmar la cuenta, el destino y el contacto con un recurso de prueba inocuo.",
          "verdict": "best",
          "outcome": "El destino obsoleto y la brecha de escalamiento quedan visibles sin afectar a los clientes.",
          "explain": "Un ejercicio controlado comprueba si la ruta documentada funciona en la cuenta nueva.",
          "next": "second"
        },
        {
          "label": "Ejecutar el procedimiento antiguo contra un recurso de producción para ver qué ocurre.",
          "verdict": "avoid",
          "outcome": "Podría modificarse un recurso equivocado y seguiría sin conocerse quién se encarga de la recuperación.",
          "explain": "La ejecución en producción no prueba de forma segura un destino sin validar."
        }
      ]
    },
    "second": {
      "prompt": "El equipo corrigió la etiqueta y añadió a una persona responsable de la recuperación. ¿Cuál es el mejor paso siguiente?",
      "choices": [
        {
          "label": "Cerrar el punto de auditoría porque se editó el documento.",
          "verdict": "avoid",
          "outcome": "La ruta real de acceso y recuperación sigue sin probarse.",
          "explain": "Actualizar el texto no demuestra preparación operativa."
        },
        {
          "label": "Repetir el escenario y verificar el rechazo del destino, el escalamiento y el traspaso de la recuperación.",
          "verdict": "best",
          "outcome": "El equipo tiene pruebas de que el proceso revisado funciona de principio a fin.",
          "explain": "Repetir el ejercicio valida las correcciones y registra resultados medibles."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Probar solo el documento.** Confirme que las personas puedan usar las herramientas y las rutas de acceso que se indican en él.
- **Realizar un escenario de producción sin límites definidos.** Defina el alcance, la autoridad para abortar y la recuperación antes de iniciar cualquier ejercicio con recursos reales.
- **Confundir resiliencia con respuesta a incidentes.** Las pruebas de fallos pueden validar el comportamiento de las aplicaciones y dejar sin probar los flujos de escalación y gestión de evidencias.
- **Declarar el éxito porque se activó una alerta.** Siga la señal a lo largo de la asignación, la investigación, la decisión, la acción y la verificación.
- **Cerrar hallazgos sin volver a probarlos.** Confirme que el rol, el contacto o la integración corregidos funcionen en las mismas condiciones de prueba.
:::

:::exam-lens Enfoque del examen
- Adapte los ejercicios de mesa, los simulacros técnicos y los experimentos de fallos al resultado que se va a probar.
- Recomiende un alcance seguro, autorización, condiciones de detención y recopilación de evidencias.
- Mida las transferencias de responsabilidad y el acceso según los criterios definidos por la organización.
- Trate las brechas detectadas después del ejercicio como mejoras asignadas a responsables que requieren verificación.
:::

## Resumen

- Los ejercicios validan conjuntamente a las personas, los procesos y la tecnología.
- Elija el tipo de ejercicio según la capacidad específica del plan que se va a probar.
- Defina de antemano el alcance, los límites de seguridad, los resultados esperados y las condiciones para abortar.
- La activación de una alerta es solo el inicio de la ruta de respuesta, no una prueba de preparación.
- Asigne los hallazgos del ejercicio y vuelva a probar las correcciones importantes.
