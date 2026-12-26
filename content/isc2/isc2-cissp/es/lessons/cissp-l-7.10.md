---
id: cissp-l-7.10
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.10
lang: es
title: Implementar estrategias de recuperación
summary: Tipos de copias de seguridad y estrategias de almacenamiento, opciones de sitio de recuperación, múltiples sitios de procesamiento, resiliencia
  del sistema, alta disponibilidad, calidad de servicio y tolerancia a fallos, elegidos para cumplir los objetivos de RTO y RPO.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
  title: SP 800-34 Rev. 1, Contingency Planning Guide for Federal Information Systems (NIST)
  checked: 2026-11-25
  expect:
  - contingency planning
- url: https://csrc.nist.gov/glossary/term/hot_site
  title: Hot site (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - hot site
- url: https://csrc.nist.gov/glossary/term/redundant_array_of_independent_disks
  title: Redundant array of independent disks (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - redundant array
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
Una farmacia en línea de tamaño medio completa un análisis de impacto en el negocio. El sistema de pedidos puede estar caído como máximo dos horas y puede perder como máximo cinco minutos de pedidos. El sistema financiero puede estar caído hasta tres días y perder como máximo un día de datos. La configuración actual de la empresa no cumple ninguno de los dos objetivos: copias de seguridad nocturnas en un NAS de la misma sala de servidores y ningún segundo sitio. Cuando la directora financiera ve las cifras, pide al director de TI una estrategia de recuperación para cada sistema, con costes, antes de la próxima reunión presupuestaria. Esta lección cubre los bloques básicos: copias de seguridad, sitios, resiliencia, alta disponibilidad y tolerancia a fallos.
:::

## Lo que necesita saber
### Los objetivos de recuperación determinan la estrategia

El análisis de impacto en el negocio fija los objetivos:

- **Objetivo de tiempo de recuperación (RTO)**: el tiempo máximo aceptable para restaurar un sistema o proceso tras una interrupción.
- **Objetivo de punto de recuperación (RPO)**: la pérdida máxima aceptable de datos, medida en tiempo.
- **Tiempo máximo tolerable de inactividad (MTD)**: el tiempo total que el negocio puede sobrevivir sin un proceso; el RTO debe caber dentro de él.

Los RTO y los RPO más bajos cuestan más. La estrategia ajusta el gasto al valor de cada sistema. NIST SP 800-34 describe cómo las estrategias de contingencia se derivan de estos objetivos.

### Tipos de copia de seguridad

| Tipo | Qué copia | Velocidad de copia | Lo que necesita la restauración |
|---|---|---|---|
| Completa | Todos los datos seleccionados | La más lenta | Solo la copia completa |
| Incremental | Los cambios desde la última copia de cualquier tipo | La más rápida | La última completa más todas las incrementales posteriores |
| Diferencial | Los cambios desde la última copia completa | Media, crece cada día | La última completa más la diferencial más reciente |

Otras técnicas: las **instantáneas** (copias puntuales de volúmenes o máquinas virtuales, rápidas pero a menudo en el mismo almacenamiento), la **replicación** (copia continua o casi continua en otro sistema, que permite un RPO muy bajo, pero que también replica la corrupción y los borrados) y el **journaling** (registros de transacciones que pueden reproducirse).

### Estrategias de almacenamiento de copias

- Siga la idea habitual **3-2-1**: al menos tres copias, en dos soportes o sistemas distintos, y una fuera de la sede.
- Mantenga al menos una copia **sin conexión o inmutable**, porque el ransomware ataca las copias accesibles.
- **Cifre** las copias de seguridad y proteja las claves por separado.
- Use el **almacenamiento electrónico en bóveda** (transferencia masiva de copias a una ubicación externa) o el **journaling remoto** (transferencia de registros de transacciones) para llevar los datos fuera de la sede.
- **Pruebe las restauraciones** con regularidad; una copia solo queda demostrada con una restauración correcta.

### Sitios de recuperación

| Sitio | Qué tiene | Tiempo de recuperación | Coste |
|---|---|---|---|
| Sitio caliente (hot) | Totalmente equipado, datos actuales o casi actuales, listo para funcionar | Minutos a horas | El más alto |
| Sitio templado (warm) | Equipos y conectividad; los datos deben restaurarse | Horas a días | Medio |
| Sitio frío (cold) | Solo espacio, energía y refrigeración | Días a semanas | El más bajo |
| Sitio móvil | Equipos en un remolque o contenedor, trasladados donde haga falta | Variable | Medio |
| Acuerdo recíproco | Otra organización le aloja en caso de desastre | Incierto | Bajo, pero difícil de exigir |
| Recuperación en la nube | Sistemas replicados o imágenes que se arrancan bajo demanda en la nube | Minutos a horas | Se paga sobre todo por el uso |

### Múltiples sitios de procesamiento

Ejecutar las cargas de trabajo en modo **activo-activo** en dos o más sitios significa que la caída de uno solo reduce la capacidad. El modo **activo-pasivo** mantiene un sitio en espera listo para asumir la carga. Los sitios deben estar lo bastante lejos entre sí como para no compartir el mismo desastre regional.

### Resiliencia, alta disponibilidad y tolerancia a fallos

- La **tolerancia a fallos** permite que un sistema siga funcionando cuando falla un componente, sin interrupción: fuentes de alimentación redundantes, **RAID**, rutas de red redundantes.
- La **alta disponibilidad (HA)** mantiene un servicio disponible con un tiempo de inactividad mínimo, a menudo mediante agrupamiento (clustering) y conmutación automática por error; puede producirse una interrupción breve.
- La **resiliencia** es la capacidad más amplia de resistir las interrupciones y recuperarse de ellas, incluidas decisiones de diseño como la degradación controlada.

Niveles de RAID que conviene conocer: **RAID 0** reparte los datos sin redundancia (solo rendimiento); **RAID 1** replica en espejo; **RAID 5** reparte los datos con paridad distribuida y sobrevive al fallo de un disco; **RAID 6** usa doble paridad y sobrevive a dos; **RAID 10** combina espejo y reparto. RAID protege frente al fallo de un disco, **no** frente al borrado, la corrupción o el ransomware, así que nunca es una copia de seguridad.

### Calidad de servicio

La **calidad de servicio (QoS)** da prioridad al tráfico crítico, como la voz, la replicación o el procesamiento de pedidos, frente al tráfico menos importante cuando hay congestión, lo que mantiene utilizables los servicios clave en condiciones degradadas.

## Cómo funciona en la práctica

### La estrategia de la farmacia

```text
Sistema de pedidos (RTO 2 h, RPO 5 min)
  Base de datos: replicación síncrona a una región de la nube a 300 km (RPO casi cero)
  Capa de aplicación: imágenes listas en la nube; runbook de conmutación automática (RTO < 1 h)
  Protección frente a corrupción: instantáneas cada 15 min + copia diaria inmutable
  Resiliencia local: servidores de aplicación en clúster, almacenamiento RAID 10, doble fuente de
  alimentación, dos proveedores de Internet

Sistema financiero (RTO 3 días, RPO 24 h)
  Copia completa nocturna en almacenamiento inmutable de la nube; restauración en la nube bajo demanda
  Restauración de prueba trimestral con usuarios de finanzas validando los datos

Todos los sistemas
  Copias 3-2-1; una copia inmutable; cuentas de administración de copias con MFA resistente al phishing
  La QoS da prioridad a la replicación y al tráfico de pedidos en la WAN
```

### Comprobar las cifras

El director de TI lo confirma con una prueba: el cambio al sitio de respaldo del sistema de pedidos tarda 47 minutos, y la pérdida de datos en la prueba es inferior a un minuto. La restauración financiera tarda 9 horas. Ambos cumplen sus objetivos, y los resultados se incluyen en el informe de continuidad del negocio.

### Conciliar la evidencia de recuperación del sistema de pedidos

La base de datos de pedidos de la farmacia informa que una réplica en la región alternativa está en buen estado, pero el ejercicio trimestral de restauración descubre que la imagen de la aplicación allí usa una configuración antigua. La meta del negocio es restaurar el servicio en dos horas y perder como máximo cinco minutos de pedidos. El estado de replicación por sí solo no demuestra que el servicio completo pueda cumplir el RTO, y tampoco protege contra todas las formas de corrupción. La persona responsable de recuperación registra el punto de replicación observado, mide cuánto tarda en iniciarse la aplicación con la configuración actual y pide a la persona responsable de pedidos que verifique una muestra de los pedidos recuperados. El equipo también confirma que sigue disponible una copia de seguridad inmutable por si los datos replicados no se pueden usar. Registra el tiempo de restauración y el punto de recuperación medidos frente a las metas, y asigna la actualización de la imagen y la repetición del ejercicio. Esta evidencia justifica la estrategia con más claridad que un estado verde de las copias de seguridad. También distingue una copia rápida de un servicio de negocio recuperable y conserva una vía de recuperación independiente para datos dañados o eliminados.

:::predict La réplica de la base de datos de pedidos está actualizada, pero la región alternativa tiene una configuración antigua de la aplicación. Las metas del negocio son un RTO de dos horas y un RPO de cinco minutos. ¿Basta el estado de la réplica para afirmar que se está preparado para la recuperación?
No. Mida la restauración del servicio completo con la configuración correcta de la aplicación, haga que la persona responsable del negocio verifique los pedidos recuperados y compare el tiempo transcurrido y la pérdida de datos con ambas metas. Conserve la copia de seguridad inmutable como una opción de recuperación independiente, porque la replicación también puede copiar datos dañados o eliminados.
:::

:::warning Errores comunes
- **Tratar RAID o la replicación como copia de seguridad.** Ambos copian los borrados y la corrupción.
- **Copias en la misma sala que los servidores.** Un incendio o un ataque de ransomware se lleva ambas.
- **No probar nunca las restauraciones.** Las copias sin probar suelen fallar cuando hacen falta.
- **Elegir un sitio frío para un sistema con un RTO de dos horas.** Ajuste el sitio al RTO.
- **Acuerdos recíprocos sin comprobar la capacidad.** El socio puede verse afectado por el mismo suceso.
- **Olvidar la seguridad de las copias.** Los atacantes van a por las consolas y las cuentas de copia.
:::

:::exam-lens Enfoque del examen
- Relacione el RTO, el RPO y el MTD con las decisiones de recuperación.
- Compare las copias completas, incrementales y diferenciales y lo que necesitan para restaurar.
- Elija entre sitios caliente, templado, frío, móvil, recíproco y de recuperación en la nube.
- Distingue la tolerancia a fallos, la alta disponibilidad y la resiliencia; conoce los niveles de RAID.
- Explique por qué importan las copias sin conexión o inmutables y las restauraciones de prueba.
:::

## Resumen

- El RTO y el RPO del análisis de impacto en el negocio determinan la estrategia y el coste.
- Las copias incrementales son rápidas de hacer pero lentas de restaurar; las diferenciales están en medio.
- Mantenga copias 3-2-1 con una sin conexión o inmutable, cifrada y probada.
- Los sitios caliente, templado y frío intercambian coste por tiempo de recuperación; la recuperación en la nube añade flexibilidad.
- La tolerancia a fallos evita la interrupción; la alta disponibilidad la minimiza; RAID no es una copia de seguridad.
- La QoS mantiene el tráfico crítico en marcha cuando falta capacidad.
