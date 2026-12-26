---
id: az700-l-connectivity-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-2
lang: es
title: Configurar autenticación y clientes de punto a sitio
summary: Configure métodos de identidad y perfiles de cliente de punto a sitio, y diagnostique fallos de autenticación, enrutamiento, DNS y específicos
  de cada plataforma.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Configure RADIUS authentication Configure authentication by using Microsoft Entra ID
  - Implement a VPN client configuration file
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-about
  title: About point-to-site VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - lets you create a secure connection to your virtual network
  - Install the client certificate on each connecting client computer
  - A P2S connection is established by starting it from the client computer
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-entra-gateway
  title: Configure Microsoft Entra authentication for P2S VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - using the new Microsoft-registered Azure VPN Client App ID
  - Configure P2S VPN gateway for Microsoft Entra ID authentication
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
Un equipo de análisis sanitario está ampliando el acceso remoto de un pequeño piloto de Windows a dispositivos Windows y macOS. La arquitectura de seguridad requiere inicio de sesión con Microsoft Entra, mientras que un grupo heredado de contratistas sigue autenticándose mediante un servicio RADIUS. El perfil actual de la puerta de enlace se generó antes de que se aprobaran el nuevo grupo de direcciones de cliente y la configuración de DNS. Debe configurar la ruta de autenticación, publicar un paquete de cliente correcto y solucionar los problemas comunicados por los usuarios sin debilitar los controles de acceso.
:::

## Lo que necesita saber

### La autenticación de Entra ID tiene requisitos previos específicos

La autenticación de Microsoft Entra ID para Azure VPN Gateway solo es compatible con las combinaciones documentadas de configuración de puerta de enlace, tipo de túnel y cliente VPN. Revise el procedimiento actual de Microsoft Learn para conocer los requisitos del inquilino, la puerta de enlace y el cliente. El administrador configura los valores adecuados del inquilino y la audiencia, habilita el túnel P2S compatible y descarga un perfil destinado a esa configuración. Es posible que un perfil genérico de OpenVPN no contenga los ajustes específicos de Entra necesarios para iniciar sesión.

La configuración de identidad debe seguir el principio de privilegio mínimo. Conceda acceso solo a los grupos que necesiten conectividad remota y revise periódicamente su pertenencia. La autenticación demuestra la identidad del usuario, pero no concede automáticamente acceso a todas las aplicaciones o subredes. Use controles de red y autorización de aplicaciones para limitar los recursos a los que puede acceder un cliente autenticado. Mantenga disponibles para el equipo de operaciones los fallos de inicio de sesión y los eventos de conexión VPN, evitando recopilar datos personales innecesarios.

Un inicio de sesión correcto en el explorador puede ir seguido de un fallo del túnel del cliente. Compruebe si la versión instalada de Azure VPN Client admite el perfil generado y si el perfil se importó correctamente. Verifique la selección del inquilino, la elegibilidad de la cuenta y los pasos documentados para registrar el cliente. Compare la configuración de un usuario afectado con la de un dispositivo administrado que funciona correctamente, pero no copie tokens de autenticación ni secretos específicos del usuario entre dispositivos.

### La autenticación RADIUS delega la decisión

Con RADIUS, Azure VPN Gateway envía solicitudes de autenticación al servidor RADIUS configurado. La puerta de enlace necesita conectividad de red con el servidor y una configuración coincidente, incluido el secreto compartido. El servicio RADIUS debe reconocer al usuario que se conecta y devolver un resultado de autorización o rechazo. Revise juntos los registros del servidor y los diagnósticos de la puerta de enlace para localizar el fallo. Un tiempo de espera agotado apunta a problemas de conectividad, firewall o disponibilidad del servicio; un rechazo explícito apunta a la directiva del usuario o a las credenciales.

Planifique la disponibilidad de RADIUS. Use la configuración compatible de servidor principal y secundario cuando corresponda, valide las rutas y las reglas de seguridad desde la subred de la puerta de enlace y pruebe la conmutación por error. Rote de forma segura el secreto compartido en ambos extremos. No lo incluya en un script confirmado en el control de código fuente ni lo pegue en un ticket. Si la organización no puede operar de forma fiable la ruta RADIUS, prefiera un método de autenticación que cumpla los mismos requisitos con menos dependencias.

