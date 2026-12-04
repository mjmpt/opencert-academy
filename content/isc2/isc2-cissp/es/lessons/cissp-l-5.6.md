---
id: cissp-l-5.6
exam: isc2-cissp
lang: es
title: "Implementar sistemas de autenticación"
summary: "Cómo Kerberos, RADIUS, TACACS+, LDAP y los protocolos de federación web autentican a usuarios y dispositivos, qué protege cada uno, sus debilidades y dónde encaja cada uno en una empresa."
---

## Escenario

El equipo de identidad de una universidad levanta el mapa de sus sistemas de autenticación antes de una revisión de seguridad. Estudiantes y personal inician sesión en los equipos de los laboratorios con Windows y en los servidores de archivos. Cada mañana, miles de portátiles y teléfonos se conectan a la Wi-Fi del campus. Los ingenieros de red inician sesión en 600 conmutadores y encaminadores. Y todo el mundo usa decenas de aplicaciones en la nube. La persona revisora pregunta por qué se usan cuatro protocolos distintos y si cada uno está configurado de forma segura. El responsable de identidad necesita explicar qué sistema se encarga de cada tarea, cómo funciona y cuáles son sus puntos débiles.

## Lo que necesita saber
### Kerberos

**Kerberos** (versión 5, RFC 4120) proporciona autenticación dentro de un dominio de red de confianza, como un dominio de Windows Active Directory. Usa criptografía simétrica y tickets, de modo que las contraseñas no se envían por la red.

Componentes:

- **Centro de distribución de claves (KDC)**, que contiene el **servicio de autenticación (AS)** y el **servicio de concesión de tickets (TGS)**.
- **Principales**: usuarios y servicios, cada uno con una clave secreta compartida con el KDC.
- **Tickets**: el **ticket de concesión de tickets (TGT)** y los **tickets de servicio**.

El flujo:

1. El usuario se autentica ante el AS y recibe un **TGT**, cifrado con una clave que solo conoce el KDC, más una clave de sesión.
2. Cuando el usuario necesita un servicio, el cliente presenta el TGT al TGS y recibe un **ticket de servicio** para ese servicio.
3. El cliente presenta el ticket de servicio al servicio, que puede descifrarlo con su propia clave y confiar en la identidad del usuario.

Fortalezas: inicio de sesión único dentro del dominio, autenticación mutua y ausencia de contraseñas en la red. Debilidades: el KDC es un punto único de fallo y un objetivo prioritario; los tickets llevan marcas de tiempo, así que los relojes deben estar sincronizados (las implementaciones solo toleran un desfase pequeño); los tickets robados y las contraseñas débiles de cuentas de servicio permiten ataques como el pass-the-ticket y el descifrado sin conexión de tickets de servicio.

### RADIUS

**RADIUS** (RFC 2865) proporciona autenticación, autorización y contabilidad centralizadas para el acceso a la red: Wi-Fi con 802.1X, VPN y autenticación en los puertos de los conmutadores. Un dispositivo de red actúa como cliente RADIUS y envía la solicitud del usuario al servidor RADIUS.

Propiedades clave: usa UDP; combina autenticación y autorización en un único intercambio; y solo protege la contraseña del usuario dentro del mensaje, con un secreto compartido, mientras que otros atributos viajan en claro. En 802.1X, el método EAP interno (por ejemplo, EAP-TLS con certificados) aporta la autenticación fuerte, y RADIUS la transporta.

### TACACS+

**TACACS+** se usa sobre todo para la **administración de dispositivos**: ingenieros que inician sesión en dispositivos de red. Usa TCP, cifra toda la carga útil y separa la autenticación, la autorización y la contabilidad. Esa separación permite la **autorización por comando**, por ejemplo, permitir a un ingeniero ejecutar comandos de consulta pero no de configuración, y la contabilidad detallada de comandos para la auditoría.

| Característica | RADIUS | TACACS+ |
|---|---|---|
| Transporte | UDP | TCP |
| Cifrado | Solo el atributo de contraseña | Toda la carga útil |
| Funciones AAA | Autenticación y autorización combinadas | Separadas |
| Autorización de comandos | Limitada | Por comando |
| Uso típico | Acceso a la red: Wi-Fi, VPN, 802.1X | Administración de dispositivos |

**Diameter** es un protocolo AAA más reciente, usado sobre todo en las redes móviles de los operadores, diseñado para superar las limitaciones de RADIUS.

### LDAP

**Lightweight Directory Access Protocol (LDAP)** consulta y actualiza directorios de usuarios, grupos y dispositivos. Las aplicaciones a menudo autentican a los usuarios mediante un enlace LDAP (bind). El LDAP sin cifrar envía las credenciales en claro, así que use **LDAPS** o LDAP con StartTLS, cuentas de enlace dedicadas con mínimo privilegio, y protéjase contra la inyección LDAP en las aplicaciones.

### Autenticación web y en la nube

