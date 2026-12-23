---
id: netp-l-3.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.3]
lang: es
title: "Recuperación ante desastres: RPO, RTO, sitios de recuperación y alta disponibilidad"
summary: "Conceptos de recuperación ante desastres y disponibilidad para redes: RPO, RTO, MTTR y MTBF, sitios fríos, templados y calientes, diseños activo-activo y activo-pasivo, copias de seguridad y pruebas de recuperación."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/recovery_point_objective
    title: "Recovery point objective (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["recovery point objective"]
  - url: https://csrc.nist.gov/glossary/term/recovery_time_objective
    title: "Recovery time objective (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["recovery time objective"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/final
    title: "NIST SP 800-34 Rev. 1, Contingency Planning Guide"
    checked: 2026-11-24
    expect: ["contingency planning"]
  - url: https://csrc.nist.gov/glossary/term/hot_site
    title: "Hot site (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["hot site"]
  - url: https://csrc.nist.gov/glossary/term/warm_site
    title: "Warm site (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["warm site"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Fallo de almacenamiento pone a prueba la velocidad de restauración frente a RTO
Una oficina regional de seguros perdió su edificio durante tres días después de que una tubería rota inundara la planta baja, incluida la sala de servidores y de red. El personal no podía atender llamadas de clientes ni abrir los expedientes de las pólizas. La aseguradora tenía copias de seguridad, pero estaban en un NAS en la misma sala. El consejo pregunta ahora al responsable de TI: cuánto tiempo podemos estar caídos, cuántos datos podemos perder y cuánto costaría hacerlo mejor. Esta lección ofrece el vocabulario y las opciones para responder a esa pregunta.
:::

## Comparar RPO, RTO, MTBF, MTTR y sitios frío, tibio y caliente

### Las cifras clave

- **Objetivo de punto de recuperación (RPO)**: la cantidad máxima de datos, medida en tiempo, que el negocio acepta perder. Un RPO de 4 horas significa copias de seguridad o replicación al menos cada 4 horas.
- **Objetivo de tiempo de recuperación (RTO)**: el tiempo máximo para restaurar un servicio tras una interrupción.
- **Tiempo máximo tolerable de inactividad (MTD)**: la caída más larga antes de que el daño sea inaceptable. El RTO debe ser más corto que el MTD.
- **Tiempo medio entre fallos (MTBF)**: tiempo medio que funciona un componente antes de fallar. Cuanto más alto, mejor.
- **Tiempo medio de reparación o restauración (MTTR)**: tiempo medio para arreglarlo. Cuanto más bajo, mejor.

Un **análisis de impacto en el negocio (BIA)** identifica los procesos críticos y sus RPO, RTO y MTD, y es el punto de partida de cualquier plan.

### Sitios de recuperación

| Tipo de sitio | Qué está listo | Tiempo de recuperación | Coste |
|---|---|---|---|
| Sitio frío | Espacio, energía, refrigeración, quizá circuitos de red; sin equipos ni datos | De días a semanas | El más bajo |
| Sitio templado | Equipos instalados, algo de conectividad, datos restaurados desde copias | De horas a días | Medio |
| Sitio caliente | Equipos, datos actuales (replicados), listo para asumir el servicio | De minutos a horas | El más alto |
| Sitio en la nube | Recursos en un proveedor de nube, iniciados o escalados bajo demanda | De minutos a horas, según el diseño | Pago por uso más replicación |

### Diseños de alta disponibilidad

- **Activo-pasivo**: un sistema gestiona el tráfico y un equipo de reserva toma el relevo si hay un fallo (por ejemplo, un par de cortafuegos). Es sencillo, pero el equipo de reserva debe probarse.
- **Activo-activo**: los dos sistemas gestionan tráfico a la vez y comparten la carga; si uno falla, el otro lleva todo. Cada uno debe dimensionarse para soportar la carga completa por sí solo.
- **Redundancia** en cada capa: dos circuitos de Internet de proveedores y rutas distintos, fuentes de alimentación redundantes, agregación de enlaces, protocolos de redundancia del primer salto (VRRP, HSRP) para las puertas de enlace predeterminadas, cortafuegos en clúster.
- **Diversidad**: dos circuitos que comparten el mismo conducto o el mismo armario de calle fallan juntos. Pida a los proveedores diversidad de trayectos.

### Copias de seguridad

- Las copias **completas**, **incrementales** (cambios desde la última copia de cualquier tipo) y **diferenciales** (cambios desde la última copia completa) equilibran el tiempo de copia frente al tiempo de restauración.
- La **regla 3-2-1**: tres copias de los datos, en dos soportes distintos, y una copia fuera de la sede (o sin conexión, o inmutable, lo que también protege frente al ransomware).
- Haga copia de seguridad de las **configuraciones de los dispositivos de red** además de los datos.
- Las **instantáneas (snapshots)** son rápidas, pero a menudo viven en el mismo sistema; no sustituyen a las copias fuera de la sede.

### Probar el plan

Un plan que nunca se ha probado suele fallar. Métodos de prueba, de ligero a pesado:

- **Ejercicio de mesa**: recorrer un escenario en una reunión.
- **Pruebas de validación**: restaurar una copia de seguridad, hacer conmutar un sistema.
- **Procesamiento en paralelo**: ejecutar el sitio de recuperación junto a producción.
- **Conmutación completa**: trasladar producción al sitio de recuperación.

Registre los tiempos reales de recuperación y compárelos con el RTO.

### Documentos de contingencia

Un **plan de continuidad de negocio (BCP)** mantiene el negocio en marcha durante una interrupción (personas, procesos, lugares de trabajo alternativos); un **plan de recuperación ante desastres (DRP)** restaura los sistemas de TI. Ambos enumeran contactos, funciones, autoridad para decidir, plantillas de comunicación y runbooks paso a paso. Guarde copias impresas o sin conexión, porque los documentos deben estar disponibles cuando la red no lo está.

## Ajustar replicación y clústeres HA a los SLA del negocio

El responsable de TI hace un BIA rápido con los jefes de departamento:

| Servicio | RPO | RTO | Notas |
|---|---|---|---|
| Sistema telefónico (PBX en la nube) | n/a | 1 hora | Necesita Internet desde cualquier sede |
| Base de datos de pólizas | 15 minutos | 4 horas | De cara al cliente |
| Carpetas compartidas | 24 horas | 2 días | Interno |
| Correo electrónico | n/a (nube) | 1 hora | Ya está en un servicio SaaS |

Recomendaciones:

1. **Base de datos de pólizas**: replicar cada 5 minutos a un entorno de recuperación en la nube (un sitio templado en la nube) con un runbook para ponerlo en marcha en menos de 2 horas.
2. **Carpetas compartidas**: copias nocturnas a una copia en la nube inmutable, más instantáneas locales para restauraciones rápidas de archivos sueltos.
3. **Red**: dos circuitos de Internet de dos proveedores con puntos de entrada distintos en el edificio; un par de cortafuegos en modo activo-pasivo; copias nocturnas de la configuración de todos los dispositivos de red en la nube.
4. **Personas**: los portátiles del personal pueden trabajar desde casa con VPN y la aplicación de telefonía en la nube, lo que cubre el RTO del teléfono aunque se pierda el edificio.
5. **Pruebas**: un ejercicio de mesa cada trimestre y una prueba completa de conmutación de la base de datos dos veces al año.

El consejo acepta el coste tras compararlo con los tres días de caída, que costaron más en negocio perdido que todo el presupuesto anual de recuperación.

Realice simulacros cronometrados de restauración al menos dos veces al año.

:::predict ¿Qué métrica define la antigüedad máxima aceptable de datos perdidos durante una interrupción?
El objetivo de punto de recuperación (RPO) define cuánta pérdida de datos tolera el negocio.
:::

:::warning Evitar confiar en respaldos sin probar o réplicas en una sola región
- **Copias de seguridad en la misma sala que producción.** Una inundación o un incendio destruye las dos. Guarde una copia fuera de la sede o en la nube.
- **No probar nunca las restauraciones.** Las copias pueden estar incompletas o corruptas. Restaure con regularidad.
- **Dos circuitos por la misma trayectoria física.** Una excavadora corta los dos. Pida diversidad de trayectos.
- **Nodos activo-activo dimensionados al 50 por ciento cada uno.** Cuando uno falla, el otro no puede soportar la carga. Dimensione cada uno para la carga completa.
- **RTO fijado sin contar con el negocio.** Las suposiciones de TI no coinciden con las necesidades del negocio. Use un BIA.
- **Olvidar las configuraciones de los dispositivos de red.** Reconstruir un cortafuegos de memoria retrasa la recuperación. Haga copias de ellas.
- **Olvidar a las personas y los accesos en el plan.** El personal necesita saber adónde ir, cómo conectarse y a quién llamar. Un plan que cubre los servidores pero no la capacidad de VPN, los portátiles y las listas de contactos falla la primera mañana de un desastre.
:::

:::exam-lens Calcular niveles de sitios de recuperación y disponibilidad
- Defina RPO, RTO, MTD, MTBF y MTTR y aplíquelos en un escenario.
- Compare los sitios de recuperación fríos, templados, calientes y en la nube.
- Explique los diseños activo-activo y activo-pasivo, y la redundancia en cada capa.
- Explique los tipos de copia de seguridad, el enfoque 3-2-1 y los métodos de prueba de DR.

Puntos clave:

- El RPO limita la pérdida de datos; el RTO limita la inactividad; ambos salen de un análisis de impacto en el negocio.
- Los sitios de recuperación equilibran coste y tiempo de recuperación: frío, templado, caliente, nube.
- Los componentes redundantes y diversos, y los pares de alta disponibilidad, eliminan los puntos únicos de fallo.
- Las copias de seguridad necesitan copias fuera de la sede o inmutables, y pruebas de restauración periódicas.
- Pruebe el plan y compare los tiempos reales de recuperación con los objetivos.
:::
