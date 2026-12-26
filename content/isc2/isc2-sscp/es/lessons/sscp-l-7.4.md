---
id: sscp-l-7.4
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-7.4
lang: es
title: Configuración de seguridad en la nube y responsabilidad compartida
summary: 'La responsabilidad en la nube se divide por modelo de servicio: los proveedores aseguran la plataforma y los clientes aseguran datos
  y configuración. La configuración de identidad, red y almacenamiento son los puntos habituales de fallo del lado del cliente. Los registros
  nativos y las herramientas de postura deben alimentar la monitorización porque las acciones en la nube no dejan rastros locales. Las elecciones
  de cifrado, custodia de claves y aislamiento de red difieren por servicio del proveedor. Los planes de salida y recuperación necesitan datos
  exportables, restauraciones probadas y diseño de recuperación de cuentas.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/146/final
  title: NIST SP 800-146, Cloud Computing Synopsis and Recommendations (NIST)
  checked: 2026-12-10
  expect:
  - Cloud Computing Synopsis and Recommendations
- url: https://csrc.nist.gov/pubs/sp/800/144/final
  title: NIST SP 800-144, Guidelines on Security and Privacy in Public Cloud Computing (NIST)
  checked: 2026-12-10
  expect:
  - Guidelines on Security and Privacy in Public Cloud Computing
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-12-10
  expect:
  - Security and Privacy Controls for Information Systems and Organizations
- url: https://www.cisecurity.org/controls/v8
  title: CIS Critical Security Controls Version 8 (CIS)
  checked: 2026-12-10
  expect:
  - CIS Critical Security Controls Version 8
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
Una empresa de capacitación mueve su sistema de reservas a un servicio en la nube y supone que el proveedor ahora maneja copias, política de contraseñas y monitorización. La primera auditoría encuentra depósitos de almacenamiento públicos, claves de administrador en hojas de cálculo, y ninguna alerta ante reglas nuevas de firewall. El soporte del proveedor dice correctamente que la plataforma es sólida y que la configuración pertenece al cliente. Esta lección explica la responsabilidad compartida por modelo de servicio y los deberes de configuración del cliente que determinan la seguridad real en la nube.
:::

## Lo que necesita saber

### Responsabilidad compartida por modelo de servicio

La seguridad en la nube divide los deberes por modelo de servicio. En los servicios de infraestructura, el proveedor asegura instalaciones, hardware y la plataforma de virtualización, mientras el cliente asegura sistemas operativos, aplicaciones, datos, identidades y reglas de red construidos encima. En los servicios de plataforma, el proveedor añade el parcheo del tiempo de ejecución y el software intermedio, mientras el cliente sigue siendo dueño de los datos, la identidad, la configuración de la aplicación y las reglas de acceso. En los servicios de software, el proveedor opera la propia aplicación, mientras el cliente gestiona la configuración del arrendatario, el ciclo de vida de usuarios, la clasificación de datos y las integraciones. Las frases de marketing sobre nube segura difuminan estas líneas. Los profesionales deben mapear cada control a una persona responsable por servicio, usando documentos de responsabilidad del proveedor como evidencia. Los enunciados de examen señalan malentendidos de modelo cuando los clientes culpan a proveedores por depósitos públicos o ajustes del proveedor por contraseñas del cliente. Nombre el modelo y después asigne el deber. La mayoría de las brechas en la nube atribuidas a la nube son fallos de configuración e identidad en la parte del cliente.

### Configuración de identidad y red

La identidad en la nube concentra poder. Las cuentas raíz necesitan factores con hardware, rotura de cristal en custodia y alertas de uso. Las cargas deben usar roles limitados, no claves longevas en código o hojas de cálculo. Las políticas siguen el privilegio mínimo, con revisión de concesiones sin uso y comodines de la prisa inicial. La red refleja las zonas locales: subredes privadas, grupos de seguridad como firewalls distribuidos, salida inspeccionada y gestión solo desde fuentes conocidas. El almacenamiento público, el uso compartido de instantáneas y los roles de servicio demasiado amplios son hallazgos recurrentes de auditoría. La infraestructura como código aporta cambios revisables, con escaneos previos al despliegue. Las respuestas de examen deben inventariar identidades y rutas de red en términos de nube, y después aplicar la misma disciplina local de privilegio mínimo y ciclo de vida. Los planos de control son superficies de ataque con API, y cada clave permanente es una credencial esperando su robo.

### Protección de datos, registro y monitorización

Los deberes sobre datos en la nube permanecen en el cliente en todo modelo. La clasificación orienta el cifrado en reposo, con claves del proveedor o del cliente, el transporte cifrado, las copias e instantáneas, la retención y eliminación, y la residencia si la ley la exige. La custodia intercambia comodidad del proveedor frente a separación y rapidez de revocación. El registro reenvía rastros de control y de datos del proveedor a una cuenta de seguridad que las administraciones no pueden alterar en silencio. Las herramientas de postura comparan continuamente la configuración con líneas base en busca de exposición pública, brechas de cifrado y de registro. Las alertas se activan ante cambios de identidad, aperturas de firewall, uso compartido de instantáneas y volúmenes inusuales de datos. Los enunciados sobre registros en incidentes en la nube esperan el reenvío del plano de control, no archivos en instancias efímeras. Diseñe la monitorización primero desde las API del proveedor y después desde la telemetría de la aplicación. La nube elimina la evidencia local por defecto a menos que el cliente disponga otra cosa.

### Resiliencia, salida y recuperación de cuentas

