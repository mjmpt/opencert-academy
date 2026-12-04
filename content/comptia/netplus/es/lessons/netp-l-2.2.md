---
id: netp-l-2.2
exam: netplus
lang: es
title: "Tecnologías de conmutación: VLAN, troncales, spanning tree y ajustes de puerto"
summary: "Cómo los conmutadores reenvían tramas, cómo las VLAN y los troncales 802.1Q separan el tráfico, cómo spanning tree evita los bucles y qué ajustes de puerto (velocidad, dúplex, MTU, agregación de enlaces, PoE) importan en instalaciones reales."
---

## Escenario

El lunes por la mañana el equipo de red de un colegio recibe una incidencia: "Toda la segunda planta sin conexión, las luces del conmutador parpadean como locas". Durante el fin de semana, una profesora conectó un pequeño conmutador de sobremesa a dos tomas de pared "para tener más velocidad". Al mismo tiempo, el responsable de TI quiere separar los portátiles de los alumnos, los PC del personal y los teléfonos IP, de modo que un alumno no pueda llegar al servidor de archivos del personal, pero el edificio tiene un solo tendido de cable hacia cada aula. Los dos problemas son de conmutación: un bucle que spanning tree debería haber detenido, y la necesidad de VLAN y troncales.

## Lo que necesita saber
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

## Cómo funciona en la práctica

**Resolver el bucle.** El conmutador de sobremesa conectó dos tomas de pared, lo que creó un bucle a través del conmutador de la planta. El conmutador de la planta tenía spanning tree desactivado "para ahorrar tiempo al arrancar". El equipo activa RSTP en todos los conmutadores, configura el conmutador de núcleo como raíz y activa PortFast y BPDU guard en los puertos de las aulas:

```
spanning-tree mode rapid-pvst
spanning-tree vlan 10,20,30 root primary
interface range GigabitEthernet1/0/1 - 44
 spanning-tree portfast
 spanning-tree bpduguard enable
```

Si alguien vuelve a conectar un conmutador, el puerto pasa a un estado de error deshabilitado en lugar de tumbar la planta.

**Separar el tráfico con VLAN.** El plan: VLAN 10 personal, VLAN 20 alumnos, VLAN 30 voz, VLAN 99 gestión. Los puertos de las aulas pasan a ser puertos de acceso con una VLAN de voz; el enlace ascendente pasa a ser troncal:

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

## Errores comunes

- **Desactivar spanning tree.** Parece inofensivo hasta que alguien crea un bucle. Mantenga RSTP activo y proteja los puertos de borde con BPDU guard.
- **Desajuste de la VLAN nativa.** Las tramas llegan a la VLAN equivocada y los conmutadores registran errores. Haga coincidir la VLAN nativa en ambos extremos.
- **Permitir todas las VLAN en cada troncal.** Los broadcasts y los riesgos viajan más lejos de lo necesario. Recorte las troncales a las VLAN en uso.
- **Esperar que las VLAN detengan el tráfico por sí solas entre subredes.** Un conmutador de capa 3 enruta entre SVI por defecto. Añada listas de acceso para bloquear lo que no debe pasar.
- **Fijar velocidad y dúplex en un solo lado.** El otro lado puede caer a semidúplex. Use autonegociación en ambos lados o fíjelos en los dos.
- **Superar el presupuesto de PoE.** Compruebe la potencia total del conmutador y la clase de cada dispositivo antes de añadir cámaras y puntos de acceso.

## Enfoque del examen

- Explique el aprendizaje de MAC, la inundación, los dominios de broadcast y los dominios de colisión.
- Configure puertos de acceso, troncales, la VLAN nativa, las VLAN de voz y el etiquetado 802.1Q en un escenario.
- Explique los roles de spanning tree, los estados de puerto, RSTP y las funciones de protección como BPDU guard.
- Elija los ajustes de puerto: velocidad, dúplex, MTU, agregación de enlaces, PoE y seguridad de puerto.

## Resumen

- Los conmutadores aprenden direcciones MAC e inundan las tramas desconocidas y de broadcast dentro de una VLAN.
- Las VLAN separan los dominios de broadcast; las troncales transportan varias VLAN con etiquetas 802.1Q.
- Spanning tree bloquea las rutas redundantes para detener los bucles; RSTP converge con rapidez.
- Las funciones de puerto de borde (PortFast, BPDU guard) protegen los puertos de acceso.
- Los ajustes de velocidad, dúplex, MTU, agregación de enlaces y PoE deben coincidir con el dispositivo conectado.