### Autenticación por certificados y requisitos del cliente

La autenticación por certificados depende de una cadena válida desde el certificado del cliente hasta la raíz de confianza configurada para la puerta de enlace VPN. Asegúrese de que el certificado esté dentro de su período de validez, sea apto para el uso de autenticación requerido y esté instalado con su clave privada en el dispositivo que se conecta. Es posible que un certificado instalado solo en el almacén del usuario no sea visible para un cliente que espera un certificado de máquina, o viceversa. Siga el procedimiento de importación específico de la plataforma.

La revocación y la renovación deben planificarse. Un portátil perdido no debería conservar el acceso simplemente porque se haya eliminado un archivo de perfil de un portal. Use el proceso de ciclo de vida de certificados de la organización y valide cómo gestiona la configuración de Azure seleccionada los certificados revocados o vencidos. Si se configuran varias raíces de confianza, lleve un registro de qué grupos de clientes dependen de cada una para que su retirada no desconecte usuarios inesperadamente.

### Configurar y distribuir el perfil de cliente

El paquete de perfil forma parte de la configuración de producción. Identifica la puerta de enlace y el comportamiento de la conexión, y puede contener configuración específica del protocolo. Genere un perfil nuevo después de los cambios pertinentes en la puerta de enlace y distribúyalo mediante herramientas de administración de dispositivos. Los usuarios no deberían descargar perfiles arbitrarios de una unidad compartida ni de un enlace que pueda sustituirse sin revisión.

Los sistemas operativos de los clientes difieren en los protocolos compatibles, los almacenes de certificados y los pasos para importar perfiles. Mantenga instrucciones independientes y probadas para cada plataforma. Para OpenVPN, use la aplicación cliente que Microsoft documenta para el modo de autenticación seleccionado. Para IKEv2 o SSTP, verifique la compatibilidad de la plataforma y la configuración integrada del cliente requerida. Mantenga actualizadas las versiones del cliente mediante la directiva de dispositivos y pruebe las actualizaciones en un anillo piloto.

Si se requiere túnel completo, enrute el tráfico de Internet de los clientes a través de Azure y tenga en cuenta la inspección del firewall, la conectividad saliente y la capacidad. Si se usa túnel dividido, envíe por la VPN solo los prefijos privados aprobados y documente que el tráfico habitual de Internet sale de forma local. El comportamiento de DNS debe coincidir con la decisión de enrutamiento. Un resolver que no sea accesible a través del túnel activo no puede resolver nombres privados. Pruebe tanto un nombre privado como uno externo para confirmar la ruta prevista.

### Diagnosticar a partir de evidencias

Recopile la categoría de identidad del usuario, el sistema operativo y la versión del cliente, la versión del perfil, la hora de conexión, la IP de cliente asignada, el método de autenticación y el texto de error pertinente. No pida al usuario que envíe claves privadas, contraseñas ni el contenido de tokens. Compare el evento con los diagnósticos de la puerta de enlace y, para RADIUS, con el registro correspondiente de la solicitud en el servidor.

Un fallo de autenticación debe investigarse en la capa de identidad, certificados o RADIUS. Un fallo de negociación del túnel requiere comprobar la compatibilidad del protocolo, la configuración del perfil y los ajustes de la puerta de enlace. Si un cliente conectado no puede acceder a una subred, analice las rutas, las NSG, el firewall y la ruta de retorno. Si falla la búsqueda de un nombre privado, compruebe el servidor y el sufijo DNS. Este orden evita sustituir un perfil de cliente funcional para resolver una regla de aplicación no relacionada.

## Cómo funciona en la práctica

El equipo divide a los usuarios en dos grupos. Los empleados usan la autenticación de Microsoft Entra mediante la configuración compatible del cliente OpenVPN. Los contratistas siguen usando RADIUS mientras su contrato esté activo. El equipo confirma que la SKU de la puerta de enlace y la configuración P2S admitan las configuraciones requeridas y documenta qué paquete de perfil corresponde a cada grupo. Comprueba que el grupo de direcciones sea único y que los prefijos remotos y las direcciones de los resolvers DNS sean accesibles desde los clientes.

