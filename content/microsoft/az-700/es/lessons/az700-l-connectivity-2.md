---
id: az700-l-connectivity-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-2
lang: es
title: Planificar el acceso VPN de punto a sitio
summary: Elegir opciones compatibles de túnel y autenticación de punto a sitio, y validar los grupos de direcciones, los perfiles de cliente,
  las rutas y el DNS.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Select an appropriate virtual network gateway SKU for point-to-site VPN requirements
  - Select and configure a tunnel type
  - Select an appropriate authentication method
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-about
  title: About point-to-site VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - lets you create a secure connection to your virtual network
  - A P2S connection is established by starting it from the client computer
  - Install the client certificate on each connecting client computer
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
Una empresa de consultoría necesita que sus ingenieros accedan a subredes privadas de Azure desde portátiles administrados mientras viajan. El equipo de seguridad exige autenticación individual, configuración controlada de los clientes y un proceso claro para renovar certificados. Un piloto se conecta correctamente desde un portátil, pero falla en otro porque el cliente tiene un sistema operativo diferente y una opción de túnel incompatible. Debes elegir un diseño de punto a sitio y preparar un proceso repetible para implementar los clientes.
:::

## Lo que necesitas saber

### Comprender la ruta de punto a sitio

Una VPN de punto a sitio (P2S) crea una conexión cifrada entre un cliente individual y una puerta de enlace de red virtual de Azure. El cliente recibe una dirección VPN del grupo de direcciones configurado. Azure enruta el tráfico de ese cliente hacia la red virtual (VNet) seleccionada y las redes conectadas, de acuerdo con las rutas de la puerta de enlace y de la red. El grupo no debe superponerse con la VNet, las redes locales ni otros grupos de clientes que participen en el mismo entorno enrutado.

El acceso P2S es útil para usuarios móviles o remotos que necesitan conectividad de red privada sin un dispositivo perimetral dedicado de sitio a sitio. No reemplaza automáticamente los controles de acceso a nivel de aplicación. Un cliente conectado sigue necesitando rutas, resolución DNS y autorización para acceder al servicio previsto. Limita los rangos de direcciones y las reglas de red a las necesidades de la empresa, y supervisa los eventos de inicio de sesión del cliente y de la puerta de enlace.

La SKU y la configuración de la puerta de enlace limitan los tipos de túnel y las características que se pueden habilitar. Consulta la matriz vigente de compatibilidad de Azure VPN Gateway para la SKU seleccionada, los sistemas operativos y el tipo de autenticación. No deduzcas la compatibilidad basándote únicamente en una aplicación cliente. Un paquete de cliente generado para un tipo de túnel quizá no incluya la configuración adecuada para otro.

### Elegir juntos el tipo de túnel y la autenticación

Azure P2S admite varios protocolos de túnel, y la compatibilidad varía según la plataforma y la configuración de la puerta de enlace. OpenVPN usa TLS y suele ser útil cuando los clientes necesitan amplia compatibilidad con plataformas o autenticación de Entra ID. IKEv2 es una opción basada en IPsec con requisitos de compatibilidad del sistema operativo. SSTP tiene sus propias limitaciones de cliente y plataforma. Elige según los clientes necesarios, el método de autenticación, la directiva de red y las capacidades de la puerta de enlace; después, verifica la tabla de compatibilidad vigente.

La autenticación determina cómo valida Azure al usuario o dispositivo que se conecta. La autenticación con certificados usa un certificado raíz de confianza configurado en la puerta de enlace y un certificado de cliente instalado en cada dispositivo. El certificado de cliente debe encadenarse al certificado raíz de confianza y estar vigente. Este método requiere procesos seguros de emisión, distribución, renovación y revocación. Un perfil de cliente copiado sin un certificado válido no es suficiente.

La autenticación de Microsoft Entra ID proporciona inicio de sesión basado en identidad para las configuraciones compatibles de OpenVPN. Requiere la configuración correcta de la puerta de enlace y del inquilino, además de un cliente VPN compatible. Los administradores deben validar los requisitos documentados de audiencia y cliente, en lugar de suponer que cualquier dispositivo unido a Entra puede conectarse. El acceso condicional y la asignación de usuarios deben diseñarse junto con la configuración de identidad, pero no reemplazan la segmentación a nivel de red.

La autenticación RADIUS delega la autenticación de usuarios a un servidor RADIUS. La puerta de enlace de Azure debe estar configurada para llegar al punto de conexión RADIUS, y la configuración del cliente y del servidor debe coincidir. Esto puede integrarse con una plataforma de autenticación existente, pero añade una dependencia de la disponibilidad del servidor y de la conectividad de red. Planifica un servicio RADIUS redundante y prueba la cadena completa, incluida la gestión del secreto compartido, antes de la implementación.

