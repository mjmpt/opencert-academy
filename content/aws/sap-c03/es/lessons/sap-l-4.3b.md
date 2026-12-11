---
id: sap-l-4.3b
exam: sap-c03
lang: es
title: "Operaciones resilientes: margen de capacidad, copias funcionales y procedimientos de continuidad"
summary: "['El margen se dimensiona según el fallo que debe sobrevivir.', 'Un ejercicio de restauración convierte la política de copias en evidencia de recuperación.', 'El acceso preparado por anticipado decide la velocidad del incidente.', 'Los derechos de eliminación de copias son un límite de seguridad.', 'Los procedimientos de continuidad son operaciones, no documentos.']"
---

## Escenario

Un servicio supera en papel su revisión de disponibilidad: dos zonas, copias automáticas, y un runbook. Una evacuación real de zona muestra entonces a la zona superviviente al 95 por ciento de capacidad, una restauración de copia tarda seis horas porque nadie la ensayó, y la persona de guardia carece de permiso para escalar la cuenta standby. Usted necesita un diseño de resiliencia operativa donde margen, prueba de restauración y acceso se ingenierizan antes de necesitarse.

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

La tabla es el atajo de decisión de esta lección. Vuelva a leer el escenario contra ella y nombre la fila que coincide con la restricción indicada en el ticket, no la fila que suena más familiar.

## Errores comunes

- Dimensionar la capacidad mínima para carga media para que la zona superviviente se sobrecargue tras una evacuación.
- Contar trabajos de copia como prueba de recuperación sin restauración cronometrada en una cuenta aislada.
- Descubrir durante un incidente que la guardia carece de permiso en la cuenta standby.
- Permitir que personas administradoras de carga eliminen copias de seguridad y copias en bóvedas en la misma cuenta.
- Elevar cuotas de terceros y de servicios solo después de que empieza el incidente pico.

## Enfoque del examen

- Dimensione la capacidad para el escenario superviviente, no para promedios.
- Pruebe la recuperación con restauraciones cronometradas en cuentas aisladas.
- Preautorice el acceso de incidentes entre cuentas de producción y standby.
- Proteja copias centralmente frente a los equipos cuyo compromiso guardan.
- Ejercite evacuación, acceso y comunicación juntos.

## Resumen

- El margen se dimensiona según el fallo que debe sobrevivir.
- Un ejercicio de restauración convierte la política de copias en evidencia de recuperación.
- El acceso preparado por anticipado decide la velocidad del incidente.
- Los derechos de eliminación de copias son un límite de seguridad.
- Los procedimientos de continuidad son operaciones, no documentos.
