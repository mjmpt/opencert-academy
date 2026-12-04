---
id: cdl-l-1.2
exam: gcp-cdl
lang: es
title: "Modelos de nube y modelos de servicio: nube privada, híbrida, multicloud, IaaS, PaaS y SaaS"
summary: "Cuándo una organización elige nube privada, nube híbrida o multicloud, y cómo IaaS, PaaS y SaaS reparten el trabajo entre cliente y proveedor."
---

## Escenario

Un grupo hospitalario tiene tres problemas sobre el escritorio del director de TI. Primero, las historias clínicas deben quedarse en su propio centro de datos por ahora, porque una revisión del regulador sigue abierta. Segundo, el equipo de analítica quiere usar BigQuery y los modelos de IA de Google. Tercero, el grupo acaba de comprar una cadena de clínicas más pequeña que ejecuta todo en otro proveedor de nube. Un ticket del CIO pregunta: "¿Qué modelo de nube estamos usando realmente, y qué modelo de servicio debe usar cada sistema nuevo?"

Responder requiere dos conjuntos de palabras. Los **modelos de nube** (también llamados modelos de implementación o arquitecturas) describen *dónde* corren las cargas de trabajo. Los **modelos de servicio** describen *cuánto* de la pila administra el proveedor.

## Lo que necesita saber
### Nube privada

Una **nube privada** es infraestructura de estilo nube usada por una sola organización. Puede correr en el centro de datos de la organización o estar alojada por un proveedor. Ofrece autoservicio y automatización, pero la organización se queda con la planificación de capacidad y, a menudo, con el hardware.

Casos de uso: requisitos estrictos de regulación o de residencia de datos, cargas muy predecibles o sistemas que aún no pueden moverse. La contrapartida es costo y velocidad: sigue comprando para el pico y no obtiene la variedad de servicios administrados del proveedor.

### Nube híbrida

Una **nube híbrida** combina infraestructura local o privada con nube pública, y las conecta para que cargas y datos trabajen juntos. Las historias clínicas del hospital se quedan en el sitio mientras la analítica corre en Google Cloud. Eso es híbrido.

Beneficios: avanzar a su propio ritmo, mantener sistemas sensibles en el sitio, usar la nube en los picos y aplicar la analítica y la IA de la nube a datos que están en parte en el sitio. La contrapartida es la complejidad: dos entornos que proteger, conectar y operar.

### Multicloud

**Multicloud** significa usar servicios de más de un proveedor de nube pública. La cadena de clínicas en otro proveedor, sumada a los proyectos del grupo en Google Cloud, hace que el hospital sea multicloud.

Motivos para elegirla: usar el mejor servicio de cada proveedor, cumplir necesidades regionales o regulatorias, evitar depender de un solo proveedor o simplemente por fusiones. La contrapartida, otra vez, es la complejidad. Los estándares abiertos y las herramientas portables como Kubernetes la reducen.

| Modelo | Dónde corren las cargas | Motivo típico | Principal contrapartida |
|---|---|---|---|
| Nube privada | Dedicada a una organización | Control, regulación, carga predecible | La capacidad y el costo de hardware siguen siendo suyos |
| Nube híbrida | Local más nube pública, conectadas | Cambio gradual, datos que deben quedarse en el sitio | Dos entornos que operar y conectar |
| Multicloud | Dos o más nubes públicas | Lo mejor de cada uno, fusiones, evitar dependencia | Más habilidades y herramientas, gobernanza más difícil |

Híbrida y multicloud no se excluyen. Muchas organizaciones grandes son ambas cosas.

### Los modelos de servicio

Los modelos de servicio describen quién administra cada capa de la pila: red, almacenamiento, servidores, virtualización, sistema operativo, runtime, datos y la aplicación misma.

- **Infraestructura como servicio (IaaS)**: el proveedor opera la infraestructura física y la virtualización. Usted administra el sistema operativo, el runtime, la aplicación y los datos. Las máquinas virtuales de Compute Engine son IaaS. Beneficio: máximo control y compatibilidad con el software existente. Contrapartida: parchea y opera más.
- **Plataforma como servicio (PaaS)**: el proveedor también opera el sistema operativo y el runtime. Usted aporta código y datos. Cloud Run y App Engine son ejemplos. Beneficio: los desarrolladores se enfocan en el código; el escalado lo resuelve la plataforma. Contrapartida: menos control sobre la plataforma subyacente.
- **Software como servicio (SaaS)**: el proveedor entrega una aplicación completa. Usted la configura y administra sus datos y usuarios. Google Workspace y Looker son ejemplos de software entregado como servicio. Beneficio: la adopción más rápida, sin trabajo de infraestructura. Contrapartida: la menor personalización.

