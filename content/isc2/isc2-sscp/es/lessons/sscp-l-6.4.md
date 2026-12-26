---
id: sscp-l-6.4
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-6.4
lang: es
title: 'Arquitectura de seguridad de redes: zonas, acceso remoto y rutas seguras'
summary: La arquitectura de seguridad de redes sitúa controles a lo largo de las rutas entre zonas de confianza. El acceso remoto debe autenticar
  usuarios y dispositivos antes de alcanzar servicios internos. Las rutas de gestión necesitan protección separada porque controlan todas las
  demás rutas. El filtrado de salida limita el robo de datos y las rutas de comando de malware desde dentro. La arquitectura registra flujos,
  responsables y comportamiento ante fallos para cada cruce.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
  title: NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)
  checked: 2026-12-10
  expect:
  - Guidelines on Firewalls and Firewall Policy
- url: https://csrc.nist.gov/pubs/sp/800/77/r1/final
  title: NIST SP 800-77 Rev. 1, Guide to IPsec VPNs (NIST)
  checked: 2026-12-10
  expect:
  - Guide to IPsec VPNs
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-12-10
  expect:
  - Security and Privacy Controls for Information Systems and Organizations
- url: https://www.rfc-editor.org/rfc/rfc4301.txt
  title: RFC 4301, Security Architecture for IP (IETF)
  checked: 2026-12-10
  expect:
  - Security Architecture for the Internet Protocol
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
Una organización benéfica permite trabajar desde casa al personal, guarda registros de donantes en un servidor alcanzable desde la red de oficina y descubre que un portátil comprometido en casa puede alcanzar la base de datos de donantes mediante el mismo acceso remoto usado para el correo. El consejo pide un diseño donde el trabajo desde casa siga siendo cómodo para correo y documentos pero no pueda vagar hacia sistemas sensibles. Esta lección cubre la arquitectura de rutas seguras: cruces de zonas, acceso remoto autenticado, planos de gestión protegidos y rutas de salida controladas.
:::

## Lo que necesita saber

### Zonas y diseño de rutas

La seguridad de redes empieza con un mapa de zonas de confianza y los flujos permitidos entre ellas. Los servicios públicos residen en una subred protegida separada de los sistemas internos, los dispositivos de usuario ocupan sus propias zonas, los servidores sensibles quedan tras cruces más estrictos, y las rutas de gestión forman un plano propio. Cada cruce recibe un propósito declarado, lado iniciador, puertos, expectativas de autenticación y comportamiento ante fallos. La denegación por defecto cierra las rutas no especificadas. Los protocolos que inherentemente inician en todas partes, como algunas herramientas entre pares, necesitan control explícito o sustitución. Los registros de arquitectura importan porque quienes responden a incidentes deben conocer las rutas previstas para detectar rápido las prohibidas. Los enunciados de examen describen alcanzabilidad plana o atajos misteriosos entre zonas. La respuesta dibuja zonas desde la sensibilidad de los datos, fuerza los cruces por puntos inspeccionados de aplicación y documenta cada flujo con una persona responsable. Monitorizar una red plana no sustituye diseñar cruces que no deberían existir.

### Diseño de acceso remoto

El acceso remoto extiende la red de oficina a ubicaciones no confiables, de modo que la autenticación y la confianza en el dispositivo deciden la alcanzabilidad. Las pasarelas VPN autentican usuarios con factores fuertes y comprobaciones de postura, y después autorizan solo las aplicaciones y zonas en alcance. El tunelado dividido envía el tráfico de Internet directamente fuera mientras el tráfico corporativo entra en el túnel, lo cual reduce la carga de la pasarela al costo de confiar en la conexión doméstica para las rutas divididas. El tunelado completo enruta todo a través de la organización, lo cual gana inspección y consistencia añadiendo latencia. El acceso por aplicación al estilo zero trust intermedia comprobaciones de identidad por servicio en lugar de presencia en la red y conviene a aplicaciones en la nube y al acceso de contratistas. Los portátiles domésticos comprometidos siguen siendo una amenaza, de modo que las aplicaciones sensibles aún necesitan su propia autenticación, certificados de dispositivo y controles de sesión. Los enunciados de examen sobre usuarios remotos que alcanzan todo apuntan a una autorización de túnel demasiado amplia. Elija acceso limitado por aplicación o zona, postura verificada del dispositivo y sesiones breves, en lugar de presencia en la red como permiso.

