---
id: netp-l-1.5b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.5]
lang: es
title: "Conectores, transceptores y estándares de terminación"
summary: "Conectores de cobre y de fibra, transceptores de la familia SFP, estándares de cableado T568A y T568B, y estándares Ethernet por nombre."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group (IEEE)"
    checked: 2026-11-23
    expect: ["ethernet"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3 Standard for Ethernet (IEEE)"
    checked: 2026-11-23
    expect: ["ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["internet protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Nuevo enlace 10G no levanta por transceptores SFP incompatibles
A un técnico se le pide terminar 24 cables en un armario de cableado y pedir las ópticas para un nuevo conmutador. El panel de parcheo está etiquetado como T568B, las tomas de pared existentes están cableadas en T568A, y la lista de compra dice "SFP, SFP+, QSFP, LC, SC, MPO". El técnico debe saber qué estándar seguir, en qué se diferencia un cable directo de un cable cruzado, y qué conector y qué transceptor corresponden a cada enlace. Una mala elección no provoca un incendio, pero puede costar un día de diagnóstico.
:::

## Identificar conectores de cobre, fibra y transceptores SFP

### Conectores de cobre

| Conector | Se usa para | Notas |
|---|---|---|
| 8P8C ("RJ45") | Ethernet | Ocho conductores, cuatro pares |
| RJ11 | Teléfono analógico, DSL | Seis posiciones, normalmente se usan dos contactos para la línea |
| Tipo F | Televisión por cable coaxial y módem de cable | Se enrosca |
| BNC | Ethernet coaxial antiguo, vídeo, equipos de prueba | Cierre de bayoneta |
| DB-9 (RS-232) | Consola serie | A menudo se usa con un adaptador USB |
| USB-C, Micro-USB | Consola en dispositivos más nuevos | |

### Conectores de fibra

| Conector | Descripción | Uso típico |
|---|---|---|
| LC (Lucent) | Formato pequeño, cierre push-pull, clip dúplex | Conmutadores modernos y SFP |
| SC (Subscriber) | Cuadrado, push-pull | Paneles de parcheo, equipos antiguos, PON |
| ST (Straight Tip) | Redondo con bayoneta | Multimodo antiguo |
| MPO/MTP | 12 o 24 fibras en un solo férula rectangular | Ópticas paralelas de 40G y 100G, troncales de alta densidad |
| FC | Redondo roscado | Equipos de prueba, telecomunicaciones |

Los conectores tienen distintos tipos de pulido. **UPC** (contacto físico ultra) suele ser azul y **APC** (contacto físico angulado, ángulo de 8 grados) es verde. APC reduce la reflexión hacia atrás y se usa en televisión por cable y en redes ópticas pasivas. Nunca acoples un APC con un UPC.

### Transceptores

Un transceptor es un módulo intercambiable en caliente que convierte las señales eléctricas al medio. Los puertos del conmutador ofrecen la jaula y usted elige el módulo.

| Formato | Velocidad | Notas |
|---|---|---|
| SFP | 1 Gbps (hasta 4 Gbps) | Formato pequeño enchufable, LC dúplex |
| SFP+ | 10 Gbps | Mismo tamaño que SFP, electrónica distinta |
| SFP28 | 25 Gbps | |
| QSFP+ | 40 Gbps | Cuatro carriles de 10 Gbps, MPO o LC |
| QSFP28 | 100 Gbps | Cuatro carriles de 25 Gbps |
| QSFP-DD / OSFP | 400 Gbps | Ocho carriles |
| GBIC | 1 Gbps | Más antiguo y más grande que SFP |

Los nombres de módulo siguen la nomenclatura IEEE 802.3: `1000BASE-T` (cobre), `1000BASE-SX` (onda corta multimodo), `1000BASE-LX` (onda larga), `10GBASE-SR` (alcance corto multimodo), `10GBASE-LR` (alcance largo monomodo, 10 km) y `10GBASE-T` (par trenzado). El primer número es la velocidad, BASE indica señalización en banda base, y el sufijo describe el medio o el alcance.

### Estándares de cableado

Los estándares **TIA/EIA-568** definen el orden de los ocho hilos de un conector 8P8C. T568A y T568B solo se diferencian en que los pares 2 y 3 intercambian su posición.

| Pin | T568A | T568B |
|---|---|---|
| 1 | Blanco/verde | Blanco/naranja |
| 2 | Verde | Naranja |
| 3 | Blanco/naranja | Blanco/verde |
| 4 | Azul | Azul |
| 5 | Blanco/azul | Blanco/azul |
| 6 | Naranja | Verde |
| 7 | Blanco/marrón | Blanco/marrón |
| 8 | Marrón | Marrón |

- Un cable **directo** tiene el mismo estándar en ambos extremos. Conecta equipos distintos, como un PC con un conmutador.
- Un cable **cruzado** tiene T568A en un extremo y T568B en el otro. Hacía falta para equipos iguales (conmutador con conmutador) antes del auto MDI-X. Los puertos modernos detectan y corrigen el orden de los pares automáticamente, así que casi nunca hacen falta cables cruzados.
- Un cable **rollover** (de consola) invierte todos los pines y conecta el puerto serie de un PC con la consola de un equipo.
- Ethernet de 10/100 Mbps usa los pines 1, 2, 3 y 6. Gigabit y superiores usan los cuatro pares.

### Hardware de terminación

- **Panel de parcheo**: terminación fija para el cable horizontal, con latiguillos cortos hacia el conmutador.
- **Bloque 110** y **bloque 66**: bloques de conexión por inserción. Una **herramienta de inserción** asienta y corta cada conductor. El 110 se usa para datos y el 66 para voz antigua.
- **Toma keystone** y **placa de pared**: la terminación en el lado del usuario.
- **Punto de demarcación (demarc)**: donde termina la responsabilidad del proveedor y empieza la del cliente.
- **MDF** (marco principal de distribución) e **IDF** (marco de distribución intermedio): las salas de cableado principal y secundarias.

## Aplicar estándares de terminación T568A y T568B de forma uniforme

**Terminar un tramo.** Siga el mismo estándar en todo el edificio (T568B en este caso), porque mezclar estándares en un tramo genera un par dividido con mucha diafonía.

1. Pela unos 25 mm de cubierta y destrenza solo lo necesario (menos de 13 mm en Cat 6).
2. Coloque los pares en el orden T568B e inserte cada conductor en el bloque del panel de parcheo con la herramienta 110.
3. Termine la toma de pared de la misma forma y etiquete los dos extremos.
4. Pruebe con un certificador de cable o, como mínimo, con un probador de mapa de hilos. Un buen resultado muestra cada par de pines:

```
Wire map: 1-1 2-2 3-3 4-4 5-5 6-6 7-7 8-8   PASS
Length: 47 m    NEXT margin: 6.2 dB   PASS
```

Un par invertido mostraría `3-6, 6-3`, y un par dividido supera la prueba de continuidad pero falla la de diafonía (NEXT).

**Pedir las ópticas.** Para el nuevo conmutador:

| Enlace | Distancia | Fibra | Módulo |
|---|---|---|---|
| Conmutador a rack de servidores | 3 m | ninguna (DAC) | Cable DAC SFP+ |
| Conmutador a distribución | 60 m | OM4 | 10GBASE-SR SFP+, LC |
| Edificio a edificio | 600 m | OS2 | 10GBASE-LR SFP+, LC |
| Núcleo a núcleo | 40 km | OS2 | 10GBASE-ER o ZR |

Puede comprobar el módulo instalado desde el conmutador:

```
Switch# show inventory
NAME: "TenGigabitEthernet1/1/1", DESCR: "10GBASE-SR SFP+"
Switch# show interfaces status
Port      Name     Status      Vlan  Duplex  Speed  Type
Te1/1/1   uplink   connected   trunk full    10G    10GBase-SR
```

### Comparar conectores de un vistazo

| Necesidad | Elija |
|---|---|
| Fibra dúplex, alta densidad | LC |
| Uso sencillo de panel push-pull | SC |
| Fibra paralela de 40G o 100G | MPO/MTP |
| Eliminar la reflexión hacia atrás en PON o CATV | APC (verde) |

Guarde transceptores SFP/SFP+ de repuesto etiquetados por longitud de onda, alcance y tipo de fibra en cada armario.

:::predict ¿Por qué deben coincidir longitud de onda y tipo de fibra en ambos extremos de un enlace SFP?
Una óptica monomodo de 1310 nm no opera de forma fiable con una multimodo de 850 nm.
:::

:::warning Evitar mezclar T568A en un extremo y T568B en el panel sin intención
- **Mezclar T568A y T568B en un mismo cable.** El resultado es un cruzado y, si va dentro de una pared, una incompatibilidad con el panel.
- **Destrenzar demasiado.** Aumenta la diafonía. Mantenga los trenzados hasta el conector.
- **Usar módulos de terceros no compatibles.** Algunos conmutadores rechazan ópticas desconocidas. Compruebe la compatibilidad con el fabricante.
- **Acoplar conectores APC con UPC.** Daño y pérdida elevada.
- **No limpiar los extremos de fibra.** Una mota de polvo provoca pérdidas. Inspeccione y limpie antes de cada acoplamiento.
- **Suponer que un SFP+ encaja en jaulas SFP en ambos sentidos.** Un módulo SFP+ en una jaula SFP solo de 1 Gbps no levantará enlace a 10G.
:::

:::exam-lens Reconocer conectores, transceptores ópticos y distribuciones de pines
- Identifique conectores por imagen o descripción (LC, SC, ST, MPO, RJ11, 8P8C, tipo F, BNC).
- Asocie los formatos de transceptor con sus velocidades.
- Aplique correctamente T568A y T568B, y los cables directos y cruzados.
- Lea un nombre de estándar Ethernet (por ejemplo 10GBASE-LR) e infiere la velocidad y el medio.
- Nombre el hardware y las herramientas de terminación (herramienta de inserción, panel de parcheo, demarc).

Puntos clave:

- Los Ethernet 8P8C siguen T568A o T568B; con extremos iguales se obtiene un cable directo.
- LC y SC son los conectores de fibra dúplex habituales, y MPO transporta muchas fibras para 40G y 100G.
- SFP es 1G, SFP+ es 10G, SFP28 es 25G, QSFP+ es 40G y QSFP28 es 100G.
- Los nombres Ethernet como 10GBASE-SR indican velocidad, señalización y medio.
- Termine con un solo estándar, etiquete ambos extremos y pruebe con un probador de cable.
:::
