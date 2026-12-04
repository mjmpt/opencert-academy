---
id: clf-l-4.1
exam: clf-c02
lang: es
title: "Modelos de precios de AWS: On-Demand, Savings Plans, instancias reservadas, Spot y opciones dedicadas"
summary: "Qué opción de compra de cómputo encaja con cada carga de trabajo, cómo funcionan el pago por adelantado y el uso compartido en AWS Organizations, cómo se cobra la transferencia de datos y cómo los niveles de almacenamiento cambian el precio."
---

## Escenario

Una startup de análisis de vídeo tiene cuatro tipos de cómputo y una factura que creció más rápido que sus ingresos. Una API web funciona todas las horas del año con una carga constante. Un trabajo nocturno por lotes procesa grabaciones, puede reiniciarse si se interrumpe y termina cuando termina. Una base de datos con licencia necesita un servidor físico porque la licencia cuenta sockets. Dos veces al año la empresa hace una gran demostración para clientes y necesita tener la capacidad disponible ese día en una zona de disponibilidad concreta. El responsable financiero abre un ticket: "Para cada carga de trabajo, ¿cuál es la opción más barata que sigue funcionando, y a qué nos comprometemos?".

## Lo que necesita saber
### Opciones de compra de cómputo

| Opción | Cómo funciona | Compromiso | Encaja con |
|---|---|---|---|
| **Instancias On-Demand** | Paga por segundo u hora por lo que se ejecuta | Ninguno | Cargas cortas, impredecibles o nuevas; pruebas |
| **Savings Plans** | Se compromete a un importe en dólares de uso de cómputo por hora, durante uno o tres años, a cambio de una tarifa menor | 1 o 3 años | Uso constante que puede cambiar de tipo de instancia o de servicio |
| **Instancias reservadas (RI)** | Se compromete a una configuración de instancia concreta en una Región o AZ durante uno o tres años | 1 o 3 años | Uso constante de un tipo de instancia conocido; también se ofrecen para RDS y otros servicios |
| **Instancias Spot** | Usan capacidad sobrante de EC2 con un gran descuento; AWS puede recuperarla con un aviso de dos minutos | Ninguno | Trabajos tolerantes a fallos y flexibles: lotes, compilaciones de CI, renderizado, análisis |
| **Dedicated Hosts** | Un servidor físico totalmente dedicado a usted, con visibilidad de sockets y núcleos | On-Demand o reservado | Licencias por socket o por núcleo, cumplimiento normativo |
| **Dedicated Instances** | Sus instancias en hardware no compartido con otros clientes, sin control a nivel de host | On-Demand o reservado | Requisitos de aislamiento sin necesidades de licencia |
| **Reservas de capacidad On-Demand** | Reservan capacidad en una AZ concreta por el tiempo que quiera, facturada a tarifa On-Demand | Ninguno; se cancela en cualquier momento | Capacidad garantizada para eventos o planes de recuperación |

### Savings Plans con más detalle

Hay varios tipos de Savings Plans. Dos son los más importantes para este examen:

- **Compute Savings Plans** se aplican al uso de EC2 sin importar la familia de instancia, el tamaño, la AZ, la Región o el sistema operativo, y también a AWS Fargate y AWS Lambda. Son los más flexibles.
- **EC2 Instance Savings Plans** se aplican a una familia de instancias en una Región, con un descuento mayor a cambio de menos flexibilidad.

Se compromete a un gasto por hora, por ejemplo 10 dólares de cómputo por hora. El uso hasta esa cantidad obtiene la tarifa con descuento; el uso por encima se factura a tarifa On-Demand.

### Opciones de pago por adelantado

Los Savings Plans y las instancias reservadas ofrecen pago **total por adelantado (all upfront)**, **parcial por adelantado (partial upfront)** y **sin pago por adelantado (no upfront)**. Más pago por adelantado da un descuento mayor. Los plazos de tres años dan descuentos mayores que los de un año.

### Compartir descuentos en AWS Organizations

Con la facturación consolidada de AWS Organizations, el descuento de las instancias reservadas y de los Savings Plans comprados en una cuenta puede aplicarse al uso equivalente de otras cuentas de la misma organización. La cuenta de administración puede desactivar el uso compartido para cuentas concretas. Así, un equipo central puede comprar compromisos para toda la empresa.

### Precios de la transferencia de datos

| Tráfico | Cargo típico |
|---|---|
| **Entrante** desde internet hacia AWS | Generalmente sin cargo |
| **Saliente** desde AWS hacia internet | Se cobra por GB, a menor precio por GB con más volumen |
| **Entre Regiones** | Se cobra por GB |
| **Entre zonas de disponibilidad** de una Región | Se cobra en muchos servicios |
| **Dentro de una sola AZ** usando IP privadas | A menudo gratuito |

