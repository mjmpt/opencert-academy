---
id: cc-l-5.2
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-5.2
lang: es
title: 'Operaciones de seguridad: endurecimiento, parches, gestión de configuración y de cambios, y registro'
summary: 'El trabajo diario que mantiene los sistemas seguros: endurecimiento con líneas base seguras, gestión de parches, gestión de configuración y de cambios, y la recolección, protección y revisión de registros, con un SIEM que los reúne.'
sources:
- url: https://csrc.nist.gov/glossary/term/configuration_management
  title: Configuration management (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - configuration management
- url: https://csrc.nist.gov/glossary/term/patch_management
  title: Patch management (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - patch management
- url: https://csrc.nist.gov/glossary/term/log_management
  title: Log management (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - log management
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)
  checked: 2026-12-23
  expect:
  - enterprise patch management
- url: https://csrc.nist.gov/glossary/term/security_information_and_event_management
  title: Security information and event management (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - security information and event management
---

:::brief Un cambio sin aprobar en el firewall provoca una caída en hora punta
Una empresa de logística sufre un ataque de ransomware a través de un equipo de VPN que tenía una falla crítica conocida. El parche llevaba siete semanas disponible. Durante la investigación, el equipo descubre que nadie sabía qué firmware ejecutaba el equipo, que un compañero había cambiado su configuración de administración sin un ticket, y que los registros del equipo se rotaban cada 24 horas, así que se perdieron los primeros días del ataque. Al nuevo responsable de seguridad de operaciones se le pide corregir lo básico para que el próximo ataque quede detenido o sea visible.
:::

## Coordinar endurecimiento, parcheo, gestión de cambios y registros

### Endurecimiento

El **endurecimiento (hardening)** reduce la **superficie de ataque** de un sistema, es decir, el conjunto de formas en que un atacante podría entrar. Pasos típicos:

- Eliminar o deshabilitar los **servicios, puertos, software y cuentas que no se necesitan**.
- **Cambiar las contraseñas y configuraciones predeterminadas**.
- Aplicar **configuraciones de seguridad**, como deshabilitar protocolos antiguos (SMBv1, TLS 1.0) y activar los cortafuegos de host.
- Limitar el acceso administrativo y usar cuentas de administración separadas.
- Activar el registro y la sincronización horaria.

Las organizaciones definen **líneas base seguras**: configuraciones mínimas documentadas para cada tipo de sistema. Los puntos de referencia del sector y las guías de seguridad de los fabricantes ayudan a construirlas. Los sistemas nuevos se crean a partir de la línea base, a menudo con plantillas o imágenes.

### Gestión de parches

La **gestión de parches** es el proceso de identificar, obtener, probar, instalar y verificar los parches (actualizaciones que corrigen fallas o agregan funciones). Un proceso típico:

1. **Inventario**: conocer cada sistema y las versiones de su software.
2. **Monitorear** los avisos de los fabricantes y las fuentes de vulnerabilidades.
3. **Evaluar y priorizar** según la severidad, la exposición (primero lo expuesto a internet) y la explotación conocida.
4. **Probar** en un entorno que no sea de producción, cuando sea posible.
5. **Desplegar** en una ventana planificada, por etapas.
6. **Verificar** que el parche está instalado, a menudo con un escaneo de vulnerabilidades.
7. **Documentar** y gestionar las excepciones.

Los parches críticos para sistemas expuestos a internet, sobre todo los que se explotan activamente, pueden requerir un **cambio de emergencia** en días u horas. Cuando un parche no puede aplicarse, usa **controles compensatorios**, como restringir el acceso, mientras se planifica una solución.

### Gestión de configuración

La **gestión de configuración** mantiene los sistemas en un estado conocido y aprobado durante toda su vida. Incluye:

- Una **línea base de configuración** para cada sistema.
- Una **base de datos de gestión de configuración (CMDB)** o un inventario que registre hardware, software, versiones y responsables.
- **Detección de desviaciones (drift)**: herramientas que comparan la configuración real con la línea base y marcan las diferencias.

### Gestión de cambios

La **gestión de cambios** controla cómo se solicitan, evalúan, aprueban, implementan y revisan los cambios en los sistemas, para que no causen caídas ni brechas de seguridad. Pasos típicos:

1. **Solicitud** con descripción, motivo y plan.
2. **Evaluación de impacto y de riesgo**, incluido el impacto en la seguridad.
3. **Aprobación** por la autoridad adecuada, a menudo un **comité de cambios (CAB)** para cambios significativos.
4. **Pruebas** y un **plan de reversión**.
5. **Implementación** en una ventana programada.
6. **Revisión y documentación**, actualizando la línea base.

Tipos: **estándar** (preaprobado, de bajo riesgo, rutinario), **normal** (requiere evaluación y aprobación) y **de emergencia** (correcciones urgentes con aprobación rápida, documentadas después). Los cambios no autorizados son en sí mismos eventos de seguridad.

### Registro y monitorización

Los **registros (logs)** documentan eventos: inicios de sesión, fallos, cambios de privilegios, cambios de configuración, conexiones de red, errores de aplicaciones. La **gestión de registros** abarca generarlos, transmitirlos, almacenarlos, analizarlos y eliminarlos. Buenas prácticas:

- Registrar los eventos que importan (autenticación, acciones de administración, alertas de las herramientas de seguridad).
- **Sincronizar la hora** entre los sistemas (NTP) para poder correlacionar los eventos.
- **Centralizar** los registros fuera del sistema de origen, para que un atacante no pueda borrarlos fácilmente.
- **Proteger la integridad** con control de acceso y almacenamiento de solo escritura donde sea necesario.
- **Conservar** los registros el tiempo suficiente para las investigaciones y las obligaciones legales.
- **Revisarlos**, de forma automática y por personas.

Un **SIEM (gestión de información y eventos de seguridad)** recoge registros de muchas fuentes, los normaliza, correlaciona los eventos, genera alertas y apoya las investigaciones. Muchos SIEM agregan funciones **SOAR** para automatizar pasos de respuesta.

### Otras operaciones diarias

- **Escaneo de vulnerabilidades** según un calendario (se trata en las pruebas de seguridad).
- Gestión de la **protección de endpoints**.
- Verificación de **copias de seguridad** y pruebas de restauración.
- **Revisiones de cuentas** y eliminación de cuentas obsoletas.

### Vigilar a los que vigilan

Las herramientas de seguridad pueden fallar en silencio. Un agente deja de enviar registros, un escáner pierde sus credenciales, una regla del SIEM se rompe tras una actualización. Los buenos equipos de operaciones vigilan el estado de sus propias herramientas: alertas cuando una fuente de registros se queda sin datos por más de una hora, un informe semanal de la cobertura de los escáneres y una verificación de que cada servidor nuevo aparece en el SIEM. Los atacantes suelen intentar desactivar el registro al principio, así que una fuente de registros que de pronto deja de enviar datos puede ser en sí misma una señal de incidente.

## Preservar líneas base y trazabilidad centralizada de auditoría

El programa del responsable de operaciones:

```text
Inventario: CMDB de todos los servidores, dispositivos de red, equipos y versiones de firmware
Endurecimiento: línea base por tipo (servidor Windows, Linux, equipo de red)
  - Valores predeterminados cambiados, servicios no usados desactivados, acceso administrativo solo desde el servidor de salto
  - Verificación de desviaciones cada semana; alertas al responsable
Acuerdos de nivel de servicio de parches
  - Estos plazos son objetivos de riesgo de esta organización, no plazos universales de NIST
  - Crítico + expuesto a internet o explotado activamente: 72 horas (cambio de emergencia)
  - Crítico interno: 14 días; Alto: 30 días; los demás: próximo ciclo mensual
  - Escaneo de verificación tras cada ciclo; las excepciones necesitan un control compensatorio
Gestión de cambios
  - Todos los cambios de configuración por tickets; CAB semanal; cambios estándar preaprobados
  - Un cambio no autorizado detectado por la herramienta de desviaciones = incidente de seguridad
Registro
  - Todos los equipos, servidores y sistemas de identidad envían registros al SIEM
  - NTP en cada dispositivo; retención de 13 meses; los administradores no pueden borrar registros
  - Alertas del SIEM: inicios de sesión VPN desde países nuevos, cambios administrativos fuera de ventana
```

### Qué habría cambiado

Con el inventario, el equipo de VPN vulnerable habría aparecido con su versión de firmware. El aviso habría coincidido con él, y como dispositivo expuesto a internet con un exploit conocido, se habría parcheado en 72 horas. Su cambio administrativo habría necesitado un ticket, y la herramienta de desviaciones habría marcado la edición no autorizada. Sus registros habrían estado en el SIEM durante más de un año, no 24 horas.

### Primeros resultados

Tras dos meses, el tiempo para parchear las fallas críticas expuestas a internet baja de 49 días a 3. La herramienta de desviaciones encuentra 12 servidores con configuraciones TLS antiguas, que se corrigen mediante cambios estándar.

Para el equipo de VPN, verifique el modelo y firmware reales frente al aviso del fabricante; el inventario podría estar desactualizado. El ticket registra el servicio afectado, la ventana aprobada, la copia de seguridad probada, los pasos de recuperación, el responsable y quien aprueba. Pruebe primero en una unidad representativa fuera de producción, si está disponible, y despliegue por etapas. Compruebe la disponibilidad de la VPN, el acceso administrativo y los registros de autenticación. Después confirme la versión instalada, repita el análisis de vulnerabilidades y compare la configuración con la línea base. Verifique que los registros sigan llegando al SIEM con la hora sincronizada. Guarde la nota de versión, el ticket, la evidencia y cualquier excepción. NIST SP 800-40 Rev. 4 describe la gestión empresarial de parches como identificar, priorizar, obtener, instalar y verificar parches; no establece un plazo único. Los objetivos de 72 horas, 14 días y 30 días son decisiones de riesgo de esta empresa y deben ajustarse a las obligaciones aplicables.

:::predict ¿Por qué conviene enviar los registros de seguridad a una plataforma central en lugar de guardarlos solo en el servidor local?
El registro centralizado permite correlación entre sistemas y protege los logs frente a borrado o manipulación local.
:::

:::warning No ejecutar cambios de emergencia sin plan de reversión ni registro
- **No tener un inventario completo**, así que algunos sistemas nunca se parchean.
- **Parchear sin verificar** la instalación.
- **Cambios de emergencia sin registro** posterior.
- **Guardar los registros solo en el dispositivo**, donde los atacantes pueden borrarlos.
- **Recolectar registros que nadie revisa.**
:::

:::exam-lens Identificar qué riesgos evita una gestión de cambios sólida
- Describir el endurecimiento y las líneas base seguras.
- Describir el proceso de gestión de parches y la priorización.
- Explicar la gestión de configuración y la detección de desviaciones.
- Describir los pasos de la gestión de cambios y los tipos de cambio.
- Explicar las buenas prácticas de gestión de registros y el papel de un SIEM.

Puntos clave:

- El endurecimiento reduce la superficie de ataque mediante líneas base seguras.
- La gestión de parches necesita inventario, priorización, pruebas, despliegue y verificación.
- La gestión de configuración mantiene los sistemas en una línea base aprobada.
- La gestión de cambios evalúa, aprueba y registra los cambios.
- Los registros centralizados, con hora sincronizada y protegidos, alimentan un SIEM para la detección y la investigación.
:::
