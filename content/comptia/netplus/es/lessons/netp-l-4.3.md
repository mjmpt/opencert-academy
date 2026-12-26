---
id: netp-l-4.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-4.3]
lang: es
title: "Funciones de seguridad de red y técnicas de defensa"
summary: "Cómo aplicar las defensas de red: endurecimiento de dispositivos, listas de control de acceso y reglas de cortafuegos, NAC y 802.1X, seguridad de puerto, subredes filtradas, IDS e IPS, filtrado de contenidos, seguridad VPN e inalámbrica, y gestión segura."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/hardening
    title: "Hardening (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["hardening"]
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy"
    checked: 2026-11-24
    expect: ["firewall"]
  - url: https://csrc.nist.gov/glossary/term/network_access_control
    title: "Network access control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["network access control"]
  - url: https://www.ieee802.org/1/pages/802.1x-2010.html
    title: "IEEE 802.1X Port-Based Network Access Control (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["port-based network access control"]
  - url: https://csrc.nist.gov/pubs/sp/800/94/final
    title: "NIST SP 800-94, Guide to Intrusion Detection and Prevention Systems"
    checked: 2026-11-24
    expect: ["intrusion detection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief El orden de reglas ACL bloquea HTTPS antes de la línea de permiso
Un grupo de consultas médicas con cuatro clínicas ha pasado una evaluación de riesgos con una lista de hallazgos: los conmutadores siguen usando contraseñas por defecto y ejecutan servicios que no se usan, cualquier dispositivo conectado a una toma de pared obtiene acceso a la red, el servidor del portal público de pacientes está en la red interna, no hay detección de intrusiones y el personal puede navegar por cualquier sitio. El proveedor de TI debe convertir estos hallazgos en defensas concretas sin interrumpir las clínicas.
:::

## Aplicar firewalls, ACL, IDS/IPS, NAC, VPN y honeypots

### Endurecimiento de dispositivos

- Cambie las **credenciales por defecto**, use cuentas individuales con AAA centralizado (RADIUS o TACACS+) y exija contraseñas fuertes y MFA cuando el dispositivo lo admita.
- **Deshabilite los servicios y puertos que no se usan**: Telnet, la gestión por HTTP, los protocolos sin uso; apague los puertos de conmutador sin uso y colóquelos en una VLAN sin uso.
- **Parchee el firmware** y siga los avisos de seguridad de los fabricantes.
- Use **protocolos seguros**: SSH, HTTPS, SNMPv3, SFTP.
- Configure un **aviso de inicio de sesión**, tiempos de espera de sesión y registro en un servidor central.
- Mantenga una **configuración base endurecida** y compare los dispositivos con ella.

### Listas de control de acceso y reglas de cortafuegos

Una **ACL** es una lista ordenada de sentencias de permiso y de denegación aplicada a una interfaz o a una VLAN. Las reglas se evalúan de arriba abajo, gana la primera coincidencia, y una **denegación implícita** al final descarta todo lo que no esté permitido. Los cortafuegos añaden **inspección con estado** (siguen las conexiones y permiten las respuestas automáticamente), reconocimiento de aplicaciones en los **cortafuegos de nueva generación (NGFW)**, identidad de usuario e inteligencia de amenazas. Escriba las reglas de lo específico a lo general, documente el propósito de cada regla y revise las reglas con regularidad.

### Control de acceso a la red

**NAC** comprueba los dispositivos y los usuarios antes de dar acceso a la red:

- Control de acceso basado en puertos **IEEE 802.1X**: el **suplicante** (dispositivo) se autentica ante el **autenticador** (conmutador o AP), que pasa las credenciales a un **servidor de autenticación** (RADIUS). Hasta que la autenticación tiene éxito, el puerto solo deja pasar el tráfico de autenticación.
- **Omisión de autenticación MAC (MAB)** para dispositivos que no pueden usar 802.1X (impresoras, algunos dispositivos médicos), con cuidado porque las direcciones MAC pueden falsificarse.
- La **evaluación de postura** comprueba el nivel de parches, el antivirus y el cifrado, y puede colocar los dispositivos no conformes en una VLAN de cuarentena.
- La **seguridad de puerto** limita cuántas MAC y cuáles pueden usar un puerto.

### Zonas y subredes filtradas

Una **subred filtrada** (históricamente llamada DMZ) aloja los servicios que deben ser accesibles desde Internet, como un portal web o una pasarela de correo, entre el exterior y la red interna. Las reglas del cortafuegos permiten que Internet llegue solo a esos servicios, y que la subred filtrada llegue a la red interna solo para necesidades concretas. La **segmentación** y la **microsegmentación** aplican la misma idea dentro de la red.

### Detección y prevención

- Un **IDS** (sistema de detección de intrusiones) observa el tráfico y avisa; un **IPS** (sistema de prevención de intrusiones) se sitúa en línea y puede bloquear. Los métodos de detección son **basados en firmas** (patrones conocidos) y **basados en anomalías** (comportamiento inusual). Pueden ser de red (NIDS/NIPS) o de host (HIDS/HIPS).
- Los **honeypots** detectan a los atacantes que sondean lugares a los que ningún usuario legítimo va.

### Filtrado de contenidos y otros controles

- El **filtrado por URL y DNS** bloquea las categorías maliciosas e inapropiadas.
- Las **pasarelas de seguridad de correo** filtran el phishing y el malware.
- La **prevención de pérdida de datos (DLP)** detecta datos sensibles que salen de la red.
- El **geovallado** restringe el acceso según la ubicación.

### Seguridad inalámbrica y VPN

WPA3 o WPA2-Enterprise con 802.1X, aislamiento de invitados, detección de APs no autorizados; VPN con cifrado fuerte y MFA (véase la lección de acceso remoto).

| Hallazgo | Control |
|---|---|
| Contraseñas por defecto, servicios sin uso | Base de endurecimiento, AAA, deshabilitar servicios |
| Cualquier dispositivo obtiene acceso | 802.1X con MAB para las excepciones, comprobaciones de postura |
| Servidor público en la red interna | Subred filtrada con reglas de cortafuegos estrictas |
| Sin detección | IDS/IPS y registro centralizado |
| Navegación sin restricciones | Filtrado DNS o por URL |

### Revisión de reglas y mínimo privilegio

Las bases de reglas de los cortafuegos crecen con los años. Revise las bases de reglas al menos una vez al año: elimine las reglas sin coincidencias, sustituya las reglas amplias (cualquier origen, cualquier puerto) por otras específicas, compruebe que cada regla tiene un responsable y una referencia de ticket, y confirme que el registro está activado para el tráfico denegado. Aplique también el mínimo privilegio al acceso de gestión: los ingenieros reciben el rol mínimo que necesitan en cada clase de dispositivo.

```oca-lab
{
  "id": "netp-l-4-3-acl-first-match",
  "type": "policy",
  "evaluation": "first-match",
  "title": "Corregir sombreado first-match de ACL en la DMZ",
  "prompt": "Asegure que internet alcance HTTPS (TCP 443) en dmz/web mientras SSH (TCP 22) y BD (TCP 5432) quedan bloqueados.",
  "trademark": "Laboratorio simulado en navegador alineado con los temas del examen CompTIA Network+ (N10-009). CompTIA y Network+ son marcas registradas de CompTIA, Inc. OpenCert Academy no está afiliada a CompTIA.",
  "rules": [
    {
      "id": "deny-all-shadow",
      "effect": "DENY",
      "subject": "internet",
      "action": "*",
      "resource": "dmz/web",
      "enabled": true
    },
    {
      "id": "allow-web-https",
      "effect": "ALLOW",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "dmz/web",
      "enabled": true
    },
    {
      "id": "deny-ssh-dmz",
      "effect": "DENY",
      "subject": "internet",
      "action": "tcp:22",
      "resource": "dmz/web",
      "enabled": true
    },
    {
      "id": "deny-db-direct",
      "effect": "DENY",
      "subject": "internet",
      "action": "tcp:5432",
      "resource": "internal/db",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Usuario de internet accede a HTTPS en dmz/web",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "dmz/web",
      "expect": "ALLOW",
      "explain": "Desactive deny-all-shadow encima de allow-web-https."
    },
    {
      "label": "Usuario de internet intenta SSH en dmz/web",
      "subject": "internet",
      "action": "tcp:22",
      "resource": "dmz/web",
      "expect": "DENY",
      "explain": "SSH desde internet sigue bloqueado por deny-ssh-dmz."
    },
    {
      "label": "Usuario de internet intenta PostgreSQL en internal/db",
      "subject": "internet",
      "action": "tcp:5432",
      "resource": "internal/db",
      "expect": "DENY",
      "explain": "El acceso directo a BD sigue bloqueado por deny-db-direct."
    }
  ]
}
```

## Evaluar reglas de primera coincidencia y la ubicación de la denegación explícita

Implementación del proveedor, clínica por clínica:

1. **Endurecimiento**: nueva configuración base para switches y cortafuegos; se eliminan las cuentas de administrador locales, salvo una cuenta de emergencia guardada en una bóveda; TACACS+ para el personal de ingeniería; solo SSH; SNMPv3; los puertos sin uso se desactivan y se trasladan a la VLAN 999.
2. **802.1X en los puertos de pared** con RADIUS, en **modo de supervisión** durante dos semanas para ver qué dispositivos fallan y después aplicar la autenticación. Los dispositivos médicos que no admiten 802.1X usan MAB con perfilado y se asignan a una VLAN restringida.

```
aaa new-model
aaa authentication dot1x default group radius
dot1x system-auth-control
interface range GigabitEthernet1/0/1 - 40
 switchport mode access
 authentication port-control auto
 mab
 dot1x pae authenticator
```

3. **Subred filtrada**: el portal de pacientes se traslada a una zona separada del cortafuegos. Reglas:

```
Allow  INTERNET -> PORTAL     TCP 443
Allow  PORTAL   -> APP-DB     TCP 5432 (solo un host de base de datos)
Deny   PORTAL   -> INTERNAL   any (log)
Deny   INTERNET -> INTERNAL   any (log)
```

4. **IPS** activado en el NGFW para el tráfico de entrada y salida del portal, con las alertas enviadas al SIEM.
5. **Filtrado DNS** para todas las clínicas, que bloquea malware, phishing y categorías para adultos, con un proceso de solicitud para las excepciones.

La evaluación de seguimiento cierra los cinco hallazgos.

Ordene siempre las entradas ACL de lo más específico a lo más general y pruebe desde un cliente aislado.

:::predict En una ACL de arriba abajo, ¿qué ocurre si un `DENY ANY` amplio aparece antes de `PERMIT HTTPS`?
Como la ACL se detiene en la primera coincidencia, el DENY descarta todo el tráfico antes de evaluar el PERMIT.
:::

:::warning Evitar colocar reglas deny amplias antes de excepciones allow específicas
- **Aplicar 802.1X el primer día.** Las impresoras y los dispositivos médicos pierden el acceso. Empiece en modo de monitorización y cree excepciones.
- **ACL con la denegación por encima de los permisos.** Gana la primera coincidencia, así que el tráfico se bloquea de forma inesperada. Ordene las reglas con cuidado.
- **Reglas temporales "any any".** Se vuelven permanentes. Use reglas específicas con caducidad y revisión.
- **Hosts de la subred filtrada con acceso amplio hacia dentro.** Un portal comprometido llega a todo. Permita solo los flujos necesarios.
- **IPS en modo de bloqueo sin ajustar.** Los falsos positivos bloquean los sistemas de la clínica. Ajuste primero en modo de detección.
- **Endurecer una vez y no volver a hacerlo.** Los dispositivos derivan. Compárelos con la base de forma continua.
- **Confiar demasiado en la omisión de autenticación MAC.** Las direcciones MAC son fáciles de copiar. Ponga los dispositivos MAB en VLAN restringidas con solo el acceso que necesitan, y use el perfilado de dispositivos para detectar un portátil que se hace pasar por una impresora.
:::

:::exam-lens Ordenar reglas ACL correctamente y elegir defensa en capas
- Aplique el endurecimiento de dispositivos: credenciales, servicios, parcheo, protocolos seguros.
- Lea y ordena las reglas de ACL y de cortafuegos, incluida la denegación implícita.
- Explique NAC, los roles de 802.1X, MAB, las comprobaciones de postura y la seguridad de puerto.
- Diseñe subredes filtradas y segmentación.
- Elija IDS o IPS, detección por firma o por anomalía, y filtrado de contenidos.

Puntos clave:

- Los dispositivos endurecidos no tienen valores por defecto, no ejecutan servicios innecesarios y solo usan protocolos seguros.
- Las ACL y los cortafuegos filtran el tráfico en orden con una denegación implícita.
- 802.1X y NAC deciden qué dispositivos y usuarios obtienen acceso.
- Las subredes filtradas aíslan los servicios públicos de las redes internas.
- IDS, IPS y el filtrado de contenidos detectan y bloquean las amenazas.
:::
