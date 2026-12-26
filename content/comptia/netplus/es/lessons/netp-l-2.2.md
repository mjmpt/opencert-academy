---
id: netp-l-2.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.2]
lang: es
title: "Tecnologías de conmutación: VLAN, troncales, spanning tree y ajustes de puerto"
summary: "Cómo los conmutadores reenvían tramas, cómo las VLAN y los troncales 802.1Q separan el tráfico, cómo spanning tree evita los bucles y qué ajustes de puerto (velocidad, dúplex, MTU, agregación de enlaces, PoE) importan en instalaciones reales."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/1/pages/802.1Q.html
    title: "IEEE 802.1Q Bridges and Bridged Networks (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["802.1q"]
  - url: https://www.ieee802.org/1/pages/802.1w.html
    title: "IEEE 802.1w Rapid Reconfiguration of Spanning Tree (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["spanning tree"]
  - url: https://csrc.nist.gov/glossary/term/vlan
    title: "VLAN (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["virtual local area network"]
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incompatibilidad de VLAN nativa activa bloqueo STP en nuevo troncal
El lunes por la mañana el equipo de red de un colegio recibe una incidencia: "Toda la segunda planta sin conexión, las luces del conmutador parpadean como locas". Durante el fin de semana, una profesora conectó un pequeño conmutador de sobremesa a dos tomas de pared "para tener más velocidad". Al mismo tiempo, el responsable de TI quiere separar los portátiles de los alumnos, los PC del personal y los teléfonos IP, de modo que un alumno no pueda llegar al servidor de archivos del personal, pero el edificio tiene un solo tendido de cable hacia cada aula. Los dos problemas son de conmutación: un bucle que spanning tree debería haber detenido, y la necesidad de VLAN y troncales.
:::

## Configurar VLAN, troncales 802.1Q, STP, LACP y seguridad de puerto

### Cómo reenvía tramas un conmutador

Un conmutador de capa 2 aprende qué **dirección MAC** está detrás de cada puerto leyendo la dirección de origen de cada trama y guardándola en su **tabla de direcciones MAC** (también llamada tabla CAM). Cuando llega una trama para un destino conocido, el conmutador la envía solo por ese puerto. Las tramas con destino desconocido y los **broadcasts**, como las peticiones ARP, se **inundan** por todos los puertos de la misma VLAN. Las entradas caducan tras unos minutos de silencio. Cada puerto del conmutador es su propio **dominio de colisión**; todos los puertos de una VLAN forman un único **dominio de broadcast**.

### VLAN

Una **LAN virtual** divide un conmutador físico (o un grupo de conmutadores) en dominios de broadcast separados. Los dispositivos de la VLAN 10 no pueden comunicarse con los de la VLAN 20 en capa 2; el tráfico entre ellos debe pasar por un router o un conmutador de capa 3, donde se puede filtrar. Los diseños habituales dan a la voz, los datos, los invitados, la gestión y las impresoras sus propias VLAN. Una **interfaz virtual conmutada (SVI)** es una interfaz virtual de un conmutador de capa 3 que actúa como puerta de enlace predeterminada de una VLAN.

### Puertos de acceso, troncales y 802.1Q

- Un **puerto de acceso** pertenece a una sola VLAN y transporta tramas sin etiquetar. Aquí se conectan los dispositivos finales.
- Un **puerto troncal** transporta varias VLAN entre conmutadores, o hacia un router, un punto de acceso o un hipervisor. **IEEE 802.1Q** añade a cada trama de la troncal una etiqueta de 4 bytes con un identificador de VLAN de 12 bits (de 1 a 4094 utilizables).
- La **VLAN nativa** es la única VLAN cuyas tramas cruzan la troncal sin etiquetar. Ambos extremos deben coincidir en ella. Cambiarla de la VLAN 1 a una VLAN sin usar y etiquetar todo es un paso habitual de endurecimiento.
- **VLAN de voz**: muchos conmutadores permiten que un puerto de acceso transporte datos sin etiquetar para el PC y voz etiquetada para un teléfono IP, de modo que un solo cable sirve para ambos.

### Spanning tree

