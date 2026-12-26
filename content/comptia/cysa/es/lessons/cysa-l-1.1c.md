---
id: cysa-l-1.1c
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.1
lang: es
title: 'Arquitectura de red y nube para analistas: segmentación, NAC, SASE y responsabilidad compartida'
summary: Cómo el diseño de red, el acceso basado en identidad y los modelos de nube cambian dónde puede observarse y detenerse un ataque.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/207/final
  title: SP 800-207, Zero Trust Architecture (NIST)
  checked: 2026-11-23
  expect:
  - zero trust
- url: https://csrc.nist.gov/glossary/term/attack_surface
  title: Attack surface (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - attack surface
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-11-23
  expect:
  - controls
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
Una cadena minorista traslada a la nube sus servidores de punto de venta y añade SD-WAN en cada tienda. Dos semanas después, se infecta el portátil de un gerente. El SOC descubre que, por compartir una VLAN plana, podía llegar a la subred de procesamiento de tarjetas. El equipo de nube afirma que la seguridad corresponde al proveedor. Le piden revisar cómo el diseño de red limita la propagación y cómo los modelos de nube asignan responsabilidades de registros y controles.
:::

## Lo que necesita saber

### Segmentación y zonas

La segmentación divide la red en zonas de seguridad y controla el tráfico entre ellas para limitar el movimiento lateral.

- **VLAN y subredes.** Separan dominios de difusión, pero requieren filtrado entre VLAN. Si un switch de capa 3 enruta libremente, hay separación lógica sin control de acceso.
- **Zonas de firewall.** Definen niveles de confianza, como usuario, servidor, DMZ, administración, invitados y OT, con reglas explícitas entre zonas. Deniegue por defecto y permita solo lo necesario para la aplicación.
- **Microsegmentación.** Aplica reglas a cada carga de trabajo, normalmente con un agente en el host o una política del hipervisor. Así, dos servidores en la misma subred no pueden comunicarse salvo que la regla lo permita.
- **DMZ.** Zona de confianza limitada para servicios accesibles desde Internet. La vulneración de un host de la DMZ no debe dar acceso a datos internos.
- **Hosts de salto y bastiones.** Punto de entrada reforzado y registrado para tareas administrativas. Evita que los protocolos de gestión sean accesibles desde redes de usuario.
- **Gestión fuera de banda.** Red separada para controladores de hardware como iDRAC, iLO e IPMI. Estos componentes tienen muchos privilegios y a menudo reciben parches tarde.

Cada límite de zona ofrece un posible punto de registro. Una conexión denegada de invitados a servidores es una señal clara. En redes planas, el tráfico interno suele pasar sin registro.

### Control de acceso a la red e identidad

- **NAC (802.1X).** Un puerto de switch o una red Wi-Fi permite el acceso después de autenticar el dispositivo. Puede asignarlo a una VLAN según su identidad y estado. Los dispositivos no gestionados pueden ir a una VLAN de cuarentena.
- **Zero Trust Network Access (ZTNA).** Concede acceso por aplicación tras verificar usuario, dispositivo y contexto, en lugar de exponer toda la red mediante una VPN amplia. NIST SP 800-207 describe un motor y administrador de políticas que deciden, y puntos de aplicación que permiten o deniegan sesiones.
- **Secure Access Service Edge (SASE).** Conjunto de servicios de red SD-WAN y seguridad en la nube, como secure web gateway, CASB, ZTNA y firewall como servicio. Security Service Edge (SSE) es su componente de seguridad. Estos servicios median entre usuarios y aplicaciones y generan registros detallados, pero son una dependencia y un objetivo valioso.
- **Redes definidas por software y SD-WAN.** Los controladores centrales distribuyen políticas a dispositivos perimetrales. Esto facilita la coherencia, pero un controlador vulnerado o mal configurado puede afectar a toda la red.

### Modelos de nube y responsabilidad compartida

| Modelo | Responsabilidad del proveedor | Responsabilidad del cliente |
| --- | --- | --- |
| IaaS | Hardware, hipervisor y red física | Sistema operativo invitado, parches, reglas de red, identidades y datos |
| PaaS | También el sistema operativo y el entorno de ejecución | Código de la aplicación, identidades, datos y configuración |
| SaaS | También la aplicación | Configuración del tenant, usuarios, datos y directivas de acceso |

Para el SOC, la responsabilidad del proveedor sobre la plataforma no incluye un contenedor de almacenamiento mal configurado, un rol con permisos excesivos ni un registro de auditoría deshabilitado. El plano de control registra quién cambió qué; ejemplos son AWS CloudTrail, Azure Activity Log y Google Cloud Audit Logs. Habilítelos en todas las cuentas y envíelos a un destino que no pueda borrar una cuenta administrativa comprometida.

Otros conceptos de nube relevantes:

- **Infraestructura como código** (Terraform, CloudFormation, Bicep): guarda la configuración en archivos que se pueden analizar para detectar valores de riesgo antes de implementar.
- **Contenedores y Kubernetes:** las cargas de trabajo suelen ser de corta duración. Los registros y la evidencia forense pueden desaparecer al reprogramar un pod, salvo que se recopilen fuera del nodo.
- **Funciones sin servidor.** El cliente no administra el sistema operativo que debe parchear o inspeccionar, así que depende de los registros de la plataforma y la aplicación.
- **Identidad como perímetro.** En la nube, las credenciales o claves robadas suelen superar el firewall en riesgo.

### Análisis de la superficie de ataque

NIST define la superficie de ataque como el conjunto de puntos en el límite de un sistema donde un usuario no autorizado puede intentar entrar o extraer datos. El analista la usa para preguntar: «¿A qué podría llegar el atacante desde aquí?». La integran servicios expuestos, cuentas, claves de API e integraciones de terceros.

## Cómo funciona en la práctica

Revise el diseño minorista en tres etapas.

**1. Trace los flujos.** Dibuje qué sistemas necesitan comunicarse para que la operación funcione. Los portátiles de las tiendas necesitan el proxy web y la aplicación de inventario. Los terminales de punto de venta solo necesitan el gateway de pago. Ningún equipo de una tienda debe llegar directamente a la subred de procesamiento de tarjetas.

**2. Defina las reglas.** Este ejemplo genérico muestra reglas de denegación predeterminada entre zonas:

```text
# zone: store-user -> zone: store-pos
deny   any  -> store-pos         log
# zone: store-pos -> zone: payment-gw
allow  tcp/443 store-pos -> payment-gw  log
# zone: store-user -> zone: internet-proxy
allow  tcp/8080 store-user -> proxy     log
deny   any any log
```

**3. Añada detección en los límites.** La palabra clave `log` es importante. Con las nuevas reglas, el intento del portátil infectado de explorar la subred de punto de venta genera registros de flujo denegado que una regla del SIEM puede contar.

```text
index=fw action=deny src_zone=store-user dest_zone=store-pos
| stats dc(dest_ip) as targets, dc(dest_port) as ports, count by src_ip
| where targets > 20 OR ports > 50
```

**4. Compruebe la parte de nube.** En la consola del proveedor, confirme que la auditoría esté activa en cada suscripción, que los registros se exporten a una cuenta protegida y que se genere una alerta ante cambios en grupos de seguridad o creación de claves de acceso para la cuenta root.

**5. Asigne responsabilidades.** Prepare una matriz de una página: el proveedor aplica parches al hipervisor; el cliente aplica parches al sistema operativo invitado, revisa los cambios de grupos de seguridad y supervisa su tenant. El SOC del proveedor no supervisa el tenant del cliente.

## Comparación de métodos de acceso remoto

| Método | Ventaja | Desventaja |
| --- | --- | --- |
| VPN de túnel completo | Familiar y permite inspección central | El usuario entra en la red y puede desplazarse lateralmente |
| VPN de túnel dividido | Reduce carga de red | El tráfico de Internet evita la inspección |
| ZTNA | Acceso por aplicación y comprobación del dispositivo | Requiere madurez en identidad e inventario |
| Host de salto con MFA | Punto de auditoría claro | Añade un paso y debe reforzarse |
| RDP o SSH directo desde Internet | No tiene una ventaja de seguridad | Recibe intentos de fuerza bruta y ataques de forma constante |

:::predict Evidencia: los dispositivos de usuarios de tienda necesitan el proxy y el servicio de inventario, las terminales POS necesitan la pasarela de pago y el registro del plano de control en la nube está habilitado en cada suscripción. ¿Qué límite debe validar primero el analista cuando se sospecha de un portátil de tienda?
Verifique que se deniegue y registre la ruta de usuarios de tienda a POS y luego inspeccione los registros de flujo pertinentes. El mapa de inventario define la comunicación necesaria; una etiqueta de VLAN por sí sola no demuestra aislamiento. Confirme la regla y su telemetría en la política y los registros reales.
:::

:::warning Errores habituales
- **Considerar una VLAN como límite de seguridad.** Sin filtrado y registro entre VLAN, no hay separación efectiva.
- **Suponer que el proveedor de nube supervisa el tenant.** La responsabilidad del proveedor llega hasta la plataforma. La configuración, las identidades y los datos del tenant son responsabilidad del cliente.
- **Dejar la auditoría para después.** No se pueden recuperar registros de nube que nunca se habilitaron.
- **Excluir de la supervisión las redes de administración.** Los atacantes buscan redes que se consideran «solo para administradores».
- **Confiar demasiado en SASE o ZTNA.** Centralizan registros y políticas, lo que ayuda, pero dependen de datos correctos de identidad y dispositivos.
- **Olvidar las cargas efímeras.** La evidencia de contenedores y funciones desaparece si no se envían los registros a otro sistema.
:::

:::exam-lens Enfoque del examen
- Elija entre segmentación, microsegmentación, NAC y ZTNA según el riesgo descrito.
- Explique las responsabilidades en IaaS, PaaS y SaaS y su relación con el registro.
- Reconozca que reducir la superficie de ataque facilita la detección.
- Identifique dónde se obtiene mejor visibilidad en un diseño y dónde queda un punto ciego.
- Describa por qué la identidad y el estado del dispositivo son centrales en las decisiones de Zero Trust.
:::

## Resumen

- La segmentación limita el movimiento lateral y crea puntos de control con registros. El filtrado importa más que la etiqueta de una VLAN.
- NAC, ZTNA y SASE relacionan el acceso con la identidad y el estado del dispositivo, pero agregan dependencias.
- La seguridad en la nube es compartida: el cliente administra la configuración, las identidades, los datos y sus registros de auditoría.
- Habilite y proteja los registros del plano de control desde el inicio.
- Los contenedores y funciones efímeros necesitan enviar sus registros a otro sistema.
- Reduzca primero la superficie de ataque y supervise lo que queda.
