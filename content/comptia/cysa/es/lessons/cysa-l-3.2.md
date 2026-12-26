---
id: cysa-l-3.2
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-3.2
lang: es
title: 'Proceso de respuesta a incidentes: ciclo de vida, NIST SP 800-61 Rev. 3 y CSF 2.0'
summary: Fases de respuesta desde la preparación hasta las actividades posteriores, cómo NIST SP 800-61 Rev. 3 las relaciona con las funciones
  de Cybersecurity Framework 2.0 y qué significan para un analista del SOC.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)
  checked: 2026-11-24
  expect:
  - incident response
- url: https://www.nist.gov/cyberframework
  title: Cybersecurity Framework (NIST)
  checked: 2026-11-24
  expect:
  - cybersecurity framework
- url: https://www.first.org/standards/frameworks/csirts/csirt_services_framework_v2.1
  title: CSIRT Services Framework version 2.1 (FIRST)
  checked: 2026-11-24
  expect:
  - csirt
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
El SOC de un minorista en línea recibe una alerta un sábado por la noche: podrían estar filtrándose datos de tarjetas desde los servidores de pago. El analista de guardia es nuevo y pregunta al responsable del equipo qué debe hacer primero. La empresa tiene un plan de respuesta a incidentes, pero se escribió hace años, nadie lo ha probado y no incluye los servicios de nube que usa ahora el minorista. Un proceso claro, que todos conocen antes del incidente, convierte el pánico en una respuesta controlada.
:::

## Lo que necesita saber

### Ciclo de vida clásico

La mayoría de las organizaciones describe la respuesta a incidentes en fases:

1. **Preparación:** políticas, planes, funciones, contactos, herramientas, registros, capacitación y ejercicios.
2. **Detección y análisis:** reconocer señales de un incidente, validarlas, determinar alcance, gravedad y tipo, y documentar.
3. **Contención:** limitar los daños con medidas inmediatas, como aislar hosts y bloquear cuentas, y a largo plazo, como aplicar correcciones provisionales antes de erradicar.
4. **Erradicación:** eliminar la causa, como malware, cuentas de atacantes, mecanismos de persistencia y vulnerabilidades explotadas.
5. **Recuperación:** restaurar sistemas y servicios, supervisar de cerca y volver a las operaciones normales.
6. **Actividades posteriores al incidente:** lecciones aprendidas, causa raíz, mejoras, conservación de pruebas e informes.

Las fases forman un ciclo. Las lecciones alimentan la preparación y la contención puede alternarse con el análisis cuando aparecen nuevas pruebas.

### NIST SP 800-61 Rev. 3

La revisión 3 de NIST SP 800-61, publicada en 2025, enmarca la respuesta a incidentes como parte de la **gestión general del riesgo de ciberseguridad** y la relaciona con las seis **funciones de CSF 2.0**:

| Función de CSF 2.0 | Papel en la respuesta a incidentes |
|---|---|
| Govern | Políticas, funciones, responsabilidades y estrategia de riesgo para la respuesta |
| Identify | Inventario de activos, evaluación de riesgos y mejoras de lecciones aprendidas |
| Protect | Salvaguardas que reducen incidentes y apoyan la respuesta, como controles de acceso, capacitación y copias de seguridad |
| Detect | Detección y análisis de anomalías y eventos adversos |
| Respond | Gestión, análisis, mitigación, informes y comunicación de incidentes |
| Recover | Restauración de activos y operaciones y comunicación de la recuperación |

El mensaje clave es que la respuesta no es solo trabajo del SOC. La gobernanza, preparación y recuperación requieren a la dirección, **operaciones de TI**, asesoría legal, **comunicaciones** y responsables del negocio.

### Definiciones y gravedad de incidentes

Un **evento** es cualquier suceso observable. Un **evento adverso** tiene consecuencias negativas. Un **incidente** amenaza la confidencialidad, integridad o disponibilidad, o infringe una política. Los modelos de gravedad suelen combinar **impacto funcional** en los servicios, **impacto sobre la información** afectada, como privacidad, datos propios o pérdida de integridad, y **capacidad de recuperación**, es decir, tiempo y recursos necesarios. La gravedad determina la escalada y la comunicación.

