---
id: netp-l-3.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.1]
lang: es
title: "Procesos organizativos: documentación, gestión de cambios y ciclo de vida"
summary: "Los procesos que mantienen estables las redes: documentación (diagramas, inventarios, líneas base), gestión de cambios, gestión de la configuración, gestión de activos y ciclo de vida, y políticas como el uso aceptable y los SLA."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Configuration management (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/pubs/sp/800/128/final
    title: "NIST SP 800-128, Security-Focused Configuration Management"
    checked: 2026-11-24
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/glossary/term/baseline
    title: "Baseline (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["baseline"]
  - url: https://csrc.nist.gov/glossary/term/service_level_agreement
    title: "Service level agreement (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["service level agreement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cambio no aprobado el viernes por la tarde provoca dos horas de caída
Una empresa de logística sufrió una caída de cuatro horas el viernes pasado. Un ingeniero cambió a las 15:00 un ajuste de enrutamiento en el conmutador de núcleo para arreglar un problema pequeño, no lo comunicó a nadie, y el cambio rompió el enlace con el almacén. Nadie más sabía qué había cambiado, la última configuración guardada tenía ocho meses y el diagrama de red seguía mostrando un cortafuegos que ya se había sustituido. La revisión del incidente pide procesos para que esto no vuelva a ocurrir. Esta lección cubre el lado organizativo de las operaciones de red.
:::

## Mantener diagramas, líneas base, SOP y control de cambios

### Documentación

Una buena documentación responde a "qué hay, cómo está conectado y cómo debe comportarse":

- Los **diagramas físicos** muestran dispositivos, racks, tendidos de cable y puertos.
- Los **diagramas lógicos** muestran VLAN, subredes, enrutamiento, VPN y zonas de confianza.
- **Vistas de capa 1, 2 y 3**: muchos equipos mantienen diagramas separados para el cableado, la conmutación y el enrutamiento.
- Los **diagramas de rack** (alzados) muestran qué hay en cada unidad de rack.
- La **gestión de direcciones IP (IPAM)** registra subredes, asignaciones, reservas y nombres DNS.
- El **inventario de activos** enumera hardware y software con números de serie, ubicaciones, responsables, garantía y fechas de soporte.
- Las **líneas base (baselines)** registran el comportamiento normal: ancho de banda, CPU, tasas de error, latencia en distintos momentos. Una línea base le dice si las cifras de hoy son anómalas.
- Los **procedimientos operativos estándar** y los **runbooks** describen paso a paso las tareas rutinarias y de emergencia.

### Gestión de cambios

Un proceso de gestión de cambios hace que los cambios estén planificados, revisados y sean reversibles:

1. **Solicitud**: qué cambiará, por qué, qué sistemas, riesgo, plan de pruebas y **plan de reversión**.
2. **Revisión y aprobación**: un comité de asesoramiento de cambios (CAB) o un aprobador comprueba el riesgo y el momento. Los **cambios estándar** (de bajo riesgo, preaprobados y repetibles) se saltan la revisión completa; los **cambios de emergencia** reciben una aprobación rápida y una revisión posterior.
3. **Programación**: una **ventana de mantenimiento** cuando el impacto es menor, comunicada a los usuarios.
4. **Implementación** siguiendo el plan.
5. **Verificación y documentación**: pruebe, actualice los diagramas y los registros, y cierre el cambio.

### Gestión de la configuración

La gestión de la configuración mantiene los dispositivos en un estado conocido y aprobado:

- **Configuraciones doradas** y plantillas para cada función de dispositivo.
- **Copias de seguridad** de las configuraciones en ejecución después de cada cambio (automatizadas mediante una herramienta de gestión de configuración de red).
- **Control de versiones** para comparar configuraciones a lo largo del tiempo y ver exactamente qué cambió.
- **Detección de deriva**: avisar cuando la configuración de un dispositivo difiere de la línea base aprobada.
- La NIST SP 800-128 describe la gestión de la configuración centrada en la seguridad: planificar, identificar e implementar configuraciones, controlar los cambios y monitorizar.

### Gestión del ciclo de vida

Cada dispositivo tiene un ciclo de vida: planificar, comprar, desplegar, operar, mantener, retirar. Siga las fechas de **fin de vida (EOL)** y **fin de soporte (EOS)** que publican los fabricantes, porque los dispositivos sin actualizaciones de seguridad se convierten en riesgos. Planifique las **actualizaciones de software y firmware**, pruébelas y mantenga un procedimiento de baja que borre configuraciones y datos antes de la eliminación.

### Políticas y acuerdos

| Documento | Finalidad |
|---|---|
| Política de uso aceptable (AUP) | Lo que los usuarios pueden y no pueden hacer en la red |
| Acuerdo de nivel de servicio (SLA) | Compromisos medibles, como una disponibilidad del 99,9 % o una respuesta en 4 horas |
| Memorando de entendimiento (MOU) | Acuerdo menos formal entre las partes |
| Acuerdo de confidencialidad (NDA) | Protege la información confidencial compartida con socios |
| Políticas de contraseñas y de acceso remoto | Reglas para credenciales y uso de VPN |
| Políticas de retención de datos y de respuesta a incidentes | Cuánto tiempo se conservan los registros y los datos; cómo se gestionan los incidentes |

### Gestión de incidentes y de problemas

La gestión de cambios evita algunas caídas, pero otras siguen ocurriendo. Dos procesos relacionados las gestionan:

- La **gestión de incidentes** restablece el servicio lo antes posible: registra el incidente, clasifica su prioridad según impacto y urgencia, lo trabaja, comunica a los usuarios y lo cierra.
- La **gestión de problemas** encuentra y elimina la **causa raíz** para que los incidentes dejen de repetirse. Un registro de problema puede seguir abierto después de cerrar el incidente, hasta que se corrija la causa subyacente (un fallo de firmware, un defecto de diseño).

Los incidentes suelen revelar documentación que falta o cambios que no aparecen en el registro de cambios. Una **revisión posterior al incidente** pregunta qué pasó, por qué, cómo se detectó, cómo se resolvió y qué lo evitará la próxima vez, sin culpar a personas concretas, para que la gente informe con honestidad.

### Endurecimiento y líneas base de seguridad

Una **línea base de seguridad** es el conjunto mínimo de ajustes que debe tener cada dispositivo de un tipo: servicios no utilizados deshabilitados, protocolos de gestión seguros, registros enviados a un servidor central, texto de aviso, y ajustes de contraseñas y AAA. Las herramientas de gestión de configuración comparan cada dispositivo con su línea base e informan de las diferencias, lo que convierte la política en algo que puede comprobar cada día.

## Seguir el ciclo de vida de activos desde compra hasta retiro

La empresa introduce un proceso ligero:

1. **Solicitudes de cambio** en el sistema de tickets, con campos obligatorios: descripción, dispositivos, riesgo (bajo, medio, alto), pasos de prueba, pasos de reversión, ventana y aprobador.
2. **CAB semanal** de 30 minutos para los cambios de riesgo medio y alto; los cambios estándar (por ejemplo añadir una VLAN a un puerto de acceso) están preaprobados.
3. **Ventanas de mantenimiento**: martes y jueves de 21:00 a 23:00 para los cambios en la red de producción.
4. **Copias de seguridad de configuración**: una herramienta entra cada noche en todos los conmutadores, routers y cortafuegos, y también después de cada cambio, guarda las configuraciones en control de versiones y envía un diff:

```
--- core-sw1 2026-11-20
+++ core-sw1 2026-11-21
 router ospf 1
- network 10.20.0.0 0.0.255.255 area 0
+ network 10.20.0.0 0.0.0.255 area 0
```

El error del viernes habría aparecido en este diff de una línea en cuestión de minutos, y la reversión habría costado un solo comando.

5. **Responsable de la documentación** por cada sede, con diagramas revisados cada trimestre y después de cada cambio importante.
6. **Líneas base**: la monitorización guarda 90 días de utilización y latencia de las interfaces, así que la pregunta "¿va lento?" tiene una cifra con la que compararse.

Programe actualizaciones críticas en ventanas aprobadas con respaldos verificados y pruebas de humo.

:::predict ¿Por qué todo ticket de cambio estándar debe incluir un plan de reversión documentado?
Un plan de reversión ofrece una ruta probada para volver al último estado operativo si ocurren fallos.
:::

:::warning Evitar omitir la actualización documental tras un arreglo urgente
- **Cambios sin plan de reversión.** Cuando algo se rompe, la gente improvisa bajo presión. Escriba primero la reversión.
- **Diagramas que nunca se actualizan.** La documentación errónea es peor que no tener ninguna. Haga de la actualización parte del cierre de un cambio.
- **Sin copias de seguridad de la configuración.** Reconstruir de memoria lleva horas. Haga copias automáticas.
- **Cambios de emergencia sin revisión posterior.** La misma emergencia se repite. Revise todos los cambios de emergencia.
- **Ignorar las fechas de fin de soporte.** Los dispositivos sin parches permanecen en la red durante años. Haga seguimiento y planifique los reemplazos.
- **Sin línea base.** No puede distinguir lo normal de lo anómalo. Recoja datos de rendimiento de forma continua.
- **Procesos tan pesados que la gente los evita.** Si un cambio trivial necesita una semana de aprobaciones, los ingenieros empiezan a hacer cambios por su cuenta. Mantenga los cambios estándar preaprobados y rápidos, y dedique el tiempo de revisión solo a los cambios arriesgados.
:::

:::exam-lens Aplicar pasos CAB, SOP y políticas de ciclo de vida
- Identifique los tipos de documentación: diagramas físicos y lógicos, diagramas de rack, IPAM, inventarios, líneas base, SOP.
- Explique los pasos de la gestión de cambios, las aprobaciones, las ventanas de mantenimiento y la reversión.
- Explique la gestión de la configuración, las configuraciones doradas, las copias de seguridad y la deriva.
- Describa la gestión del ciclo de vida (EOL, EOS, actualizaciones, baja) y políticas como AUP, SLA, MOU y NDA.

Puntos clave:

- La documentación registra qué existe, cómo se conecta y cómo es lo normal.
- La gestión de cambios hace que los cambios estén planificados, aprobados, programados y sean reversibles.
- La gestión de la configuración mantiene los dispositivos en un estado aprobado, con copia de seguridad y versionado.
- La gestión del ciclo de vida sigue los dispositivos desde la compra hasta la baja segura.
- Las políticas y los acuerdos fijan reglas y compromisos medibles.
:::