La transferencia de datos saliente es uno de los tres impulsores principales del costo, junto con el cómputo y el almacenamiento. Amazon CloudFront puede reducir el costo de servir contenido a los usuarios.

### Precios del almacenamiento

El almacenamiento se factura principalmente por GB al mes. Las clases más baratas cambian un precio de almacenamiento menor por cargos de recuperación, duraciones mínimas de almacenamiento o un acceso más lento. S3 Standard cuesta más por GB que S3 Glacier Deep Archive pero no tiene cargo de recuperación. Los tipos de volumen de EBS difieren en precio según el rendimiento, y las IOPS aprovisionadas añaden costo. Las solicitudes, como las llamadas PUT y GET de S3, también se cobran.

## Cómo funciona en la práctica

El responsable financiero y el arquitecto revisan las cargas de trabajo.

```text
Carga de trabajo         Patrón                        Elección
API web                  24x7, constante, puede pasar  Compute Savings Plan, 1 año,
                         a contenedores el año que viene sin pago por adelantado, dimensionado a la base
Lote nocturno            Interrumpible, flexible       Instancias Spot, varios tipos de instancia,
                         inicio y fin                  puntos de control en los trabajos
Base de datos con licencia Licencia por socket         Dedicated Host
Días de demostración     Capacidad en una AZ           Reserva de capacidad On-Demand para
                         dos días al año               la ventana de la demo, luego cancelar
Todo lo que supere la base  Picos, pruebas             On-Demand
```

### Dimensionar el Savings Plan

El arquitecto abre las recomendaciones de Savings Plans en la consola de Facturación y administración de costos. Basándose en los últimos 30 días, sugiere un compromiso por hora y muestra el ahorro estimado. El equipo se compromete a algo ligeramente inferior a la base constante, para que cada dólar comprometido se use, y deja que los picos se ejecuten On-Demand.

### Hacer seguro el uso de Spot

El trabajo por lotes guarda el progreso después de cada archivo de vídeo. Si AWS recupera una instancia Spot, el aviso de dos minutos permite al trabajo terminar el archivo actual, y la siguiente instancia continúa desde el último punto de control. Usar varios tipos de instancia aumenta la probabilidad de que haya capacidad sobrante disponible.

### Comparar la factura

```text
Cómputo mensual, unidades de planificación
                     Antes (todo On-Demand)   Después
API web                      100                 72   (Savings Plan)
Lote nocturno                 60                 18   (Spot)
Base de datos con licencia    40                 40   (Dedicated Host, necesario)
Capacidad para demos           0                  3   (reserva, 2 días)
Total                        200                133
```

## Errores comunes

- **Ejecutar trabajos por lotes interrumpibles On-Demand.** Spot está pensado para ellos con un gran descuento.
- **Poner una base de datos de producción que no puede detenerse en Spot.** La capacidad Spot puede recuperarse con dos minutos de aviso.
- **Comprar un compromiso mayor que el uso constante.** El compromiso no usado se paga igualmente; dimensiona según la base.
- **Confundir Dedicated Hosts con Dedicated Instances.** Solo los Dedicated Hosts dan visibilidad de sockets y núcleos para el licenciamiento.
- **Pensar que una reserva de capacidad es un descuento.** Garantiza capacidad a tarifas On-Demand; combínela con un Savings Plan para obtener un descuento.

## Enfoque del examen

- Elegir On-Demand, Savings Plans, instancias reservadas, Spot, Dedicated Hosts, Dedicated Instances o reservas de capacidad para una carga de trabajo descrita.
- Conocer los plazos de uno y tres años y las opciones de pago por adelantado.
- Explicar cómo se comparten los descuentos entre cuentas en AWS Organizations.
- Describir los cargos de transferencia de datos: entrante generalmente gratuita, saliente y entre Regiones con cargo.
- Entender que las clases de almacenamiento intercambian precio de almacenamiento por costo y velocidad de recuperación.

## Resumen

- On-Demand no tiene compromiso; los Savings Plans y las instancias reservadas cambian un compromiso de 1 o 3 años por tarifas más bajas.
- Los Compute Savings Plans son los más flexibles y también cubren Fargate y Lambda.
- Spot es lo más barato para trabajo interrumpible; AWS avisa con dos minutos antes de recuperarlo.
- Los Dedicated Hosts respaldan licencias por socket; las reservas de capacidad garantizan capacidad en una AZ.
- Los datos entrantes son generalmente gratuitos, la transferencia saliente y entre Regiones tiene cargo, y el precio del almacenamiento varía según la clase.
