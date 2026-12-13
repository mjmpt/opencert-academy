---
id: cysa-l-4.2
exam: cysa
lang: es
title: Informes y comunicación en operaciones de seguridad y respuesta a incidentes
summary: 'Cómo comunicarse durante y después de incidentes: partes interesadas y escalamiento, notificaciones regulatorias y a clientes, informes, análisis de causa raíz, lecciones aprendidas y métricas SOC como tiempos medios de detección y respuesta.'
---

## Escenario

Una empresa de logística contuvo un ataque de ransomware que cifró dos servidores de gestión de almacén. Las operaciones se interrumpieron durante nueve horas. Ahora, el director ejecutivo quiere un informe para la junta, el equipo legal pregunta si se debe notificar a clientes y reguladores, la aseguradora solicita una cronología y el responsable del SOC quiere saber por qué el ataque se detectó después de iniciarse el cifrado. Una comunicación clara y precisa importa tanto como la respuesta técnica.

## Lo que necesita saber

### Partes interesadas y escalamiento

Durante un incidente, distintos grupos necesitan información distinta en momentos diferentes:

| Parte interesada | Información necesaria | Canal habitual |
|---|---|---|
| Equipo del incidente | Detalles técnicos en tiempo real | Chat o puente dedicado, fuera de banda si los sistemas están comprometidos |
| Ejecutivos | Impacto en el negocio, decisiones y cronología | Informes breves en intervalos establecidos |
| Equipo legal y cumplimiento | Hechos sobre datos afectados y obligaciones de notificación | Comunicación protegida por privilegio legal |
| Empleados | Qué hacer y qué evitar | Correo, intranet y responsables |
| Clientes y socios | Impacto, acciones y contactos | Comunicados acordados |
| Reguladores y autoridades | Notificaciones obligatorias y cooperación | Canales formales |
| Aseguradora | Aviso, cronología y costos | Según lo establecido en la póliza |

Los criterios de **escalamiento** del plan definen cuándo involucrar a ejecutivos, equipo legal y partes externas, según la gravedad, tipo de datos e impacto en el negocio. Use **comunicación fuera de banda** si el correo o chat pueden estar comprometidos.

### Informes regulatorios y contractuales

Muchas leyes y contratos establecen obligaciones y plazos de notificación, por ejemplo, las leyes de protección de datos personales, normas sectoriales de infraestructura crítica, reglas de redes de pago para datos de tarjetas y obligaciones contractuales con clientes. El equipo legal decide si se notifica y cómo. El SOC proporciona hechos precisos: qué datos, cuántos registros, qué sistemas y durante qué período.

### Informe del incidente

Un informe final suele incluir:

- **Resumen ejecutivo:** qué ocurrió, impacto, estado actual y decisiones clave.
- **Cronología:** detección, acciones principales, contención, erradicación y recuperación con horarios.
- **Alcance e impacto:** sistemas, datos, usuarios, procesos de negocio y duración.
- **Causa raíz** y ruta de ataque, a menudo relacionada con ATT&CK.
- **Acciones realizadas** y pruebas recopiladas.
- **Recomendaciones** con responsables y fechas.
- **Indicadores de compromiso** para intercambio y detección.

Escriba con hechos, evite especular y señale claramente las suposiciones.

### Análisis de causa raíz y lecciones aprendidas

El **análisis de causa raíz (RCA)** va más allá del desencadenante inmediato para encontrar causas subyacentes: por qué existía la vulnerabilidad, por qué no se detectó antes el ataque y por qué tardó tanto la contención. Puede usar los **cinco porqués** y diagramas de causa y efecto. La reunión de **lecciones aprendidas** debe realizarse pronto, incluir a todos los equipos participantes y centrarse en mejorar, no en culpar. Documente las acciones resultantes y haga seguimiento.

### Métricas del SOC

| Métrica | Significado |
|---|---|
| Tiempo medio de detección (MTTD) | Desde la vulneración hasta la detección |
| Tiempo medio de respuesta (MTTR) | Desde la detección hasta la contención |
| Tiempo medio de recuperación | Desde la contención hasta las operaciones normales |
| Volumen de alertas y tasa de falsos positivos | Carga de trabajo y calidad de ajuste |
| Tasa de escalamiento | Proporción de alertas que se convierten en incidentes |
| Tiempo de permanencia | Tiempo que los atacantes estuvieron presentes antes de ser detectados |

