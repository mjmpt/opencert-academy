---
id: cysa-l-3.2
exam: cysa
lang: es
title: 'Proceso de respuesta a incidentes: ciclo de vida, NIST SP 800-61 Rev. 3 y CSF 2.0'
summary: Fases de respuesta desde la preparación hasta las actividades posteriores, cómo NIST SP 800-61 Rev. 3 las relaciona con las funciones de Cybersecurity Framework 2.0 y qué significan para un analista del SOC.
---

## Escenario

El SOC de un minorista en línea recibe una alerta un sábado por la noche: podrían estar filtrándose datos de tarjetas desde los servidores de pago. El analista de guardia es nuevo y pregunta al responsable del equipo qué debe hacer primero. La empresa tiene un plan de respuesta a incidentes, pero se escribió hace años, nadie lo ha probado y no incluye los servicios de nube que usa ahora el minorista. Un proceso claro, que todos conocen antes del incidente, convierte el pánico en una respuesta controlada.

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
Detection & analysis
  22:14 Alert: outbound connections from checkout-02 to unknown host on TCP 443
  22:20 Analyst validates: new process injected into web server; JS file on checkout page changed
  22:31 Severity: High (payment data, customer-facing); incident commander paged
Containment
  22:45 Remove checkout-02 from load balancer; block destination domain at WAF and proxy
  23:05 Take memory capture and disk snapshot of checkout-02 before changes
  23:20 Check checkout-01 and -03: same modified JS on -03 -> remove from pool too
Eradication
  Sun 02:00 Root cause: vulnerable plugin; attacker web shell found; remove, rotate secrets
Recovery
  Sun 06:00 Rebuild servers from clean images with patched plugin; file integrity monitoring on
  Sun 08:00 Return to service with enhanced monitoring for 30 days
Post-incident
  Legal: card brands and acquirer notified per contract; regulator assessment
  Lessons learned meeting within 2 weeks; plan updated with cloud runbooks
```

### Preparación para el próximo incidente

La mayor parte de las mejoras ocurre durante la preparación: mantenga actualizadas las listas de contactos, defina quién puede desconectar sistemas, asegure que los registros cubran servicios de nube y se conserven el tiempo suficiente, apruebe de antemano acciones de contención comunes y realice ejercicios con la dirección al menos una vez al año. Contratar una firma externa de respuesta a incidentes acelera la ayuda cuando faltan capacidades internas.

Registre en el caso la decisión de contención, quién la aprobó y el motivo. Los reguladores, la aseguradora y la reunión de lecciones aprendidas preguntarán por qué se eligió una opción. Una breve justificación escrita en el momento resulta más convincente que un recuerdo reconstruido semanas después.

Conserve estos registros con el caso durante el plazo que exija la política y téngalos disponibles para la reunión de lecciones aprendidas.

## Errores habituales

- **Borrar y reconstruir antes de recopilar pruebas**, lo que impide analizar la causa raíz.
- **No definir de antemano quién puede desconectar sistemas del negocio.**
- **Tener planes que ignoran servicios de nube y SaaS.**
- **Omitir las lecciones aprendidas** porque el incidente «terminó».
- **Usar marcas de tiempo y notas deficientes**, que debilitan los informes legales y regulatorios.

## Enfoque del examen

- Ordene las fases de respuesta y explique qué ocurre en cada una.
- Explique cómo NIST SP 800-61 Rev. 3 alinea la respuesta con las funciones de CSF 2.0.
- Determine la gravedad mediante impacto funcional, impacto sobre la información y capacidad de recuperación.
- Identifique las funciones y partes interesadas que participan en la respuesta.

## Resumen

- Las fases son preparación, detección y análisis, contención, erradicación, recuperación y actividades posteriores.
- SP 800-61 Rev. 3 relaciona la respuesta con Govern, Identify, Protect, Detect, Respond y Recover de CSF 2.0.
- La gravedad combina impacto en el negocio, impacto sobre los datos y capacidad de recuperación.
- Recopile pruebas antes de reconstruir sistemas.
- Las lecciones aprendidas mejoran la preparación.
