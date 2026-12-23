---
id: netp-l-1.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.2]
lang: es
title: "Dispositivos y equipos de red"
summary: "Routers, switches, firewalls, puntos de acceso, balanceadores de carga, proxies y otros equipos, qué hace cada uno y dónde se ubica."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/firewall
    title: "Firewall (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["firewall"]
  - url: https://csrc.nist.gov/glossary/term/router
    title: "Router (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["router"]
  - url: https://csrc.nist.gov/glossary/term/switch
    title: "Switch (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["switch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Expansión de sucursal reemplaza hubs planos por switches gestionados y firewalls
Una empresa se muda a un nuevo piso con 60 escritorios, una sala de reuniones, un requisito de Wi-Fi para invitados y una pequeña aplicación web alojada en dos servidores. El técnico de redes recibe una cotización con un router, un switch de núcleo, cuatro switches de acceso, dos firewalls, puntos de acceso inalámbricos, un controlador y un balanceador de carga. El gerente de la oficina pregunta por qué hacen falta tantas cajas. El técnico tiene que explicar qué hace cada dispositivo, en qué capa trabaja y qué pasa si se omite.
:::

## Comparar routers, switches, firewalls, AP y balanceadores

### Switches

Un switch conecta dispositivos dentro de una misma red. Un switch de capa 2 aprende la dirección MAC de origen de cada trama que entra, la guarda en la **tabla de direcciones MAC** (también llamada tabla CAM) asociada al puerto, y reenvía las tramas siguientes solo al puerto donde está la MAC de destino. Los destinos desconocidos y los broadcast se inundan por todos los puertos de la VLAN. Cada puerto es su propio dominio de colisión, así que el Ethernet conmutado full-duplex moderno no tiene colisiones.

- **Los switches administrables** admiten VLAN, spanning tree, seguridad de puertos, SNMP y CLI remota. Los **no administrables** funcionan al conectarlos, sin configuración.
- **Los switches de capa 3 (multicapa)** también enrutan entre VLAN en hardware, usando interfaces virtuales de switch (SVI).
- **Los switches PoE** alimentan teléfonos, cámaras y puntos de acceso por el mismo par trenzado.
- **Acceso, distribución y núcleo** describen funciones: los switches de acceso atienden a los usuarios, la distribución los agrega, y el núcleo mueve el tráfico rápido entre bloques de distribución.

### Routers

Un router conecta redes IP distintas y reenvía paquetes según su tabla de enrutamiento (ver las lecciones de enrutamiento). Es la puerta de enlace predeterminada de los hosts que están detrás. Los routers de borde conectan un sitio con un ISP y normalmente hacen la traducción de direcciones de red (NAT). Los routers separan los dominios de broadcast: un broadcast no cruza un router.

### Firewalls

Un firewall permite o deniega tráfico según una política. Un filtro de paquetes **sin estado** evalúa cada paquete por separado usando origen, destino y puerto. Un firewall **con estado** lleva el registro de las conexiones y permite automáticamente el tráfico de retorno. Un firewall de **nueva generación (NGFW)** agrega conciencia de aplicaciones, identidad de usuario, prevención de intrusiones e inspección TLS. NIST describe un firewall como una pasarela que limita el acceso entre redes según la política de seguridad local. Los firewalls existen como equipos de hardware, máquinas virtuales, software en el host y servicios en la nube.

### Puntos de acceso inalámbricos y controladores

Un **punto de acceso (AP)** conecta los clientes Wi-Fi con la red cableada en la capa 2. Un **controlador de LAN inalámbrica (WLC)** configura de forma centralizada muchos APs ligeros, maneja el roaming y la administración de radiofrecuencia. Los APs **autónomos** se configuran uno por uno. Los APs administrados desde la nube se configuran desde un panel del fabricante en la nube. Los APs suelen alimentarse por PoE.

### Balanceadores de carga

Un balanceador de carga reparte las solicitudes de los clientes entre varios servidores, verifica su estado y saca de la rotación a los que fallan. Presenta a los clientes una sola dirección IP virtual (VIP). Los balanceadores de capa 4 deciden por IP y puerto; los de capa 7 pueden mirar encabezados HTTP, URL y cookies, y terminar TLS. Los algoritmos incluyen round robin, menos conexiones y distribución ponderada. La persistencia de sesión (sticky sessions) mantiene a un usuario en el mismo servidor.

### Proxies y proxies inversos

Un **proxy directo** se ubica entre los usuarios e Internet, puede hacer caché y filtrado, y oculta las direcciones internas. Un **proxy inverso** se ubica delante de los servidores, acepta las conexiones de los clientes en su nombre y ofrece caché, terminación TLS y protección. Los proxies trabajan en la capa 7.

### Detección y prevención de intrusiones

Un **IDS** inspecciona copias del tráfico y genera alertas. Un **IPS** se ubica en línea y puede descartar tráfico malicioso. La detección se hace por firma o por anomalía. Un sensor basado en red recibe el tráfico desde un puerto SPAN o un tap.

### Otros equipos

