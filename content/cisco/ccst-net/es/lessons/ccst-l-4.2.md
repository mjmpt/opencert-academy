---
id: ccst-l-4.2
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-4.2
lang: es
title: Cableado a partir de un diagrama de red
summary: Utilice un diagrama de red proporcionado para conectar cables de conexión entre switches y routers en topologías pequeñas, incluida la
  alimentación y la disposición del bastidor.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://man7.org/linux/man-pages/man8/ip.8.html
  title: ip(8) Linux manual page
  checked: 2026-12-09
  expect:
  - network devices
  - routing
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
Un ingeniero desliza un diagrama de una página sobre el escritorio. Dos switches de acceso, un router, dos paneles de parcheo y una fila de puntos de pared etiquetados deben convertirse en una red pequeña funcional antes de que llegue el personal. Cada cable tiene un inicio y un fin con nombre. Las regletas de alimentación se colocan en el lado correcto del bastidor. Nada se improvisa. La lectura de diagramas convierte un enredo de cables azules en una secuencia: alimentación al final, parcheo de cobre por etiqueta, fibra por par etiquetado, conexiones de panel de parcheo según mapa de puertos. El examen llama a esto conectar los cables apropiados a partir de un diagrama de ingeniero, y la puntuación premia el orden y el etiquetado tanto como la rapidez.
:::

## Lo que necesita saber

### Lectura del diagrama antes de tocar un cable

Un diagrama de topología pequeña muestra dispositivos, interfaces, tipos de cable y extremos. Lea primero los nombres de los dispositivos, como SW1, SW2 y R1, luego las etiquetas de interfaz como Gi1/0/1 o la lista de interfaces WAN con nombre del router proporcionada por el ingeniero. Siga cada línea desde una caja de dispositivo hasta la siguiente y anote el medio en la línea: parcheo de cobre, par de fibra, consola o alimentación. Anote los puertos que deben quedar vacíos para crecimiento futuro. Anote los números de panel de parcheo y las etiquetas de puntos de pared. Un diagrama sin etiquetas de interfaz aún restringe el emparejamiento de dispositivo a dispositivo, y el ticket debe registrar los puertos elegidos.

La disposición física del bastidor sigue la lógica de flujo de aire y servicio. Los espacios de ventilación permanecen despejados. Los switches pesados van abajo donde los rieles y bandejas los soportan. Los paneles de parcheo se ubican cerca de los switches que alimentan para mantener cortos los cables. La distribución de fibra permanece separada de los cables de cobre cuando el espacio lo permite. La distribución eléctrica llega a regletas protegidas con holgura para bucles de servicio. Los organizadores de cables sujetan mazos sin aplastar el cierre de puertas. Fotografíe el frente terminado antes de cerrar puertas para que la próxima visita parta de evidencia en lugar de memoria.

La planificación eléctrica precede al cableado de datos. Confirme tensión, cantidad de tomas, capacidad de disyuntores y cobertura de sistema de alimentación ininterrumpida para los dispositivos de red de los que dependen teléfonos y puntos de acceso. Los switches PoE alimentan teléfonos y puntos de acceso mediante los cables de datos, de modo que esos cables transportan energía además de tráfico. Etiquete las regletas de alimentación y registre qué dispositivos comparten cada circuito. Un bastidor ordenado en un solo circuito sobrecargado falla en conjunto durante una falla que regletas etiquetadas habrían localizado en segundos.

### Conexión correcta de cobre, fibra y consola

Los cables de conexión de cobre unen puertos de switch con paneles de parcheo, paneles de parcheo mediante tendidos horizontales con puntos de pared, y puntos de pared con dispositivos. Los cables cortos etiquetados reducen el desorden y el riesgo de diafonía. Acomode los cables con bucles de servicio en lugar de dobleces cerrados. Mantenga los cables alejados de bordes metálicos afilados. Pruebe la velocidad de negociación de cada nuevo enlace tras conectarlo. Una luz de enlace sin la velocidad esperada sugiere límites de categoría, pares dañados o un cable fabricado para señalización antigua. Reemplace y vuelva a probar antes de escalar teorías de configuración.

El parcheo de fibra utiliza tipos de conector y modos coincidentes en ambos extremos, respeta la polaridad y mantiene tapas protectoras en los extremos sin usar. Los cables multimodo conectan ópticas multimodo. Los cables monomodo conectan ópticas monomodo. Mezclar modos y conectores introduce pérdidas. Los límites de radio de curvatura evitan que las microcurvaturas expulsen la señal fuera del vidrio. El trabajo de fibra se detiene en la limpieza, el asentamiento y la comprobación visual para el personal de nivel inicial. La medición de luz y el empalme corresponden a técnicos especializados en fibra con los instrumentos adecuados.

Los cables de consola proporcionan administración fuera de banda cuando falla el acceso por red. Un cable de consola etiquetado desde un portátil al puerto de consola del switch permite trabajos de recuperación sin perturbar los enlaces de producción. Los adaptadores seriales y los cables de consola USB son habituales en los maletines. Conserve un kit de consola probado dentro del armario del bastidor con un perfil de portátil funcional conocido. El diagrama puede omitir los cables de consola porque son temporales. Aun así, el plan debe indicar qué puerto pertenece a cada dispositivo para iniciar la recuperación en minutos.

### Topologías pequeñas y orden de verificación

