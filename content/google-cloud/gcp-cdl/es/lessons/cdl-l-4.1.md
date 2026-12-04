---
id: cdl-l-4.1
exam: gcp-cdl
lang: es
title: "Pasar a la nube: términos de migración y conceptos básicos de cómputo"
summary: "Cargas de trabajo, descubrimiento y evaluación, los enfoques de migración desde retirar hasta reimaginar, y los términos de cómputo (VMs, contenedores, microservicios, serverless, Spot VMs, Kubernetes, autoescalado, balanceo de carga, servicios administrados)."
---

## Escenario

Una empresa manufacturera tiene 220 servidores en dos salas de servidores antiguas. Algunos ejecutan el sistema ERP, otros una herramienta de reportes de planta que nadie abre desde hace un año, y otros un portal de pedidos a medida escrito hace diez años. El CIO firmó un plan para dejar las salas de servidores en dos años. El primer ticket del líder de migración dice: "Inventariar cada carga de trabajo y decidir qué pasa con cada una. Usar las mismas palabras que el proveedor de nube para que finanzas y el socio nos entiendan."

## Lo que necesita saber
### Cargas de trabajo y descubrimiento

Una **carga de trabajo** (workload) es una aplicación o servicio junto con los recursos que necesita, como sus servidores, bases de datos y almacenamiento. Los planes de migración se hacen por carga de trabajo, no por servidor.

El **descubrimiento y la evaluación** son la primera fase. Encuentre cada carga de trabajo, mida cómo se usa, mapee sus dependencias (qué apps hablan con qué bases de datos) y estime el costo y el esfuerzo en la nube. En Google Cloud, **Migration Center** ayuda a reunir datos de inventario, analizarlos y estimar el costo de ejecutarlos en Google Cloud. Saltarse este paso causa sorpresas después, como una app olvidada que depende de un servidor que acaba de apagar.

### Los enfoques de migración

La guía del examen enumera los términos siguientes. Aprenda qué significa cada uno y cuándo encaja.

- **Retirar (retire)**: apagar la carga de trabajo porque nadie la necesita. La herramienta de reportes sin uso es candidata. Ahorra dinero de inmediato.
- **Retener (retain)**: dejar la carga de trabajo donde está por ahora, porque todavía no puede o no debe moverse (una regla del regulador, un contrato, un mainframe).
- **Rehospedar (rehost, lift and shift)**: mover la carga de trabajo a VMs en la nube con cambios mínimos o nulos. Es la forma más rápida de salir de un centro de datos. Obtiene infraestructura en la nube, pero pocos beneficios nuevos.
- **Cambiar de plataforma (replatform, move and improve)**: mover con alguna optimización para usar servicios en la nube, como pasar la base de datos a un servicio administrado, sin reescribir la app.
- **Refactorizar (refactor)**: cambiar el código y la arquitectura de la aplicación para usar funciones nativas de la nube, como dividirla en servicios o contenedores.
- **Reimaginar (reimagine)**: repensar el proceso de negocio y reconstruirlo con servicios modernos de nube, datos e IA, a veces reemplazando la app por completo.

Tenga en cuenta una diferencia de nombres: el Cloud Architecture Center de Google describe replatform como "lift and optimize" y usa "move and improve" para refactor. La guía del examen asocia "move and improve" con replatform. En el examen, siga la redacción de la guía; en proyectos reales, acuerde las definiciones con su socio desde el principio.

| Enfoque | Cambio en la app | Velocidad | Beneficio de la nube |
|---|---|---|---|
| Retirar | Se apaga | Inmediata | Costo ahorrado |
| Retener | Ninguno, se queda | n/a | Ninguno por ahora |
| Rehospedar | Poco o ninguno | Rápida | Bajo a medio |
| Cambiar de plataforma | Algunos componentes pasan a servicios administrados | Media | Medio |
| Refactorizar | Cambian el código y la arquitectura | Más lenta | Alto |
| Reimaginar | Se rediseñan el proceso y la app | La más lenta | El más alto |

### Términos de cómputo