Los enlaces redundantes entre conmutadores crean **bucles**. Las tramas Ethernet no tienen límite de saltos, así que un broadcast da vueltas sin fin, las tablas MAC oscilan y la red se colapsa (una **tormenta de broadcast**). El **Spanning Tree Protocol (STP, IEEE 802.1D)** lo evita: los conmutadores eligen un **puente raíz** (el de ID más bajo), cada conmutador escoge su mejor camino hacia la raíz (**puerto raíz**), cada segmento tiene un **puerto designado**, y los puertos restantes quedan **bloqueados**. Si falla un enlace activo, un puerto bloqueado toma el relevo. **Rapid Spanning Tree (RSTP, 802.1w)** converge en segundos en lugar de en 30 a 50 segundos; **MSTP (802.1s)** ejecuta árboles separados para grupos de VLAN. Los puertos de borde que dan a dispositivos finales se configuran como **PortFast** o puertos de borde para que se activen de inmediato, y **BPDU guard** apaga un puerto si aparece en él un conmutador.

### Ajustes de puerto que causan problemas

| Ajuste | Qué controla | Problema habitual |
|---|---|---|
| Velocidad y dúplex | 10/100/1000 Mbps y superiores, medio o completo dúplex | Un desajuste de dúplex causa colisiones tardías y transferencias lentas |
| MTU y tramas jumbo | Carga máxima de la trama (1500 bytes estándar, unos 9000 para jumbo) | Una MTU no coincidente descarta paquetes grandes, habitual en redes de almacenamiento |
| Agregación de enlaces (LACP, IEEE 802.1AX) | Agrupa varios enlaces en un único enlace lógico | Un lado agrupado y el otro no provoca bucles o descartes |
| Alimentación por Ethernet (802.3af, at, bt) | Alimentación para teléfonos, AP, cámaras | Se supera el presupuesto de potencia y los dispositivos se reinician |
| Seguridad de puerto | Limita las direcciones MAC por puerto | Un dispositivo legítimo queda bloqueado tras cambiar la base de un portátil |

```oca-lab
{
  "id": "netp-l-2-2-vlan-triage",
  "type": "branch",
  "title": "Diagnosticar un troncal VLAN roto entre dos switches",
  "prompt": "Los hosts de VLAN 20 no alcanzan su gateway predeterminado por el enlace troncal tras el traslado.",
  "trademark": "Laboratorio simulado en navegador alineado con los temas del examen CompTIA Network+ (N10-009). CompTIA y Network+ son marcas registradas de CompTIA, Inc. OpenCert Academy no está afiliada a CompTIA.",
  "start": "trunk",
  "nodes": {
    "trunk": {
      "prompt": "Los registros indican discrepancia de VLAN nativa y VLAN 20 ausente en el enlace. ¿Qué inspecciona primero?",
      "choices": [
        {
          "label": "Revisar listas de VLAN permitidas e IDs de VLAN nativa en ambos extremos 802.1Q",
          "next": "stp",
          "verdict": "best",
          "outcome": "Se identifican la VLAN nativa dispar y la poda de VLAN 20",
          "explain": "Ambos extremos deben coincidir en VLAN nativa y VLAN permitidas."
        },
        {
          "label": "Desactivar Spanning Tree globalmente en ambos switches",
          "verdict": "avoid",
          "outcome": "Los bucles de capa 2 pueden causar tormenta de broadcast",
          "explain": "Nunca desactive STP para diagnosticar troncales."
        }
      ]
    },
    "stp": {
      "prompt": "VLAN 20 ya está permitida y las nativas coinciden. ¿Qué confirma el funcionamiento correcto?",
      "choices": [
        {
          "label": "Verificar estado STP forwarding y direcciones MAC aprendidas en VLAN 20",
          "verdict": "best",
          "outcome": "El tráfico fluye sin bucles y los hosts llegan al gateway",
          "explain": "STP forwarding y aprendizaje MAC validan el troncal."
        },
        {
          "label": "Convertir ambos puertos troncales a acceso VLAN 1",
          "verdict": "avoid",
          "outcome": "Se rompe la segmentación y caen las demás VLAN",
          "explain": "Los uplinks multi-VLAN deben seguir como troncales 802.1Q."
        }
      ]
    }
  }
}
```

## Evitar bucles de conmutación e intercambios no autorizados de puertos de acceso