El operador configura los ajustes de autenticación P2S en la hoja de la puerta de enlace de red virtual, guarda la configuración y obtiene el paquete de cliente adecuado. El texto exacto de la interfaz y la disposición de la descarga pueden cambiar con las actualizaciones del producto, por lo que el procedimiento de cambio enlaza a los artículos actuales de Microsoft sobre Entra P2S y la configuración del cliente. El paquete se analiza, se versiona y se asigna a un pequeño grupo piloto mediante la administración de dispositivos.

La prueba piloto captura un registro de diagnóstico mínimo:

```text
Grupo de usuarios: empleado
Cliente: Azure VPN Client, dispositivo Windows administrado
Versión del perfil: p2s-2026-12-12.2
Autenticación: Microsoft Entra ID
Dirección asignada al cliente: 172.30.240.18
Túnel: conectado
Búsqueda de DNS privado: correcta
Prueba TCP de la aplicación: correcta
```

Para la prueba de contratistas, el ingeniero de operaciones verifica que la puerta de enlace pueda comunicarse con el servidor RADIUS y que el servidor registre la solicitud. La cuenta de prueba está autorizada solo para el grupo de contratistas. El equipo rota un secreto compartido de prueba durante una tarea de mantenimiento controlada y confirma que ambos extremos aceptan el nuevo valor antes de cerrar el cambio.

La guía de soporte agrupa los errores según la etapa observable. Si el usuario no puede iniciar sesión, verifique la asignación al grupo y la configuración documentada del inquilino y el cliente. Si el inicio de sesión funciona, pero no se establece ningún túnel, compare el protocolo, la versión del cliente y el perfil. Si se establece el túnel, pero fallan los recursos privados, inspeccione las rutas y los controles de seguridad. Si fallan los nombres privados, pruebe la dirección del servidor DNS configurado y compruebe que su ruta pase por la VPN. Si falla una sola plataforma, compare su protocolo compatible y su almacén de certificados con los requisitos oficiales.

Cuando cambia el grupo de direcciones de la puerta de enlace o el servidor DNS, el administrador crea una nueva versión del perfil, la prueba en cada plataforma de cliente y la implementa en el anillo piloto. La implementación general se realiza solo después de que funcionen el inicio de sesión, el establecimiento del túnel, el DNS privado y el acceso a las aplicaciones. El paquete anterior permanece disponible para la reversión durante el período de transición aprobado y después se retira para que los dispositivos nuevos no importen ajustes obsoletos.

### Comparar modelos de autenticación

| Método | Evidencia de identidad | Dependencia operativa principal | Evidencia de diagnóstico habitual |
| --- | --- | --- | --- |
| Microsoft Entra ID | Inicio de sesión del usuario con una configuración compatible del cliente | Inquilino, asignación de grupos y cliente VPN compatible | Registro de inicio de sesión y versión del perfil del cliente |
| RADIUS | Decisión de autenticación del servicio RADIUS central | Conectividad de la puerta de enlace y estado del servicio RADIUS | Evento de la puerta de enlace y entrada correspondiente en el registro RADIUS |
| Certificado | Certificado de cliente encadenado a la raíz de confianza configurada | Emisión, protección de la clave privada, renovación y revocación | Cadena del certificado, validez y almacén del cliente |