- **Máquina virtual (VM)**: una computadora de software con su propio sistema operativo, que se ejecuta en un host físico. Compute Engine ofrece VMs.
- **Contenedores y contenedorización**: empaquetar una aplicación con sus dependencias en una unidad ligera y portable que comparte el kernel del sistema operativo del host. Los contenedores arrancan rápido y se ejecutan igual en una laptop, en las instalaciones propias o en la nube.
- **Aplicaciones y microservicios**: una aplicación monolítica es una sola unidad grande. Una arquitectura de microservicios la divide en servicios pequeños e independientes que se comunican mediante APIs y pueden desplegarse y escalarse por separado.
- **Computación serverless**: ejecuta código o contenedores sin administrar servidores. El proveedor se encarga del aprovisionamiento y del escalado, a menudo hasta cero, y usted paga por lo que usa. Cloud Run es un ejemplo.
- **Spot VMs**: VMs ofrecidas con descuentos importantes a partir de capacidad sobrante. Compute Engine puede interrumpirlas (detenerlas o borrarlas) en cualquier momento para recuperar capacidad, así que encajan con trabajo tolerante a fallas, como trabajos por lotes y renderizado, no con una base de datos que siempre debe estar disponible.
- **Kubernetes**: un sistema de código abierto para desplegar, escalar y administrar contenedores. Google Kubernetes Engine (GKE) es el servicio de Kubernetes administrado de Google.
- **Autoescalado**: agregar o quitar recursos automáticamente según la carga. Los grupos de instancias administrados pueden agregar VMs cuando sube el uso de CPU y quitarlas cuando baja.
- **Balanceo de carga**: repartir el tráfico entrante entre muchos backends y enviar tráfico solo a los que están sanos. Cloud Load Balancing lo hace.
- **Servicios administrados**: servicios en los que el proveedor opera la infraestructura, los parches, las copias de seguridad y el escalado, como Cloud SQL o BigQuery. Su equipo se concentra en usarlos.

## Cómo funciona en la práctica

Después de cuatro semanas de descubrimiento con Migration Center, el líder de migración presenta el plan.

```text
Workload                  Users  Decision     Target
Shop-floor reports (old)  0      Retire       none, archive data to Cloud Storage
Mainframe payroll         HR     Retain       review in year 2
ERP (vendor certified)    600    Rehost       Compute Engine VMs
ERP database              ERP    Replatform   Cloud SQL (managed)
Order portal (monolith)   2,000  Refactor     containers on GKE, split into services
Quote process (email+xls) sales  Reimagine    new app on Cloud Run + Gemini drafting
Nightly batch renders     eng    Rehost       Spot VMs in a managed instance group
```

### Por qué estas decisiones

El proveedor del ERP solo da soporte a sistemas operativos específicos, así que rehospedar es lo más seguro. Pasar su base de datos a Cloud SQL elimina el trabajo de parches y copias de seguridad sin cambiar código: esa es la parte de "mejorar". El portal de pedidos tiene temporadas de mucho uso y lanzamientos frecuentes, así que dividirlo en servicios en contenedores sobre GKE permite que cada parte escale y se publique por su cuenta. El proceso de cotización es lento y manual, así que el equipo lo rediseña en lugar de copiarlo. Los renderizados por lotes pueden reiniciarse si se interrumpen, así que las Spot VMs reducen su costo.

### Oleadas

El líder agrupa las cargas de trabajo en oleadas: primero los rehospedajes fáciles para ganar habilidades y confianza, luego los cambios de plataforma, y después los proyectos de refactorización y reimaginación. Cada oleada tiene un plan de reversión y una ventana de corte acordada con el negocio.

## Errores comunes

- **Saltarse el descubrimiento.** Las dependencias desconocidas rompen las apps después del corte. Primero el inventario.
- **Migrar todo tal cual.** Algunas cargas de trabajo deberían retirarse; otras merecen un rediseño.
- **Usar Spot VMs para sistemas críticos que siempre deben estar activos.** Pueden interrumpirse en cualquier momento.
- **Pensar que contenedores y VMs son lo mismo.** Los contenedores comparten el kernel del host y son más ligeros; cada VM tiene un sistema operativo completo.
- **Esperar grandes beneficios de un rehospedaje puro.** Es rápido, pero cambia poco; planifique la optimización posterior.

## Enfoque del examen

- Defina carga de trabajo y explique el descubrimiento y la evaluación.
- Elija retirar, retener, rehospedar, cambiar de plataforma, refactorizar o reimaginar para una carga de trabajo descrita.
- Defina VMs, contenedores, microservicios, serverless, Spot VMs, Kubernetes, autoescalado, balanceo de carga y servicios administrados.
- Explique el equilibrio entre la velocidad de migración y el beneficio de la nube.

## Resumen

- Planifique las migraciones por carga de trabajo, empezando por el descubrimiento y la evaluación.
- Retirar y retener deciden qué no mover; rehospedar, cambiar de plataforma, refactorizar y reimaginar deciden cómo mover.
- Más cambio lleva más tiempo, pero da más beneficio de la nube.
- Los contenedores son ligeros y portables; Kubernetes y GKE los ejecutan a escala.
- Las Spot VMs son baratas, pero pueden interrumpirse; úselas para trabajo tolerante a fallas.
- El autoescalado y el balanceo de carga mantienen las apps ágiles y resilientes.