En las aplicaciones web y en la nube, **SAML 2.0** y **OpenID Connect** proporcionan inicio de sesión único federado a través de un proveedor de identidad, mientras que **OAuth 2.0** gestiona la autorización delegada de las API. Estos mecanismos conectan el directorio corporativo con los SaaS sin nuevas contraseñas.

### Inicio de sesión único entre sistemas

El inicio de sesión único significa que una sola autenticación da acceso a muchos sistemas. Kerberos lo proporciona dentro del dominio; SAML y OIDC lo proporcionan para la web y la nube. El riesgo habitual es la concentración: el KDC y el proveedor de identidad deben ser los sistemas mejor protegidos de la organización.

### Endurecer los propios sistemas de autenticación

Los servidores de autenticación son objetivos de alto valor. Los controladores de dominio y los KDC deben estar en su propio nivel protegido, gestionado solo desde estaciones de trabajo de acceso privilegiado. Los servidores RADIUS y TACACS+ necesitan redundancia, porque cuando fallan nadie puede conectarse a la Wi-Fi ni iniciar sesión en los dispositivos de red; deben existir cuentas de respaldo locales, pero guardadas bajo llave en la bóveda. Todos estos sistemas deben enviar sus registros al SIEM, donde las ráfagas de autenticaciones fallidas, las solicitudes de tickets inusuales y los cambios en los propios sistemas generan alertas.

## Cómo funciona en la práctica

### El mapa de la universidad

```text
Tarea                                Sistema       Comprobaciones de configuración
Inicio de sesión en equipo de lab    Kerberos (AD) Sincronización de reloj mediante NTP; contraseñas
y servidor de archivos                             fuertes en cuentas de servicio o cuentas
                                                   gestionadas; monitorización de solicitudes
                                                   de tickets inusuales
Wi-Fi del campus                     RADIUS +      EAP-TLS con certificados de dispositivo para
                                     802.1X        el personal; validación del certificado del
                                                   servidor exigida en los clientes; secretos
                                                   compartidos únicos por controlador de acceso
Inicio de sesión de administración   TACACS+       Autorización por comando: mesa de ayuda solo
de dispositivos de red                             lectura, ingenieros con acceso completo;
                                                   contabilidad de comandos enviada al SIEM;
                                                   cuenta local de respaldo en la bóveda
Consultas a directorios de           LDAPS         Cuenta de enlace con mínimo privilegio; sin
aplicaciones                                       enlaces anónimos
Aplicaciones en la nube              SAML / OIDC   SSO a través del IdP en la nube con MFA;
                                                   aprovisionamiento SCIM
```

### Un inicio de sesión Wi-Fi, de principio a fin

1. Un portátil del personal se conecta al SSID del campus.
2. El punto de acceso (autenticador) solicita la autenticación 802.1X.
3. El portátil presenta su certificado mediante EAP-TLS, transportado dentro de RADIUS hasta el servidor.
4. El servidor RADIUS valida el certificado y devuelve aceptación, con una asignación de VLAN.
5. La contabilidad registra el inicio y el fin de la sesión para la auditoría.

## Errores comunes

- **Ignorar la sincronización de relojes en Kerberos.** Los relojes desfasados provocan fallos de autenticación.
- **Contraseñas débiles en cuentas de servicio dentro de un dominio Kerberos.** Los tickets de servicio pueden descifrarse sin conexión.
- **Dar por hecho que RADIUS cifra todo.** Solo se protege el atributo de contraseña; apóyese en los métodos EAP y en un transporte seguro.
- **Usar RADIUS para la administración de dispositivos cuando se necesita control por comando.** TACACS+ encaja mejor.
- **Enlaces LDAP sin cifrar.** Las credenciales viajan en claro; use LDAPS o StartTLS.
- **No validar los certificados de servidor en los clientes Wi-Fi.** Así, los usuarios se conectan a puntos de acceso falsos.

## Enfoque del examen

- Describa los componentes de Kerberos y el flujo de tickets, así como sus principales debilidades.
- Compare RADIUS y TACACS+ por transporte, cifrado y separación de AAA.
- Elija un sistema de autenticación para el acceso a la red, la administración de dispositivos, las consultas a directorios y el SSO en la nube.
- Explique cómo el SSO concentra el riesgo en el KDC o en el proveedor de identidad.

## Resumen

- Kerberos usa un KDC con AS y TGS para emitir TGT y tickets de servicio; los relojes deben estar sincronizados.
- RADIUS usa UDP, combina autenticación y autorización, y solo protege la contraseña.
- TACACS+ usa TCP, cifra toda la carga útil y separa AAA para el control por comando.
- LDAP necesita LDAPS o StartTLS y cuentas de enlace con mínimo privilegio.
- SAML y OIDC federan el inicio de sesión web; OAuth 2.0 autoriza el acceso a las API.
- Proteja el KDC y el proveedor de identidad como los sistemas de identidad más críticos.
