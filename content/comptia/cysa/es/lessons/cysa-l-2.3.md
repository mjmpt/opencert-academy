---
id: cysa-l-2.3
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.3
lang: es
title: Priorización y mitigación de vulnerabilidades
summary: Uso de CVSS, EPSS, el catálogo CISA KEV y el contexto del negocio para decidir qué corregir primero, y correcciones comunes para fallas
  web y del sistema.
origin: ai-draft
sources:
- url: https://www.first.org/cvss/
  title: Common Vulnerability Scoring System (FIRST)
  checked: 2026-11-23
  expect:
  - common vulnerability scoring system
- url: https://www.first.org/epss/
  title: Exploit Prediction Scoring System (FIRST)
  checked: 2026-11-23
  expect:
  - exploit prediction scoring system
- url: https://www.cisa.gov/known-exploited-vulnerabilities-catalog
  title: Known Exploited Vulnerabilities Catalog (CISA)
  checked: 2026-11-23
  expect:
  - known exploited vulnerabilities
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10 (OWASP)
  checked: 2026-11-23
  expect:
  - web application security risks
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
El escaneo del lunes muestra 9.400 hallazgos abiertos, de los que 612 tienen gravedad alta o crítica. El equipo de parches puede realizar unas 80 modificaciones por semana. El CISO pregunta cuáles 80. Si se ordenan solo por CVSS, la lista empieza con una escalada local de privilegios en un servidor de laboratorio. Mientras tanto, una vulnerabilidad del gateway VPN con puntuación 8.8 aparece en una lista gubernamental de fallas explotadas. Priorizar significa decidir qué corregir primero con más de una puntuación y explicar el orden a los responsables de los sistemas.
:::

## Lo que necesita saber

### Por qué la gravedad no equivale al riesgo

CVSS Base mide la gravedad posible de una falla en un escenario estándar de peor caso. El riesgo añade tres factores que la puntuación ignora: probabilidad de explotación, exposición del activo e importancia para la organización. NIST SP 800-40 Rev. 4 presenta la aplicación de parches como una gestión del mantenimiento basada en riesgo. Use la puntuación base como inicio, no como decisión final.

### Datos para decidir la prioridad

| Dato | Pregunta | Fuente |
| --- | --- | --- |
| Gravedad | ¿Qué daño puede causar la falla? | CVSS base y valoración del proveedor |
| Probabilidad de explotación | ¿Es probable que alguien la explote pronto? | EPSS y disponibilidad de exploits |
| Explotación conocida | ¿Se explota actualmente? | Catálogo CISA KEV y avisos de proveedores e ISAC |
| Exposición | ¿Puede acceder un atacante? | Ubicación de red, acceso desde Internet y segmentación |
| Criticidad del activo | ¿Qué función cumple o qué datos guarda? | CMDB y análisis de impacto en el negocio |
| Controles compensatorios | ¿Hay controles que ya impiden la explotación? | Regla WAF, segmentación y EDR |
| Esfuerzo y riesgo de corrección | ¿Qué costo o interrupción tendría? | Gestión de cambios |
| Plazos regulatorios | ¿Una norma exige una fecha? | Requisitos de cumplimiento |

### EPSS y KEV

- **Exploit Prediction Scoring System (EPSS)**, mantenido por FIRST, estima de 0 a 1 la probabilidad de que una CVE se explote en la práctica durante los próximos 30 días. Una CVE con EPSS de 0.92 y CVSS medio puede ser más urgente que otra con CVSS 9.8 y EPSS 0.001.
- El catálogo **Known Exploited Vulnerabilities (KEV)** de CISA enumera vulnerabilidades con pruebas de explotación activa. Las agencias civiles federales de EE. UU. deben corregir los elementos antes de la fecha límite, y muchas organizaciones privadas lo usan como una señal importante. Si la falla está en KEV y usted la tiene, trátela como urgente.
- El código de exploit en repositorios públicos o herramientas de explotación aumenta la probabilidad aunque la falla aún no aparezca en KEV.

### Contexto del entorno

- **Exposición.** Un sistema expuesto a Internet tiene más riesgo que uno interno. Una falla accesible solo desde una VLAN de administración con MFA tiene prioridad menor.
- **Criticidad del activo.** Los controladores de dominio, proveedores de identidad, sistemas de pago y servidores de respaldo son más importantes que equipos de laboratorio.
- **Sensibilidad de los datos.** Una falla media en una base con historiales médicos tiene más riesgo que una falla alta en un quiosco.
- **Ruta de ataque.** Una falla menor en un host de salto conectado a todo puede servir de punto de apoyo.
- **Controles compensatorios.** Una regla WAF que bloquea el patrón de exploit o una red aislada reduce la urgencia, pero no elimina la falla.

### Objetivos de tiempo de corrección

