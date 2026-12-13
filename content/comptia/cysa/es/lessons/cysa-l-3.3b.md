---
id: cysa-l-3.3b
exam: cysa
lang: es
title: 'Técnicas de respuesta: contención, erradicación y recuperación'
summary: Cómo elegir y aplicar métodos de contención, como aislamiento, segmentación y acciones sobre cuentas y credenciales; eliminar el acceso del atacante; reconstruir y restaurar sistemas de forma segura; validar la recuperación y supervisar posibles regresos.
---

## Escenario

La investigación de la empresa de ingeniería confirma que un atacante usó por VPN la contraseña filtrada de una cuenta de servicio, extrajo credenciales de un servidor de archivos y pasó a otros tres servidores, incluido un controlador de dominio. El comandante del incidente necesita un plan de contención y erradicación que elimine al atacante y no solo el malware encontrado, además de un plan de recuperación que restablezca los servicios sin permitir una nueva entrada.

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
Containment (Day 1)
  - Isolate FS-01, FS-02, APP-01 via EDR; restrict DC-02 to admin VLAN only
  - Disable svc-backup; block attacker VPN source IPs; require MFA on VPN for all users
  - Block SMB/RDP between server VLANs except from admin jump hosts
Eradication (Day 2-3)
  - Hunt for persistence across all servers: scheduled tasks, services, WMI subscriptions
  - Remove 2 attacker accounts found in AD; remove "Domain Admins" from svc-backup
  - Reset all privileged and service account passwords; rotate KRBTGT twice, 10 hours apart
  - Patch the VPN appliance; review VPN logs for other suspicious logins
Recovery (Day 3-7)
  - Rebuild FS-01, FS-02, APP-01 from gold images; restore file data from pre-13:30 backup
  - DC-02: rebuild and re-promote after cleanup verification
  - Monitoring: alerts on svc-backup, attacker IPs, LSASS access, new admin group members
Validation
  - Purple team re-runs credential dumping and lateral movement techniques -> detected and blocked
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

## Errores habituales

- **Eliminar solo el malware** mientras quedan cuentas y credenciales del atacante.
- **Aplicar una contención parcial** que alerte al atacante y provoque acciones destructivas.
- **Restaurar copias de seguridad creadas después de la vulneración.**
- **Reactivar sistemas sin reforzarlos ni supervisarlos.**
- **Olvidar el vector de acceso inicial**, y permitir que el atacante vuelva a entrar.

## Enfoque del examen

- Elija métodos de contención, como aislamiento, segmentación, acciones sobre cuentas y bloqueos de red.
- Planifique la eliminación de persistencia, cuentas, credenciales y el vector inicial.
- Recupere mediante reconstrucción, restauración de copias limpias, refuerzo, validación y supervisión.
- Use controles compensatorios si se retrasa una solución permanente.

## Resumen

- Contenga pronto y coordine para no alertar al atacante.
- Elimine todos los puntos de acceso, no solo el primer malware encontrado.
- Cambie credenciales vulneradas, incluidas las de servicio y cuentas privilegiadas.
- Reconstruya con imágenes confiables y restaure copias limpias.
- Supervise después de la recuperación y valide las medidas.
