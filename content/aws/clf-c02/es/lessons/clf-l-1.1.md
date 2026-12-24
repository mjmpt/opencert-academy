---
id: clf-l-1.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.1]
lang: es
title: "Por qué las empresas se mudan a AWS: las seis ventajas de la computación en la nube"
summary: "Costo variable, economías de escala, sin adivinar la capacidad, rapidez, sin mantener centros de datos y alcance global, además de alta disponibilidad, elasticidad y agilidad, cada una ligada a una decisión real."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense", "economies of scale", "Stop guessing capacity", "Go global in minutes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-lifecycle.html
    title: "Amazon EC2 instance state changes (Amazon EC2 User Guide)"
    checked: 2026-12-24
    expect: ["Billing by instance state", "Charges are incurred for the storage of any Amazon EBS volumes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Decisión sobre renovación de hardware
Una empresa minorista compara renovar servidores locales con migrar a AWS. Debe planificar una base estable y un pico estacional, y medir los resultados después del cambio.
:::

## Escenario

Un minorista regional tiene su tienda en línea en seis servidores de un bastidor alquilado. Cada noviembre la tienda se vuelve lenta durante la venta de fiestas, y el año pasado dos veces la página de pago agotó el tiempo de espera durante una hora. Cada febrero, esos mismos servidores trabajan al 10 por ciento de su carga. El alquiler del bastidor y una renovación de hardware vencen el próximo año, y la cotización del proveedor para servidores nuevos está sobre el escritorio de la directora financiera. Ella abre un ticket para el responsable de TI: "Antes de firmar esta cotización, dígame con palabras sencillas qué cambia si la tienda se muda a AWS, y cuáles de esos cambios podemos medir".

El responsable de TI tiene que responder con los beneficios que AWS describe por sí mismo, relacionar cada uno con una partida del presupuesto o con un incidente pasado, y evitar prometer cosas que la nube no hace por sí sola.

## Lo que necesita saber
### Las seis ventajas en una tabla

AWS describe seis ventajas de la computación en la nube en su documento técnico de resumen (whitepaper). El examen espera que relacione cada una con una situación de negocio, así que apréndalas como decisiones, no como eslóganes.

| Ventaja | Qué significa en la práctica | Ejemplo del minorista |
|---|---|---|
| **Cambiar gasto fijo por gasto variable** | No hay compra inicial de servidores. Paga lo que usa, cuando lo usa | No hay cotización de servidores que firmar; la factura sigue al tráfico |
| **Beneficiarse de economías de escala masivas** | AWS compra y opera a una escala que ninguna empresa individual alcanza, así que el precio por unidad es menor | El cómputo por hora cuesta menos de lo que el minorista podría construirlo |
| **Dejar de adivinar la capacidad** | Agrega o quita capacidad en minutos en lugar de comprar para el pico | Ya no hay que dimensionar seis servidores para un mes al año |
| **Aumentar la velocidad y la agilidad** | Los recursos nuevos están a unos clics o a un comando de distancia | Una copia de prueba de la tienda para la nueva función de búsqueda, la misma tarde |
| **Dejar de gastar en operar y mantener centros de datos** | El tiempo del personal pasa de montar y cablear a trabajar en lo que nota el cliente | Las dos personas que cambian discos trabajan ahora en la tienda |
| **Llegar al mundo entero en minutos** | Despliega en las Regiones de AWS de todo el mundo con unos clics | Una tienda para clientes de otro país sin contrato de centro de datos allí |

### Cambiar gasto fijo por gasto variable

En las instalaciones propias, el minorista paga seis servidores tanto si la tienda vende un artículo como diez mil. Eso es un **gasto fijo** y, a menudo, un **gasto de capital (CapEx)**: dinero invertido por adelantado en activos que pierden valor. En AWS, la tienda paga por segundo o por hora de las instancias que se ejecutan, por GB de almacenamiento y por GB de datos enviados hacia afuera. Eso es un **gasto variable**, que normalmente se trata como **gasto operativo (OpEx)**. Cuando el tráfico baja en febrero, también baja la factura. Cuando un experimento fracasa, el equipo elimina los recursos y deja de pagar por ellos.

### Beneficiarse de economías de escala masivas

AWS opera millones de servidores para cientos de miles de clientes. Comprar hardware, energía y capacidad de red a esa escala reduce el costo unitario, y AWS ha trasladado esas bajadas de precio con el tiempo. El minorista no puede negociar ese tipo de precio para seis servidores. Fíjese en lo que esta ventaja no es: no trata de que el minorista use menos recursos. Eso es el dimensionamiento correcto (right-sizing), una idea distinta que se explica en la lección de economía de la nube.

### Dejar de adivinar la capacidad

Cuando compra hardware, adivina. Si adivina demasiado alto, paga servidores inactivos en febrero. Si adivina demasiado bajo, la página de pago agota el tiempo de espera en noviembre. En la nube puede empezar pequeño y agregar capacidad cuando la necesita, a menudo de forma automática. Esta es la ventaja que responde a los dos apagones de la temporada de fiestas del minorista.

### Aumentar la velocidad y la agilidad

Un servidor nuevo en las instalaciones propias necesita una orden de compra, una entrega, montaje, cableado y la instalación del sistema operativo. Puede tardar semanas. En AWS, el mismo servidor está listo en minutos. Como los recursos son baratos de crear y baratos de eliminar, los equipos prueban más ideas. Un experimento fallido cuesta unas horas de cómputo, no un servidor que pasa cuatro años en un rincón.

### Dejar de gastar en operar y mantener centros de datos

Operar un centro de datos significa energía, refrigeración, seguridad física, repuestos y personal de guardia para reemplazar un disco defectuoso. AWS asume ese trabajo. El personal del minorista puede dedicar su tiempo al producto, a la velocidad de la tienda y a sus clientes. AWS llama a esto concentrarse en el trabajo que diferencia a su negocio.

### Llegar al mundo entero en minutos

AWS tiene Regiones en varios continentes. Cada Región contiene varias **zonas de disponibilidad (Availability Zones)**, que son ubicaciones aisladas con su propia energía y su propia red. Una empresa puede desplegar la misma aplicación en otra Región para atender a usuarios de allí con menor latencia, sin firmar un contrato de alquiler en el extranjero.

### Alta disponibilidad, elasticidad y agilidad

La tarea del examen nombra tres beneficios relacionados. Suenan parecido, así que compárelos con cuidado.

| Beneficio | Pregunta que responde | Cómo lo entrega AWS |
|---|---|---|
| **Alta disponibilidad** | ¿La carga de trabajo sigue funcionando cuando falla un componente? | Copias en más de una zona de disponibilidad y balanceadores de carga que envían tráfico solo a servidores sanos |
| **Elasticidad** | ¿La capacidad sigue a la demanda de forma automática, hacia arriba y hacia abajo? | Amazon EC2 Auto Scaling agrega instancias en el pico y las quita después |
| **Agilidad** | ¿Qué tan rápido pasamos de la idea a una prueba en marcha? | Recursos a demanda, servicios administrados, infraestructura como código |

La **escalabilidad** está cerca de la elasticidad. Un sistema escalable puede crecer para manejar más carga. Un sistema elástico crece y se reduce por sí mismo cuando cambia la carga. Todo sistema elástico es escalable, pero un sistema que escala a mano una vez al año es escalable y no elástico.

## Cómo funciona en la práctica


```text
Propuesta AWS para comercio minorista (una Región, 2 Availability Zones):
- Nivel web de base: 2 instancias EC2 (1 por AZ) detrás de Elastic Load Balancing
- Pico de noviembre: Auto Scaling amplía hasta 8 instancias -> vuelve a 2 en enero
- Base de datos: Amazon RDS Multi-AZ administrado con conmutación automática al standby
- KPI medibles: costo mensual por pedido | minutos de interrupción del checkout | tiempo para crear staging | horas de hardware = 0
```

```bash
aws ec2 describe-availability-zones --region eu-west-1 --query "AvailabilityZones[].ZoneName"
```


El responsable de TI escribe una comparación de una página para la directora financiera. Las cifras son unidades de planificación, no precios, así que la comparación sigue siendo válida cuando cambian los precios.

### Relacionar cada línea con una ventaja

- Sin cotización inicial y una factura que sigue al tráfico: **cambiar gasto fijo por gasto variable**.
- Dos servidores la mayor parte del año y ocho en noviembre: **dejar de adivinar la capacidad**, lograda con **elasticidad**.
- Un servidor en cada una de dos zonas de disponibilidad y un respaldo de base de datos: **alta disponibilidad**. Si una zona tiene un problema, la otra mantiene la tienda abierta.
- Una copia de preparación (staging) de la tienda creada desde una plantilla en minutos: **velocidad y agilidad**.
- Sin cambios de discos ni visitas al bastidor: **dejar de gastar en operar centros de datos**.

### Comprobar la presencia global

El responsable de TI le muestra a la directora cómo se ven las Regiones y las zonas desde una cuenta. En la consola de administración de AWS, el selector de Región de la barra superior lista las Regiones. Desde una terminal:

El comando lista los nombres de las zonas de una Región. Cada una es un dominio de fallo separado que la tienda puede usar.

### Qué medir después de la mudanza

La directora financiera pidió resultados medibles. El responsable de TI se compromete con cuatro cifras para el primer año: costo mensual por pedido, minutos de caída de la página de pago, tiempo para crear un entorno de prueba y horas del personal dedicadas al hardware. Cada cifra se relaciona con una ventaja, así que la revisión dentro de doce meses será una comparación y no una opinión.

:::predict Prevé antes de comprobar: una startup trasladó su único servidor web a AWS y afirma que ya tiene alta disponibilidad y que sus datos se replican en todo el mundo. ¿Qué dos ideas son incorrectas?
Un único servidor no tiene alta disponibilidad por estar en AWS. La replicación global debe diseñarse y configurarse; no ocurre automáticamente.
:::

:::warning Trampas de conceptos de nube
La nube ofrece capacidades de elasticidad, alcance global y disponibilidad, pero el diseño y la configuración determinan si una carga realmente las utiliza.
:::

:::exam-lens Puntos de verificación del CLF-C02 para clf-1.1
Relaciona costo variable, economías de escala, dimensionamiento, agilidad, mantenimiento de centros de datos y alcance global con evidencias del escenario.
:::

## Errores comunes

- **Confundir las economías de escala con ahorrar usando menos.** Las economías de escala son los precios unitarios más bajos de AWS. Apagar servidores inactivos es dimensionamiento correcto, y es trabajo suyo.
- **Mezclar elasticidad con alta disponibilidad.** La elasticidad sigue a la demanda. La alta disponibilidad sobrevive a un fallo. Un diseño puede tener una sin la otra.
- **Suponer que la nube siempre es más barata.** Un servidor dejado encendido a tamaño completo todo el año puede costar más de lo previsto. La ventaja es que puede ajustar el costo al uso, no que el costo baje solo.
- **Pensar que un solo servidor en la nube es de alta disponibilidad.** La alta disponibilidad viene de su diseño, por ejemplo copias en dos zonas de disponibilidad, no de la palabra nube.
- **Tratar "llegar al mundo entero" como mover datos al extranjero por defecto.** Los datos se quedan en la Región que elija. Llegar al mundo entero es una opción, no una copia automática.

## Enfoque del examen

- Relacionar una afirmación de negocio con una de las seis ventajas, por ejemplo "sin inversión inicial" con gasto variable.
- Distinguir elasticidad, escalabilidad, alta disponibilidad y agilidad en un escenario corto.
- Reconocer que las economías de escala bajan los precios de AWS, mientras que el dimensionamiento correcto reduce su propio desperdicio.
- Explicar con palabras sencillas el paso de CapEx a OpEx.
- Saber que las zonas de disponibilidad son el bloque básico de la alta disponibilidad dentro de una Región.

## Resumen

- AWS nombra seis ventajas: gasto variable, economías de escala, sin adivinar la capacidad, velocidad y agilidad, sin mantenimiento de centros de datos y alcance global.
- Gasto variable significa pagar por lo que se ejecuta, normalmente como gasto operativo.
- La elasticidad cambia la capacidad según la demanda de forma automática. La alta disponibilidad mantiene una carga de trabajo en marcha a pesar de los fallos.
- La agilidad es el tiempo corto entre la idea y un experimento en marcha, con un costo bajo por fracasar.
- Las Regiones y las zonas de disponibilidad hacen posible el alcance global y la alta disponibilidad, pero su diseño tiene que usarlas.