### Protección del plano de gestión

Las rutas administrativas controlan firewalls, conmutadores, consolas en la nube y servidores, de modo que merecen el aislamiento más fuerte. Las interfaces de gestión no deben orientarse a zonas de usuarios ni a Internet. Las personas administradoras las alcanzan mediante hosts de salto con sesiones registradas, credenciales separadas, factores resistentes al phishing y elevación acotada en el tiempo. Los protocolos de gestión de dispositivos de red necesitan variantes cifradas y autenticadas, con valores por defecto del proveedor y servicios no autenticados desactivados. Las copias de configuración apoyan recuperación y auditoría, guardadas con protección frente a los dispositivos que describen. La gestión fuera de banda para hardware añade una ruta paralela que debe autenticarse como cualquier otra, porque por diseño salta los controles normales de red. Los enunciados de examen que exponen consolas de conmutadores a redes de usuarios o cuentas raíz de nube a portátiles de oficina plantan fallos del plano de gestión. El remedio enruta la administración por un punto de estrangulamiento monitorizado con sus propias reglas de zona. Quien alcanza la gestión es dueño de la arquitectura, digan lo que digan los firewalls.

### Salida y exposición de servicios

La arquitectura de seguridad vigila las rutas de salida tan cuidadosamente como las de entrada. El filtrado de salida limita qué sistemas internos pueden iniciar conexiones a Internet, en qué puertos, mediante proxies inspeccionados donde corresponda. Los hosts comprometidos tienen entonces dificultad para alcanzar servidores de comando, robar datos por puertos encubiertos o resolver dominios maliciosos libremente. DNS se convierte en una ruta controlada de resolvedor en lugar de que cualquier host llame a cualquier servidor. Los servicios públicos merecen proxies inversos o balanceadores de carga que oculten direcciones de origen, impongan límites de peticiones y terminen TLS de forma consistente. Los servicios de metadatos en la nube y los endpoints de enlace local necesitan reglas de bloqueo desde cargas de trabajo que nunca deberían consultarlos. Los mapas de publicación deben enumerar cada oyente público con una persona responsable y un propósito. Los enunciados de examen sobre portátiles infectados que emiten balizas libremente o servidores de nómina navegando por la web apuntan a un control de salida ausente. Cierre las rutas de salida por defecto, permita mediante canales inspeccionados y revise los oyentes públicos como activos con responsables.

## Cómo funciona en la práctica

La organización benéfica redibuja los cruces para el trabajo desde casa. El extracto siguiente muestra el mapa de rutas adoptado para el sistema de donantes y el acceso remoto.

```text
Extracto de arquitectura de rutas, sistemas de organización benéfica
Zonas: Internet, Web pública, dispositivos del personal, base de datos de donantes y host de salto de administración
Flujos permitidos:
  Personal desde casa -> proveedor de identidad con MFA -> aplicaciones de documentos aprobadas
  Personal desde casa -> base de datos de donantes: sin flujo directo; intermediario de aplicación solo con certificado de dispositivo
  Personal de oficina -> servidor de aplicaciones de donantes por los puertos de base de datos requeridos mediante el cortafuegos
  Administradores -> host de salto con sesión registrada -> dispositivos de donantes y de red
Flujos denegados y registrados:
  VLAN del personal -> base de datos de donantes directamente por puertos de base de datos
  Servidores de nóminas y donantes -> rutas generales de navegación por Internet
  Cualquier sesión de túnel doméstico -> interfaces de administración
Receptores públicos revisados: sitio Web y aplicación identificada; responsables registrados
```

