---
id: ccst-l-3.1
exam: ccst-net
lang: es
title: "Cables y conectores de LAN"
summary: "Identifique el cableado de fibra, par trenzado de cobre y coaxial, además de los tipos de conectores RJ-45, RJ-11 y de fibra comunes utilizados en redes de área local."
---

## Escenario

Una remodelación en un aula deja una caja con cables variados sobre el escritorio. Algunos extremos encajan en puertos de portátiles con ocho contactos de resorte. Otros conectores más delgados solo encajan en las antiguas tomas telefónicas de pared. Algunos cables gruesos con collares tipo bayoneta se encuentran junto a cables de conexión de fibra amarillos con pequeños conectores cuadrados en las puntas. Los estudiantes deben clasificar a simple vista el cableado Ethernet de cobre, el cableado telefónico, el cableado coaxial de televisión y la fibra antes de iniciar cualquier resolución de problemas. La identificación de cables es una habilidad física. El cable equivocado en la mano adecuada crea fallas que lucen exactamente como fallas de red, desde un enlace caído hasta tráfico unidireccional.

## Lo que necesita saber

### Par trenzado de cobre y RJ-45

El par trenzado sin blindaje, UTP, domina Ethernet en oficinas. Cuatro pares trenzados transportan señales diferenciales que cancelan las interferencias. Categorías como Cat5e, Cat6 y Cat6A implican mayor ancho de banda y mejor rendimiento frente a la diafonía, donde Cat5e suele transportar Gigabit Ethernet y las categorías superiores admiten enlaces cortos más rápidos. El par trenzado blindado, STP, añade un blindaje de lámina o malla para espacios eléctricamente ruidosos a un mayor costo y con requisitos más estrictos de puesta a tierra. Los cables de conexión utilizan conductores trenzados para permitir flexibilidad. Los conductores sólidos pertenecen al cableado horizontal permanente terminado en tomas de pared y paneles de parcheo.

El conector de un cable de conexión Ethernet se denomina comúnmente RJ-45, un conector modular de ocho posiciones con ocho contactos. Ethernet Gigabit moderno y velocidades superiores utilizan los cuatro pares. La señalización más antigua de 10 y 100 Mbit/s utilizaba dos pares, razón por la cual un par dañado puede mantener un enlace a velocidad reducida en lugar de fallar por completo en algunos casos. Las tomas se cablean según el estándar de asignación de pines T568A o T568B. La coherencia en el orden de los colores importa más que la elección entre ambos estándares, siempre que todo el enlace siga un mismo patrón de extremo a extremo en un cable directo.

La elección del cable responde a la distancia y al entorno. Ethernet basado en estándares sobre par trenzado admite 100 metros de canal para las velocidades comunes, incluidos los cables de conexión en ambos extremos. Los recorridos que superan esa distancia requieren switches, fibra o enlaces inalámbricos. El radio de curvatura, la tensión y las terminaciones afectan el rendimiento de forma invisible. Un cable doblado o aplastado puede negociar una velocidad baja o caer de manera intermitente bajo carga. Reemplazar pronto un cable de conexión sospechoso es un diagnóstico económico frente a horas de análisis de protocolos.

### El cableado telefónico, el coaxial y la fibra aparecen en los mismos edificios

RJ-11 es un conector modular más pequeño utilizado para teléfonos y líneas analógicas, comúnmente con cuatro o seis posiciones. Un conector RJ-11 puede encajar físicamente en una toma de estilo RJ-45 en algunos equipos, lo que crea una trampa clásica: el conector asienta, los pines quedan desalineados respecto a los pares esperados y el enlace falla, o la línea telefónica invalida las suposiciones sobre el puerto. Las etiquetas de los puertos y las comprobaciones con probador evitan el error. Nunca fuerce un conector telefónico en una toma de datos para probar una corazonada.

El cable coaxial transporta la señal por un conductor central rodeado de dieléctrico, blindaje y cubierta. Ethernet Thicknet y Thinnet son piezas de museo, mientras que el coaxial sigue siendo común en televisión por cable, algunas plantas de banda ancha y enlaces de radio con conectores F roscados. Familias de impedancia coaxial como 50 ohmios y 75 ohmios sirven para sistemas distintos. Un tendido coaxial tipo televisión no sustituye a un cable de conexión Ethernet a pesar de su forma redonda similar.

La fibra transporta pulsos de luz a través de hebras de vidrio o plástico e ignora las interferencias eléctricas y los bucles de tierra. La fibra multimodo utiliza un núcleo más ancho, normalmente con múltiples fuentes de luz en LED, y sirve para recorridos más cortos dentro de edificios. La fibra monomodo utiliza un núcleo estrecho con fuentes láser y sirve para recorridos largos en campus y proveedores. Los conectores de fibra incluyen conectores LC de factor de forma pequeño habituales en equipos modernos, conectores cuadrados SC, conectores de bayoneta ST en plantas multimodo antiguas y conectores multifibra MPO para sistemas paralelos. Los extremos de fibra sucios provocan pérdidas que ningún cambio de configuración puede corregir.

### Cableado directo, lógica de cable cruzado y pruebas

