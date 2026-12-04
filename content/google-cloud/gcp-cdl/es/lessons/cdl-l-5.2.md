---
id: cdl-l-5.2
exam: gcp-cdl
lang: es
title: "Google como parte de su equipo de seguridad: defensa en profundidad, inteligencia de amenazas y seguridad de la IA"
summary: "Cómo Google Cloud protege cada capa de la pila de IA, qué agregan Google Threat Intelligence, Security Command Center y Google Security Operations, el valor de una infraestructura segura desde el diseño y herramientas de seguridad de IA como Gemini en Google Security Operations, AI Protection y Model Armor."
---

## Escenario

Una startup de salud tiene tres ingenieros de seguridad y un entorno de Google Cloud que crece rápido. Está lanzando un chatbot para pacientes construido sobre Gemini, guarda historias clínicas que no puede filtrar y recibe miles de alertas de seguridad por semana que nadie tiene tiempo de leer. Después de un casi incidente, cuando un bucket de prueba con datos de pacientes de muestra estuvo público durante un día, el CISO escribe al consejo: "No podemos contratar un equipo de seguridad de 30 personas. ¿Qué partes de Google pueden funcionar como parte del nuestro?"

## Lo que necesita saber
### Defensa en profundidad

La **defensa en profundidad** significa muchas capas de protección, de modo que la falla de un control no expone todo. Google aplica esto desde el hardware hasta las aplicaciones, y la guía del examen destaca que se extiende a **cada capa de la pila de IA**:

- **Infraestructura**: los centros de datos, chips y redes que entrenan y sirven los modelos.
- **Datos**: datos de entrenamiento, prompts y respuestas, protegidos con cifrado, control de acceso y DLP.
- **Modelos**: protección contra la manipulación, el robo y el mal uso.
- **Plataforma**: los servicios usados para construir y ejecutar IA, como Gemini Enterprise Agent Platform, con IAM y registros.
- **Agentes**: controles sobre lo que los agentes pueden acceder y hacer, y revisión de sus entradas y salidas.

### Seguro desde el diseño

Google construye y opera su propia **infraestructura central**: centros de datos propios con seguridad física en capas, **servidores y equipos de red diseñados a medida** y **hardware y software de seguridad propios**, como el chip de seguridad Titan, que ayuda a verificar que las máquinas arranquen solo código confiable. Los clientes heredan esta base. No tienen que diseñar ellos mismos la seguridad de la cadena de suministro del hardware, los controles de acceso físico ni la integridad del arranque.

### Google Threat Intelligence

**Google Threat Intelligence** da a las organizaciones una visión proactiva de quién ataca, cómo y con qué herramientas. Su análisis se alimenta de tres fuentes únicas:

- **La enorme visibilidad global de Google** en sus productos y su red.
- **La experiencia de primera línea en respuesta a incidentes de Mandiant**, obtenida investigando filtraciones reales.
- **Los datos colaborativos de detección de amenazas de VirusTotal** sobre archivos, URLs y dominios maliciosos.

El valor para el negocio es actuar antes de que llegue el ataque, por ejemplo bloqueando infraestructura ligada a un grupo conocido por atacar al sector salud.

### Security Command Center

**Security Command Center** ayuda a las organizaciones a descubrir, priorizar y corregir de forma proactiva los riesgos de seguridad y las configuraciones incorrectas en su entorno de Google Cloud. Encuentra problemas como buckets públicos, permisos de IAM demasiado amplios, software vulnerable y actividad sospechosa, y los ordena para que un equipo pequeño corrija primero lo más importante. El bucket de prueba público habría aparecido como un hallazgo de alta prioridad.

### Google Security Operations

**Google Security Operations** es una plataforma unificada de operaciones de seguridad. Ingiere grandes volúmenes de telemetría de seguridad (registros de sistemas de nube, endpoints, red e identidad), detecta amenazas y acelera la investigación y la respuesta con capacidades de SIEM y SOAR. En lugar de miles de alertas sueltas, los analistas trabajan casos con los eventos relacionados ya correlacionados.

### Ofertas de seguridad asistidas por IA y centradas en IA

- **Gemini en Google Security Operations**: ayuda de IA para los analistas, como buscar datos de seguridad en lenguaje natural, resumir casos y sugerir próximos pasos. Un equipo pequeño trabaja más rápido.
- **AI Protection**: ayuda a las organizaciones a descubrir sus activos de IA, evaluar sus riesgos y proteger las cargas de IA durante todo su ciclo de vida.
- **Model Armor**: revisa los prompts que se envían a los modelos y las respuestas que vuelven, para detectar intentos de inyección de prompts y jailbreak, contenido dañino y fugas de datos sensibles.

