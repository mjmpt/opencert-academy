---
id: sap-l-4.3b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.3
lang: es
title: 'Operaciones resilientes: margen de capacidad, copias funcionales y procedimientos de continuidad'
summary: El margen se dimensiona según el fallo que debe sobrevivir. Un ejercicio de restauración convierte la política de copias en evidencia
  de recuperación. El acceso preparado por anticipado decide la velocidad del incidente. Los derechos de eliminación de copias son un límite de
  seguridad. Los procedimientos de continuidad son operaciones, no documentos.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
  title: Amazon EC2 Auto Scaling (AWS)
  checked: 2026-12-10
  expect:
  - auto scaling
- url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
  title: AWS Well-Architected Framework (AWS)
  checked: 2026-12-10
  expect:
  - well-architected framework
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
  title: What is Amazon CloudWatch (AWS)
  checked: 2026-12-10
  expect:
  - cloudwatch
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-automation.html
  title: AWS Systems Manager Automation (AWS)
  checked: 2026-12-10
  expect:
  - automation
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
Un servicio supera en papel su revisión de disponibilidad: dos zonas, copias automáticas, y un runbook. Una evacuación real de zona muestra entonces a la zona superviviente al 95 por ciento de capacidad, una restauración de copia tarda seis horas porque nadie la ensayó, y la persona de guardia carece de permiso para escalar la cuenta standby. Usted necesita un diseño de resiliencia operativa donde margen, prueba de restauración y acceso se ingenierizan antes de necesitarse.
:::

## Lo que necesita saber

### Margen de capacidad para pérdida de zona y componentes

El diseño Multi AZ solo ayuda cuando la capacidad superviviente puede cargar producción. Una arquitectura que corre dos zonas al 70 por ciento cada una pierde la mitad de su capacidad en un fallo de zona y sobrecarga a la superviviente, produciendo tiempos agotados en cascada que parecen un segundo fallo. La planificación de margen dimensiona la flota para que la pérdida de la zona mayor o del mayor conjunto de fallos de instancia aún sirva la demanda máxima dentro de objetivos de latencia. Los mínimos de Auto Scaling reflejan ese dimensionamiento de superviviente, no la carga media, y las pruebas de carga prueban el comportamiento a capacidad superviviente con cachés frías y colas drenando. Los pools de conexiones a bases de datos, puertos NAT y cuotas de rendimiento forman parte del mismo inventario de margen, porque un superviviente de cómputo que no puede conectar ni transferir a la tasa requerida no ha sobrevivido realmente.

El margen tiene un precio que el diseño indica explícitamente. Correr a capacidad dimensionada para superviviente en operación normal parece desperdicio en periodos tranquilos, razón por la cual el requisito de resiliencia registra el escenario de fallo que lo justifica y el objetivo de nivel de servicio que protege. Los picos estacionales se prevén en la capacidad mínima antes de que llegue el pico. Las cuotas de dependencias de terceros, como límites de tasa de proveedores de pagos y limitadores de API gateway, se elevan antes de eventos pico porque los aumentos de cuota son operaciones lentas que no pueden improvisarse durante un incidente. El examen espera respuestas de margen ligadas a un escenario nombrado de fallo en lugar de un llamado genérico a capacidad extra.

La gestión de cuotas es la disciplina de margen pasada por alto que los ejercicios de continuidad exponen. Las cuotas de servicio para instancias, balanceadores, NAT gateways, solicitudes KMS y limitadores de API son techos a nivel de cuenta que la capacidad planeada puede golpear durante escalado superviviente o promoción DR, produciendo fallos que parecen defectos de arquitectura mientras los aumentos de cuota están pendientes. Las solicitudes de cuota tardan, a veces días, así que el diseño de continuidad inventaría cuotas por cuenta frente a escenarios supervivientes y de recuperación, solicita aumentos antes de temporadas pico y ejercicios, y alarma cerca de utilización del techo. Las cuotas de dependencias de terceros se comportan idénticamente, con proveedores de pagos y API SaaS limitando tráfico de recuperación que la plataforma supuso disponible. Las revisiones de margen en tiempos de paz que ignoran cuotas certifican un diseño que las cuentas no tienen permitido ejecutar. Los ejercicios de restauración de copias afloran los mismos techos desde la dirección contraria, porque las flotas restauradas solicitan las mismas familias de instancias y volúmenes que producción. El patrón profesional mantiene un registro de cuotas propiedad de la ingeniería de plataforma, revisado trimestralmente y antes de cada ejercicio mayor o evento pico, para que la capacidad de continuidad esté autorizada además de diseñada. El margen que no puede lanzarse no es margen.

### Copias que son restauraciones probadas