**Corregir el bucle.** El conmutador de escritorio conectaba dos puertos de pared, lo que creó un bucle a través del conmutador de planta. El spanning tree estaba deshabilitado en el conmutador de planta «para ahorrar tiempo durante el arranque». El equipo habilita RSTP en todos los conmutadores, establece el conmutador central como raíz y activa PortFast y BPDU Guard en los puertos de las aulas:

```
spanning-tree mode rapid-pvst
spanning-tree vlan 10,20,30 root primary
interface range GigabitEthernet1/0/1 - 44
 spanning-tree portfast
 spanning-tree bpduguard enable
```

Si alguien vuelve a conectar un conmutador, el puerto pasa al estado error-disabled en vez de dejar sin servicio a toda la planta.

**Separar el tráfico con VLAN.** El plan: VLAN 10 para el personal, VLAN 20 para los alumnos, VLAN 30 para voz y VLAN 99 para gestión. Los puertos de las aulas pasan a ser puertos de acceso con una VLAN de voz; el enlace ascendente pasa a ser un troncal:

```
vlan 10
 name STAFF
vlan 20
 name STUDENTS
vlan 30
 name VOICE
interface GigabitEthernet1/0/5
 switchport mode access
 switchport access vlan 20
 switchport voice vlan 30
interface GigabitEthernet1/0/48
 switchport mode trunk
 switchport trunk allowed vlan 10,20,30,99
 switchport trunk native vlan 999
```

El conmutador de capa 3 del núcleo tiene SVI para cada VLAN y una lista de acceso que impide que la VLAN 20 llegue a la subred del servidor de archivos del personal. El equipo verifica con `show vlan brief`, `show interfaces trunk` y `show spanning-tree`, y después prueba desde un portátil de alumno que el servidor de archivos ya no responde.

Apague puertos libres, cambie la VLAN nativa fuera de VLAN 1 y habilite BPDU Guard en puertos de acceso.

:::predict ¿Por qué Spanning Tree Protocol (STP) bloquea enlaces redundantes entre switches?
Sin STP, los enlaces redundantes de capa 2 crean tormentas de broadcast y bucles MAC; STP elige un puente raíz y bloquea bucles.
:::

:::warning Evitar dejar puertos de acceso sin usar activos en VLAN de producción
- **Desactivar spanning tree.** Parece inofensivo hasta que alguien crea un bucle. Mantenga RSTP activo y proteja los puertos de borde con BPDU guard.
- **Desajuste de la VLAN nativa.** Las tramas llegan a la VLAN equivocada y los conmutadores registran errores. Haga coincidir la VLAN nativa en ambos extremos.
- **Permitir todas las VLAN en cada troncal.** Los broadcasts y los riesgos viajan más lejos de lo necesario. Recorte las troncales a las VLAN en uso.
- **Esperar que las VLAN detengan el tráfico por sí solas entre subredes.** Un conmutador de capa 3 enruta entre SVI por defecto. Añada listas de acceso para bloquear lo que no debe pasar.
- **Fijar velocidad y dúplex en un solo lado.** El otro lado puede caer a semidúplex. Use autonegociación en ambos lados o fíjelos en los dos.
- **Superar el presupuesto de PoE.** Compruebe la potencia total del conmutador y la clase de cada dispositivo antes de añadir cámaras y puntos de acceso.
:::

:::exam-lens Diagnosticar etiquetado VLAN, poda de troncales, roles STP y LACP
- Explique el aprendizaje de MAC, la inundación, los dominios de broadcast y los dominios de colisión.
- Configure puertos de acceso, troncales, la VLAN nativa, las VLAN de voz y el etiquetado 802.1Q en un escenario.
- Explique los roles de spanning tree, los estados de puerto, RSTP y las funciones de protección como BPDU guard.
- Elija los ajustes de puerto: velocidad, dúplex, MTU, agregación de enlaces, PoE y seguridad de puerto.

Puntos clave:

- Los conmutadores aprenden direcciones MAC e inundan las tramas desconocidas y de broadcast dentro de una VLAN.
- Las VLAN separan los dominios de broadcast; las troncales transportan varias VLAN con etiquetas 802.1Q.
- Spanning tree bloquea las rutas redundantes para detener los bucles; RSTP converge con rapidez.
- Las funciones de puerto de borde (PortFast, BPDU guard) protegen los puertos de acceso.
- Los ajustes de velocidad, dúplex, MTU, agregación de enlaces y PoE deben coincidir con el dispositivo conectado.
:::