### Configuración del cliente y enrutamiento

Después de configurar P2S, descarga o genera el perfil de cliente VPN mediante el flujo de trabajo compatible del portal, PowerShell o CLI. El paquete puede incluir configuración para los sistemas operativos cliente y tipos de túnel compatibles. Distribuye solo el perfil pertinente. Protege las claves privadas y los certificados de cliente, y proporciona pasos de instalación adecuados para la plataforma de los dispositivos administrados.

Las rutas del cliente determinan qué destinos usan la VPN. Según el diseño, el cliente puede enviar por el túnel el tráfico dirigido a prefijos de Azure mientras el tráfico habitual de Internet permanece local, o enrutar un conjunto más amplio de tráfico a través de Azure. Revisa deliberadamente el comportamiento de túnel dividido. Si los nombres DNS no se resuelven aunque haya conectividad por IP, inspecciona la configuración DNS del cliente y los servidores DNS accesibles a través del túnel. Un túnel activo no garantiza que el cliente haya recibido el sufijo DNS o el solucionador esperados.

Cuando cambia un prefijo de una VNet o de una red conectada, actualiza la puerta de enlace y vuelve a generar o distribuir la configuración del cliente si el flujo de trabajo documentado lo requiere. Los perfiles antiguos pueden omitir rutas nuevas o dirigir a los usuarios a una configuración obsoleta de la puerta de enlace. Versiona los paquetes de cliente y registra la fecha, el túnel compatible y la directiva de caducidad de los certificados. No envíes claves privadas por correo electrónico ni las guardes en una carpeta pública compartida.

### Tomar decisiones con una matriz de requisitos

| Requisito | Pregunta de diseño | Evidencia previa a la implementación |
| --- | --- | --- |
| Clientes administrados con Windows y macOS | ¿Qué protocolos de túnel admite cada sistema operativo? | Matriz vigente de compatibilidad de clientes y puertas de enlace de Azure |
| Identidad individual y directiva central | ¿Se admite la autenticación de Entra para el túnel seleccionado? | Requisitos de configuración del inquilino, el cliente y la puerta de enlace |
| Infraestructura de autenticación existente | ¿Puede RADIUS llegar de forma fiable desde la puerta de enlace? | Conectividad, redundancia y proceso para el secreto compartido |
| Confianza específica del dispositivo | ¿Se pueden emitir y revocar certificados de forma segura? | Procedimientos de confianza raíz, renovación y revocación |
| Acceso solo a Azure | ¿Qué prefijos de VNet y ajustes DNS deben recibir los clientes? | Perfil generado y prueba integral de resolución de nombres |
| Inspección de tráfico amplia | ¿El tráfico de los clientes dirigido a Internet debe atravesar Azure? | Diseño de rutas, capacidad del firewall y responsabilidades operativas |

## Cómo funciona en la práctica

La empresa de consultoría admite portátiles con Windows y una flota más pequeña de macOS. El equipo primero registra las subredes de Azure necesarias, los prefijos locales, el grupo de direcciones de clientes y los servidores DNS. Comprueba que `172.30.240.0/24` no esté en uso en los entornos conectados. El administrador verifica que la SKU seleccionada de VPN Gateway admita la configuración elegida de autenticación OpenVPN y Entra en la región de destino. Solo entonces el equipo habilita P2S y configura el grupo de direcciones y los ajustes de autenticación.

El flujo de trabajo del portal es: abrir la puerta de enlace de red virtual, seleccionar Point-to-site configuration, configurar el grupo de direcciones, elegir un tipo de túnel y un método de autenticación compatibles, guardar y, luego, descargar el perfil de cliente. Las etiquetas exactas pueden cambiar, así que consulta la guía vigente de Learn al realizar un cambio en producción. El perfil generado se prueba en un dispositivo administrado por cada sistema operativo antes de implementarlo mediante la administración de puntos de conexión.

Una lista de comprobación del piloto separa la conexión del acceso al servicio:

```text
1. Instala el cliente VPN aprobado y el perfil actualizado.
2. Autentícate con la identidad asignada o el certificado emitido.
3. Confirma que el cliente recibe una dirección de 172.30.240.0/24.
4. Confirma que la ruta privada de Azure prevista usa la interfaz VPN.
5. Resuelve el nombre del servicio interno con el solucionador previsto.
6. Conéctate al puerto aprobado de la aplicación.
7. Desconéctate y confirma que se elimina la ruta del cliente.
```

