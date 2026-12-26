---
id: cysa-l-1.4
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.4
lang: es
title: Inteligencia de amenazas y búsqueda de amenazas
summary: Tipos de actores, fuentes y nivel de confianza de la inteligencia, comunidades de intercambio y funcionamiento de una búsqueda basada
  en hipótesis.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/150/final
  title: SP 800-150, Guide to Cyber Threat Information Sharing (NIST)
  checked: 2026-11-23
  expect:
  - cyber threat information sharing
- url: https://csrc.nist.gov/glossary/term/threat_intelligence
  title: Threat intelligence (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - threat
- url: https://attack.mitre.org/
  title: MITRE ATT&CK
  checked: 2026-11-23
  expect:
  - tactics
- url: https://csrc.nist.gov/glossary/term/indicator_of_compromise
  title: Indicator of compromise (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - indicator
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
Un boletín de un CERT nacional indica que un afiliado de ransomware ataca hospitales de la región mediante una falla en un dispositivo VPN y enumera doce direcciones IP y tres hashes de archivos. Usted trabaja para un grupo hospitalario regional. Su gerente pregunta: «¿Estamos incluidos en este boletín?» y «¿Cómo sabemos qué hacer con esta información?». La inteligencia de amenazas solo es útil si cambia una decisión. Esta lección explica qué es, de dónde procede, cómo se evalúa y comparte, y cómo prepara la búsqueda de amenazas de la lección siguiente.
:::

## Lo que necesita saber

### Tipos de inteligencia

La inteligencia es información recopilada, procesada y analizada para respaldar una decisión. Hay distintos niveles para distintos públicos.

| Nivel | Público | Contenido habitual | Vigencia |
| --- | --- | --- | --- |
| Estratégico | Dirección, junta | Quién ataca al sector, tendencias y riesgo para el negocio | De meses a años |
| Operativo | Responsables del SOC y de respuesta a incidentes | Detalles de campañas, objetivos y tiempos del adversario | De semanas a meses |
| Táctico | Analistas y buscadores de amenazas | Tácticas, técnicas y procedimientos (TTP) del adversario y sus herramientas | Meses |
| Técnico | Ingenieros de detección | Direcciones IP, dominios, hashes y URL (IOC) | De horas a días |

Los indicadores técnicos caducan más rápido. Un atacante puede cambiar una dirección IP en minutos. Cambiar una técnica, como usar PowerShell para descargar una carga, cuesta mucho más. Por eso los equipos maduros prefieren detecciones basadas en comportamientos antes que listas de indicadores.

### Fuentes

- **Fuentes abiertas (OSINT).** Blogs de proveedores, informes de investigadores, redes sociales, sitios de publicación de datos y filtraciones públicas.
- **Gobiernos y CERT nacionales.** Por ejemplo, avisos de CISA y su catálogo Known Exploited Vulnerabilities.
- **Comunidades de intercambio de información.** Los ISAC e ISAO sectoriales permiten que colegas compartan observaciones de entornos similares.
- **Fuentes comerciales y proveedores.** Suelen seleccionar los datos y aportar contexto y niveles de confianza.
- **Telemetría interna.** Las alertas propias, los registros de incidentes y los honeypots son la inteligencia más pertinente para la organización.
- **Web oscura y foros cerrados.** Pueden aportar credenciales filtradas e información sobre ventas de acceso, pero su recopilación y manejo requieren cuidado.

### Calidad y manejo

- **Confianza y fiabilidad.** Evalúe por separado cuánto confía en la fuente y en la información. Una fuente confiable también puede difundir una suposición equivocada.
- **Actualidad y pertinencia.** Un indicador de una amenaza dirigida a otro sector o a un producto que no se usa tiene poca prioridad.
- **Traffic Light Protocol (TLP).** Sus etiquetas, como TLP:RED, AMBER, GREEN y CLEAR, indican hasta dónde puede compartirse un documento. Respete la etiqueta.
- **Estándares de intercambio.** STIX describe objetos de inteligencia y TAXII los transporta entre sistemas. NIST SP 800-150, Guide to Cyber Threat Information Sharing, explica cómo establecer relaciones de intercambio, incluidos los aspectos legales y de confianza.
- **Plataforma de inteligencia de amenazas (TIP).** Recopila fuentes, elimina duplicados, asigna puntuaciones y envía indicadores al SIEM, EDR y los firewalls.

### Ciclo de inteligencia

1. **Requisitos.** ¿Qué decisiones debe respaldar la inteligencia? Por ejemplo: «¿Qué grupos de ransomware atacan al sector sanitario de nuestra región?».
2. **Recopilación.** Obtenga datos de las fuentes anteriores.
3. **Procesamiento.** Normalice formatos, elimine duplicados y traduzca.
4. **Análisis.** Evalúe pertinencia, confianza e implicaciones.
5. **Difusión.** Entregue la información adecuada a cada público.
6. **Comentarios.** ¿Fue útil? Ajuste los requisitos.

### Marcos que estructuran la inteligencia

MITRE ATT&CK cataloga tácticas y técnicas de adversarios observadas en la práctica y ofrece un vocabulario común. Las tácticas son los objetivos, como Initial Access, Execution y Persistence. Las técnicas son los medios para alcanzarlos. Los informes citan cada vez más identificadores de técnicas, como T1566 para Phishing, que se pueden comparar con la cobertura de detección.

## Cómo funciona en la práctica

Analice el boletín en cuatro pasos.

**1. Determine la pertinencia.** ¿Usa el dispositivo VPN mencionado? Compruebe el inventario de activos.

```text
index=assets product="*vpn*" vendor="ExampleNet"
| stats values(version) by host
```

Hay dos gateways con una versión afectada. La información es muy pertinente.

**2. Busque indicadores en el historial.** La inteligencia sirve para revisar el pasado y anticipar riesgos. Busque durante 90 días las doce IP y los tres hashes.

```text
index=fw OR index=vpn earliest=-90d
  (dest_ip IN (203.0.113.10, 203.0.113.11, 198.51.100.77) OR src_ip IN (203.0.113.10, 203.0.113.11, 198.51.100.77))
| stats count min(_time) as first max(_time) as last by src_ip dest_ip
```

Hay una coincidencia: 198.51.100.77 se autenticó en la VPN hace 19 días. Abra ahora una investigación de incidente. Puede ser una coincidencia o una vulneración, pero corresponde a la campaña.

**3. Extraiga los comportamientos.** El informe dice que el adversario usa una herramienta remota legítima, añade una cuenta local al grupo de administradores y elimina copias sombra. Son TTP. Conviértalas en detecciones: un nuevo administrador local creado dentro de la hora posterior al inicio de sesión en VPN, la ejecución de `vssadmin delete shadows` desde un proceso que no es de copia de seguridad, o la instalación de una herramienta remota no aprobada.

**4. Distribuya y ajuste.** Cargue los IOC técnicos en la lista de vigilancia del SIEM y en la lista de bloqueo del firewall, con vencimiento a los 30 días. Añada fuente y nivel de confianza, y programe una revisión. No bloquee una dirección compartida de CDN solo porque apareció una vez en una fuente.

### Evaluación de una fuente

| Pregunta | Buena señal | Señal de advertencia |
| --- | --- | --- |
| ¿Quién la produjo? | Proveedor o CERT conocido que explica su método | Lista anónima |
| ¿Qué antigüedad tienen los indicadores? | Tienen fecha y vencimiento | Nunca caducan |
| ¿Incluye contexto? | Campaña, TTP y nivel de confianza | Lista de IP sin contexto |
| ¿Cuál es la tasa de falsos positivos? | Se comprobó con registros propios | Coincide con CDN y proveedor de nube propios |
| ¿Qué reglas de intercambio se aplican? | Etiqueta TLP | Ninguna |

:::predict Un boletín de CERT menciona una versión de dispositivo VPN que aparece en el inventario de activos, y una de las direcciones indicadas aparece en un registro de autenticación de hace 19 días. ¿Qué debe concluir y hacer primero el analista?
El boletín es pertinente y la coincidencia del registro es una pista, no una prueba de compromiso. Abra un caso, conserve el evento y los registros VPN circundantes, valide la dirección y la marca de tiempo, y compruebe si la cuenta y el origen coinciden con una conexión aprobada. Busque telemetría de autenticación y de endpoints relacionada con el mismo período. Registre la fuente, el nivel de confianza y los límites de cobertura de registros. Si aparece actividad que lo corrobore, siga el proceso de incidentes. Si no aparece, conserve la coincidencia como observación investigada y continúe supervisando. No trate todas las direcciones indicadas como adversarios confirmados ni bloquee una dirección de servicio compartida sin comprobar su función e impacto. Haga caducar los controles temporales de indicadores y revíselos frente a inteligencia actualizada.
:::

:::warning Errores habituales
- **Confundir listas de IOC con inteligencia.** Una lista de IP es un dato. La inteligencia lo relaciona con una amenaza, un nivel de confianza y una decisión.
- **Bloquear sin fecha de vencimiento.** Los indicadores caducan y las direcciones se reasignan. Los bloqueos antiguos interrumpen el tráfico del negocio.
- **Ignorar las etiquetas de intercambio.** Compartir material TLP:RED con un proveedor rompe la confianza y puede cerrar el acceso a otras fuentes.
- **Mirar solo hacia el futuro.** La vulneración puede haber ocurrido antes del boletín. Busque en el historial.
- **Recopilar sin requisitos.** Una fuente que nadie pidió carga a los analistas con alertas irrelevantes.
- **Aceptar etiquetas de alta confianza sin comprobarlas.** Contraste una muestra de indicadores con la telemetría propia.
:::

:::exam-lens Enfoque del examen
- Distinga la inteligencia estratégica, operativa, táctica y técnica por su público y contenido.
- Evalúe la fiabilidad, actualidad y pertinencia de una fuente.
- Explique mecanismos y restricciones de intercambio como TLP, STIX, TAXII e ISAC.
- Convierta un informe en acciones: buscar en el historial, añadir detecciones, actualizar bloqueos e informar a las partes interesadas.
- Describa el ciclo de inteligencia e indique dónde intervienen los comentarios.
:::

## Resumen

- La inteligencia respalda decisiones. Los indicadores sin contexto no bastan.
- La inteligencia basada en comportamientos y TTP dura más que las IP y los hashes.
- Evalúe la fiabilidad de la fuente y la confianza en la información, y respete TLP.
- Busque siempre los indicadores nuevos en la telemetría histórica.
- Asigne vencimiento y revisión a los bloqueos, e incorpore las lecciones a los requisitos.