La comodidad del trabajo desde casa sobrevivió limitando el acceso remoto a aplicaciones en lugar de conceder en bloque la red de oficina. La base de datos de donantes perdió su ruta directa desde dispositivos del personal, la gestión ganó un punto de estrangulamiento registrado y la salida de servidores se redujo a canales aprobados. Eso es arquitectura haciendo el trabajo que la monitorización no puede, al retirar rutas antes de que existan paquetes. Para el examen, mapee primero zonas y flujos, autentique usuarios y dispositivos remotos por aplicación, aísle los planos de gestión y filtre la salida. La presencia en la red nunca es permiso por sí sola.

### Comparación

| Cruce | Diseño débil | Diseño seguro |
| --- | --- | --- |
| Casa a sistemas de oficina | Un túnel concede toda la red | Acceso por aplicación con comprobaciones de usuario y dispositivo |
| Personal a datos sensibles | Alcanzabilidad directa de la base de datos desde dispositivos de usuario | Cruce por capa de aplicación con reglas de firewall |
| Administración | Consolas alcanzables desde redes de usuarios | Zona de host de salto con sesiones registradas |
| Salida de servidores | Cualquier servidor puede llamar libremente a Internet | Rutas por proxy y límites de puerto por rol del servidor |
| Servicios públicos | Servidores de origen expuestos directamente | Proxy o balanceador de carga con límites de peticiones |

Diseñe cruces desde flujos de datos con denegación por defecto. La presencia remota, la alcanzabilidad de gestión y la salida de servidores necesitan cada una rutas limitadas y autenticadas.

:::predict Los empleados remotos necesitan un único servicio de tickets. Un diseño propuesto daría a cada empleado acceso de red a toda la zona administrativa. ¿Qué debe solicitar la revisión de arquitectura?
Asigne el flujo de aplicación requerido, las comprobaciones de identidad y las dependencias necesarias. Defina un límite que permita el servicio aprobado y mantenga la separación respecto de otros sistemas administrativos. Documente cómo el equipo de soporte verificará el acceso, revisará los registros y revocará una conexión. Una conexión remota protegida puede cifrar el tráfico en tránsito y, aun así, dar acceso a más destinos de los necesarios para el trabajo.
:::

:::warning Errores comunes
- Conceder a los túneles remotos alcance completo de red cuando el personal necesita dos aplicaciones.
- Exponer consolas de gestión a zonas de usuarios o a Internet pública.
- Permitir a servidores sensibles rutas de salida sin restricción a Internet para uso de malware.
- Publicar servidores de origen directamente mientras proxies y límites permanecen sin usar.
- Tratar la presencia en la red desde una VPN como autorización para cada servicio interno.
:::

:::exam-lens Enfoque del examen
- Dibuje zonas de confianza y flujos permitidos con denegación por defecto en cada cruce.
- Limite el acceso remoto por usuario, dispositivo y aplicación en lugar de por presencia en la red.
- Aísle los planos de gestión tras hosts de salto con sesiones privilegiadas registradas.
- Filtre la salida mediante rutas inspeccionadas y controle las rutas de resolución DNS.
- Inventaríe oyentes públicos con responsables y oculte orígenes tras puntos de entrada controlados.
:::

## Resumen

- La arquitectura de seguridad de redes sitúa controles a lo largo de las rutas entre zonas de confianza.
- El acceso remoto debe autenticar usuarios y dispositivos antes de alcanzar servicios internos.
- Las rutas de gestión necesitan protección separada porque controlan todas las demás rutas.
- El filtrado de salida limita el robo de datos y las rutas de comando de malware desde dentro.
- La arquitectura registra flujos, responsables y comportamiento ante fallos para cada cruce.
