---
id: cysa-l-3.3b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-3.3
lang: es
title: 'Técnicas de respuesta: contención, erradicación y recuperación'
summary: Cómo elegir y aplicar métodos de contención, como aislamiento, segmentación y acciones sobre cuentas y credenciales; eliminar el acceso
  del atacante; reconstruir y restaurar sistemas de forma segura; validar la recuperación y supervisar posibles regresos.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)
  checked: 2026-11-24
  expect:
  - incident response
- url: https://csrc.nist.gov/pubs/sp/800/86/final
  title: SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)
  checked: 2026-11-24
  expect:
  - forensic
- url: https://attack.mitre.org/
  title: MITRE ATT&CK
  checked: 2026-11-24
  expect:
  - tactics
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
La investigación de la empresa de ingeniería confirma que un atacante usó por VPN la contraseña filtrada de una cuenta de servicio, extrajo credenciales de un servidor de archivos y pasó a otros tres servidores, incluido un controlador de dominio. El comandante del incidente necesita un plan de contención y erradicación que elimine al atacante y no solo el malware encontrado, además de un plan de recuperación que restablezca los servicios sin permitir una nueva entrada.
:::

## Lo que necesita saber

### Métodos de contención

| Método | Ejemplo | Desventaja |
|---|---|---|
| Aislamiento del host | Contención de red de EDR, desconexión o VLAN de cuarentena | Detiene la propagación, pero el host queda fuera de servicio |
| Segmentación | Reglas de firewall entre zonas y bloqueo de SMB, RDP y WinRM laterales | Puede afectar las operaciones |
| Acciones sobre cuentas | Deshabilitar cuentas, cambiar contraseñas y revocar sesiones y tokens | Los usuarios pueden quedar temporalmente bloqueados |
| Bloqueos de red | Bloquear dominios e IP de C2 en proxy, DNS y firewall | El atacante puede cambiar de infraestructura |
| Detener un servicio | Desconectar una aplicación vulnerada | Impacto en el negocio |
| Retirar del balanceador de carga | Quitar del tráfico un servidor web vulnerado | Reduce la capacidad |

La **contención a corto plazo** detiene daños inmediatos. La **contención a largo plazo** mantiene los sistemas utilizables con controles temporales mientras se prepara la erradicación. Coordine las acciones para que el atacante no detecte medidas parciales y cambie de táctica. Ante intrusiones avanzadas, los equipos a veces planean una «expulsión» coordinada en un momento elegido.

### Erradicación

La erradicación elimina todos los puntos de acceso:

- Malware, webshells, tareas programadas, servicios, claves Run del registro y otros mecanismos de **persistencia**.
- **Cuentas creadas por el atacante**, pertenencia añadida a grupos, claves API, autorizaciones de aplicaciones OAuth y reglas de buzón.
- **Credenciales vulneradas:** cambie contraseñas de usuarios y cuentas de servicio afectadas. En incidentes de Active Directory, restablezca cuentas privilegiadas y cambie dos veces la contraseña de KRBTGT según las indicaciones del proveedor.
- **Vector de acceso inicial:** aplique un parche a la vulnerabilidad, cierre el servicio expuesto y exija MFA en la VPN.

Use la cronología y el mapeo ATT&CK para revisar cada táctica del atacante y comprobar que no se omita nada.

### Recuperación

- **Reconstruya** sistemas vulnerados a partir de imágenes confiables si ya no se puede confiar en ellos, en vez de intentar limpiarlos.
- **Restaure datos** desde copias anteriores a la vulneración, después de analizarlas.
- **Refuerce** los sistemas antes de reabrirlos: aplique parches, líneas base y retire accesos innecesarios.
- **Valide:** pruebe las funciones, busque indicadores de compromiso y compare la integridad de archivos.
- **Supervise** de cerca durante semanas: busque técnicas e indicadores conocidos del atacante.
- **Vuelva a operar** por etapas, empezando con los servicios de menor riesgo.

### Controles compensatorios durante la recuperación