| Capa | Local | IaaS | PaaS | SaaS |
|---|---|---|---|---|
| Aplicación y datos | Usted | Usted | Usted | El proveedor opera la app; usted es dueño de los datos y la configuración |
| Runtime y SO | Usted | Usted | Proveedor | Proveedor |
| Virtualización y servidores | Usted | Proveedor | Proveedor | Proveedor |
| Instalaciones y red | Usted | Proveedor | Proveedor | Proveedor |

La regla general: al pasar de IaaS hacia SaaS, cedes control y ganas velocidad y menos trabajo operativo.

### La responsabilidad compartida sigue al modelo

Las tareas de seguridad siguen la misma división. En todos los modelos, el cliente sigue siendo responsable de sus datos, sus usuarios y quién tiene acceso. En IaaS el cliente también parchea el sistema operativo invitado. En SaaS, el proveedor hace casi todo lo demás.

## Cómo funciona en la práctica

El director de TI asigna a cada sistema nuevo un modelo de nube y un modelo de servicio.

```text
System                       Cloud model    Service model   Why
Patient records (EHR)        private/on-prem none (stays)   regulator review open
Records analytics            hybrid         PaaS (BigQuery) query copies of data in the cloud
Clinic chain booking app     multicloud     SaaS (vendor)   came with the acquisition
New patient portal           public cloud   PaaS (Cloud Run) small team, needs to scale
Legacy imaging server        public cloud   IaaS (VMs)      vendor supports only its own OS image
Staff email and documents    public cloud   SaaS            no reason to run it ourselves
```

### Leer el resultado

El hospital es a la vez híbrido (local más Google Cloud) y multicloud (Google Cloud más otro proveedor). Cada sistema nuevo recibe el modelo de servicio más administrado que aún cumple sus necesidades. El servidor heredado de imágenes necesita IaaS porque su proveedor solo certifica una imagen específica de sistema operativo. El portal de pacientes recibe PaaS, para que los dos desarrolladores no parcheen servidores.

### Cuándo revisar

La elección no es permanente. Cuando cierre la revisión del regulador, el sistema de historias clínicas podrá pasar a Google Cloud. Una VM migrada tal cual podrá reconstruirse después como un servicio PaaS en contenedores. Los líderes deben esperar que la combinación cambie con el tiempo.

## Errores comunes

- **Llamar multicloud a cualquier uso de dos entornos.** Local más una nube pública es híbrido. Multicloud significa dos o más nubes públicas.
- **Elegir IaaS por costumbre.** Los equipos acostumbrados a servidores suelen elegir VM cuando una plataforma administrada eliminaría el trabajo de parches y escalado.
- **Suponer que SaaS elimina toda la responsabilidad del cliente.** Siga administrando usuarios, accesos y sus datos.
- **Ignorar los costos de conexión y gobernanza.** Híbrido y multicloud requieren redes, identidad y monitoreo que abarquen los entornos.
- **Tratar la nube privada como automáticamente más segura.** La seguridad depende de controles y operación, no solo de la ubicación.

## Enfoque del examen

- Asociar una situación de negocio con nube privada, nube híbrida o multicloud, con su beneficio y contrapartida.
- Explicar quién administra qué en IaaS, PaaS y SaaS.
- Elegir el modelo de servicio que equilibra control con velocidad y esfuerzo operativo.
- Reconocer que la responsabilidad sobre datos y accesos queda en el cliente en todos los modelos.

## Resumen

- Nube privada: dedicada a una organización, más control, más costo.
- Nube híbrida: local más nube pública, conectadas.
- Multicloud: dos o más proveedores de nube pública.
- IaaS da más control; SaaS da menos trabajo; PaaS queda en el medio.
- Ir hacia SaaS cambia control por velocidad y menos operación.
- El cliente siempre es dueño de sus datos, usuarios y decisiones de acceso.