### Funciones y participantes

Una respuesta típica incluye un **comandante del incidente**, que coordina; **analistas y responsables de respuesta**, que realizan el trabajo técnico; operaciones de TI, que cambian sistemas; **asesoría legal y cumplimiento**, que gestionan obligaciones de notificación y pruebas; comunicaciones, que prepara mensajes internos y externos; **recursos humanos**, en casos internos; y **ejecutivos**, que toman decisiones de negocio. También pueden participar autoridades, reguladores, redes de pago, aseguradoras y firmas contratadas para responder a incidentes.

### Documentación

Registre todo con marcas de tiempo: alertas, decisiones, aprobaciones, acciones y pruebas recopiladas. Use una herramienta de tickets o gestión de casos. La documentación sirve a necesidades legales, reguladores y revisiones de lecciones aprendidas.

### Fuentes e indicadores de detección

Los incidentes se descubren por distintas vías: alertas SIEM y EDR, IDS/IPS, informes de usuarios, tickets de asistencia, avisos de inteligencia, socios, clientes, autoridades e incluso notas de rescate. Los **precursores** indican que podría ocurrir un incidente, como avisos de vulnerabilidad o escaneos. Los **indicadores** muestran que está ocurriendo o ya ocurrió. Los analistas deben distinguir con rapidez incidentes reales de falsos positivos. Para ello, necesitan saber cómo se comporta normalmente cada sistema. Las líneas base, el contexto del activo, como responsable, criticidad y datos, y la correlación entre fuentes agilizan la validación. A cada incidente validado se le asigna de inmediato un número de caso, al que se vinculan desde el principio las pruebas y decisiones.

### Opciones de estrategia de contención

Las decisiones de contención equilibran daños, impacto en el negocio y necesidades de preservar pruebas. Aislar un servidor de pagos detiene las ventas; dejarlo conectado arriesga más datos. Valore el daño posible, preservación de pruebas, disponibilidad del servicio, tiempo y recursos, y eficacia esperada. Los criterios acordados de antemano agilizan decisiones bajo presión.

## Cómo funciona en la práctica

Repase paso a paso el incidente del minorista del sábado:

```text
Detección y análisis
  22:14 Alerta: conexiones salientes de checkout-02 a un host desconocido por TCP 443
  22:20 El analista valida: proceso nuevo inyectado en el servidor Web; archivo JS cambiado en la página de pago
  22:31 Gravedad: alta (datos de pago, cara al cliente); se avisó al comandante del incidente
Contención
  22:45 Se quitó checkout-02 del balanceador de carga; se bloqueó el dominio de destino en WAF y proxy
  23:05 Se capturó memoria y una instantánea del disco de checkout-02 antes de los cambios
  23:20 Se comprobaron checkout-01 y -03: el mismo JS modificado estaba en -03; también se retiró del grupo
Erradicación
  Domingo 02:00 Causa raíz: complemento vulnerable; se encontró una shell Web del atacante; se retiró y se rotaron secretos
Recuperación
  Domingo 06:00 Servidores reconstruidos desde imágenes limpias con el complemento parcheado; supervisión de integridad de archivos activada
  Domingo 08:00 Servicio restablecido con supervisión reforzada durante 30 días
Después del incidente
  Legal: marcas de tarjetas y adquirente notificados según el contrato; evaluación del regulador
  Reunión de lecciones aprendidas dentro de 2 semanas; plan actualizado con guías de operación en la nube
```

### Preparación para el próximo incidente

La mayor parte de las mejoras ocurre durante la preparación: mantenga actualizadas las listas de contactos, defina quién puede desconectar sistemas, asegure que los registros cubran servicios de nube y se conserven el tiempo suficiente, apruebe de antemano acciones de contención comunes y realice ejercicios con la dirección al menos una vez al año. Contratar una firma externa de respuesta a incidentes acelera la ayuda cuando faltan capacidades internas.

Registre en el caso la decisión de contención, quién la aprobó y el motivo. Los reguladores, la aseguradora y la reunión de lecciones aprendidas preguntarán por qué se eligió una opción. Una breve justificación escrita en el momento resulta más convincente que un recuerdo reconstruido semanas después.