| Equipo | Función |
|---|---|
| Módem | Convierte entre el medio del proveedor (cable, DSL, ONT de fibra) y Ethernet |
| Repetidor / extensor | Regenera o retransmite una señal |
| Hub | Dispositivo de capa 1 obsoleto que repite a todos los puertos |
| Concentrador / pasarela VPN | Termina los túneles VPN de acceso remoto y de sitio a sitio |
| Almacenamiento de red (NAS, SAN) | Almacenamiento a nivel de archivo (NAS) o de bloque (SAN) en la red |
| Convertidor de medios | Une cobre y fibra |
| Teléfono VoIP, cámara, impresora | Equipos finales que necesitan direcciones, VLAN y PoE |

## Ubicar cada dispositivo en la capa empresarial adecuada

El nuevo piso puede construirse así:

```
Internet --- ISP modem --- [Firewall pair] --- [Core L3 switch] --- [Access switch x4] --- desks, APs
                                |                      |
                          DMZ: [Load balancer] ---- web server 1, web server 2
```

1. El **firewall** es la única conexión con el ISP y aplica la política. La VLAN 10 del personal puede navegar hacia afuera, la VLAN 30 de invitados solo puede llegar a Internet, y la DMZ solo acepta TCP 443 desde afuera.
2. El **switch core de capa 3** tiene la dirección de puerta de enlace de cada VLAN (SVI), así que el tráfico entre VLAN nunca necesita pasar por el firewall, salvo que la política lo exija.
3. Los **switches de acceso** con PoE alimentan los teléfonos de escritorio y los cuatro APs.
4. El **WLC o el panel en la nube** envía los mismos SSID a todos los APs.
5. El **balanceador de carga** le da a la aplicación web una sola VIP, `203.0.113.10`, y verifica `/health` en ambos servidores.

Unas pocas líneas de configuración con estilo Cisco muestran un switch de capa 3 enrutando entre dos VLAN. La sintaxis cambia según el fabricante, pero la idea es la misma.

```
interface vlan 10
 ip address 10.10.10.1 255.255.255.0
interface vlan 30
 ip address 10.10.30.1 255.255.255.0
ip routing
```

Para revisar cómo el switch ha aprendido los hosts usaría `show mac address-table`:

```
Vlan    Mac Address       Type        Ports
10      00aa.bb11.2233    DYNAMIC     Gi1/0/5
10      00aa.bb11.4455    DYNAMIC     Gi1/0/7
30      00aa.bb99.0001    DYNAMIC     Gi1/0/22
```

### Elegir el dispositivo

| Necesidad | Usar | Capa |
|---|---|---|
| Conectar muchos hosts en una red | Switch | 2 |
| Conectar redes distintas o el ISP | Router | 3 |
| Permitir o bloquear según política | Firewall | 3 a 7 |
| Cobertura Wi-Fi | Punto de acceso (con controlador) | 2 |
| Repartir carga y verificar estado | Balanceador de carga | 4 o 7 |
| Ocultar usuarios, hacer caché o filtrar la web | Proxy | 7 |
| Detectar o bloquear ataques | IDS o IPS | 3 a 7 |

Documente antes de comprar si el sitio requiere gestión fuera de banda, presupuesto PoE para AP y teléfonos, y fuentes redundantes.

:::predict ¿Qué dispositivo inspecciona cargas útiles de capa 7 y mantiene tablas de sesión con estado entre zonas?
Un firewall de nueva generación (NGFW) rastrea sesiones activas e inspecciona tráfico de aplicación.
:::

:::warning Evitar usar switches de capa 2 donde se requieren fronteras de enrutamiento
- **Usar un hub o un switch no administrable donde se necesitan VLAN.** Los switches no administrables no pueden etiquetar ni separar el tráfico.
- **Tratar el firewall como la única seguridad.** Segmenta también dentro de la red.
- **Poner un IDS donde no puede ver el tráfico.** Un IDS necesita un puerto espejo o un tap en la ruta que debe vigilar.
- **Puntos únicos de falla.** Un firewall, un switch de núcleo o un balanceador de carga deja todo el sitio caído. Despliegue pares.
- **Confundir proxy directo con proxy inverso.** El directo atiende a los clientes que salen; el inverso protege a los servidores que reciben conexiones.
- **Olvidar el presupuesto de PoE.** Un switch tiene un límite total de potencia. Cuente los vatios de teléfonos, cámaras y APs.
:::

:::exam-lens Asociar equipos y funciones a los requisitos del negocio
- Seleccione el equipo correcto para un requisito y nombre su capa OSI.
- Distingue firewalls sin estado, con estado y de nueva generación.
- Conoce la diferencia entre IDS (alerta) e IPS (bloquea), y entre proxy directo e inverso.
- Explique qué agrega un controlador a los puntos de acceso y qué agrega un switch de capa 3 a un switch de capa 2.
- Explique cómo un balanceador de carga mejora la disponibilidad.

Puntos clave:

- Los switches conectan hosts dentro de una red por dirección MAC; los routers conectan redes por dirección IP.
- Los firewalls aplican política, y los tipos con estado y de nueva generación siguen conexiones y aplicaciones.
- Los puntos de acceso extienden la LAN por radio, y los controladores administran muchos de ellos.
- Los balanceadores de carga reparten solicitudes y sacan los servidores que fallan mediante verificaciones de estado.
- Los proxies trabajan en la capa 7, y el IDS detecta mientras el IPS bloquea en línea.
:::
