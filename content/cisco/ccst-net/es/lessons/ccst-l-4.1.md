---
id: ccst-l-4.1
exam: ccst-net
lang: es
title: "Interpretación de las luces de estado de dispositivos Cisco"
summary: "Identifique los colores y patrones de las luces de estado en dispositivos Cisco y explique cuándo debe informarse cada indicación a un ingeniero."
---

## Escenario

Un ingeniero llama a un contacto en el sitio y hace una pregunta sencilla: describa las luces del switch sin abrir el armario. El contacto informa una luz verde, una luz ámbar parpadeando y un puerto apagado junto a una PC ocupada. En un minuto las posibilidades se reducen a un dispositivo sano con una falla de puerto, un dispositivo iniciando o una pila con fallas. Las luces de estado son el lenguaje del panel frontal del hardware de red. El personal de nivel inicial transmite evidencia útil hacia arriba solo cuando el color, el patrón y la temporalidad se describen con precisión. Los informes vagos desperdician la visita del ingeniero que unas luces precisas habrían enfocado.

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
Front panel reading pattern
PWR steady green: supply feed present
SYS steady green: boot completed, system healthy
Port 12 steady green: link up to desk PC
Port 13 dark: no link at switch
Port 13 desk PC shows no cable icon
Action: check patch cord seating, then wall plate, then in wall run
```

Alimentación más sistema en verde descartan el dispositivo en sí. El puerto 12 verde demuestra el funcionamiento del switch para un vecino. El puerto 13 apagado en ambos extremos localiza la falla en la ruta del puerto: cable de conexión, toma de pared, tendido horizontal o cruce en el panel de parcheo. Ningún comando IP puede reparar un enlace apagado. Sigue una prueba con cable de conexión de reemplazo. Si el enlace vuelve, el cable antiguo se embolsa y etiqueta. Si sigue apagado, se prueba el tendido y se revisa la configuración del puerto del switch con el ingeniero.

| Indicador | Significado común fijo | Significado común parpadeando | Primera respuesta |
| --- | --- | --- | --- |
| PWR | Alimentación presente | Varía según modelo | Revisar suministro si está apagado |
| SYS verde | Arranque superado, sano | Arranque en curso en algunos modelos | Esperar arranque si se encendió recién |
| Puerto verde | Enlace activo | Actividad de tráfico | Probar capas sobre la 1 si está sin red |
| Puerto ámbar | Falla o estado bloqueado | Errores o estado de aprendizaje | Informar etiqueta y patrón |
| Puerto apagado | Sin enlace | No aplica | Revisar cable y energía del par |

## Errores comunes

- Informar un color sin la etiqueta junto a la luz.
- Suponer que el ámbar siempre significa falla durante los primeros minutos de arranque.
- Abrir equipos energizados para inspeccionar placas.
- Desconectar cables de apilamiento durante un ordenamiento estético.
- Perseguir ajustes IP mientras el puerto del switch no muestra enlace.

## Enfoque del examen

- Verde fijo suele significar enlace o sistema saludable.
- Verde parpadeante suele significar actividad.
- Ámbar señala estados de falla, bloqueo o error según la leyenda del modelo.
- Puerto apagado significa sin enlace hasta demostrar lo contrario.
- Informe dispositivo, etiqueta, color, patrón y temporalidad.

## Resumen

- Los paneles frontales comprimen la capa 1 y el estado de arranque en evidencia.
- Las fotografías preservan leyendas y patrones para los ingenieros.
- La evidencia de enlace apagado detiene especulaciones de capas superiores.
- Las luces de pila y PoE amplían la misma habilidad de lectura.
- La observación permanece dentro de los límites de seguridad.