Conserve estos registros con el caso durante el plazo que exija la política y téngalos disponibles para la reunión de lecciones aprendidas.

### Ejemplo trabajado: elegir la siguiente acción de respuesta

A las 22:14, la supervisión informa de una conexión saliente inusual desde checkout-02. La alerta es un evento, todavía no un incidente confirmado. El analista revisa el registro de procesos y el registro de cambios Web. Ambos muestran actividad fuera de la ventana de lanzamiento aprobada y el responsable del servicio de pagos confirma que hay transacciones de clientes afectadas. Estos hechos independientes respaldan la clasificación como incidente y un impacto funcional alto. El analista abre un caso, registra la fuente y las horas de recopilación y avisa al comandante del incidente según el plan de escalamiento.

El comandante pide a operaciones retirar checkout-02 del grupo de servicio mientras se captura evidencia. Esto limita la exposición y mantiene disponibles los demás nodos de pago. El equipo de respuesta comprueba esos nodos y el historial de despliegue compartido. Un cambio no autorizado coincidente en checkout-03 amplía el alcance. El equipo registra esa actualización y obtiene aprobación para retirar también ese nodo del servicio. La secuencia muestra por qué la determinación del alcance y la contención pueden alternarse. Un primer límite es provisional hasta revisar la siguiente evidencia.

El registro del caso distingue hechos confirmados de hipótesis de trabajo. Anota quién aprobó cada acción, el efecto empresarial y la evidencia preservada antes de los cambios. Tras una recuperación limpia, el equipo compara la cronología con el plan. Si faltaba una fuente de registros en la nube, el responsable y la fecha límite para incorporarla se convierten en una tarea de preparación. Esto cierra el ciclo con una mejora concreta en vez de un recordatorio general.

:::predict La telemetría de pago muestra que la página cambió a las 22:20, la alerta saliente comenzó seis minutos antes y dos servidores hermanos comparten la misma imagen de despliegue; ¿qué debe hacer ahora el responsable del incidente?
Validar las señales como un solo incidente, abrir un caso y determinar el alcance de los tres servidores mientras se preserva su estado actual. El responsable debe asignar a alguien la recopilación de registros y capturas con marcas de tiempo, preguntar al responsable del servicio por el impacto actual en los pagos y registrar la gravedad según el impacto empresarial, informativo y de recuperación. Luego se puede aprobar la contención teniendo en cuenta el riesgo documentado y las necesidades de evidencia. La imagen compartida es una pista para investigar, no prueba de que todos los servidores estén comprometidos. Mantenga el análisis en curso durante la contención y actualice el alcance cuando cambie la evidencia. Cuando se entiendan los sistemas afectados y la causa, elimine la causa, recupere desde imágenes confiables, supervise el comportamiento del servicio y documente las decisiones para la revisión posterior al incidente.
:::

:::warning Errores habituales
- **Borrar y reconstruir antes de recopilar pruebas**, lo que impide analizar la causa raíz.
- **No definir de antemano quién puede desconectar sistemas del negocio.**
- **Tener planes que ignoran servicios de nube y SaaS.**
- **Omitir las lecciones aprendidas** porque el incidente «terminó».
- **Usar marcas de tiempo y notas deficientes**, que debilitan los informes legales y regulatorios.
:::

:::exam-lens Enfoque del examen
- Ordene las fases de respuesta y explique qué ocurre en cada una.
- Explique cómo NIST SP 800-61 Rev. 3 alinea la respuesta con las funciones de CSF 2.0.
- Determine la gravedad mediante impacto funcional, impacto sobre la información y capacidad de recuperación.
- Identifique las funciones y partes interesadas que participan en la respuesta.
:::

## Resumen

- Las fases son preparación, detección y análisis, contención, erradicación, recuperación y actividades posteriores.
- SP 800-61 Rev. 3 relaciona la respuesta con Govern, Identify, Protect, Detect, Respond y Recover de CSF 2.0.
- La gravedad combina impacto en el negocio, impacto sobre los datos y capacidad de recuperación.
- Recopile pruebas antes de reconstruir sistemas.
- Las lecciones aprendidas mejoran la preparación.