| Necesidad | Oferta de Google | Valor para el negocio |
|---|---|---|
| Conocer a los atacantes antes de que ataquen | Google Threat Intelligence | Defensa proactiva |
| Encontrar y corregir configuraciones incorrectas | Security Command Center | Menos filtraciones por errores |
| Detectar y responder en todos los registros | Google Security Operations | Respuesta más rápida, menos ataques sin detectar |
| Acelerar a los analistas | Gemini en Google Security Operations | Hacer más con un equipo pequeño |
| Proteger las cargas de IA | AI Protection | Visibilidad y control sobre el riesgo de IA |
| Revisar entradas y salidas de los modelos | Model Armor | Chatbots y agentes más seguros |

### Por qué menos herramientas conectadas ayudan a un equipo pequeño

Un equipo de seguridad pequeño pierde tiempo saltando entre muchas consolas separadas, cada una con sus propias alertas. Cuando los hallazgos de postura, la inteligencia de amenazas y los datos de detección se juntan, un hallazgo puede contrastarse con la actividad conocida de los atacantes y con los eventos de registro relacionados en un solo lugar. Eso acorta el tiempo entre la alerta y la decisión, que es la medida que más importa cuando solo hay tres personas de guardia.

## Cómo funciona en la práctica

El CISO presenta al consejo un plan en capas.

```text
Layer          Control                                    Tool
Infrastructure inherited secure-by-design platform        Google Cloud
Posture        continuous misconfiguration findings,      Security Command Center
               "public bucket" = critical, fix in 4 hours
Data           patient data classified and masked in      Sensitive Data Protection
               test environments
Model / agent  chatbot prompts and replies screened       Model Armor
               AI assets inventoried and assessed         AI Protection
Detection      cloud, endpoint and identity logs          Google Security Operations
               correlated into cases
Analysts       natural language search, case summaries    Gemini in Google SecOps
Intelligence   indicators tied to healthcare attackers    Google Threat Intelligence
```

### Una semana después

Security Command Center marca un nuevo bucket público en minutos, y su dueño lo corrige el mismo día. Un probador intenta que el chatbot revele los datos de otro paciente; Model Armor bloquea el prompt. Google Security Operations agrupa 4,000 alertas en doce casos, y Gemini resume cada uno, así que los tres ingenieros revisan los importantes antes del almuerzo.

### Qué hace Google y qué no

Google aporta la plataforma, la inteligencia y las herramientas. La startup sigue decidiendo las políticas, corrigiendo los hallazgos y siendo dueña de sus datos y accesos. Hacer que Google sea parte del equipo significa usar su escala y su experiencia, no entregarle la responsabilidad.

## Errores comunes

- **Pensar que un solo control basta.** La defensa en profundidad supone que alguna capa fallará.
- **Confundir Security Command Center con Google Security Operations.** El primero administra la postura y los riesgos en Google Cloud; el segundo detecta y responde a amenazas en muchas fuentes de registros.
- **Olvidar los riesgos propios de la IA.** Los chatbots y los agentes necesitan revisión de entradas y salidas y visibilidad de los activos.
- **Ignorar el valor de la inteligencia.** Conocer los métodos de los atacantes permite bloquearlos antes.
- **Suponer que la IA reemplaza a los analistas.** Gemini acelera a los analistas; las personas siguen decidiendo.

## Enfoque del examen

- Reconoce cómo Google protege cada capa de la pila de IA: infraestructura, datos, modelos, plataforma y agentes.
- Nombre las fuentes de Google Threat Intelligence: la visibilidad de Google, Mandiant y VirusTotal.
- Explique el valor de Security Command Center y de una plataforma SecOps unificada como Google Security Operations.
- Describa la infraestructura segura desde el diseño y las ofertas de seguridad de IA: Gemini en Google Security Operations, AI Protection y Model Armor.

## Resumen

- La defensa en profundidad pone controles en capas, desde el hardware hasta los agentes.
- Los centros de datos, servidores, red y chips Titan propios de Google forman una base segura desde el diseño.
- Google Threat Intelligence se apoya en Google, Mandiant y VirusTotal.
- Security Command Center encuentra y prioriza riesgos y configuraciones incorrectas.
- Google Security Operations ingiere telemetría y acelera la detección y la respuesta.
- Model Armor y AI Protection protegen las cargas de IA; Gemini ayuda a los analistas.
