---
id: saa-l-4.2
exam: saa-c03
lang: es
title: "Cómputo optimizado en coste: opciones de compra, Spot, Savings Plans y dimensionado"
summary: "Cómo reducir el coste de cómputo de EC2 y de contenedores eligiendo entre bajo demanda, Savings Plans, instancias reservadas y Spot, dimensionando con Compute Optimizer, usando Graviton y sin servidor, y programando los recursos que no son de producción."
---

## Escenario

Un minorista en línea ejecuta 120 instancias EC2, todas bajo demanda. Los servidores web de producción funcionan las 24 horas a un 15 por ciento aproximado de CPU en tipos de instancia grandes. El procesamiento nocturno de imágenes se ejecuta en una flota que permanece inactiva 20 horas al día. Los entornos de desarrollo y pruebas funcionan todo el fin de semana. El director financiero pide al equipo de arquitectura que reduzca un tercio el gasto en cómputo este trimestre sin perjudicar el rendimiento del sitio de clientes.

## Lo que necesita saber
### Opciones de compra

| Opción | Compromiso | Descuento | Mejor para |
|---|---|---|---|
| Bajo demanda | Ninguno | Ninguno | Cargas a corto plazo, impredecibles o nuevas |
| Savings Plans (Compute) | 1 o 3 años de gasto en dólares por hora | Significativo | Uso constante en EC2, Fargate y Lambda, en cualquier familia o Región |
| Savings Plans (instancias EC2) | 1 o 3 años, una familia de instancias en una Región | Mayor | Uso estable de una familia concreta |
| Instancias reservadas (Standard, Convertible) | 1 o 3 años para atributos concretos | Significativo | EC2 constante y algunos servicios gestionados como RDS |
| Instancias Spot | Ninguno | Descuentos muy grandes | Trabajo tolerante a fallos, flexible e interrumpible |
| Dedicated Hosts / Instances | Varía | Ninguno (premium) | Necesidades de licencias o de cumplimiento normativo |

Los **Savings Plans** se aplican automáticamente al uso que coincida, hasta el importe horario comprometido. Los **Savings Plans de Compute** son los más flexibles: se aplican a distintas familias de instancias, tamaños, sistemas operativos y Regiones, y también a Fargate y Lambda. Las **instancias reservadas** están ligadas a atributos de la instancia; las RI **Convertibles** pueden cambiarse. Las **reservas de capacidad** garantizan capacidad en una AZ, pero no dan descuento por sí solas; combínelas con Savings Plans o RI.

### Instancias Spot

Spot usa capacidad sobrante de EC2 con un gran descuento. AWS puede recuperarla con un **aviso de interrupción de dos minutos**. Spot encaja con trabajos por lotes, compilaciones de CI, renderizado, big data y contenedores sin estado. Diseñe para la interrupción: guarde puntos de control del trabajo, use **grupos de Auto Scaling con instancias mixtas** (una base bajo demanda más Spot), reparta entre varios tipos de instancia y AZ, y use la estrategia de asignación optimizada por capacidad para reducir la tasa de interrupciones.

### Dimensionado

**AWS Compute Optimizer** analiza las métricas de CloudWatch y recomienda mejores tipos y tamaños de instancia para EC2, grupos de Auto Scaling, EBS, Lambda y ECS en Fargate. Dimensione antes de comprar compromisos; si no, se compromete con desperdicio. Instale el agente de CloudWatch para obtener métricas de memoria y mejorar las recomendaciones.

### Decisiones de arquitectura que reducen el coste

- Las instancias **Graviton** (basadas en Arm) suelen ofrecer mejor relación precio-rendimiento para cargas compatibles.
- El **Auto Scaling** ajusta la capacidad a la demanda, en lugar de dimensionar para el pico todo el día.
- Los servicios **sin servidor** como Lambda y Fargate cobran por el uso real; son buenos para cargas irregulares o de bajo volumen.
- Los **contenedores** permiten meter más cargas en cada instancia.
- **Programación**: detén las instancias de desarrollo y pruebas fuera del horario laboral con Instance Scheduler o con reglas de EventBridge.

### Visibilidad

Use **Cost Explorer** para ver el uso por servicio, cuente y etiquete, las **recomendaciones de Savings Plans** para el tamaño del compromiso, **AWS Budgets** para las alertas, y las **etiquetas de asignación de costes** para que cada equipo vea sus propios costes.

## Cómo funciona en la práctica

El plan del minorista:

```text
1. Visibilidad: activar las etiquetas de asignación de costes (equipo, entorno); Cost Explorer por etiqueta
2. Dimensionar: Compute Optimizer -> capa web m5.2xlarge al 15% de CPU -> m7g.large (Graviton)
   tras pruebas de carga; Auto Scaling mínimo 4, máximo 16, seguimiento de destino al 50% de CPU
3. Comprometer: tras dimensionar, comprar un Savings Plan de Compute a 1 año para la base constante
   (alrededor del 70% del gasto bajo demanda posterior al dimensionado)
4. Spot: flota de procesamiento de imágenes como grupo de Auto Scaling con política de instancias mixtas,
   OnDemandBaseCapacity 0, Spot en 6 tipos de instancia, optimizado por capacidad; puntos de control del trabajo en S3
5. Programar: las instancias de desarrollo y pruebas se detienen a las 19:00 y arrancan a las 07:00 entre semana; apagadas los fines de semana
6. Seguir: revisión mensual del ahorro en Cost Explorer; alerta de Budgets al 80% del objetivo
```

Fragmento de una política de instancias mixtas para la flota por lotes:

```text
"MixedInstancesPolicy": {
  "InstancesDistribution": {
    "OnDemandBaseCapacity": 0,
    "OnDemandPercentageAboveBaseCapacity": 0,
    "SpotAllocationStrategy": "capacity-optimized"
  },
  "LaunchTemplate": {
    "Overrides": [ {"InstanceType":"c6i.xlarge"}, {"InstanceType":"c6a.xlarge"},
                   {"InstanceType":"c7g.xlarge"}, {"InstanceType":"m6i.xlarge"} ]
  }
}
```

### Cálculo aproximado del ahorro

Si la capa web cuesta 40.000 USD al mes bajo demanda y el dimensionado la reduce a la mitad, hasta 20.000 USD, un Savings Plan que cubra el 70 por ciento de ese importe (14.000 USD) con un descuento de, por ejemplo, un 30 por ciento, ahorra unos 4.200 USD más. Spot para la flota por lotes y la programación de desarrollo y pruebas añaden más ahorro. El orden importa: primero dimensiona, después compromete y por último optimiza lo que queda.

### Vigilar los compromisos

Los compromisos solo ahorran dinero si se usan. Vigile los informes de **utilización** y de **cobertura** de los Savings Plans. Una utilización baja significa que se ha comprometido de más; una cobertura baja significa que podría comprometer más. Revise cada trimestre, y alinee los nuevos compromisos con las migraciones previstas para no comprometerse con familias de instancias que va a abandonar.

### Costes de contenedores y sin servidor

En los contenedores, **ECS y EKS sobre EC2** permiten usar Savings Plans, proveedores de capacidad Spot y el empaquetado (*bin packing*) para llenar las instancias; **Fargate** elimina la gestión de instancias y admite **Fargate Spot** para tareas interrumpibles, y los Savings Plans de Compute también cubren Fargate. En Lambda, el coste depende de las solicitudes, la duración y el tamaño de memoria; más memoria puede terminar antes y a veces costar menos, así que ajústela con mediciones reales. Las funciones Lambda que se ejecutan constantemente con un volumen alto pueden salir más baratas como contenedores. Elija el modelo según el patrón de uso: una carga alta y constante favorece las instancias con compromisos, y una carga irregular o baja favorece lo sin servidor.

### Gobierno que mantiene el ahorro

El ahorro se pierde cuando nadie es responsable de él. Dé a cada equipo un informe mensual de costes por etiqueta, defina presupuestos de AWS Budgets por cuenta con alertas para los responsables, y use las políticas de control de servicios o las políticas de etiquetas de AWS Organizations para exigir etiquetas de asignación de costes en los recursos nuevos. Una revisión mensual breve de los diez cambios de coste más grandes detecta pronto nuevos desperdicios, como una flota de pruebas de carga olvidada o una instancia sobredimensionada lanzada para una demo.

## Errores comunes

- **Comprar instancias reservadas o Savings Plans antes de dimensionar.**
- **Ejecutar cargas con estado y sensibles a interrupciones en Spot** sin una alternativa.
- **Usar un único tipo de instancia Spot**, lo que aumenta las interrupciones.
- **Dejar los entornos de no producción encendidos 24/7.**
- **Ignorar Graviton** en cargas compatibles.
- **No etiquetar**, de modo que ningún equipo es responsable de sus costes.

## Enfoque del examen

- Elija entre bajo demanda, Savings Plans, instancias reservadas, Spot y las opciones dedicadas para una carga.
- Diseñe arquitecturas basadas en Spot que toleren interrupciones.
- Dimensione con Compute Optimizer y use Auto Scaling.
- Use lo sin servidor, los contenedores, Graviton y la programación para reducir el coste de cómputo.

## Resumen

- Dimensione primero, y después comprometa con Savings Plans o RI para el uso constante.
- Spot ofrece grandes descuentos para cargas interrumpibles y flexibles.
- Los Savings Plans de Compute ofrecen la mayor flexibilidad entre servicios y Regiones.
- Programe los recursos de no producción y use Auto Scaling para la carga variable.
- Vigile la utilización y la cobertura de los compromisos.
