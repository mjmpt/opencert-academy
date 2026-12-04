---
id: cdl-l-4.2
exam: gcp-cdl
lang: es
title: "Cómputo en Google Cloud: Compute Engine, GKE, Cloud Run y Cloud Run functions"
summary: "El valor de negocio de ejecutar máquinas virtuales en Compute Engine, contenedores en GKE y código serverless en Cloud Run y Cloud Run functions, y cómo elegir entre ellos."
---

## Escenario

Una empresa de medios tiene un sitio de noticias, un servicio de transcodificación de video y un conjunto de scripts pequeños que redimensionan imágenes cuando los editores las suben. El tráfico se multiplica por diez cuando hay una gran noticia. El equipo de plataforma pasa la mitad de la semana aplicando parches a servidores y redimensionando clústeres a mano. En una revisión posterior a un incidente, después de que el sitio se puso lento en una noche electoral, el jefe de ingeniería escribe: "Necesitamos la opción de cómputo correcta para cada trabajo, y necesitamos que escale sin nosotros."

## Lo que necesita saber
### Compute Engine: máquinas virtuales en la infraestructura de Google

**Compute Engine** permite crear y ejecutar máquinas virtuales en la infraestructura de Google. Elija el tipo de máquina (CPU, memoria, GPUs), la imagen del sistema operativo, los discos y la red.

Valor de negocio:

- **Control y compatibilidad**: ejecutar casi cualquier software, incluidas apps comerciales que necesitan un sistema operativo específico.
- **Migración rápida**: rehospedar servidores existentes con pocos cambios.
- **Variedad de tipos de máquina**, desde VMs pequeñas de uso general hasta máquinas optimizadas para memoria y para aceleradores.
- **Precios flexibles**: bajo demanda, descuentos por uso comprometido para cargas estables y Spot VMs para trabajo interrumpible.
- **Escalado y resiliencia** con grupos de instancias administrados, autoescalado y balanceo de carga.

La contrapartida: usted administra el sistema operativo, los parches y buena parte del diseño de escalado.

### GKE: Kubernetes administrado para contenedores

**Google Kubernetes Engine (GKE)** es el servicio de Kubernetes administrado de Google. Kubernetes nació en Google, y GKE opera el plano de control por usted. GKE ofrece dos modos:

- **Autopilot**: Google administra los nodos, el escalado y gran parte de la configuración de seguridad. Usted despliega las cargas de trabajo y paga por los recursos que solicitan.
- **Standard**: usted administra los grupos de nodos y tiene más control sobre la configuración.

Valor de negocio: los contenedores se ejecutan igual en todas partes, muchos servicios comparten infraestructura de forma eficiente, los despliegues y las reversiones son rápidos, y la plataforma escala y se repara sola. GKE encaja con organizaciones que ejecutan muchos servicios en contenedores o que necesitan la portabilidad de Kubernetes.

### Cloud Run: contenedores serverless

**Cloud Run** es una plataforma serverless totalmente administrada para ejecutar contenedores. Despliega una imagen de contenedor o código fuente; Cloud Run le da un endpoint HTTPS, lo escala según las solicitudes y puede escalar a cero cuando no hay tráfico.

Valor de negocio: no hay servidores ni clústeres que administrar, usted paga por lo que usa, el despliegue es rápido y el escalado es automático para el tráfico con picos. Encaja con apps web, APIs y trabajos en segundo plano empaquetados como contenedores.

### Cloud Run functions: código basado en eventos

**Cloud Run functions** (antes Cloud Functions) ejecuta pequeños fragmentos de código en respuesta a eventos o solicitudes HTTP, como un archivo que llega a un bucket de Cloud Storage o un mensaje en un topic de Pub/Sub. Usted escribe una función; Google la construye y la ejecuta en Cloud Run.

Valor de negocio: muy poco que administrar, rapidez para construir lógica de integración y automatizaciones, y un costo ligado a los eventos reales.

### Cómo elegir

| Opción | Usted administra | Escala | Ideal para |
|---|---|---|---|
| Compute Engine | SO, software, diseño de escalado | Con grupos de instancias | Apps heredadas y comerciales, control total, hardware especial |
| GKE | Cargas de trabajo (Autopilot) o también nodos (Standard) | Pods y nodos | Muchos servicios en contenedores, portabilidad de Kubernetes |
| Cloud Run | Contenedor o código fuente | Automáticamente, incluso a cero | Apps web y APIs en contenedores, tráfico con picos |
| Cloud Run functions | Una función | Por evento | Código de integración y automatización basado en eventos |

