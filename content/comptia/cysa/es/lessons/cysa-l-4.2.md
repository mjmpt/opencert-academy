---
id: cysa-l-4.2
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-4.2
lang: es
title: Informes y comunicación en operaciones de seguridad y respuesta a incidentes
summary: 'Cómo comunicarse durante y después de incidentes: partes interesadas y escalamiento, notificaciones regulatorias y a clientes, informes,
  análisis de causa raíz, lecciones aprendidas y métricas SOC como tiempos medios de detección y respuesta.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/root_cause_analysis
  title: Root cause analysis (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - root cause
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)
  checked: 2026-11-24
  expect:
  - incident response
- url: https://csrc.nist.gov/glossary/term/key_performance_indicator
  title: Key performance indicator (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - performance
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
Una empresa de logística contuvo un ataque de ransomware que cifró dos servidores de gestión de almacén. Las operaciones se interrumpieron durante nueve horas. Ahora, el director ejecutivo quiere un informe para la junta, el equipo legal pregunta si se debe notificar a clientes y reguladores, la aseguradora solicita una cronología y el responsable del SOC quiere saber por qué el ataque se detectó después de iniciarse el cifrado. Una comunicación clara y precisa importa tanto como la respuesta técnica.
:::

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
Informe al consejo (resumen)
  - Qué ocurrió: el ransomware cifró 2 servidores de almacén el 03 de noviembre; las operaciones se detuvieron durante 9h
  - Causa: se explotó el dispositivo VPN sin parches 6 días antes; el atacante usó una cuenta de administrador válida
  - Detección: EDR alertó al comenzar el cifrado; no alertó del movimiento lateral anterior
  - Datos: no hay evidencia de exfiltración (se revisaron los registros del proxy y cortafuegos); legal: no
    se requiere notificación de datos personales; se informó a los clientes sobre los retrasos
  - Costo: ingresos perdidos y costos de recuperación estimados; se notificó a la aseguradora dentro del plazo de la póliza
  - Decisiones solicitadas: presupuesto para MDR 24/7; reemplazo de VPN; MFA en todas partes
Análisis de causa raíz (cinco porqués)
  - ¿Por qué se cifró? El atacante tenía derechos de administrador en los servidores.
  - ¿Por qué tenía derechos de administrador? Una cuenta de administrador comprometida sin MFA.
  - ¿Por qué se comprometió? Se recolectaron credenciales después de explotar la VPN.
  - ¿Por qué se podía explotar la VPN? El parche se publicó 3 semanas antes y no se aplicó.
  - ¿Por qué no se aplicó? No había un SLA para dispositivos de red y no estaba claro quién era el responsable.
Métricas de este incidente
  - Tiempo de permanencia: 6 días; MTTD (desde el primer movimiento lateral): 5.5 días; tiempo para contener: 50 min
```

### Comunicación durante el incidente

Establezca una frecuencia fija de actualizaciones, por ejemplo, cada dos horas para ejecutivos, aunque haya pocas novedades. Mantenga una fuente única de información, como el registro del caso, y asegúrese de que los equipos legal y de comunicaciones aprueben las declaraciones a clientes. Evite jerga técnica en los informes de negocio y no especule públicamente sobre pérdida de datos antes de confirmar los hechos.

### Comunicación interna con el personal

Durante un incidente, los empleados necesitan instrucciones breves y claras: qué sistemas evitar, cómo informar de actividad sospechosa, si tendrán que restablecer contraseñas y dónde se publicarán las actualizaciones. Dé a los gerentes frases orientativas para que sus respuestas sean coherentes. Después, un resumen breve para el personal, sin detalles sensibles, explica lo ocurrido y los cambios que verán, lo que genera apoyo para controles nuevos como MFA o restricciones de acceso remoto.

Mantenga plantillas para estos mensajes en el plan de respuesta, de modo que el equipo edite un borrador en vez de escribir desde cero bajo presión.

Revise las plantillas cada año.

### Ejemplo trabajado: emitir una actualización fiable del incidente

A las 14:00, el comandante del incidente prepara una actualización para ejecutivos, el equipo legal, operaciones y la aseguradora. El registro del caso respalda tres hechos: dos servidores de almacén estuvieron sin servicio durante nueve horas, el equipo de respuesta restauró el servicio desde sistemas confiables y los registros de identidad muestran actividad desde seis días antes de la primera alerta. El equipo revisó registros concretos del proxy y del cortafuegos, pero aún no resolvió una brecha de visibilidad de identidad. La actualización expresa esos puntos e identifica las fuentes de evidencia y sus intervalos de tiempo.

La versión ejecutiva explica el efecto empresarial, el estado actual del servicio, las decisiones solicitadas y cuándo llegará la siguiente actualización. No incluye registros sin procesar ni indicadores técnicos que no ayuden a tomar una decisión empresarial. El equipo legal recibe las categorías de datos conocidas, los sistemas afectados, las fechas pertinentes y las incertidumbres para que pueda evaluar las obligaciones aplicables. El SOC no anuncia una conclusión legal. La aseguradora recibe la notificación requerida y la cronología mediante la ruta de contacto aprobada de la póliza; se conserva una copia en el caso.

Para los empleados, el equipo de comunicaciones prepara una instrucción breve sobre los sistemas disponibles y dónde informar de problemas. Legal y comunicaciones revisan el mensaje para clientes antes de publicarlo. Los equipos internos usan un canal aprobado que sigue disponible si el correo corporativo está afectado. Cada mensaje incluye una marca de tiempo y una versión para que quienes responden puedan identificar qué se envió y cuándo.

Después de la recuperación, el equipo realiza un análisis de causa raíz sin tratar la primera alerta como si fuera toda la causa. Pregunta por qué no se vio la actividad anterior, si la propiedad de activos o cuentas retrasó la escalación y qué controles podrían mejorar la detección. Cada conclusión está respaldada por evidencia o marcada como pendiente. Las acciones reciben responsables, fechas límite y un método de verificación. MTTD, tiempo de contención y tiempo de recuperación se informan con definiciones de inicio y finalización para que las comparaciones futuras sigan siendo significativas.

:::predict El incidente de logística está contenido, pero los registros de identidad muestran una brecha de seis días antes de la detección, la aseguradora pide hoy una cronología y el equipo legal todavía no decidió si se debe notificar; ¿qué debe comunicar el gerente del SOC?
Proporcione una cronología factual con marcas de tiempo e indique claramente el alcance actual, el impacto confirmado, las preguntas abiertas y la hora de la siguiente actualización. Entregue al equipo legal la evidencia necesaria para evaluar las obligaciones de notificación sin decidir por él. Envíe a la aseguradora la información que exige la póliza por el canal aprobado y centre el resumen para el consejo en el impacto operativo, el estado de respuesta y las decisiones solicitadas. Declare que la brecha de registros limita la certeza. No convierta la ausencia de evidencia en prueba de que no se accedió a los datos.
:::

```oca-lab
{
  "id": "cysa-42-incident-update-branch",
  "type": "branch",
  "title": "Prepare una actualización de incidente defendible",
  "start": "facts",
  "nodes": {
    "facts": {
      "prompt": "La aseguradora solicita una cronología y hay una brecha de visibilidad de seis días en los registros de identidad. ¿Qué debe incluir la actualización?",
      "choices": [
        {
          "label": "Afirmar que no hubo acceso durante la brecha porque no existe ningún registro.",
          "verdict": "avoid",
          "outcome": "La actualización hace una afirmación sin respaldo.",
          "explain": "La falta de telemetría no demuestra que no haya ocurrido actividad."
        },
        {
          "label": "Enumerar horas confirmadas, fuentes de evidencia y la brecha de visibilidad como limitación pendiente.",
          "verdict": "best",
          "outcome": "Quienes leen pueden distinguir los hechos conocidos de la incertidumbre.",
          "explain": "Una cronología factual debe describir tanto la evidencia como sus límites.",
          "next": "audience"
        }
      ]
    },
    "audience": {
      "prompt": "El equipo legal sigue evaluando las obligaciones de notificación. ¿Qué debe proporcionarle el SOC?",
      "choices": [
        {
          "label": "Enviar al equipo legal los datos, sistemas y fechas conocidos, además de las preguntas sin resolver.",
          "verdict": "best",
          "outcome": "El equipo legal recibe evidencia útil para su evaluación.",
          "explain": "El SOC aporta hechos exactos mientras legal evalúa la notificación."
        },
        {
          "label": "Declarar que no hace falta notificar según los registros actuales.",
          "verdict": "avoid",
          "outcome": "El SOC formula una conclusión legal sin contar con evidencia completa.",
          "explain": "El equipo legal evalúa las obligaciones con los hechos y requisitos aplicables."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Comunicarse por canales comprometidos.**
- **Especular sobre exposición de datos** antes de completar el análisis.
- **Incumplir plazos de notificación** por involucrar tarde al equipo legal.
- **Centrar las lecciones aprendidas en buscar culpables**, lo que oculta información.
- **Emitir recomendaciones sin responsable ni fecha.**
:::

:::exam-lens Enfoque del examen
- Identifique a las partes interesadas y las vías de escalamiento, y comuníquese con cada una de forma adecuada.
- Explique obligaciones regulatorias, contractuales y de notificación a clientes.
- Describa el informe del incidente, el análisis de causa raíz y las lecciones aprendidas.
- Use métricas SOC, como MTTD, MTTR y tiempo de permanencia.
:::

## Resumen

- Adapte la comunicación a cada parte interesada y use canales fuera de banda cuando sea necesario.
- El equipo legal decide las notificaciones; el SOC aporta rápidamente hechos precisos.
- Los informes incluyen resumen, cronología, alcance, causa raíz y recomendaciones.
- RCA busca causas subyacentes y las lecciones aprendidas producen acciones con seguimiento.
- MTTD, MTTR y tiempo de permanencia muestran mejoras de detección y respuesta.