Cuando una solución permanente tarde, por ejemplo, porque aún no hay parche del proveedor, aplique **controles compensatorios**: parche virtual en WAF o IPS, más supervisión, acceso restringido o límites temporales de servicio.

### Comunicación

Informe a las partes interesadas del estado, los tiempos previstos de restablecimiento y acciones necesarias de los usuarios, como cambios de contraseña. Coordine con el equipo legal lo que se puede comunicar externamente.

### Confirmación de que el atacante se fue

La recuperación no termina cuando los sistemas vuelven a estar en línea. Durante varias semanas, busque las técnicas e indicadores del atacante, revise a diario los cambios de grupos privilegiados, supervise persistencia nueva en hosts reconstruidos y genere alertas para inicios de sesión desde la infraestructura conocida del atacante. Compare las líneas base posteriores con las imágenes limpias para encontrar cambios inesperados. Si reaparecen indicadores, trate el caso como un nuevo incidente vinculado al anterior y revise qué pasó por alto la erradicación.

### Mejora de los tiempos de contención

Mida cuánto tardó cada paso y qué lo retrasó: falta de EDR en algunos servidores, ausencia de autoridad previa para desactivar cuentas de servicio o falta de claridad sobre los responsables de red. Convierta cada demora en una mejora, como aprobar de antemano acciones de contención para escenarios habituales.

### Particularidades de nube y SaaS

En la nube, la contención utiliza grupos de seguridad, ACL de red y políticas de identidad en vez de cables. Revoque claves de acceso, rote secretos, retire roles IAM maliciosos o permisos de aplicaciones OAuth, y busque recursos que el atacante haya creado en otras regiones, como instancias de minería de criptomonedas.

## Cómo funciona en la práctica

```text
Contención (día 1)
  - Aislar FS-01, FS-02 y APP-01 mediante EDR; restringir DC-02 solo a la VLAN de administración
  - Deshabilitar svc-backup; bloquear las direcciones IP de origen de la VPN del atacante; exigir MFA en la VPN para todos los usuarios
  - Bloquear SMB/RDP entre VLAN de servidores, salvo desde hosts de salto de administración
Erradicación (días 2-3)
  - Buscar persistencia en todos los servidores: tareas programadas, servicios y suscripciones WMI
  - Eliminar 2 cuentas del atacante encontradas en AD; quitar "Domain Admins" de svc-backup
  - Restablecer las contraseñas de todas las cuentas privilegiadas y de servicio; rotar KRBTGT dos veces, con 10 horas de diferencia
  - Aplicar parches al dispositivo VPN; revisar los registros de VPN para detectar otros inicios de sesión sospechosos
Recuperación (días 3-7)
  - Reconstruir FS-01, FS-02 y APP-01 desde imágenes maestras; restaurar datos de archivos desde la copia anterior a las 13:30
  - DC-02: reconstruir y volver a promover después de verificar la limpieza
  - Supervisión: alertas sobre svc-backup, direcciones IP del atacante, acceso a LSASS y nuevos miembros de grupos de administración
Validación
  - El equipo púrpura vuelve a ejecutar técnicas de volcado de credenciales y movimiento lateral -> detectadas y bloqueadas
```

Compruebe administradores locales y tareas programadas nuevas durante la erradicación:

```text
PS> Get-LocalGroupMember -Group "Administrators"
PS> Get-ScheduledTask | Where-Object {$_.Date -gt (Get-Date).AddDays(-14)}
```

### Cuándo escalar la erradicación

Si el atacante llegó a controladores de dominio o proveedores de identidad, es posible que ya no se pueda confiar en todo el sistema de identidad. Estos casos suelen requerir especialistas, un plan completo de recuperación de identidad y, a veces, reconstruir el directorio. Decida pronto si bastan los recursos internos.

### Comprobaciones finales antes del cierre

Antes de cerrar el incidente, confirme que se cambiaron todas las credenciales afectadas, que cada sistema reconstruido está en las herramientas de supervisión, que funcionan las copias de seguridad de sistemas restaurados y que se corrigió y probó el vector de acceso inicial. Registre cada comprobación con su fecha y responsable.