Los planes de resiliencia en la nube merecen el mismo rigor de RTO y RPO que en edificios. Los diseños multizona sobreviven a fallos de instalaciones, las copias en cuentas separadas sobreviven al compromiso de credenciales, y las copias inmutables sobreviven al ransomware que alcanza roles de producción. La salida pregunta si los datos se exportan en formatos utilizables, si se entienden licencias y DNS, y si el servicio puede reconstruirse a tiempo. La recuperación de cuentas evita bloqueos: raíz de rotura de cristal en custodia dual, contactos actualizados y simulacros sin depender de un solo buzón. Las caídas del proveedor ocurren, por lo que las funciones esenciales necesitan degradación elegante y puentes manuales. Las respuestas de examen deben hacer corresponder la arquitectura con los objetivos de recuperación, proteger las copias de la misma identidad comprometida, y ensayar la recuperación de cuentas. Quienes alquilan infraestructura siguen siendo dueños de la configuración, los datos y los deberes de recuperación que deciden la supervivencia.

## Cómo funciona en la práctica

La empresa de capacitación corrige la configuración en la nube con controles nativos del proveedor. El extracto siguiente muestra un patrón de política de privilegio mínimo y las comprobaciones de auditoría registradas.

```text
Extracto de refuerzo de seguridad en la nube, sistema de reservas
Decisiones de identidad:
  La cuenta raíz tiene inscrito un factor de hardware; el procedimiento de emergencia está en una bóveda y genera alertas
  Roles de aplicación limitados a los depósitos y las colas requeridos; se retiraron las claves de usuario de larga duración
Decisiones de red:
  Aplicación en subred privada; entrada pública solo mediante un balanceador de carga controlado
  Los depósitos de almacenamiento bloquean el acceso público en la configuración de nivel de cuenta; verificado mediante análisis de postura
Datos y supervisión:
  Copias de seguridad copiadas a una cuenta separada con retención inmutable durante 30 días
  Registros del plano de control reenviados a la cuenta de seguridad; las nuevas reglas del cortafuegos generan una alerta en el teléfono de guardia
Responsabilidad compartida registrada por servicio, con un responsable del cliente identificado en cada fila
```

Las correcciones residen directamente en la parte del cliente. La solidez del proveedor nunca abordó depósitos públicos, claves en hojas de cálculo ni cambios silenciosos de red: eran configuración del arrendatario. Las copias en cuentas separadas y los registros reenviados protegen recuperación y evidencia frente a quienes administran producción. Para el examen, divida los deberes por modelo de servicio antes de asignar culpas o comprar herramientas. La limitación de identidad, la exposición de red, el cifrado y la custodia de datos, el reenvío de registros y la recuperación probada son trabajo de configuración del cliente en todo modelo. La nube cambia dónde se ejecutan los controles, no quién es dueño de los resultados.

### Comparación

| Modelo de servicio | Parte del proveedor | Parte del cliente que decide las auditorías |
| --- | --- | --- |
| Servicio de infraestructura | Instalaciones, hardware y plataforma de virtualización | Sistemas invitados, identidades, redes y datos |
| Servicio de plataforma | Plataforma de ejecución e infraestructura subyacente | Configuración de la aplicación, datos y reglas de acceso |
| Servicio de software | Operación de la aplicación y plataforma bajo ella | Ajustes del arrendatario, usuarios, datos e integraciones |
| Todos los modelos | Resiliencia física y de plataforma host | Clasificación, elecciones de cifrado, registro y pruebas de recuperación |

La responsabilidad sigue la fila del modelo de servicio una por una. Los clientes siempre son dueños de los datos, las identidades y las consecuencias de configuración en los servicios que despliegan.

:::predict Un proveedor de bases de datos administradas confirma que los parches de infraestructura están actualizados. Una auditoría todavía detecta un rol de informes administrado por el cliente con acceso de escritura. ¿Quién debe atender el hallazgo?
El equipo del cliente responsable de la política de acceso debe revisar y corregir el rol según el acuerdo de servicio. Verifique los permisos efectivos con una identidad de prueba aprobada y conserve evidencia de que los informes siguen funcionando. Los registros de parches del proveedor cubren otra parte del modelo de responsabilidad compartida.
:::

:::warning Errores comunes
- Suponer que la seguridad del proveedor incluye depósitos del arrendatario, contraseñas y reglas de firewall.
- Guardar claves longevas de administrador en código, hojas de cálculo o unidades compartidas.
- Dejar el almacenamiento público por ajustes por defecto que nadie verificó tras su creación.
- Mantener registros y copias en la misma cuenta que controlan las administraciones de la carga de trabajo.
- Saltar los simulacros de exportación, restauración y recuperación de cuentas raíz hasta que el bloqueo golpea.
:::

:::exam-lens Enfoque del examen
- Asigne los deberes en la nube por modelos de servicio de infraestructura, plataforma y software.
- Limite las identidades en la nube con roles de privilegio mínimo y recuperación protegida de la raíz.
- Configure redes privadas, entrada controlada y salida para cargas de trabajo.
- Cifre y clasifique datos con deberes explícitos de custodia de claves y retención.
- Reenvíe los registros del plano de control fuera de la cuenta y pruebe la recuperación de copias y la salida.
:::

## Resumen

- La responsabilidad en la nube se divide por modelo de servicio: los proveedores aseguran la plataforma y los clientes aseguran datos y configuración.
- La configuración de identidad, red y almacenamiento son los puntos habituales de fallo del lado del cliente.
- Los registros nativos y las herramientas de postura deben alimentar la monitorización porque las acciones en la nube no dejan rastros locales.
- Las elecciones de cifrado, custodia de claves y aislamiento de red difieren por servicio del proveedor.
- Los planes de salida y recuperación necesitan datos exportables, restauraciones probadas y diseño de recuperación de cuentas.
