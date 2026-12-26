---
id: ccst-l-4.1
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-4.1
lang: es
title: Interpretación de las luces de estado de dispositivos Cisco
summary: Identifique los colores y patrones de las luces de estado en dispositivos Cisco y explique cuándo debe informarse cada indicación a un
  ingeniero.
origin: ai-draft
sources:
- url: https://man7.org/linux/man-pages/man8/ip.8.html
  title: ip(8) Linux manual page
  checked: 2026-12-09
  expect:
  - network devices
  - routing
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
Un ingeniero llama a un contacto en el sitio y hace una pregunta sencilla: describa las luces del switch sin abrir el armario. El contacto informa una luz verde, una luz ámbar parpadeando y un puerto apagado junto a una PC ocupada. En un minuto las posibilidades se reducen a un dispositivo sano con una falla de puerto, un dispositivo iniciando o una pila con fallas. Las luces de estado son el lenguaje del panel frontal del hardware de red. El personal de nivel inicial transmite evidencia útil hacia arriba solo cuando el color, el patrón y la temporalidad se describen con precisión. Los informes vagos desperdician la visita del ingeniero que unas luces precisas habrían enfocado.
:::

## Lo que necesita saber

### Indicadores de sistema, alimentación y pila

Los switches y routers Cisco utilizan diodos emisores de luz cuyo significado depende de la familia del modelo. Las etiquetas comunes en switches incluyen PWR para alimentación, SYS o SYSTEM para estado del sistema, MODE para selección de modo de puerto, STACK para pertenencia a la pila y MASTER para liderazgo de la pila. Una luz de sistema verde fija generalmente significa que el dispositivo superó la autoprueba de encendido y ejecuta su software operativo. El color ámbar durante el arranque es normal mientras se ejecutan las pruebas. Un ámbar sostenido, rojo en algunas familias o ninguna luz tras aplicar energía señala una falla que merece escalarse indicando la etiqueta exacta.

Las indicaciones de alimentación separan el hardware muerto de la configuración muerta. La ausencia de luz de alimentación significa revisar la toma, el enchufe, el asentamiento de la fuente y el disyuntor antes de tocar ajustes. Un indicador de alimentación encendido con un indicador de sistema apagado apunta al interior del dispositivo en el arranque o estado del hardware. Los modelos con fuentes redundantes iluminan cada fuente por separado. Las fuentes modulares solo pueden reasentarse por personal capacitado cuando el procedimiento del fabricante lo permite. Las fotografías de las etiquetas superan la memoria de colores en los tickets porque distintas familias de modelos reutilizan colores con significados diferentes.

Las luces de pila importan en instalaciones de switches apilados. Los miembros de la pila se encadenan mediante cables de apilamiento, eligen un maestro y actúan como un solo switch lógico. Un patrón de luz de pila que muestra un miembro aislado del anillo advierte sobre un cable de apilamiento roto o una unidad retirada. Cablear una pila como anillo físico preserva el servicio cuando falla un cable. El personal de soporte técnico nunca debe desconectar cables de apilamiento para ordenar un bastidor sin el registro de cambios que explique la topología.

### Indicadores de enlace y actividad de puertos

Las luces de puerto informan estado del enlace, actividad, velocidad, dúplex o entrega PoE según el botón de modo o el diseño del modelo. Verde fijo comúnmente significa un enlace activo. Verde parpadeante significa actividad de tráfico. Ámbar fijo en un puerto a menudo significa una falla como un estado deshabilitado por error, una negociación fallida o un puerto apagado administrativamente en algunos diseños. Ámbar parpadeante puede indicar que existe enlace con errores o un puerto en estado de aprendizaje o bloqueo de árbol de expansión en puertos de acceso. Sin luz en un puerto ocupado significa sin enlace físico, cable dañado, puerto deshabilitado o extremo remoto apagado.