Solo entonces el comandante firma el cierre con una nota breve que enlace al informe final y a las mejoras pendientes.

### Ejemplo trabajado: contener, verificar y luego ampliar el alcance

Una alerta de supervisión en un servidor de aplicaciones interno se corrobora con un inicio de sesión inusual de una cuenta. El responsable del servicio confirma que un flujo de trabajo de clientes es lento y los registros de identidad muestran que la cuenta también accedió a un segundo host administrado. El líder del incidente registra los hechos por separado de la hipótesis de que ambos hosts tengan una causa común. El propietario de la cuenta confirma que no forma parte de una tarea de mantenimiento programada.

El equipo de respuesta comprueba en el plan del incidente quién tiene autoridad para suspender la cuenta y aislar un servidor. Primero conserva los registros pertinentes de identidad, endpoint y aplicación y luego pide al aprobador designado que autorice la acción eficaz menos disruptiva. La cuenta se suspende y se revocan las sesiones activas mediante herramientas administrativas aprobadas. Operaciones aísla el primer host del servicio normal según la autoridad de cambio documentada. El equipo supervisa el flujo de trabajo de clientes y comunica claramente el estado al responsable del servicio.

La contención no termina cuando desaparece la alerta. Los analistas revisan el segundo host, la actividad relacionada de la cuenta y los registros del servicio en busca de acceso persistente. Si el segundo host muestra actividad coincidente, se actualiza el alcance del incidente y se aplica el mismo proceso de aprobación. Si no la muestra, el equipo registra qué fuentes revisó y el intervalo de tiempo. Así se evitan tanto el cierre prematuro como una afirmación sin respaldo de que todos los sistemas están afectados.

La erradicación sigue a la causa y al alcance confirmados. Quienes responden retiran el acceso no autorizado, corrigen la debilidad subyacente y verifican el resultado antes de la recuperación. La recuperación restablece el servicio desde fuentes confiables con supervisión reforzada. El caso registra cada acción, aprobación, efecto y referencia de evidencia para que otra persona pueda entender la decisión más adelante.

:::predict Se confirma una alerta de servidor, el responsable del servicio informa de impacto en clientes y quienes responden ven la misma cuenta en un segundo host administrado; ¿qué decisión de contención deben preparar?
Trate ambos hosts y la cuenta como un alcance en evolución, conserve los registros pertinentes y presente al comandante del incidente opciones delimitadas que reduzcan el riesgo y consideren el impacto en el servicio. Confirme qué acciones están autorizadas, quién puede aprobarlas y qué evidencia se debe capturar primero. Deshabilitar una cuenta o aislar un host podría ser adecuado según el plan, pero la decisión depende del acceso actual, la necesidad empresarial y los requisitos de evidencia. Vuelva a comprobar el segundo host después de cada acción y documente el motivo y el resultado. No confunda la eliminación de un artefacto visible con la eliminación de la causa subyacente.
:::

:::warning Errores habituales
- **Eliminar solo el malware** mientras quedan cuentas y credenciales del atacante.
- **Aplicar una contención parcial** que alerte al atacante y provoque acciones destructivas.
- **Restaurar copias de seguridad creadas después de la vulneración.**
- **Reactivar sistemas sin reforzarlos ni supervisarlos.**
- **Olvidar el vector de acceso inicial**, y permitir que el atacante vuelva a entrar.
:::

:::exam-lens Enfoque del examen
- Elija métodos de contención, como aislamiento, segmentación, acciones sobre cuentas y bloqueos de red.
- Planifique la eliminación de persistencia, cuentas, credenciales y el vector inicial.
- Recupere mediante reconstrucción, restauración de copias limpias, refuerzo, validación y supervisión.
- Use controles compensatorios si se retrasa una solución permanente.
:::

## Resumen

- Contenga pronto y coordine para no alertar al atacante.
- Elimine todos los puntos de acceso, no solo el primer malware encontrado.
- Cambie credenciales vulneradas, incluidas las de servicio y cuentas privilegiadas.
- Reconstruya con imágenes confiables y restaure copias limpias.
- Supervise después de la recuperación y valide las medidas.
