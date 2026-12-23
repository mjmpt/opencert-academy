---
id: cc-l-2.2
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-2.2
lang: es
title: Redundancia, continuidad del negocio y recuperación ante desastres
summary: Cómo la redundancia y la alta disponibilidad mantienen los sistemas en funcionamiento ante fallas de componentes, y cómo el análisis de impacto en el negocio, el RTO, el RPO, las copias de seguridad, los sitios de recuperación y los planes probados mantienen el negocio en marcha ante interrupciones mayores.
sources:
- url: https://csrc.nist.gov/glossary/term/high_availability
  title: High availability (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - high availability
- url: https://csrc.nist.gov/glossary/term/business_continuity_plan
  title: Business continuity plan (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - business continuity plan
- url: https://csrc.nist.gov/glossary/term/disaster_recovery_plan
  title: Disaster recovery plan (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - disaster recovery plan
- url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
  title: SP 800-34 Rev. 1, Contingency Planning Guide (NIST)
  checked: 2026-11-24
  expect:
  - contingency planning
---

:::brief Un corte eléctrico en el centro principal prueba los objetivos RTO y RPO
El centro de despacho de emergencias de una ciudad enruta sus llamadas en dos servidores de un mismo edificio. Una tubería de agua rota inunda la sala de servidores una noche de domingo. Las copias de seguridad están en un NAS dentro de la misma sala. Las llamadas se enrutan a mano, en papel, durante nueve horas. En la revisión posterior, el administrador municipal pide al equipo de seguridad de TI un plan para que la próxima falla, ya sea un disco, un servidor, un edificio o un ataque de ransomware, no detenga el servicio que salva vidas.
:::

## Distinguir redundancia, continuidad de negocio y recuperación ante desastres

### Redundancia y alta disponibilidad

La **redundancia** significa tener más de un componente crítico, de modo que si uno falla, otro asuma su función. Elimina los **puntos únicos de falla**. Formas comunes:

- **Energía**: fuentes de alimentación duales, sistemas de alimentación ininterrumpida (UPS) para cortes breves, generadores para cortes largos.
- **Almacenamiento**: arreglos RAID en los que varios discos guardan los datos, de modo que un disco puede fallar sin pérdida.
- **Servidores**: clústeres de dos o más nodos, de modo que una carga de trabajo se mueve a un nodo sano.
- **Red**: dos proveedores de internet, dos conmutadores, dos cortafuegos en un par de conmutación por falla.
- **Sitios**: una segunda ubicación que puede ejecutar el servicio si se pierde la primera.

La **alta disponibilidad (HA)** es el objetivo al que sirve la redundancia: un sistema que permanece operativo durante un porcentaje de tiempo muy alto, a menudo expresado en "nueves" (99,9 % equivale a unas 8,8 horas de inactividad al año; 99,99 % son menos de una hora). Los diseños de HA usan la **conmutación por falla (failover)**, el cambio automático de un componente averiado a uno de respaldo.

La redundancia no es lo mismo que una copia de seguridad. Un disco en espejo copia al instante un borrado o un cifrado por ransomware. Las copias de seguridad dan una copia separada de un punto anterior en el tiempo.

### Continuidad del negocio y recuperación ante desastres

- La **continuidad del negocio (BC)** mantiene en funcionamiento las **funciones esenciales del negocio** durante y después de una interrupción. Abarca personas, procesos, instalaciones y proveedores, no solo TI. Un **plan de continuidad del negocio (BCP)** describe cómo hacerlo.
- La **recuperación ante desastres (DR)** restablece los **sistemas de TI y los datos** después de un desastre. Un **plan de recuperación ante desastres (DRP)** suele formar parte del esfuerzo de continuidad más amplio.
- La **respuesta a incidentes** atiende un evento de seguridad. Un ataque de ransomware puede empezar como un incidente y activar el plan de DR.

NIST agrupa estos conceptos bajo la **planificación de contingencias**.

### Análisis de impacto en el negocio

Un **análisis de impacto en el negocio (BIA)** identifica qué funciones son más importantes y cuánto tiempo puede sobrevivir el negocio sin ellas. Para cada función establece:

- **Tiempo máximo tolerable de inactividad (MTD)**: el lapso más largo que la función puede estar caída antes de que el daño sea inaceptable.
- **Objetivo de tiempo de recuperación (RTO)**: el tiempo objetivo para restablecer la función o el sistema después de una interrupción. El RTO debe ser menor que el MTD.
- **Objetivo de punto de recuperación (RPO)**: la cantidad máxima aceptable de **pérdida de datos**, medida en tiempo. Un RPO de 15 minutos significa que las copias o la replicación deben capturar los datos al menos cada 15 minutos.

Un RTO y un RPO bajos cuestan más. El BIA permite a los líderes decidir en qué casos ese gasto está justificado.

### Copias de seguridad

Tipos comunes de copias de seguridad:

- **Completa**: copia todo. Fácil de restaurar, lenta y voluminosa.
- **Incremental**: copia los cambios desde la última copia de cualquier tipo. Rápida de hacer, más lenta de restaurar (la completa más cada incremental).
- **Diferencial**: copia los cambios desde la última copia completa. La restauración necesita la completa más la diferencial más reciente.

Una regla común es **3-2-1**: tres copias de los datos, en dos tipos distintos de medios, con una copia **fuera de las instalaciones (off-site)**. Muchas organizaciones agregan una copia **offline o inmutable** que el ransomware no puede cifrar. Las copias de seguridad que nunca se prueban en una restauración no son confiables.

### Sitios de recuperación

- **Sitio caliente**: totalmente equipado, con datos actualizados y sistemas en funcionamiento, listo en minutos u horas. El más costoso.
- **Sitio tibio**: equipos y conectividad instalados, pero los datos y los sistemas deben cargarse. Listo en horas o días.
- **Sitio frío**: solo espacio, energía y refrigeración. Hay que llevar los equipos. Listo en días o semanas. El más barato.
- **Recuperación en la nube**: réplicas o copias de seguridad en una región de nube, que se activan cuando se necesitan; a menudo es una opción tibia o caliente con buena relación costo-efectividad.

### Probar los planes

Los planes deben probarse. Tipos, de menor a mayor intensidad:

- **Revisión de lista de verificación** y **ejercicio de mesa**: las personas recorren el plan sobre el papel.
- **Simulación** o **recorrido** de un escenario con los equipos involucrados.
- **Prueba paralela**: los sistemas de recuperación se encienden y funcionan junto a producción.
- **Prueba de interrupción total**: se apaga producción y el sitio de recuperación asume la carga. Es la más realista y la de mayor riesgo.

```oca-lab
{
  "id": "cc-l-2-2-bcdr-triage",
  "type": "branch",
  "title": "Elegir la respuesta BC/DR adecuada ante una caída regional",
  "prompt": "La sala principal pierde energía. La plataforma de pedidos tiene un RPO de 15 minutos y un RTO de 1 hora. Elija el siguiente paso.",
  "trademark": "Simulación en navegador alineada con el esquema oficial del examen ISC2 Certified in Cybersecurity (CC). ISC2 y Certified in Cybersecurity son marcas comerciales de ISC2, Inc. OpenCert Academy no está afiliada a ISC2.",
  "start": "outage",
  "nodes": {
    "outage": {
      "prompt": "El sitio secundario está disponible, pero el restablecimiento eléctrico tardará 8 horas. ¿Qué debe iniciar la coordinación del incidente?",
      "choices": [
        {
          "label": "Activar la conmutación por error hacia el sitio de respaldo warm/hot standby",
          "next": "verify",
          "verdict": "best",
          "outcome": "La restauración inicia dentro del objetivo RTO de 1 hora",
          "explain": "Esperar 8 horas incumpliría el RTO aprobado existiendo capacidad secundaria."
        },
        {
          "label": "Esperar a que vuelva la energía principal antes de revisar las copias",
          "verdict": "avoid",
          "outcome": "La caída supera ampliamente el RTO de 1 hora",
          "explain": "Los planes BC/DR existen para mantener o restaurar operaciones críticas con rapidez."
        }
      ]
    },
    "verify": {
      "prompt": "El sitio secundario ya está encendido. ¿Qué debe confirmar antes de declarar la recuperación completa?",
      "choices": [
        {
          "label": "Verificar la vigencia de datos frente al RPO de 15 minutos y probar flujos críticos",
          "verdict": "best",
          "outcome": "La recuperación se confirma con integridad y disponibilidad validadas",
          "explain": "La funcionalidad comprobada y la actualidad de datos demuestran que se cumplieron RTO y RPO."
        },
        {
          "label": "Cerrar el incidente en cuanto enciendan los servidores",
          "verdict": "avoid",
          "outcome": "Brechas de replicación o integraciones rotas pasan inadvertidas",
          "explain": "Que un servidor arranque no demuestra que el servicio esté operativo."
        }
      ]
    }
  }
}
```

## Ajustar sitios de respaldo y copias de seguridad a RTO y RPO

El plan del equipo para el despacho:

```text
BIA: enrutamiento de llamadas  MTD 15 min  RTO 5 min   RPO 0 (ninguna llamada perdida)
     Registros CAD             MTD 4 h     RTO 1 h     RPO 5 min
     Nómina                    MTD 5 días  RTO 2 días  RPO 24 h
Redundancia (sitio principal):
  - Dos servidores de enrutamiento en clúster activo/en espera, UPS + generador
  - Dos operadores de red, dos cortafuegos en par de conmutación por falla
Segundo sitio (caliente): clúster de enrutamiento en el edificio del condado, a 12 km,
  replicación síncrona del estado de las llamadas, conmutación probada cada mes
Copias de seguridad: base de datos CAD cada 5 min al segundo sitio; completa nocturna;
  copia inmutable semanal en una bóveda de nube (3-2-1 más offline)
Pruebas: ejercicio de mesa cada trimestre; prueba paralela dos veces al año; una
  prueba de interrupción total al año en una ventana de bajo volumen
```

### Por qué cada decisión

El enrutamiento de llamadas no tolera inactividad ni pérdida de datos, así que tiene un sitio caliente y replicación síncrona, la opción más costosa. La nómina puede esperar días, así que las copias nocturnas y una restauración manual bastan. El gasto se ajusta al impacto.

### La primera prueba completa

Durante la prueba anual, el sitio principal se apaga a las 03:00. El enrutamiento pasa al sitio del condado en 3 minutos, dentro del RTO. El equipo encuentra una brecha: la consola de radio del segundo sitio usa una configuración antigua. Se corrige y se agrega a la lista de verificación mensual.

:::predict Un servicio tolera hasta 15 minutos de pérdida de datos y debe restaurarse en 2 horas. ¿Qué métrica es cada una?
15 minutos corresponde al Recovery Point Objective (RPO) y 2 horas al Recovery Time Objective (RTO).
:::

:::warning No considerar una copia sin probar como un plan de recuperación
- **Tratar RAID o la replicación como copia de seguridad.** Ambas copian de inmediato los errores y el malware.
- **Guardar las copias de seguridad en la misma sala** que los sistemas que protegen.
- **Fijar el RTO y el RPO sin un BIA**, de modo que no coincidan ni con la necesidad del negocio ni con el presupuesto.
- **Nunca probar las restauraciones ni la conmutación por falla.**
- **Pensar que la DR lo cubre todo.** La continuidad también necesita personas, espacio de trabajo y proveedores.
:::

:::exam-lens Evaluar compensaciones entre RTO y RPO ante caídas
- Explicar la redundancia, los puntos únicos de falla, la conmutación por falla y la alta disponibilidad.
- Distinguir la continuidad del negocio, la recuperación ante desastres y la respuesta a incidentes.
- Definir MTD, RTO y RPO y usarlos para elegir soluciones.
- Comparar las copias completas, incrementales y diferenciales, y la regla 3-2-1.
- Comparar los sitios caliente, tibio y frío, y planificar los tipos de prueba.

Puntos clave:

- La redundancia elimina los puntos únicos de falla y respalda la alta disponibilidad.
- La continuidad mantiene las funciones esenciales en marcha; la DR restablece TI después de un desastre.
- Un BIA fija el MTD, el RTO y el RPO para cada función.
- Las copias de seguridad necesitan copias fuera de sitio y offline, y pruebas de restauración periódicas.
- Los sitios caliente, tibio y frío equilibran costo frente a velocidad de recuperación.
:::