Las topologías en estrella cuelgan cada dispositivo de acceso de un switch o pila central. Los diseños en estrella extendida conectan en cascada switches de acceso desde switches de distribución en sitios más grandes. Los patrones en anillo aparecen en cableado de pila y algunos diseños resilientes. Los patrones en malla aparecen entre dispositivos troncales donde múltiples rutas protegen el servicio. Leer la forma predice el alcance de la falla. Un switch central caído apaga toda la estrella. Un switch de acceso caído apaga un armario. Un cable de anillo de pila roto degrada la redundancia antes de interrumpir el servicio.

La verificación sigue el orden de encendido. Aplique energía primero a los dispositivos troncales, espere a que los indicadores de sistema completen el arranque, luego conecte los enlaces ascendentes, después los enlaces de acceso y por último los dispositivos finales. Confirme las luces de enlace frente al diagrama línea por línea. Confirme las velocidades negociadas en los enlaces hacia hosts. Solicite al ingeniero la salida de comandos show en los enlaces ascendentes cuando exista acceso de administración. Pruebe un dispositivo final por switch y un dispositivo final por grupo de puntos de pared. Registre los puertos reales usados junto a las etiquetas del diagrama para que la documentación envejezca bien.

La disciplina de cambios protege el próximo incidente. Etiquete ambos extremos de cada cable nuevo. Actualice el mapa de puertos. Embolse los cables retirados con notas en lugar de perder evidencia de fallas en una caja de piezas. Fotografíe el frente y la parte posterior del bastidor cuando corresponda. Anote puertos de reserva y cables de reserva. El diagrama deja de ser un artefacto de proyecto y se convierte en la memoria del sitio que el personal de soporte consulta años después cuando el instalador original ya no está.

## Cómo funciona en la práctica

Conecte el puerto 24 del switch SW1 al puerto 24 del panel de parcheo PP1 para el punto de pared W24, luego verifique el enlace y la velocidad negociada desde la PC de escritorio.

```
Líneas del diagrama
SW1 Gi1/0/24 a PP1 puerto 24
PP1 puerto 24 al punto de pared W24 mediante cableado horizontal fijo
W24 a la computadora de escritorio mediante un cable de interconexión corto

Sesión de verificación
ip link show
ping -c 4 192.168.20.1
```

El enlace en el switch más el enlace en la PC demuestran el asentamiento del cable y la continuidad del tendido. La velocidad negociada en el detalle de `ip link` o en los ajustes de la interfaz debe coincidir con el diseño para esa clase de PC. Un resultado de 100 Mbit/s donde se diseñó gigabit devuelve al técnico a revisar la categoría del cable y el estado de los pares. El ping a la puerta de enlace demuestra entonces las rutas de capa 2 y capa 3 a través del nuevo enlace. Diagrama, luces, velocidad, ping: cada veredicto habilita el siguiente paso.

| Elemento del diagrama | Significado en la práctica | Acción de cableado | Verificación |
| --- | --- | --- | --- |
| Caja de dispositivo con etiqueta de interfaz | Punto inicial o final nombrado | Parchee exactamente ese puerto | Luz de enlace en el puerto nombrado |
| Línea de cobre entre cajas | Ruta de parcheo Ethernet | Cable directo etiquetado | Comprobación de velocidad negociada |
| Línea de fibra con marcas de par | Enlace óptico | Cables de modo coincidente, polaridad mantenida | Estado del enlace, prueba experta si está apagado |
| Número de panel de parcheo | Cruce de cableado fijo | Cable corto según mapa de puertos | Prueba de enlace de punto de pared a PC |
| Etiqueta de regleta eléctrica | Alcance de alimentación y circuito | Carga según plan, etiquetar salida | Indicadores de arranque pasan |

:::predict El diagrama conecta SW1 Gi1/0/24 con PP1 puerto 24 y luego con el punto de pared W24, pero la PC del escritorio informa un enlace de 100 Mbit/s cuando se espera gigabit. ¿Qué evidencia debería comprobarse primero?
Confirma la categoría del cable de conexión y el estado de los pares; luego compara ambos extremos con el diagrama antes de investigar la configuración.
:::

:::warning Errores comunes
- Parchear por proximidad en lugar de seguir las etiquetas del diagrama.
- Doblar cables de fibra más allá de lo permitido por el radio de curvatura.
- Encender todo a la vez antes de verificar el arranque.
- Dejar cables antiguos conectados sin registro de su propósito.
- Olvidar los kits de consola hasta que se necesita acceso de administración.
:::

:::exam-lens Enfoque del examen
- Los diagramas nombran dispositivos, interfaces, medios y extremos.
- La disposición del bastidor protege flujo de aire, soporte y bucles de servicio.
- Los parcheos de cobre siguen mapas de puertos del panel. La fibra sigue modo y polaridad.
- El orden de encendido es núcleo primero, enlaces ascendentes segundo, acceso al final.
- Ambos extremos de cada cable llevan etiqueta.
:::

## Resumen

- La secuencia supera a la prisa en el trabajo de montaje físico.
- Las comprobaciones de enlace y velocidad habilitan pruebas de capas superiores.
- Las fotografías y mapas de puertos preservan la instalación.
- Los puertos y cables de reserva forman parte del diseño.
- El acceso de consola se planifica antes de necesitarlo.