Una copia es una capacidad de recuperación solo cuando una restauración se ha cronometrado y verificado. Las bóvedas de AWS Backup centralizan planes de copia entre servicios con reglas de retención y ciclo de vida, y las copias entre cuentas protegen contra compromiso a nivel de cuenta y eliminación accidental por el equipo de carga. Las ventanas de recuperación a un punto en el tiempo para bases de datos reducen la pérdida de datos por errores lógicos, mientras las copias inmutables con Object Lock protegen contra eliminación estilo ransomware. Los ensayos de restauración en cuentas aisladas miden duración, validan pruebas de humo de aplicación frente a datos restaurados, y registran punto y tiempo de recuperación logrados por conjunto de datos. Los hallazgos como grants KMS ausentes en la cuenta de restauración o AMI obsoletas se corrigen como defectos de canalización, no se descubren durante un incidente real.

El diseño de copias separa niveles de datos por necesidad de recuperación. Los datos de pago reciben copias frecuentes protegidas con automatización de restauración probada. Los datos analíticos reciben copias programadas ajustadas a su coste de reconstrucción. Los datos efímeros de caché pueden no necesitar ninguna copia porque pueden regenerarse, y pagar por respaldarlos es desperdicio. La protección contra eliminación mediante bloqueo de bóveda y SCP que deniegan eliminar copias fuera del rol de administradora de copias cierra la ruta de ransomware donde una atacante elimina primero las copias. El requisito de continuidad se cumple cuando un ejercicio de restauración, no un documento de política, demuestra los números que la dirección aprobó.

### Procedimientos, acceso y comunicación durante eventos de continuidad

Los procedimientos de continuidad fallan en acceso y comunicación más a menudo que en tecnología. Los roles de guardia preautorizados mediante conjuntos de permisos de Identity Center llegan a producción y cuentas standby con MFA, los runbooks de Systems Manager se ejecutan bajo roles de automatización limitados, y el acceso break glass se guarda en bóveda con alarmas y revisión tras el uso. Las plantillas de comunicación para clientes, reguladores e interesadas internas existen antes del incidente, con personas decisoras nombradas para conmutación de tráfico, promoción de datos y actualizaciones públicas de estado. Las líneas de tiempo de incidentes se reconstruyen desde evidencia centralizada de CloudTrail y CloudWatch en la cuenta de archivo de registros, que sobrevive al compromiso de la cuenta de carga.

Los procedimientos se ejercitan en una cadencia que coincide con la tasa de cambio. Los simulacros de evacuación de zona, ensayos de restauración de copias, game days de interrupción de dependencias y regreso a operaciones normales son operaciones programadas con responsables, no teatro anual. Cada ejercicio compara resultados logrados con objetivos de nivel de servicio y archiva huecos frente a arquitectura, canalización o formación. Los requisitos de continuidad de negocio conectan finalmente con las lecciones anteriores de este dominio: la estrategia DR fija objetivos de recuperación, el diseño de radio de explosión acota fallos, y los procedimientos operativos prueban ambos bajo presión. Un plan de continuidad que vive solo en un documento no ha sido diseñado, ha sido descrito.

## Cómo funciona en la práctica

Dimensione la capacidad mínima para carga superviviente, bloquee copias en una cuenta central de bóveda, y ensaye acceso más restauración. El bloque de comandos enumera bóvedas de copias para poder auditar ajustes de copia y bloqueo.

```bash
aws backup list-backup-vaults --region us-east-1
aws backup describe-backup-vault --backup-vault-name payments-vault --region us-east-1
```

Paso 1: dimensione mínimos de Auto Scaling y capacidad de bases de datos para que la carga máxima corra dentro de objetivos tras perder la zona mayor, y pruebe la carga de la configuración superviviente con cachés frías.

Paso 2: centralice copias bajo AWS Backup en una cuenta de bóveda con reglas de copia, bloqueo de bóveda y Object Lock donde se requiere, y deniegue la eliminación de copias a roles de carga mediante SCP.

Paso 3: ensaye una restauración en una cuenta aislada trimestralmente, cronometrando recuperación de datos, pruebas de humo de aplicación y correcciones de grants KMS, y registre objetivos de recuperación logrados por conjunto de datos.

Paso 4: preautorice conjuntos de permisos de guardia para cuentas de producción y standby, publique plantillas de comunicación y derechos de decisión, y ejecute un simulacro de evacuación de zona que incluya pasos de acceso y notificación.

### Comparación

| Elemento de continuidad | Punto de diseño | Prueba |
| --- | --- | --- |
| Capacidad superviviente | Mínimos dimensionados para pico tras pérdida de zona | Prueba de carga a configuración superviviente |
| Copias centrales protegidas | Cuenta de bóveda con bloqueo y eliminación limitada | Ejercicio cronometrado de restauración aislada |
| Acceso preautorizado de incidentes | Conjuntos de Identity Center para producción y standby | Inicio en simulacro sin concesiones de emergencia |
| Plantillas de decisión y comunicación | Responsables nombradas para conmutación y estado | Línea de tiempo del ejercicio revisada por interesadas |
| Margen de cuotas | Límites de dependencias y servicios elevados antes del pico | Inventario de cuotas con fechas de revisión |

