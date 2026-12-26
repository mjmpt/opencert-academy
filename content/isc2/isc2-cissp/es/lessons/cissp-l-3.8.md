---
id: cissp-l-3.8
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.8
lang: es
title: Aplicar principios de seguridad al diseño de sitios e instalaciones
summary: Elegir y distribuir un emplazamiento con análisis de peligros, CPTED, zonas de seguridad, barreras por capas y la seguridad de las personas
  como prioridad, antes de construir un solo muro.
origin: ai-draft
sources:
- url: https://www.cisa.gov/topics/physical-security
  title: Physical Security (CISA)
  checked: 2026-11-25
  expect:
  - physical security
- url: https://csrc.nist.gov/glossary/term/defense_in_depth
  title: Defense-in-depth (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - defense-in-depth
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
Una aseguradora regional planea un nuevo centro de datos y un edificio de operaciones. El equipo de instalaciones preselecciona tres parcelas. La más barata está en una llanura de inundación, junto a una planta química, con un aparcamiento público que llega hasta el muro del edificio. La segunda está en un polígono industrial con una única carretera de acceso. La tercera cuesta más, pero está en un terreno más alto, cerca de dos subestaciones eléctricas y de dos rutas de fibra. El director financiero pide a la arquitecta de seguridad una recomendación de una página para el viernes: "¿Qué parcela, y qué debe incluir el diseño para que no paguemos dos veces por la seguridad?" La respuesta empieza mucho antes de las cerraduras y las cámaras. La elección del emplazamiento y el diseño de las instalaciones son las decisiones de seguridad física más baratas que toma una organización, porque todo lo que se añade después cuesta más y funciona peor.
:::

## Lo que necesita saber
### Por qué el diseño va primero

Los controles físicos incorporados a un emplazamiento, como la distancia, el terreno, los muros y la distribución de las salas, funcionan cada día sin personal, sin energía y sin software. Los controles añadidos después, como guardias y cámaras adicionales, cuestan dinero cada año y dependen de que las personas presten atención. Un buen diseño también abarata los controles posteriores: un edificio con una única entrada pública necesita un solo mostrador de recepción, no tres. El principio detrás de esta lección es la misma **defensa en profundidad** que se usa en toda la seguridad: varias capas independientes, de modo que el fallo de una capa no deje expuesto el activo.

### Factores de elección del emplazamiento

Un estudio del emplazamiento mira las amenazas y las dependencias, no solo el precio.

- **Peligros naturales**: zonas inundables, fallas sísmicas, riesgo de incendios forestales, tormentas severas, deslizamientos de tierra. Los mapas públicos de peligros y los datos de las aseguradoras ayudan aquí.
- **Peligros humanos e industriales**: vecinos que almacenan productos químicos o combustible, aeropuertos y rutas de vuelo, líneas ferroviarias que transportan mercancías peligrosas, zonas de alta criminalidad.
- **Acceso y respuesta**: distancia a los servicios de bomberos, policía y emergencias médicas; más de una carretera de acceso, para que un solo corte no aísle el emplazamiento.
- **Suministros**: electricidad de más de una subestación, suministro de agua y rutas de telecomunicaciones diversas que no compartan una misma zanja ni un mismo puente.
- **Visibilidad**: una instalación sensible suele beneficiarse de un perfil bajo. Nada de grandes carteles que anuncien "Centro de datos".
- **Distancia a otros emplazamientos**: un emplazamiento de recuperación debe estar lo bastante lejos para no compartir el mismo desastre regional, pero lo bastante cerca para las necesidades de personal y de replicación de datos.

### Prevención del delito mediante el diseño del entorno

**CPTED** usa el entorno físico para disuadir el delito, en lugar de depender solo de guardias o de la tecnología. Tiene cuatro ideas centrales:

- **Vigilancia natural**: visuales despejadas, buena iluminación y ventanas que dan a los caminos, para que quien se acerca se sienta observado.
- **Control natural de accesos**: senderos, jardinería, vallas y la forma del edificio guían a las personas hacia unas pocas entradas controladas y las alejan de las zonas sensibles.
- **Refuerzo territorial**: límites claros, señales, cambios en el pavimento y puertas indican dónde termina el espacio público y empieza el privado.
- **Mantenimiento**: los espacios bien cuidados transmiten que alguien se preocupa y vigila. Las luces rotas y los setos descuidados transmiten lo contrario.

El CPTED es barato cuando se aplica en la fase de diseño y caro de adaptar después. Además complementa los controles técnicos: una cámara funciona mejor cuando la zona que vigila está iluminada y el camino junto a ella es el único camino posible.

### Zonas y capas

Una instalación es más fácil de proteger cuando se divide en **zonas** de sensibilidad creciente, cada una con su propio control.

| Capa | Ejemplos de controles | Propósito |
|---|---|---|
| Perímetro | Vallas, puertas, bolardos, terraplenes, iluminación, cámaras | Disuadir y retrasar; definir el límite |
| Terrenos | Aparcamiento controlado, distancia entre el aparcamiento y el edificio, jardinería que no deje escondites | Mantener vehículos y merodeadores lejos de los muros |
| Exterior del edificio | Pocas entradas, puertas reforzadas, sin ventanas en planta baja cerca de las salas sensibles, control de acceso a la cubierta | Hacer la entrada lenta y visible |
| Recepción y vestíbulo | Registro de visitas, torniquetes, mostrador de guardia | Identificar a todos los que entran |
| Áreas de trabajo interiores | Zonas con tarjeta, escritorio limpio, despachos cerrados | Limitar el movimiento a lo necesario |
| Núcleo | Sala de servidores, cajas fuertes, salas de red sin muros exteriores | Proteger los activos más valiosos en lo más profundo |

Las salas más sensibles deben ir en el centro del edificio: sin muros exteriores, sin ventanas, sin falsos techos ni suelos elevados compartidos con zonas públicas, y con sus propios sistemas ambientales. Un intruso tiene entonces que atravesar varias capas, y cada una puede detectarlo y retrasarlo.

### Disuadir, detectar, retrasar, responder

La seguridad física suele describirse como una secuencia. **Disuadir** a los atacantes con controles visibles. **Detectarlos** con sensores, cámaras y personal de alerta. **Retrasarlos** con barreras durante el tiempo suficiente para que llegue la **respuesta**. Una comprobación de diseño es sencilla de enunciar: ¿el retraso de cada capa es mayor que el tiempo que necesita la respuesta? Si la fuerza de guardia necesita diez minutos para llegar, una puerta que retrasa a un intruso decidido solo dos minutos no basta por sí sola.

### La seguridad de las personas va primero

La vida humana siempre tiene prioridad sobre los activos. Los códigos de incendios y de edificación exigen salidas de emergencia, rutas de evacuación iluminadas y puertas que permitan salir en una emergencia. Eso crea una tensión clásica: una puerta que debe impedir la entrada de intrusos también debe permitir que el personal escape. La respuesta es el diseño, por ejemplo puertas cerradas desde fuera pero que siempre se abren desde dentro, con una alarma al usarse, y cerraduras eléctricas de **fallo a salvo (fail-safe)** en las puertas de salida que se liberan cuando se corta la energía. Las cerraduras de **fallo seguro (fail-secure)**, que permanecen cerradas sin energía, van en las puertas por las que nadie necesita escapar, como una jaula dentro de una sala de datos.

## Cómo funciona en la práctica

### Puntuar las tres parcelas

El arquitecto elabora una tabla sencilla de puntuación y la adjunta a la recomendación.

```text
Factor (peso)                    Parcela A (barata)  Parcela B (polígono)  Parcela C (terreno alto)
Inundación y peligro natural (3)        1                   3                      5
Vecinos industriales (2)                1                   3                      4
Accesos viarios y respuesta (2)         3                   2                      4
Diversidad de energía y fibra (3)       2                   2                      5
Perímetro y retranqueo (2)              1                   3                      4
Total ponderado (máx. 60)              19                  31                     54
```

La parcela C gana en riesgo aunque cueste más. La nota al director financiero explica que el aparcamiento de la parcela A pegado al muro exigiría muros resistentes a explosiones o guardias permanentes, y que su riesgo de inundación obligaría a elevar toda la sala de datos: ambas cosas cuestan más a lo largo de diez años que la diferencia de precio.

### Requisitos de diseño para la parcela elegida

La recomendación enumera las reglas de diseño que deben seguir los arquitectos:

1. Retranqueo de vehículos: sin aparcamiento a una distancia establecida del edificio, aplicado con bolardos y jardinería.
2. Una única entrada pública con personal; entrada de personal con lectores de tarjeta y torniquetes; entregas por un muelle separado con su propia zona de espera.
3. Sala de datos en el núcleo del edificio, sin muros exteriores, con su propia climatización y su propia zona de incendio.
4. Iluminación y cobertura de cámaras en cada acceso, sin esquinas ciegas cerca de las puertas.
5. Salidas de emergencia que se abren hacia fuera desde dentro, con alarma y de fallo a salvo ante un corte de energía.

### Asignar controles a las capas

| Requisito | Capa | Función |
|---|---|---|
| Bolardos y retranqueo | Terrenos | Retrasar vehículos |
| Iluminación y jardinería abierta | Terrenos | Disuadir y detectar |
| Torniquetes y tarjetas | Entrada del edificio | Detectar y retrasar |
| Sala de datos en el núcleo | Interior | Retrasar |
| Salidas de fallo a salvo con alarma | Edificio | Seguridad de las personas, detectar el uso indebido |

:::predict Evidencia: el terreno menos costoso está expuesto a inundaciones, junto a una planta química y cerca de un estacionamiento público; otro terreno tiene una sola vía de acceso. ¿Qué ubicación debe encabezar la recomendación?
Recomiende primero el terreno en una zona más elevada, sujeto a confirmar la exposición a peligros, el acceso, la respuesta ante emergencias y la resiliencia de los servicios públicos. El terreno más barato, expuesto a inundaciones y junto a una planta química, añade dependencias externas evitables. El terreno con una sola vía requiere una evaluación documentada del acceso y la continuidad. Compare los riesgos residuales y los costos del ciclo de vida; luego diseñe barreras por capas y demoras de respuesta alrededor del terreno elegido.
:::

:::warning Errores comunes
- **Elegir el emplazamiento solo por el precio.** Los peligros y la falta de diversidad de suministros cuestan más durante la vida del edificio que lo que ahorra el terreno.
- **Añadir seguridad después de construir.** Adaptar muros, retranqueos y la distribución de las salas es lento y caro; inclúyalo en el diseño.
- **Poner la sala de servidores contra un muro exterior o bajo una cubierta.** El agua, los vehículos y los intrusos la alcanzan con más facilidad.
- **Hacer que las salidas sean de fallo seguro.** Las puertas de salida deben dejar salir a las personas cuando se corta la energía; la seguridad de las personas gana.
- **Anunciar la instalación.** Los grandes carteles y los equipos visibles le dicen al atacante qué hay dentro.
- **Ignorar el tiempo de respuesta.** Las barreras que retrasan menos de lo que necesita la respuesta solo frenan un poco al intruso.
:::

:::exam-lens Enfoque del examen
- Explique cómo la elección del emplazamiento reduce el riesgo de las amenazas naturales, humanas y de suministros.
- Describa los principios de CPTED y da un ejemplo de cada uno.
- Aplique zonas por capas con los activos más sensibles en el núcleo.
- Relacione disuadir, detectar, retrasar y responder con las decisiones de diseño.
- Elija el cierre de fallo a salvo o de fallo seguro y explique por qué la seguridad de las personas va primero.
:::

## Resumen

- La elección del emplazamiento y la distribución son los controles físicos más baratos y duraderos.
- Evalúa peligros, vecinos, accesos, suministros, visibilidad y distancia a otros emplazamientos.
- El CPTED usa la vigilancia natural, el control natural de accesos, el refuerzo territorial y el mantenimiento.
- Organice la instalación en capas desde el perímetro hasta el núcleo, con las salas más sensibles en lo más profundo.
- El retraso de cada capa debe cubrir el tiempo que necesita la respuesta.
- La seguridad de las personas siempre va primero: las salidas de emergencia se abren en las emergencias y son de fallo a salvo.