Las indicaciones de velocidad varían. Algunos dispositivos encienden un diodo por puerto para enlace y actividad, otros codifican tasas de 10, 100, 1000 o superiores mediante color o patrón de parpadeo, y los modelos administrados exponen la velocidad mediante el botón MODE o la interfaz de administración. No memorice una imagen de fabricante como ley universal. Lea la leyenda impresa junto a las luces o en la documentación del modelo. Las preguntas del examen usan los patrones comunes: verde fijo enlace activo, verde parpadeante actividad, ámbar falla y apagado sin enlace. Las respuestas que inventan significados de color más allá de la leyenda pierden puntos.

Los indicadores PoE en puertos con entrega de energía muestran si un teléfono, cámara o punto de acceso recibe alimentación. Una luz PoE apagada junto a un teléfono muerto más una luz de enlace apagada concentra las comprobaciones en los pares del cable, el presupuesto PoE del switch y el estado de energía del puerto. Una luz PoE encendida sin enlace traslada la sospecha al cable del teléfono más allá de los primeros metros o al propio teléfono. La evidencia del panel frontal ordena la visita: alimentación, enlace, actividad y luego solicitudes de configuración al ingeniero remoto.

### Cómo informar las luces para que un ingeniero pueda actuar

Los informes de luces útiles nombran el dispositivo, la etiqueta, el color y el patrón con palabras: fijo, parpadeando lento, parpadeando rápido o apagado. Añada el tiempo. Si el ámbar estuvo presente al encender y desapareció en dos minutos como exige el arranque, o si persiste veinte minutos después. Añada contexto vecino: qué puertos cercanos lucen normales, si el dispositivo de escritorio detrás del puerto tiene energía y si el cable está bien asentado en ambos extremos. Una fotografía tomada de frente, con las etiquetas legibles, supera cualquier descripción verbal y debe figurar en el ticket.

Los límites de seguridad van antes que la curiosidad. Las luces de estado pueden leerse a través de rejillas y ventanas de puertas sin abrir equipos energizados. Nunca mire directamente al interior de puertos de fibra láser. Ventiladores dañados, olor a quemado, condensadores abultados y disparos repetidos de disyuntores detienen la visita y escalan de inmediato. Las tareas de nivel inicial incluyen observación e informe, no reparación a nivel de placa. La expresión del examen sobre actuar bajo instrucción de un ingeniero refleja ese límite: observe con precisión, transmita con exactitud y no cambie nada sin indicación.

La lógica de escenarios relaciona las luces con las capas. Luz de enlace encendida con actividad parpadeando y un usuario aún sin conexión desplaza la falla por encima de la capa física. Luz de enlace apagada en switch y dispositivo excluye ajustes IP hasta restaurar la ruta. Ámbar de sistema persistente tras completar el arranque escala el estado de hardware. Ámbar de puerto tras un comando de apagado de un ingeniero confirma estado administrativo y no daño de cable. Cada patrón responde una primera pregunta diferente, razón por la cual interpretar luces suma puntos en escenarios.

## Cómo funciona en la práctica

Un contacto en el sitio fotografía el panel frontal del switch. Los usuarios informan un escritorio caído. El ingeniero pide PWR, SYS y las etiquetas de los puertos afectados en ese orden.

```
Patrón de lectura del panel frontal
PWR verde fijo: hay alimentación
SYS verde fijo: arranque completo y sistema en buen estado
Puerto 12 verde fijo: enlace activo con la computadora de escritorio
Puerto 13 apagado: no hay enlace en el conmutador
La computadora de escritorio del puerto 13 no muestra el icono de cable
Acción: comprobar primero la conexión del cable de interconexión, luego la placa de pared y después el cableado interno
```

Alimentación más sistema en verde descartan el dispositivo en sí. El puerto 12 verde demuestra el funcionamiento del switch para un vecino. El puerto 13 apagado en ambos extremos localiza la falla en la ruta del puerto: cable de conexión, toma de pared, tendido horizontal o cruce en el panel de parcheo. Ningún comando IP puede reparar un enlace apagado. Sigue una prueba con cable de conexión de reemplazo. Si el enlace vuelve, el cable antiguo se embolsa y etiqueta. Si sigue apagado, se prueba el tendido y se revisa la configuración del puerto del switch con el ingeniero.