Las métricas ayudan a mostrar mejoras y justificar recursos, pero no deberían fomentar cerrar alertas demasiado pronto.

### Intercambio de inteligencia después de un incidente

Compartir indicadores y lecciones con socios confiables ayuda a que otros se protejan. ISAC, CERT y comunidades de proveedores aceptan indicadores anonimizados, como dominios maliciosos, hashes de archivos y técnicas de atacantes. Use reglas acordadas, como Traffic Light Protocol (TLP), para indicar hasta dónde se puede difundir la información. Quite los detalles internos sensibles antes de compartir. Los equipos legales y de comunicaciones deben aprobar la información que sale de la organización.

## Cómo funciona en la práctica

```text
Board report (summary)
  - What happened: ransomware encrypted 2 warehouse servers on 03 Nov; operations stopped 9h
  - Cause: unpatched VPN appliance exploited 6 days earlier; attacker used valid admin account
  - Detection: EDR alerted at encryption start; earlier lateral movement not alerted
  - Data: no evidence of exfiltration (proxy and firewall logs reviewed); legal: no
    personal data notification required; customers informed of delays
  - Cost: estimated lost revenue and recovery costs; insurer notified within policy deadline
  - Decisions requested: budget for 24/7 MDR; VPN replacement; MFA everywhere
RCA (five whys)
  - Why encrypted? Attacker had admin rights on servers.
  - Why admin rights? Compromised admin account without MFA.
  - Why compromised? Credentials harvested after VPN exploit.
  - Why VPN exploitable? Patch released 3 weeks earlier, not applied.
  - Why not applied? No SLA for network appliances; owner unclear.
Metrics for this incident
  - Dwell time: 6 days; MTTD (from first lateral movement): 5.5 days; time to contain: 50 min
```

### Comunicación durante el incidente

Establezca una frecuencia fija de actualizaciones, por ejemplo, cada dos horas para ejecutivos, aunque haya pocas novedades. Mantenga una fuente única de información, como el registro del caso, y asegúrese de que los equipos legal y de comunicaciones aprueben las declaraciones a clientes. Evite jerga técnica en los informes de negocio y no especule públicamente sobre pérdida de datos antes de confirmar los hechos.

### Comunicación interna con el personal

Durante un incidente, los empleados necesitan instrucciones breves y claras: qué sistemas evitar, cómo informar de actividad sospechosa, si tendrán que restablecer contraseñas y dónde se publicarán las actualizaciones. Dé a los gerentes frases orientativas para que sus respuestas sean coherentes. Después, un resumen breve para el personal, sin detalles sensibles, explica lo ocurrido y los cambios que verán, lo que genera apoyo para controles nuevos como MFA o restricciones de acceso remoto.

Mantenga plantillas para estos mensajes en el plan de respuesta, de modo que el equipo edite un borrador en vez de escribir desde cero bajo presión.

Revise las plantillas cada año.

## Errores habituales

- **Comunicarse por canales comprometidos.**
- **Especular sobre exposición de datos** antes de completar el análisis.
- **Incumplir plazos de notificación** por involucrar tarde al equipo legal.
- **Centrar las lecciones aprendidas en buscar culpables**, lo que oculta información.
- **Emitir recomendaciones sin responsable ni fecha.**

## Enfoque del examen

- Identifique a las partes interesadas y las vías de escalamiento, y comuníquese con cada una de forma adecuada.
- Explique obligaciones regulatorias, contractuales y de notificación a clientes.
- Describa el informe del incidente, el análisis de causa raíz y las lecciones aprendidas.
- Use métricas SOC, como MTTD, MTTR y tiempo de permanencia.

## Resumen

- Adapte la comunicación a cada parte interesada y use canales fuera de banda cuando sea necesario.
- El equipo legal decide las notificaciones; el SOC aporta rápidamente hechos precisos.
- Los informes incluyen resumen, cronología, alcance, causa raíz y recomendaciones.
- RCA busca causas subyacentes y las lecciones aprendidas producen acciones con seguimiento.
- MTTD, MTTR y tiempo de permanencia muestran mejoras de detección y respuesta.