Si la autenticación del usuario se realiza correctamente, pero el nombre de la aplicación no se resuelve, comprueba los ajustes del servidor DNS y la ruta hasta ese solucionador. Si el DNS resuelve el nombre, pero la conexión agota el tiempo de espera, inspecciona los NSG, las reglas del firewall, las rutas efectivas y el servicio de escucha de la aplicación. Si un dispositivo no puede establecer un túnel, compara la versión del sistema operativo, la versión del cliente, el túnel seleccionado, la validez del certificado y la fecha y hora del perfil generado con las del dispositivo que funciona correctamente.

Para la autenticación con certificados, emite un certificado de cliente individual desde la PKI aprobada de la organización. Instala el certificado raíz emisor en la configuración de la puerta de enlace, carga la cadena pública del certificado de cliente según lo requiera el flujo de trabajo compatible e instala en el dispositivo administrado el certificado de cliente con su clave privada. Conserva los registros de emisión y revocación. Para la autenticación de Entra, concede acceso solo a los usuarios necesarios y valida el inicio de sesión con el cliente oficial y la configuración del inquilino. Para RADIUS, prueba la conectividad entre la puerta de enlace y el servidor, así como los registros de autenticación, antes de ampliar el piloto.

Cuando el equipo actualiza un prefijo de direcciones, crea una nueva versión del perfil, la prueba en dispositivos piloto y luego la implementa en la flota. Anuncia la fecha de retirada del perfil anterior y elimina de la distribución los paquetes obsoletos. El manual operativo incluye una ruta de reversión y un contacto de soporte, pero no publica credenciales compartidas ni claves privadas.

:::predict Un portátil administrado se conecta mediante P2S, pero un segundo sistema operativo falla porque la opción de túnel no es compatible. ¿Qué debe estandarizar la implementación?
Elija un tipo de túnel compatible con cada plataforma cliente y combínelo con el método de autenticación requerido. Publique un perfil probado que incluya el grupo de direcciones aprobado, las rutas, DNS y las instrucciones de renovación; después, valide cada sistema operativo durante la prueba piloto.
:::

:::warning Errores habituales
- **Elegir un túnel basándose solo en preferencias.** Confirma la compatibilidad con la SKU de la puerta de enlace, la opción de autenticación y cada sistema operativo cliente.
- **Superponer el grupo de clientes con otros rangos.** Compruébalo frente a los rangos de Azure, el centro de datos, las sucursales y otros accesos remotos.
- **Tratar el inicio de sesión correcto como autorización de red.** Prueba por separado las rutas, el DNS, los NSG, los firewalls y los permisos de la aplicación.
- **Distribuir perfiles obsoletos.** Versiona la configuración generada y vuelve a emitirla cuando cambien los ajustes de la puerta de enlace o los requisitos de rutas.
- **Usar certificados sin controles de ciclo de vida.** Define cómo emitirlos, protegerlos, renovarlos, gestionar su caducidad y revocarlos antes de implementarlos a gran escala.
- **Suponer que la autenticación de Entra funciona con cualquier protocolo de cliente.** Valida el túnel y el flujo de trabajo de cliente específicos en la documentación vigente de Microsoft.
:::

:::exam-lens Enfoque del examen
- Seleccionar un tipo de túnel P2S según los requisitos de la plataforma cliente y las características necesarias.
- Comparar la autenticación con certificados, Microsoft Entra ID y RADIUS, junto con sus dependencias.
- Identificar la SKU de la puerta de enlace y la compatibilidad del sistema operativo como restricciones de diseño.
- Comprender el grupo de direcciones del cliente, las rutas, el DNS y el perfil de configuración generado.
- Diagnosticar por separado los fallos del lado del cliente y los fallos de autenticación, de la puerta de enlace y de la ruta hasta la aplicación.
:::

## Resumen

- P2S proporciona a cada cliente remoto una ruta cifrada hasta una puerta de enlace VPN de Azure.
- El grupo de direcciones del cliente debe planificarse teniendo en cuenta todas las redes enrutadas.
- El tipo de túnel, la SKU de la puerta de enlace, la autenticación y el sistema operativo cliente deben ser compatibles.
- La autenticación con certificados, Entra ID y RADIUS requiere configuraciones y operaciones diferentes.
- Los perfiles generados, las rutas, el DNS y las directivas de la aplicación afectan a la experiencia final del usuario.
- Prueba cada plataforma cliente y la ruta completa hasta el servicio antes de implementar a gran escala.