Los cables directos conectan el pin 1 con el pin 1 hasta el pin 8 con el pin 8 y son adecuados para enlaces de host a switch. Los cables cruzados intercambian los pares de transmisión y recepción e históricamente unían dos dispositivos similares de forma directa. Las interfaces modernas que usan auto MDIX detectan el tipo de cable conectado y se ajustan, por lo que un solo cable directo suele servir para todos los casos. Las preguntas de examen con redacción más antigua aún esperan la regla clásica: los dispositivos iguales antes requerían cable cruzado y los dispositivos distintos usaban cable directo. Responda con la regla que implique la época del escenario y tenga en cuenta auto MDIX en contextos modernos.

La polaridad importa en los pares de fibra. La transmisión debe encontrarse con la recepción en el extremo remoto. Los cables de fibra dúplex están etiquetados y a menudo sujetos con clip para que invertirlos sea una acción deliberada. Un enlace sin luz en ambos extremos puede simplemente tener invertidas las hebras de transmisión y recepción en un panel de parcheo. Los enlaces de cobre muestran la negociación de velocidad y dúplex como primera evidencia. Los enlaces de fibra requieren comprobaciones de nivel de luz con probadores adecuados realizados por personal capacitado. La limpieza y la inspección antes de medir evitan perseguir pérdidas fantasma causadas por grasa de los dedos en la cara del conector.

El etiquetado de cables es una habilidad de soporte disfrazada de orden. Etiquete ambos extremos, registre los números de puerto del panel de parcheo y del switch, y fotografíe los bastidores desordenados antes de tocarlos. Muchas interrupciones en aulas se rastrean hasta un cable movido durante la limpieza. Una revisión de etiquetas de cinco minutos supera una búsqueda de configuración de cinco horas. Cuando un cable de reemplazo resuelve una falla, guarde el cable sospechoso en una bolsa etiquetada para poder estudiar el patrón en lugar de que desaparezca en un cajón.

## Cómo funciona en la práctica

Clasifique los cables por conector y pruebe el tendido Ethernet por velocidad negociada. La velocidad de la interfaz cae de gigabit a 100 Mbit/s cuando un par está dañado en la señalización más antigua, una pista explicada debajo de los comandos.

```
Windows negotiated speed check
netsh interface show interface

Linux link check
ip link show
cat /sys/class/net/eth0/speed

Cable sorting notes
RJ-45: eight contacts, wider plug
RJ-11: four or six contacts, narrower plug
LC fibre: small square clip connector
SC fibre: larger square connector
```

La salida de `ip link` incluye el estado del enlace y a menudo detalles de negociación en la línea de terminal. El archivo de velocidad en sysfs informa la tasa negociada directamente en los sistemas Linux que lo exponen. Una caída de 1000 a 100 en un puerto gigabit conocido apunta a un par dañado, una terminación deficiente o un cable limitado a categorías anteriores. Los cables de fibra se clasifican por la forma del conector antes de cualquier decisión de emparejamiento. El veredicto de la capa física va primero porque cada capa superior hereda sus defectos.

| Medio o conector | Característica identificativa | Uso común | Punto de vigilancia |
| --- | --- | --- | --- |
| Cable de conexión UTP con RJ-45 | Conector ancho, ocho contactos | Ethernet de host a switch | Un par dañado reduce la velocidad |
| Conector RJ-11 | Conector modular más estrecho | Líneas telefónicas | Encaja por error en algunas tomas de datos |
| Coaxial con conector F | Cable redondo, collar roscado | Planta de televisión por cable | Las familias de impedancia difieren |
| Fibra multimodo LC o SC | Cubierta de color claro a menudo | Troncal dentro de edificio | Coincidencia de modo y conector |
| Fibra monomodo | Núcleo estrecho, cubierta amarilla a menudo | Enlaces de campus y proveedor | Requiere equipo de grado láser |

## Errores comunes

- Forzar un conector telefónico RJ-11 en una toma de datos solo porque entra.
- Suponer que un enlace gigabit de cuatro pares funciona a máxima velocidad con un par dañado.
- Superar los 100 metros de par trenzado sin un dispositivo activo o fibra.
- Mezclar fibra monomodo con equipo multimodo en cualquiera de los extremos.
- Manipular las caras de los conectores de fibra y luego culpar al extremo remoto por la pérdida.

## Enfoque del examen

- RJ-45 sirve para cables de conexión Ethernet con ocho contactos.
- RJ-11 sirve para líneas telefónicas y debe mantenerse fuera de las tomas de datos.
- El coaxial sirve para plantas de televisión y radio, no para puntos de red Ethernet modernos.
- Multimodo sirve para recorridos cortos. Monomodo sirve para recorridos largos.
- El cable directo sirve de host a switch. Auto MDIX resuelve los antiguos casos de cable cruzado.

## Resumen

- Identifique el medio por su conector antes de depurar protocolos.
- La categoría y la longitud determinan la capacidad del par trenzado.
- La polaridad y la limpieza de la fibra determinan la salud del enlace de fibra.
- Las etiquetas y los registros de puertos convierten las fallas de cableado en soluciones rápidas.
- La velocidad negociada es evidencia de la capa física.