:::predict Los usuarios de Windows y macOS necesitan autenticación de Entra, mientras que los contratistas siguen usando RADIUS. El perfil de cliente generado es anterior a un cambio aprobado del grupo de direcciones y DNS. ¿Qué se debe corregir primero?
Confirme los requisitos previos de autenticación de la puerta de enlace y la compatibilidad de las plataformas cliente, vuelva a generar el perfil con el grupo de direcciones y la configuración DNS aprobados, y distribuya el paquete correcto a cada grupo de usuarios. Mantenga probada por separado la ruta RADIUS de los contratistas y conserve el alcance de acceso previsto.
:::
```oca-lab
{
  "id": "az700-connectivity-2b-client-auth-profile",
  "type": "branch",
  "title": "Publicar el perfil P2S correcto para cada grupo de usuarios",
  "start": "profile",
  "nodes": {
    "profile": {
      "prompt": "Una prueba piloto en Windows y macOS necesita autenticación de Entra, pero el paquete actual es anterior a un cambio aprobado del grupo de direcciones y DNS. ¿Qué debe hacer primero el equipo?",
      "choices": [
        {
          "label": "Edite el paquete antiguo en cada portátil y deje sin cambios el perfil de la puerta de enlace.",
          "verdict": "avoid",
          "outcome": "Las configuraciones de los clientes pueden diferir de la puerta de enlace y entre sí.",
          "explain": "El perfil debe coincidir con la configuración aprobada de la puerta de enlace. Un paquete generado de forma repetible proporciona a la prueba piloto rutas y configuración DNS coherentes."
        },
        {
          "label": "Verifique los requisitos previos de la puerta de enlace y los clientes; después, genere y pruebe un perfil nuevo de Entra con los valores aprobados del grupo de direcciones y DNS.",
          "verdict": "best",
          "outcome": "El paquete coincide con la configuración aprobada actual y con las plataformas cliente probadas.",
          "explain": "Un paquete de cliente obsoleto puede contener valores desactualizados del grupo de direcciones o DNS. Confirme la compatibilidad de la plataforma y publique un perfil nuevo antes de distribuirlo.",
          "next": "contractor"
        }
      ]
    },
    "contractor": {
      "prompt": "Los contratistas siguen usando RADIUS. ¿Cómo se debe gestionar su ruta de acceso durante la implementación de Entra?",
      "choices": [
        {
          "label": "Mantenga RADIUS como una ruta de autenticación documentada y probada por separado, con el alcance previsto para sus usuarios y su red.",
          "verdict": "best",
          "outcome": "La migración del personal puede avanzar sin ampliar ni interrumpir inadvertidamente el acceso de los contratistas.",
          "explain": "El escenario requiere dos grupos de autenticación. Valide cada ruta y deje explícito su alcance de acceso en vez de suponer que un perfil sirve para ambos."
        },
        {
          "label": "Cambie a los contratistas al perfil de Entra sin comprobar su preparación de identidad ni la compatibilidad de sus clientes.",
          "verdict": "avoid",
          "outcome": "Los contratistas podrían perder el acceso o recibir un perfil cuyos requisitos de autenticación no puedan cumplir.",
          "explain": "Antes de cambiar un perfil, se deben verificar el método de autenticación, la preparación de los usuarios y la compatibilidad de los clientes de cada grupo."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Usar un perfil para un modo de autenticación incorrecto.** Genere y distribuya el paquete asociado al túnel y al método de identidad configurados.
- **Suponer que iniciar sesión con una identidad concede amplio acceso a la red.** Aplique autorización de red y de aplicaciones después de la autenticación.
- **Ignorar la conectividad de RADIUS.** Una directiva de usuario correcta no sirve si la puerta de enlace no puede contactar con el servidor.
- **Compartir claves privadas de certificados.** Emita credenciales adecuadas para cada dispositivo y proteja su ciclo de vida.
- **Probar un solo sistema operativo.** Valide las versiones reales de los clientes, la importación de perfiles y los almacenes de certificados en cada plataforma compatible.
- **Confundir el estado de conexión con el éxito de DNS o de las aplicaciones.** Pruebe el resolver, el nombre privado, la ruta y el puerto de la aplicación como pasos separados.
:::

:::exam-lens Enfoque del examen
- Configure la autenticación de Entra ID, RADIUS o certificados solo con requisitos compatibles de túnel y cliente.
- Identifique la función de la configuración del inquilino, la asignación de usuarios, la conectividad de RADIUS y las raíces de certificados de confianza.
- Seleccione y distribuya el paquete de configuración de cliente correcto.
- Solucione por separado los problemas de inicio de sesión, establecimiento del túnel, rutas, DNS y acceso a las aplicaciones.
- Reconozca que los requisitos del sistema operativo y del software cliente afectan al diseño.
:::

## Resumen

- La selección del método de autenticación introduce dependencias distintas de identidad y disponibilidad.
- Entra ID P2S requiere la combinación documentada de configuración de puerta de enlace y cliente.
- RADIUS depende de la conectividad con el servidor, de ajustes coincidentes y de un servicio disponible.
- El acceso mediante certificados requiere raíces de confianza, claves privadas protegidas y gestión del ciclo de vida.
- Los perfiles de cliente deben coincidir con el túnel configurado y probarse en cada plataforma compatible.
- La solución de problemas debe avanzar desde la autenticación hasta las comprobaciones del túnel, la ruta, DNS y las aplicaciones.
