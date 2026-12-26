---
id: netp-l-4.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-4.1]
lang: es
title: "Conceptos básicos de seguridad de red: CIA, autenticación, cifrado y segmentación"
summary: "Las ideas de seguridad detrás del diseño de redes: confidencialidad, integridad y disponibilidad, autenticación, autorización y contabilidad, MFA, cifrado en tránsito y en reposo, PKI, mínimo privilegio, defensa en profundidad, segmentación, confianza cero y cumplimiento normativo."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/defense_in_depth
    title: "Defense in depth (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["defense"]
  - url: https://csrc.nist.gov/glossary/term/least_privilege
    title: "Least privilege (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "NIST SP 800-207, Zero Trust Architecture"
    checked: 2026-11-24
    expect: ["zero trust"]
  - url: https://csrc.nist.gov/glossary/term/multi_factor_authentication
    title: "Multi-factor authentication (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["authentication"]
  - url: https://www.rfc-editor.org/rfc/rfc8446
    title: "RFC 8446, The Transport Layer Security (TLS) Protocol Version 1.3"
    checked: 2026-11-24
    expect: ["transport layer security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Contraseña administrativa compartida impide rastrear un borrado de configuración
Un despacho de contabilidad con 60 empleados tiene una red plana: cada PC, impresora, servidor y el Wi-Fi comparten una sola subred, todos tienen la misma contraseña de Wi-Fi, las cuentas de administrador se comparten, y el servidor de archivos de clientes es accesible desde el Wi-Fi de invitados. El cuestionario de auditoría de un cliente pregunta cómo protege la firma la confidencialidad y la integridad, quién puede acceder a los archivos de los clientes, cómo se registra el acceso y si los datos están cifrados. La responsable de oficina pide al contratista de TI una explicación clara y un plan.
:::

## Aplicar tríada CIA, zero trust, MFA, segmentación y cifrado

### La tríada CIA

- **Confidencialidad**: solo las personas autorizadas pueden leer los datos. Herramientas: cifrado, control de acceso, segmentación.
- **Integridad**: los datos no se modifican sin que se detecte. Herramientas: hashes, firmas digitales, control de cambios.
- **Disponibilidad**: los sistemas y los datos están disponibles cuando se necesitan. Herramientas: redundancia, copias de seguridad, protección frente a DDoS, parcheado.

Las decisiones de seguridad a menudo equilibran una cosa frente a otra; por ejemplo, controles más estrictos pueden ralentizar el acceso.

### AAA

- **Autenticación**: demostrar quién es usted (contraseña, certificado, token, biometría).
- **Autorización**: lo que puede hacer una vez autenticado (roles, grupos, permisos).
- **Contabilidad**: registrar lo que hizo (registros, registros de sesión).

Los dispositivos de red usan servidores AAA centrales: **RADIUS** (UDP 1812/1813, habitual para acceso a la red y VPN) y **TACACS+** (TCP 49, separa autenticación, autorización y contabilidad, habitual para la administración de dispositivos). **LDAP** (389, LDAPS 636) consulta directorios como Active Directory. **Kerberos** emite tickets para el inicio de sesión único en dominios Windows. **SAML** y **OpenID Connect** federan identidades con aplicaciones en la nube.

### Autenticación multifactor

MFA combina factores de categorías distintas: algo que **sabe** (contraseña), algo que **tiene** (teléfono, token, tarjeta inteligente), algo que **es** (huella dactilar). Dos contraseñas no son MFA. MFA bloquea la mayoría de los ataques que usan contraseñas robadas.

### Cifrado

- **En tránsito**: TLS (HTTPS, LDAPS, SMTPS), VPN IPsec, SSH, WPA3 en Wi-Fi.
- **En reposo**: cifrado de discos y bases de datos, copias de seguridad cifradas.
- El cifrado **simétrico** (AES) usa una clave compartida y es rápido; el cifrado **asimétrico** (RSA, ECC) usa un par de claves pública y privada, y se usa para el intercambio de claves y las firmas.
- **PKI (infraestructura de clave pública)**: las autoridades de certificación emiten **certificados** que vinculan una clave pública con un nombre. Los navegadores y los dispositivos confían en los certificados firmados por las CA de confianza. Los certificados caducan y pueden revocarse.

### Principios de diseño

- **Mínimo privilegio**: da a usuarios y sistemas solo el acceso que necesitan.
- **Defensa en profundidad**: capas de controles (cortafuegos, segmentación, protección de endpoints, MFA, monitorización), para que un solo fallo no lo exponga todo.
- **Segmentación**: divida la red en zonas (VLAN, subredes, cortafuegos) con reglas entre ellas; así, un PC comprometido no puede llegar a todo.
- **Confianza cero**: nunca confiar solo por la ubicación en la red; verificar usuario, dispositivo y contexto en cada solicitud de acceso (NIST SP 800-207).
- **Separación de funciones** y **necesidad de conocer** para el trabajo sensible.

### Controles físicos y otros

Las cerraduras y las tarjetas de acceso, las cámaras y la eliminación segura protegen el hardware. Las **tecnologías de engaño**, como los **honeypots**, atraen a los atacantes y avisan a los defensores.

### Cumplimiento normativo

Las leyes y los estándares fijan requisitos de seguridad de red: **PCI DSS** para datos de tarjetas, **RGPD** y leyes de privacidad similares para datos personales, y normas sectoriales para salud o finanzas. Suelen exigir segmentación, cifrado, registros, revisiones de acceso y localización de los datos.

### Métodos de autenticación comparados

| Método | Cómo funciona | Uso típico |
|---|---|---|
| Contraseña | Secreto compartido | En todas partes; la más débil por sí sola |
| Código de un solo uso (TOTP, SMS) | Código de una aplicación o de un mensaje | Segundo factor; los códigos de aplicación son más seguros que los SMS |
| Notificación push | Aprobar en un teléfono registrado | Segundo factor; use la comprobación del número frente a los ataques por fatiga |
| Llave de hardware o tarjeta inteligente | Clave privada en un dispositivo (FIDO2, PIV) | El factor común más fuerte, resistente al phishing |
| Certificado | Certificado de dispositivo o de usuario que comprueba el servidor | 802.1X EAP-TLS, VPN |
| Biometría | Huella o rostro, que normalmente libera una clave guardada en el dispositivo | Portátiles y teléfonos |

El **inicio de sesión único (SSO)** permite que los usuarios inicien sesión una vez y lleguen a muchas aplicaciones a través de un proveedor de identidad, lo que además da un único lugar donde imponer MFA y retirar el acceso cuando alguien se va.

### Vocabulario de riesgo

Una **vulnerabilidad** es una debilidad; una **amenaza** es algo que podría explotarla; un **exploit** es el método; el **riesgo** combina probabilidad e impacto. Los controles de seguridad reducen el riesgo; rara vez lo eliminan, por eso la monitorización y la respuesta siguen siendo necesarias.

## Imponer privilegio mínimo y no repudio en los equipos

El plan del contratista para el despacho:

| Área | Cambio |
|---|---|
| Segmentación | VLAN para los PC del personal, servidores, impresoras, invitados y gestión; reglas de cortafuegos entre ellas; los invitados solo a Internet |
| Autenticación | Cuentas individuales, MFA para el correo, la VPN y el acceso remoto; WPA3-Enterprise para el Wi-Fi del personal con RADIUS |
| Autorización | Carpetas de clientes por grupo de equipo; los administradores tienen cuentas de administración separadas que solo usan para tareas de administración |
| Contabilidad | Registro centralizado del acceso a archivos, inicios de sesión y eventos del cortafuegos, conservado 12 meses |
| Cifrado | HTTPS en todas partes, BitLocker en los portátiles, copias de seguridad cifradas, VPN para el personal remoto |
| Disponibilidad | Dos enlaces de Internet, SAI, copias de seguridad nocturnas con una copia fuera de la sede |

Ejemplo de conjunto de reglas de cortafuegos entre zonas (simplificado):

```
Allow  STAFF   -> SERVERS   TCP 445, 443      (recursos compartidos y aplicaciones web)
Allow  STAFF   -> PRINTERS  TCP 9100, 631
Allow  MGMT    -> ALL       TCP 22, 443       (solo administradores)
Allow  GUEST   -> INTERNET  any
Deny   GUEST   -> any internal
Deny   any     -> any       (registrar)
```

Las respuestas de la auditoría se vuelven concretas: la segmentación y los grupos de acceso protegen la confidencialidad, el registro y el control de cambios protegen la integridad, y la redundancia y las copias de seguridad protegen la disponibilidad.

Sustituya cuentas locales compartidas por accesos nominales TACACS+ o RADIUS con MFA.

Para la auditoría, haz una revisión pequeña de accesos antes de cambiar toda la oficina. Identifica primero el recurso y después indica qué función necesita acceder y por qué. El personal necesita los recursos compartidos de clientes y las aplicaciones web aprobadas. Las impresoras necesitan tráfico de impresión desde el personal y administración, pero ninguna conexión al servidor de archivos. Los dispositivos invitados necesitan DNS e Internet, pero ninguna ruta a las subredes internas. Los administradores de red necesitan acceso de gestión desde una estación administrativa controlada, con cuentas individuales y MFA. Un registro de denegación para un intento desde invitados al servidor es una evidencia útil; una conexión exitosa demostraría que el límite sigue mal configurado. Registra el dispositivo de prueba, las zonas de origen y destino, el resultado de la regla, la hora y el ticket de cambio. El plan valida el acceso con cuentas de prueba autorizadas, sin sondear sistemas desconocidos ni modificar datos de producción.

Cuando un contratista se va, el proveedor de identidad debe deshabilitar la cuenta individual, revocar sesiones activas cuando sea posible y quitar la pertenencia a grupos. El equipo de red también debe revisar las cuentas locales de los switches y el acceso VPN, porque quizá no sigan automáticamente los cambios de identidad en la nube. Prueba el resultado con una cuenta autorizada que ahora deba ser denegada y confirma que la denegación aparezca en el registro central. Guarda juntos la aprobación, el resultado de prueba y el evento de registro para repetir la revisión y distinguir entre una solicitud bloqueada, una ruta ausente y un inicio de sesión fallido.

:::predict ¿Qué concepto de seguridad verifica cada solicitud sin importar si proviene de la LAN o WAN?
Zero trust elimina la confianza implícita por ubicación y valida identidad, dispositivo y autorización en cada conexión.
:::

:::warning Evitar mantener credenciales predeterminadas del fabricante en switches, AP o cámaras
- **Redes planas.** Un PC infectado llega a todos los servidores. Segmente y filtre.
- **Cuentas de administrador compartidas.** Sin responsabilidad y con contraseñas que se propagan. Use cuentas de administración individuales y separadas.
- **Llamar MFA a dos contraseñas.** Ambas son "algo que sabe". Añada un segundo tipo de factor.
- **Certificados caducados.** Los servicios fallan y los usuarios aprenden a aceptar las advertencias. Controle las fechas de caducidad.
- **Cifrado solo en tránsito.** Un portátil robado expone todo. Cifre también en reposo.
- **Tratar la confianza cero como un producto.** Es un enfoque: comprobaciones de identidad, estado del dispositivo y contexto en cada acceso.
:::

:::exam-lens Conectar principios de seguridad con arquitecturas reales de red
- Aplique la tríada CIA y AAA a escenarios, y conozca RADIUS, TACACS+, LDAP, Kerberos y SAML.
- Identifique los tipos de factor de MFA.
- Explique el cifrado en tránsito y en reposo, simétrico frente a asimétrico, PKI y certificados.
- Aplique el mínimo privilegio, la defensa en profundidad, la segmentación y la confianza cero.
- Reconoce los factores de cumplimiento como PCI DSS y RGPD.

Puntos clave:

- La confidencialidad, la integridad y la disponibilidad son los objetivos; los controles y registros AAA regulan y documentan el acceso.
- MFA usa distintos tipos de factor y detiene la mayoría de los ataques con contraseñas robadas.
- Cifre en tránsito y en reposo; PKI hace fiables las claves públicas.
- El mínimo privilegio, la defensa en profundidad, la segmentación y la confianza cero dan forma a los diseños seguros.
- Las normas de cumplimiento suelen convertir estos principios en requisitos.
:::