| Indicador | Significado común fijo | Significado común parpadeando | Primera respuesta |
| --- | --- | --- | --- |
| PWR | Alimentación presente | Varía según modelo | Revisar suministro si está apagado |
| SYS verde | Arranque superado, sano | Arranque en curso en algunos modelos | Esperar arranque si se encendió recién |
| Puerto verde | Enlace activo | Actividad de tráfico | Probar capas sobre la 1 si está sin red |
| Puerto ámbar | Falla o estado bloqueado | Errores o estado de aprendizaje | Informar etiqueta y patrón |
| Puerto apagado | Sin enlace | No aplica | Revisar cable y energía del par |

:::predict Los indicadores PWR y SYS del switch están encendidos en verde fijo, el puerto 12 parpadea en verde y la aplicación del usuario sigue agotando el tiempo de espera. ¿En qué debería centrarse la siguiente comprobación?
El puerto tiene enlace y actividad, así que registra el error de la aplicación y prueba la ruta por encima del enlace físico.
:::
```oca-lab
{
  "id": "ccst-41-light-review",
  "type": "branch",
  "title": "Lee los indicadores del switch",
  "start": "power",
  "nodes": {
    "power": {
      "prompt": "Después del arranque, PWR está verde, SYS está verde y un puerto de escritorio está apagado tanto en el switch como en la PC. ¿Qué debería informar primero la persona de contacto del sitio?",
      "choices": [
        {
          "label": "Informa la etiqueta del puerto y comprueba que el cable de conexión esté bien insertado en ambos extremos.",
          "verdict": "best",
          "outcome": "El dispositivo parece estar en buen estado y se ha aislado para revisar la ruta del enlace apagado.",
          "explain": "Un puerto apagado indica que no hay enlace. La etiqueta exacta y el estado del cable orientan la siguiente comprobación física.",
          "next": "timing"
        },
        {
          "label": "Cambia la dirección y la puerta de enlace de la PC.",
          "verdict": "avoid",
          "outcome": "El enlace sigue caído y el cambio de dirección añade variables que no vienen al caso.",
          "explain": "La configuración de direcciones no puede restablecer un enlace físico que está apagado en ambos extremos."
        }
      ]
    },
    "timing": {
      "prompt": "Un indicador SYS estaba ámbar durante el arranque y ahora está verde fijo. ¿Qué debería decir el ticket?",
      "choices": [
        {
          "label": "Informa de una falla del sistema persistente basándote únicamente en el color durante el arranque.",
          "verdict": "avoid",
          "outcome": "El informe describe un estado que ya no está presente.",
          "explain": "El estado actual en verde fijo y el momento en que ocurrió cambian la interpretación."
        },
        {
          "label": "Registra el estado ámbar durante el arranque y el estado verde actual, junto con el tiempo transcurrido.",
          "verdict": "best",
          "outcome": "Así, el ingeniero puede distinguir una transición normal de arranque de una indicación persistente.",
          "explain": "El color, la etiqueta, el patrón y el momento hacen que la observación sea útil en distintos modelos."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Informar un color sin la etiqueta junto a la luz.
- Suponer que el ámbar siempre significa falla durante los primeros minutos de arranque.
- Abrir equipos energizados para inspeccionar placas.
- Desconectar cables de apilamiento durante un ordenamiento estético.
- Perseguir ajustes IP mientras el puerto del switch no muestra enlace.
:::

:::exam-lens Enfoque del examen
- Verde fijo suele significar enlace o sistema saludable.
- Verde parpadeante suele significar actividad.
- Ámbar señala estados de falla, bloqueo o error según la leyenda del modelo.
- Puerto apagado significa sin enlace hasta demostrar lo contrario.
- Informe dispositivo, etiqueta, color, patrón y temporalidad.
:::

## Resumen

- Los paneles frontales comprimen la capa 1 y el estado de arranque en evidencia.
- Las fotografías preservan leyendas y patrones para los ingenieros.
- La evidencia de enlace apagado detiene especulaciones de capas superiores.
- Las luces de pila y PoE amplían la misma habilidad de lectura.
- La observación permanece dentro de los límites de seguridad.