:::predict Tras perder una zona de disponibilidad, la flota restante funciona al 92 por ciento de la capacidad probada y un ejercicio de restauración no puede descifrar la copia de seguridad en la cuenta de recuperación. ¿Qué debería hacer la persona responsable de continuidad antes de declarar que el diseño está listo?
Trate ambos resultados como brechas de preparación. Dimensione y valide suficiente margen para el escenario indicado de pérdida de componentes, y confirme que la cuenta de recuperación tiene el acceso necesario a la clave antes del siguiente ejercicio de restauración. Pruebe una restauración representativa en la cuenta y región previstas y registre el tiempo de recuperación alcanzado, el punto de datos y las comprobaciones del servicio. Limite los permisos para eliminar datos y cambiar claves a funciones de confianza. Un calendario de copias de seguridad escrito o una cifra nominal de capacidad no demuestra que la ruta de recuperación funcione.
:::

```oca-lab
{
  "id": "sap-c03-continuity-capacity-restore",
  "type": "branch",
  "title": "Demuestre la capacidad y la recuperación de copias de seguridad ante fallos",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Tras perder una zona de disponibilidad, la flota restante alcanza el 92 por ciento de la capacidad probada. ¿Qué debería hacer la persona responsable de continuidad antes de declarar listo el diseño?",
      "choices": [
        {
          "label": "Aceptar el resultado porque el servicio permaneció en línea durante este ejercicio.",
          "verdict": "avoid",
          "outcome": "El diseño apenas demuestra margen para un aumento posterior de la demanda u otro fallo de componentes.",
          "explain": "Sobrevivir a un ejercicio no demuestra capacidad suficiente para el escenario de fallo indicado. Compare la carga observada con la demanda requerida y valide un objetivo seguro de margen."
        },
        {
          "label": "Mida la capacidad restante frente a la carga requerida, establezca un objetivo de margen y repita la prueba de pérdida.",
          "verdict": "best",
          "outcome": "El equipo puede demostrar si la flota restante mantiene el nivel de servicio requerido tras la pérdida probada.",
          "explain": "El margen debe dimensionarse para el fallo que el diseño afirma poder soportar. Registre la carga de prueba, la capacidad restante y el resultado visible para las personas usuarias; después verifique el objetivo revisado en un ejercicio.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Hay una copia de seguridad, pero el ejercicio de restauración anterior no pudo descifrarla en la cuenta de recuperación. ¿Cuál es la siguiente prueba necesaria?",
      "choices": [
        {
          "label": "Dar por cerrada la brecha después de confirmar que el trabajo de copia de seguridad terminó correctamente.",
          "verdict": "avoid",
          "outcome": "El equipo aún no tiene pruebas de que la cuenta de recuperación pueda descifrar o restaurar los datos.",
          "explain": "Un trabajo de copia de seguridad correcto no prueba los permisos de recuperación, el acceso a la clave, la duración de restauración ni la utilidad de la aplicación. La condición de restauración fallida debe probarse de nuevo y documentarse."
        },
        {
          "label": "Restaure una copia representativa en la cuenta y región previstas, valide el acceso a la clave y las comprobaciones del servicio, y registre el tiempo de recuperación.",
          "verdict": "best",
          "outcome": "El equipo prueba toda la ruta de recuperación, incluida la dependencia de la clave y un resultado de servicio utilizable.",
          "explain": "Una política de copias de seguridad no demuestra que se pueda recuperar. Confirme que la identidad de recuperación puede usar la clave necesaria, realice la restauración y registre el tiempo de recuperación alcanzado y las pruebas de validación."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Dimensionar la capacidad mínima para carga media para que la zona superviviente se sobrecargue tras una evacuación.
- Contar trabajos de copia como prueba de recuperación sin restauración cronometrada en una cuenta aislada.
- Descubrir durante un incidente que la guardia carece de permiso en la cuenta standby.
- Permitir que personas administradoras de carga eliminen copias de seguridad y copias en bóvedas en la misma cuenta.
- Elevar cuotas de terceros y de servicios solo después de que empieza el incidente pico.
:::

:::exam-lens Enfoque del examen
- Dimensione la capacidad para el escenario superviviente, no para promedios.
- Pruebe la recuperación con restauraciones cronometradas en cuentas aisladas.
- Preautorice el acceso de incidentes entre cuentas de producción y standby.
- Proteja copias centralmente frente a los equipos cuyo compromiso guardan.
- Ejercite evacuación, acceso y comunicación juntos.
:::

## Resumen

- El margen se dimensiona según el fallo que debe sobrevivir.
- Un ejercicio de restauración convierte la política de copias en evidencia de recuperación.
- El acceso preparado por anticipado decide la velocidad del incidente.
- Los derechos de eliminación de copias son un límite de seguridad.
- Los procedimientos de continuidad son operaciones, no documentos.
