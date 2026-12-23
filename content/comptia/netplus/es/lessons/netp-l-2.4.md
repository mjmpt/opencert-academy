---
id: netp-l-2.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.4]
lang: es
title: "Instalaciones físicas: racks, cableado, energía y entorno"
summary: "Lo que importa al instalar equipos de red: salas MDF e IDF, unidades de rack y flujo de aire, paneles de parcheo y gestión de cables, energía (SAI, PDU, circuitos), monitorización ambiental, extinción de incendios y seguridad física."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/af/
    title: "IEEE 802.3af DTE Power via MDI (IEEE 802.3 WG)"
    checked: 2026-11-24
    expect: ["power"]
  - url: https://csrc.nist.gov/glossary/term/availability
    title: "Availability (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["availability"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls"
    checked: 2026-11-24
    expect: ["security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Armario IDF se sobrecalienta tras instalar switches PoE en rack cerrado
Un bufete de abogados en crecimiento ocupa una segunda planta. El plan dice "ponga los conmutadores en el armario de la limpieza". Durante el recorrido, el técnico de red encuentra que no hay refrigeración, una sola toma de pared compartida con una aspiradora, una tubería de agua que cruza el techo y una puerta sin cerradura. El año pasado la sala de servidores principal se sobrecalentó en agosto y fallaron dos conmutadores. El socio responsable pregunta qué necesita una instalación adecuada y cuánto costará. Esta lección cubre el lado físico de las redes, que causa más caídas que la mayoría de los errores de configuración.
:::

## Planificar flujo de aire, cableado, energía UPS y puesta a tierra

### Salas y distribución

- El **marco principal de distribución (MDF)** es la sala central donde suelen estar los circuitos de Internet, los conmutadores de núcleo, los cortafuegos y los servidores.
- Los **marcos de distribución intermedios (IDF)** son armarios de cableado más pequeños en cada planta o sección del edificio, conectados al MDF mediante cableado troncal (a menudo fibra).
- **Punto de demarcación (demarc)**: donde termina la responsabilidad del proveedor y empieza la suya. Sepa dónde está y etiquételo.
- El cobre horizontal que va desde el IDF hasta las tomas de pared está limitado a **100 metros** en Ethernet de par trenzado (enlace permanente de 90 m más los latiguillos), así que las plantas grandes necesitan más de un IDF.

### Racks

- La altura del equipo en rack se mide en **unidades de rack (U)**: 1U = 1,75 pulgadas (44,45 mm). Los racks habituales son de 42U.
- Los racks de **dos postes** albergan paneles de parcheo y conmutadores ligeros; los racks de **cuatro postes** y los armarios cerrados albergan servidores y equipos pesados.
- Planifique el **flujo de aire**: la mayoría de los equipos de red y servidores toman aire frío por delante y expulsan aire caliente por detrás. Organice las filas en disposición de **pasillo caliente / pasillo frío**, use paneles ciegos en los espacios vacíos y mantenga la dirección del flujo de los conmutadores (de delante a atrás o de atrás a delante) coherente con la sala.
- El equipo pesado va abajo; deja espacio para la gestión de cables y para crecer.

### Cableado y etiquetado

- Los **paneles de parcheo** terminan los cables horizontales en el rack; latiguillos cortos conectan los paneles con los conmutadores.
- Use **organizadores de cables** horizontales y verticales, mantenga separados la energía y los datos, respete el radio de curvatura (sobre todo en fibra) y evite las bridas tensas que aplastan los cables.
- **Etiquete** los dos extremos de cada cable y cada puerto, y mantenga la documentación (mapas de puertos, diagramas de rack) actualizada.
- Los códigos de construcción de muchos lugares exigen cable con clasificación plenum en los espacios de climatización.

### Energía

| Componente | Finalidad |
|---|---|
| Circuito dedicado | Evita que otras cargas disparen el interruptor del equipo de red |
| SAI (sistema de alimentación ininterrumpida, UPS) | Mantiene los equipos en marcha durante cortes breves y permite un apagado limpio en cortes largos; se dimensiona en VA/W y autonomía |
| PDU (unidad de distribución de energía) | Reparte la energía en el rack; las PDU gestionadas informan de la carga y pueden apagar tomas de forma remota |
| Fuentes de alimentación redundantes | Dos fuentes en PDU y circuitos separados sobreviven a un fallo |
| Generador | Cortes largos, con conmutador de transferencia automático |
| Presupuesto PoE | Potencia total que el conmutador puede entregar a teléfonos, APs y cámaras |

Calcule la carga: sume la potencia de todos los dispositivos, mantenga el SAI a una fracción segura de su capacidad y compruebe la autonomía con esa carga.

### Entorno

Monitorice la **temperatura** y la **humedad** con sensores que avisen. El exceso de calor acorta la vida del hardware; la humedad baja aumenta el riesgo de electricidad estática; la humedad alta provoca condensación. Mantenga las tuberías de agua alejadas o instale detección de fugas. Las salas necesitan una **extinción de incendios** adecuada para la electrónica (los sistemas de agente limpio son habituales en salas de servidores; los rociadores suelen exigirlos el código), además de detección de humo.

### Seguridad física

Cierre con llave salas y armarios, controle el acceso con tarjetas y registros, use cámaras cuando esté justificado y nunca deje puertos de red activos en zonas públicas. El acceso físico a un conmutador da a un atacante un puerto de consola y una forma de saltarse los controles de red.

### Documentación de la sala

Cada instalación necesita un pequeño conjunto de documentos guardados junto al rack y en la wiki de TI: un **alzado de rack** (qué hay en cada U), un **mapa de puertos** desde el panel de parcheo hasta la toma de pared, un **mapa de energía** (qué dispositivo está en qué PDU, SAI y circuito), y los datos de contacto y los identificadores de circuito del proveedor en el demarc. Cuando llaman a un técnico de noche, estos documentos deciden si la reparación lleva diez minutos o dos horas. Actualícelos como parte de cada cambio, no después.

## Auditar instalaciones físicas de refrigeración y capacidad eléctrica

La recomendación del técnico para la nueva planta:

1. **Sala**: convierta una pequeña oficina en un IDF en lugar del armario. Tendrá una puerta cerrable con acceso por tarjeta, un circuito dedicado de 20 A, una pequeña unidad de aire acondicionado split y un sensor de temperatura y humedad que envía correos a la bandeja de TI.
2. **Rack**: un armario cerrado de 24U con flujo de aire de delante a atrás, dos paneles de parcheo de 48 puertos, dos conmutadores PoE de 48 puertos, organizadores horizontales entre paneles y conmutadores, y paneles ciegos en el espacio sin uso.
3. **Troncal**: dos hilos de fibra multimodo OM4 hasta el MDF de la planta inferior (unos 40 m), con módulos SFP+ para enlaces ascendentes de 10 Gbps.
4. **Energía**: un SAI de rack line-interactive de 1500 VA. Cálculo de carga:

```
2 x PoE switch (base)          2 x 60 W  = 120 W
PoE devices: 20 phones x 6 W            = 120 W
             6 APs x 15 W               =  90 W
Patch panel lights, sensor               =  10 W
Total                                    ≈ 340 W
UPS 1500 VA / 1000 W -> about 34 % load; vendor chart gives about 25 minutes runtime
```

5. **Documentación**: diagrama de alzado del rack, mapa de puertos y etiquetas (`IDF2-PP1-24` en el panel, la misma en la toma de pared).

El socio aprueba la conversión de la oficina tras ver que el plan del armario habría repetido el fallo del verano pasado.

Calcule presupuestos PoE incluidos picos de arranque y verifique alimentaciones duales A/B.

:::predict ¿Por qué los racks se disponen frente a frente y espalda con espalda en pasillos fríos y calientes?
Alinear admisión y escape evita que el aire caliente recircule hacia las entradas de equipos vecinos.
:::

:::warning Evitar sobrecargar un solo circuito UPS con switches núcleo de doble fuente
- **Armarios sin refrigeración.** Los conmutadores y las baterías del SAI fallan pronto con el calor. Planifique la refrigeración desde el primer día.
- **Compartir circuitos con otras cargas.** Un hervidor o una aspiradora disparan el interruptor. Use un circuito dedicado.
- **Ignorar el límite de 100 m del cobre.** Los tramos largos causan errores que parecen problemas de software. Añada un IDF o use fibra.
- **Sin etiquetas.** Cada cambio se convierte en seguir cables a mano. Etiquete los dos extremos.
- **Direcciones de flujo de aire mezcladas.** Conmutadores de atrás a delante en un rack de delante a atrás envían aire caliente a la toma. Iguale el flujo.
- **Salas de red abiertas.** El acceso físico anula la mayoría de los controles lógicos de seguridad de red.
:::

:::exam-lens Verificar estándares físicos, flujo de aire, energía y etiquetado
- Explique MDF, IDF, demarc y la diferencia entre cableado troncal y horizontal.
- Planifique racks: unidades de rack, flujo de aire, pasillos caliente y frío, gestión de cables y etiquetado.
- Elija componentes de energía: circuitos dedicados, SAI, PDU, fuentes redundantes, generadores y presupuesto PoE.
- Explique los controles ambientales (temperatura, humedad, extinción de incendios) y la seguridad física.

Puntos clave:

- El MDF alberga el equipo de núcleo; los IDF dan servicio a las plantas mediante enlaces troncales.
- Los racks necesitan un flujo de aire planificado, gestión de cables y etiquetas.
- Los circuitos dedicados, los SAI, las PDU y las fuentes redundantes mantienen estable la energía.
- Monitorice la temperatura y la humedad, y use una extinción de incendios adecuada.
- Cierre con llave las salas de red; el acceso físico salta los controles lógicos.
:::