Las organizaciones definen plazos de corrección por prioridad, por ejemplo, 48 horas para fallas críticas expuestas a Internet y explotadas, 14 días para otras fallas críticas, 30 días para altas y 90 días para medias. Establezca objetivos realistas, aprobados por la dirección y medidos.

## Cómo funciona en la práctica

Cree una clasificación repetible para los 612 hallazgos.

**1. Enriquezca cada CVE.** Combine los hallazgos con CVSS, EPSS, KEV y etiquetas de activos.

```text
CVE             CVSS  EPSS   KEV  Asset                Exposure   Criticality
CVE-2023-4966   9.4   0.97   yes  vpn-gw-01            Internet   High
CVE-2024-3400   10.0  0.96   yes  fw-edge-02           Internet   High
CVE-2022-31705  8.2   0.01   no   lab-esx-03           Internal   Low
CVE-2021-44228  10.0  0.97   yes  inventory-api-02     Internal   Medium
CVE-2023-12345  5.9   0.62   no   shop-web-03          Internet   High
```

Los identificadores ilustran el patrón. Consulte siempre los datos vigentes.

**2. Aplique reglas.** Este esquema es sencillo:

```text
P1: KEV = yes AND exposure = Internet -> 48 hours
P2: KEV = yes OR (EPSS >= 0.5 AND criticality >= Medium) -> 7 days
P3: CVSS >= 7.0 AND (Internet OR criticality = High) -> 14 days
P4: CVSS >= 7.0 other -> 30 days
P5: everything else -> next cycle or 90 days
```

**3. Ejecute una consulta.** Ejemplo para un SIEM o una herramienta de datos:

```text
| inputlookup findings.csv
| lookup kev.csv cve OUTPUT kev
| lookup epss.csv cve OUTPUT epss
| eval priority=case(kev="yes" AND exposure="Internet","P1",
                     kev="yes" OR (epss>=0.5 AND crit!="Low"),"P2",
                     cvss>=7 AND (exposure="Internet" OR crit="High"),"P3",
                     cvss>=7,"P4", true(),"P5")
| stats count by priority
```

Resultado: P1 tiene 3 hallazgos, P2 tiene 21, P3 tiene 70, P4 tiene 140 y P5 incluye el resto. Ahora tiene 24 elementos que deben moverse esta semana y una justificación para cada uno.

**4. Comunique la decisión.** Para cada P1, envíe al responsable del sistema el activo, CVE, motivo de urgencia, como KEV y exposición a Internet, solución y plazo. Indique qué hará si no se puede instalar el parche a tiempo, por ejemplo, aplicar un parche virtual o aislar el sistema.

**5. Reclasifique cuando aparezcan novedades.** Una nueva entrada en KEV o la publicación de un exploit eleva la prioridad. Repita la clasificación al menos semanalmente.

### Comparación de ejemplo

| Hallazgo | CVSS | Orden solo por CVSS | Orden por riesgo | Motivo |
| --- | --- | --- | --- | --- |
| Escalada local en servidor de laboratorio | 9.8 | 1 | Último | Sin exposición, datos ni explotación |
| Falla de VPN incluida en KEV | 8.8 | 3 | Primero | Explotada, expuesta a Internet y con acceso a la red |
| Falla web con exploit público en sitio de pagos | 6.5 | 8 | Segundo | Probable, expuesta y con datos valiosos |

### Ejemplo trabajado: convertir una lista ordenada en una decisión de cambio

Un responsable de vulnerabilidades recibe tres hallazgos antes de una junta semanal de cambios. El primero es una vulnerabilidad de VPN incluida en KEV en una puerta de enlace usada por personal remoto. El segundo es un problema con CVSS alto en un servidor de desarrollo sin ruta desde redes de usuarios o Internet. El tercero es una falla Web de gravedad media en el portal público de pagos. La junta necesita un orden y una explicación defendible, no un solo número copiado del analizador.

El responsable comprueba primero que el producto y la versión de cada hallazgo coincidan con el activo afectado. Un inventario desactualizado puede volver irrelevante para un host concreto un aviso correcto. El responsable de VPN confirma la versión de la puerta de enlace y el equipo consulta las indicaciones de corrección del proveedor. Como se sabe que el hallazgo se explota y la puerta de enlace está expuesta, se solicita la primera ventana de cambio segura. El responsable comprueba la redundancia, la configuración de copias de seguridad y un plan de reversión. Si no se puede aplicar un parche de inmediato, el equipo documenta una reducción temporal de la exposición y una fecha firme de reevaluación.

Para el servidor de desarrollo, el responsable verifica que el aislamiento sea real. El host aún necesita parches, pero su accesibilidad y función empresarial actuales justifican una ventana posterior. Si se aplaza el parche, la excepción debe tener alcance limitado, responsable y duración definida. Para el portal de pagos, el equipo confirma que el componente vulnerable esté en la ruta de solicitudes y que la actualización propuesta haya superado las pruebas de preparación. Se programa después de la puerta de enlace, mientras el responsable de la aplicación prepara los pasos de supervisión y reversión.

