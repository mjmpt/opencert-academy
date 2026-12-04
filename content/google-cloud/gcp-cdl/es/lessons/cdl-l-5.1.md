---
id: cdl-l-5.1
exam: gcp-cdl
lang: es
title: "Fundamentos de seguridad en la nube: amenazas, seguridad en la nube frente a instalaciones propias, la tríada CIA y el cifrado"
summary: "Las amenazas comunes y su impacto en el negocio, cómo cambian las responsabilidades de seguridad en la nube, control, cumplimiento, confidencialidad, integridad y disponibilidad, términos clave de seguridad y cifrado en reposo, en tránsito y en uso."
---

## Escenario

Una cadena regional de farmacias está moviendo su sistema de recetas a Google Cloud. El año pasado, un correo de phishing llevó ransomware a una PC de una tienda, y las farmacias estuvieron cerradas dos días. Ahora el consejo le hace tres preguntas al nuevo CISO antes de aprobar la migración: "¿Qué amenazas enfrentamos realmente? ¿La nube es más segura o más riesgosa que nuestra sala de servidores? ¿Y cómo se protegen los datos de los clientes cuando se guardan, se envían y se usan?"

## Lo que necesita saber
### Las amenazas y su impacto en el negocio

La guía del examen enumera amenazas que un líder de nube debería reconocer. Para cada una, piense en el efecto en el negocio, no solo en el técnico.

| Amenaza | Qué es | Impacto en el negocio |
|---|---|---|
| DDoS | Inunda un servicio con tráfico para que los usuarios reales no puedan llegar | Ventas perdidas, interrupción, daño a la reputación |
| Ransomware | Malware que cifra los datos y exige un pago | Tiempo de inactividad, rescate, pérdida de datos |
| Criptominería | Los atacantes usan su cómputo para minar criptomonedas | Facturas enormes e inesperadas, sistemas más lentos |
| Malware y virus | Software malicioso que roba, daña o espía | Robo de datos, fraude, costo de limpieza |
| Phishing | Mensajes falsos engañan a las personas para que entreguen credenciales o ejecuten malware | Toma de cuentas, puerta de entrada al ransomware |
| Configuración incorrecta | Ajustes que exponen recursos, como un bucket de almacenamiento público | Filtración de datos, multas |
| Sistemas de terceros no protegidos | El sistema débil de un proveedor se vuelve su puerta de entrada | Filtración a través de la cadena de suministro |
| Daño físico | Incendio, inundación o robo que afecta al hardware | Interrupción, pérdida de datos |
| Ataques a LLM | Inyección de prompts, fuga de datos o mal uso de modelos de IA | Respuestas de IA erróneas o dañinas, datos expuestos |

Muchas filtraciones en la nube vienen de configuraciones incorrectas y credenciales robadas, no de romper la infraestructura del proveedor.

### Seguridad en la nube frente a seguridad en las instalaciones propias

En las instalaciones propias, la organización es responsable de todo: edificios, hardware, redes, sistemas operativos, aplicaciones, datos y personas. En la nube, la responsabilidad es **compartida**. El proveedor protege la infraestructura subyacente (centros de datos, hardware, la red global y los servicios que ejecuta). El cliente protege lo que pone en la nube y cómo lo configura: identidades y accesos, datos, código de las aplicaciones y ajustes de los servicios.

La nube también cambia las herramientas. Los controles se definen en software, pueden aplicarse de forma coherente a cada proyecto y quedan registrados por defecto. El proveedor emplea grandes equipos de seguridad y aplica parches a la infraestructura de forma continua. La otra cara es que un solo ajuste incorrecto puede exponer datos a internet, así que la disciplina en la configuración importa más.

### Control, cumplimiento y la tríada CIA

La guía enumera cinco ideas que definen un modelo de seguridad en la nube:

- **Control**: la organización decide quién puede acceder a qué, dónde viven los datos y cómo se administran las claves.
- **Cumplimiento**: cumplir leyes, regulaciones y estándares, como las normas de privacidad de la salud para las recetas, y poder demostrarlo.
- **Confidencialidad**: solo las personas y sistemas autorizados pueden leer los datos.
- **Integridad**: los datos son exactos y no se cambiaron sin autorización. La dosis de una receta no debe alterarse.
- **Disponibilidad**: los sistemas y los datos se pueden usar cuando se necesitan. Una farmacia no puede despachar recetas durante una interrupción.

La confidencialidad, la integridad y la disponibilidad juntas se llaman la **tríada CIA**.

### Términos clave