Una regla práctica: elija la opción más administrada que cumpla la necesidad técnica. Vaya hacia las VMs solo cuando necesite el control.

### Escalar y pagar con cada opción

Cada opción escala y cobra de forma distinta, y eso a menudo decide la elección. Compute Engine cobra el tiempo de VM mientras la VM está encendida, esté ocupada o no, así que las VMs ociosas cuestan dinero. Los grupos de instancias administrados pueden agregar y quitar VMs, pero siempre hay un mínimo. GKE Autopilot cobra los recursos que solicitan sus cargas de trabajo, y Standard cobra los nodos que ejecuta. Cloud Run cobra los recursos usados mientras se atienden solicitudes (o el tiempo de instancia si elige esa opción) y puede escalar a cero, así que un servicio sin tráfico de noche cuesta poco. Cloud Run functions cobra por invocación y por tiempo de cómputo. Para cargas con largos periodos tranquilos y picos cortos, las opciones serverless suelen ganar en costo. Para cargas estables y pesadas que funcionan todo el día, las VMs o GKE con descuentos por uso comprometido pueden ser más baratos. Los líderes deberían pedir el patrón de tráfico antes de aprobar una plataforma.

### Portabilidad

Los contenedores son el hilo común. Una imagen de contenedor construida para Cloud Run también puede ejecutarse en GKE, y al revés, porque ambos usan imágenes de contenedor estándar. Eso mantiene abiertas las opciones: un equipo puede empezar en Cloud Run y pasar a GKE después si necesita más control.

## Cómo funciona en la práctica

El jefe de ingeniería asigna cada carga de trabajo.

```text
Workload                    Today                Target                Reason
News website (stateless)    6 VMs, manual scale  Cloud Run             10x spikes, scale to zero at night
Video transcoding           4 big VMs            GKE Autopilot         many parallel container jobs
Image resize on upload      cron script on VM    Cloud Run functions   trigger: Cloud Storage object finalized
Licensed ad server          2 VMs (vendor OS)    Compute Engine        vendor certifies only its OS image
```

### Otra noche electoral

En el siguiente gran evento, Cloud Run agrega instancias en segundos a medida que suben las solicitudes, y luego las quita cuando baja el tráfico. El servicio de transcodificación encola trabajos que GKE ejecuta en contenedores en paralelo. Cada subida de imagen dispara una función que escribe miniaturas, sin ningún servidor esperando ocioso. Solo el servidor de anuncios sigue en VMs, en un grupo de instancias administrado con autoescalado.

### Qué gana el equipo

Los parches se reducen a las dos VMs del servidor de anuncios. La factura sigue al tráfico en lugar de a la capacidad pico. Los lanzamientos se convierten en despliegues de contenedores que pueden revertirse en minutos. Ahora el equipo dedica su tiempo a funciones del producto.

## Errores comunes

- **Usar VMs para todo.** Muchas cargas web funcionan mejor y más barato en Cloud Run.
- **Elegir GKE para una sola app pequeña.** Kubernetes agrega conceptos; Cloud Run puede bastar.
- **Olvidar que escalar a cero tiene un costo.** La primera solicitud después de un periodo ocioso puede ser más lenta; configure instancias mínimas si eso importa.
- **Tratar las funciones como una plataforma de aplicaciones completa.** Las funciones encajan con tareas pequeñas basadas en eventos; los servicios más grandes van en Cloud Run o GKE.
- **Ignorar las licencias.** Algún software comercial solo tiene soporte en VMs específicas.

## Enfoque del examen

- Explique el valor de negocio de Compute Engine para ejecutar VMs.
- Explique el valor de negocio de GKE para desplegar y administrar contenedores, incluido Autopilot.
- Explique el valor de negocio de serverless con Cloud Run y Cloud Run functions.
- Elija la opción de cómputo que encaje con las necesidades de control, el patrón de tráfico y el esfuerzo del equipo.

## Resumen

- Compute Engine: VMs con control total y precios flexibles.
- GKE: Kubernetes administrado; Autopilot administra los nodos por usted.
- Cloud Run: contenedores serverless que escalan con las solicitudes, incluso a cero.
- Cloud Run functions: código basado en eventos con una administración mínima.
- Elija la opción más administrada que siga cumpliendo el requisito.