El registro incluye la gravedad CVSS, el contexto EPSS, el estado KEV, la exposición del activo, la importancia de los datos y del servicio, las salvaguardas conocidas, el responsable, la fecha límite y el motivo de la decisión. Estos campos ayudan a explicar por qué dos hallazgos con puntuaciones similares reciben fechas distintas. También permiten reevaluar cuando cambia la exposición o aparece un aviso nuevo. El responsable revisa el orden en el siguiente ciclo, porque el riesgo es una decisión actual y no una propiedad permanente de un ticket.

:::predict El equipo tiene dos hallazgos abiertos: una falla de menor puntuación en una VPN expuesta a Internet e incluida en el catálogo KEV, y un problema local de mayor puntuación en un host de laboratorio aislado. ¿Cuál debe recibir la primera ventana de cambio?
Priorice la falla de VPN porque la explotación confirmada, la exposición a Internet y el acceso a la red empresarial elevan su riesgo práctico. Compruebe EPSS y CVSS para obtener más contexto y luego verifique el producto afectado y la corrección disponible. El problema del laboratorio aún necesita un responsable y una fecha de revisión, pero su mayor puntuación base no supera la exposición inmediata y la evidencia de explotación de la VPN.
:::

```oca-lab
{
  "id": "cysa-23-priority-branch-v1",
  "type": "branch",
  "title": "Elija primero el cambio de vulnerabilidad",
  "start": "gateway",
  "nodes": {
    "gateway": {
      "prompt": "La puerta de enlace VPN está expuesta a Internet y su falla confirmada aparece en KEV. El parche superó las pruebas de preparación. ¿Qué solicitud de cambio recibe la primera ventana?",
      "choices": [
        {
          "label": "Aplicar parches al host de laboratorio aislado porque su CVSS es mayor",
          "verdict": "avoid",
          "outcome": "La puerta de enlace expuesta sigue siendo el riesgo empresarial más urgente.",
          "explain": "Una puntuación base por sí sola omite el estado de explotación y el contexto del servicio accesible."
        },
        {
          "label": "Programar el parche de VPN en la primera ventana segura",
          "verdict": "best",
          "outcome": "La puerta de enlace expuesta y explotada activamente se atiende primero.",
          "explain": "El estado KEV, la exposición externa y la corrección validada justifican una programación urgente.",
          "next": "followup"
        }
      ]
    },
    "followup": {
      "prompt": "La puerta de enlace no se puede actualizar hasta una ventana breve de mantenimiento mañana. ¿Qué debe registrar hoy el responsable?",
      "choices": [
        {
          "label": "Cerrar el hallazgo porque ya se reservó una ventana de mantenimiento",
          "verdict": "avoid",
          "outcome": "La condición vulnerable sigue presente y sin seguimiento.",
          "explain": "Una cita de cambio futura no demuestra que la corrección se haya completado."
        },
        {
          "label": "Registrar una reducción temporal y limitada de la exposición, además de la fecha límite del parche",
          "verdict": "best",
          "outcome": "El riesgo tiene responsable, acción provisional y seguimiento fechado.",
          "explain": "Una medida temporal no sustituye la corrección validada programada."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Ordenar solo por CVSS.** Se dedica tiempo a fallas inaccesibles mientras esperan las vulnerabilidades explotadas.
- **Ignorar los datos del activo.** Sin un inventario correcto y datos de criticidad, priorizar es adivinar. Corrija también la CMDB.
- **Tratar EPSS como una certeza.** Es una probabilidad, no un veredicto. Un valor bajo aún indica alguna posibilidad.
- **Convertir controles compensatorios en permanentes.** Una regla temporal de WAF necesita vencimiento y un plan para aplicar el parche.
- **Omitir la conversación con el responsable.** Una clasificación que nadie acepta no produce resultados. Acuerde los plazos de servicio por adelantado.
- **No volver a priorizar.** Las prioridades cambian cuando comienza la explotación.
:::

:::exam-lens Enfoque del examen
- Ordene vulnerabilidades por gravedad, explotación, exposición y valor del activo.
- Explique qué aportan EPSS y KEV a CVSS y cuándo determinan la decisión.
- Elija un plazo de corrección y justifíquelo.
- Reconozca cuándo es aceptable usar controles compensatorios de forma temporal.
- Identifique los datos ausentes que impiden priorizar bien, como un inventario.
:::

## Resumen

- El riesgo depende de amenaza, vulnerabilidad e impacto en contexto. CVSS cubre solo parte de esos factores.
- KEV indica explotación activa, EPSS estima probabilidad y la exposición y criticidad definen el impacto.
- Convierta el criterio en reglas y consultas para clasificar de forma coherente y repetible.
- Relacione prioridades con plazos acordados y vuelva a clasificarlas cuando cambie la amenaza.
- Explique cada prioridad a los responsables en términos de negocio.