- **Prevención de pérdida de datos (DLP)**: descubrir, clasificar y proteger los datos sensibles para que no se filtren. Sensitive Data Protection de Google Cloud lo hace.
- **Acceso privilegiado**: cuentas con derechos poderosos, como las de administradores. Necesitan la protección más fuerte y el monitoreo más cercano.
- **Mínimo privilegio**: dar a cada persona o servicio solo el acceso que necesita para su tarea, y nada más.
- **Arquitectura de confianza cero (zero trust)**: nunca confiar en una solicitud solo porque viene de dentro de la red; verificar la identidad, el dispositivo y el contexto en cada solicitud.
- **Seguridad por defecto**: los productos vienen con ajustes seguros ya activados, como el cifrado, de modo que los clientes están protegidos sin pasos adicionales.
- **Postura de seguridad**: el estado general de seguridad de una organización, incluidos sus controles, configuraciones y riesgos conocidos.
- **Ciberresiliencia**: la capacidad de seguir operando y recuperarse rápido durante y después de un ataque.
- **Firewall**: un control que permite o bloquea el tráfico de red según reglas.
- El **cifrado** convierte datos legibles (texto plano) en texto cifrado ilegible usando una clave. El **descifrado** lo revierte con la clave correcta.

### El cifrado en tres estados

- **En reposo**: datos guardados en disco o en una base de datos. Google Cloud cifra por defecto los datos de los clientes en reposo, sin ninguna acción. Los clientes también pueden administrar sus propias claves, por ejemplo con Cloud Key Management Service.
- **En tránsito**: datos que se mueven por una red. Google cifra y autentica los datos en tránsito en una o más capas de red cuando salen de los límites físicos que Google controla, y usa TLS para el tráfico hacia los servicios de Google.
- **En uso**: datos que se procesan en memoria. **Confidential Computing** mantiene los datos cifrados incluso mientras se procesan, con protección basada en hardware, de modo que ni siquiera el host puede leerlos.

| Estado | Ejemplo | Protección en Google Cloud |
|---|---|---|
| En reposo | Registros de recetas en Cloud SQL | Cifrado en reposo por defecto; claves administradas por el cliente opcionales |
| En tránsito | La app de la tienda envía una receta | TLS y el cifrado en tránsito de Google |
| En uso | Un trabajo de analítica procesa registros | Confidential Computing |

## Cómo funciona en la práctica

El CISO responde al consejo con un mapa de riesgos de una página.

```text
Risk                        Control                                   Owner
Phishing -> ransomware      2-step verification for all staff,        IT
                            email filtering, backups kept separately
Misconfigured bucket        org policy: block public access;          Cloud team
                            Security Command Center findings reviewed
Cryptomining on stolen keys least privilege, no long-lived keys,      Cloud team
                            budget alerts on sudden spend
DDoS on the patient portal  Cloud Armor at the edge                   Cloud team
Data leak of prescriptions  Sensitive Data Protection scans,          Data owner
                            encryption at rest (default)
Physical damage             multi-zone deployment, backups in         Cloud team
                            another region
Prompt injection (chatbot)  Model Armor screening prompts and output  AI team
```

### ¿La nube es más segura?

La respuesta del CISO es honesta: la infraestructura del proveedor está mejor protegida que la sala de servidores de la farmacia, y el cifrado viene activado por defecto. La farmacia sigue siendo dueña de las identidades, los accesos y la configuración. La migración es más segura si esas tareas del cliente se hacen bien, y más riesgosa si se ignoran.

### Aplicar la tríada CIA

Para las recetas, la integridad es crítica: una dosis cambiada puede dañar a un paciente. Los registros de auditoría guardan cada cambio, y solo los farmacéuticos pueden escribir registros. La disponibilidad también es crítica: el sistema se ejecuta en varias zonas. La confidencialidad se protege con cifrado y mínimo privilegio.

## Errores comunes

- **Suponer que el proveedor protege todo.** Los clientes siguen siendo dueños de las identidades, los accesos, los datos y la configuración.
- **Ignorar la configuración incorrecta.** Es una de las causas más comunes de filtraciones en la nube.
- **Confundir integridad y confidencialidad.** La confidencialidad trata de quién puede leer; la integridad, de si los datos se cambiaron.
- **Olvidar los datos en uso.** El cifrado en reposo y en tránsito no protege los datos en memoria; Confidential Computing sí.
- **Tratar la confianza cero como un producto.** Es un enfoque: verificar cada solicitud, cada vez.
- **Dejar la IA fuera del modelo de amenazas.** Los chatbots y los agentes agregan riesgos como la inyección de prompts.

## Enfoque del examen

- Reconoce las amenazas comunes, incluidos los ataques a LLM, y su impacto en el negocio.
- Explique en qué se diferencia la responsabilidad de seguridad entre la nube y las instalaciones propias.
- Defina control, cumplimiento, confidencialidad, integridad y disponibilidad.
- Defina DLP, acceso privilegiado, mínimo privilegio, confianza cero, seguridad por defecto, postura, resiliencia, firewall y cifrado.
- Explique el cifrado en reposo, en tránsito y en uso.

## Resumen

- Las amenazas van desde DDoS y ransomware hasta configuraciones incorrectas y ataques a LLM.
- En la nube, el proveedor protege la infraestructura; el cliente protege sus datos, accesos y ajustes.
- La tríada CIA: confidencialidad, integridad, disponibilidad; además de control y cumplimiento.
- El mínimo privilegio y la confianza cero limitan lo que puede alcanzar un atacante.
- Google Cloud cifra los datos en reposo por defecto y protege los datos en tránsito.
- Confidential Computing protege los datos mientras se procesan.
