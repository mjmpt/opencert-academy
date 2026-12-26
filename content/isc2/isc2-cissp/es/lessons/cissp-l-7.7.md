---
id: cissp-l-7.7
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.7
lang: es
title: Operar y mantener las medidas de detección y prevención
summary: Cómo gestionar cortafuegos, IDS e IPS, listas de permitidos y de denegados, servicios de seguridad de terceros, sandboxing, honeypots,
  antimalware y herramientas basadas en aprendizaje automático, para que sigan funcionando, bien ajustadas y comprobadas.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
  title: SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)
  checked: 2026-11-25
  expect:
  - firewall
- url: https://csrc.nist.gov/glossary/term/honeypot
  title: Honeypot (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - honeypot
- url: https://csrc.nist.gov/pubs/sp/800/83/r1/final
  title: SP 800-83 Rev. 1, Guide to Malware Incident Prevention and Handling (NIST)
  checked: 2026-11-25
  expect:
  - malware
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
Una empresa de logística tenía sobre el papel una buena pila de seguridad: cortafuegos de nueva generación, un IPS, un sandbox para el correo y EDR en cada portátil. Una revisión tras una intrusión iniciada por phishing muestra cómo se degradó en la práctica. El cortafuegos tenía 3.800 reglas, 900 de ellas de tipo "cualquiera a cualquiera" de proyectos antiguos. El IPS funcionaba solo en modo de detección porque una regla bloqueó en su día una aplicación de negocio. El sandbox del correo se saltaba para una lista de dominios de socios "de confianza", y uno de ellos estaba comprometido. Y el EDR estaba desactivado en el 11 por ciento de los portátiles, por usuarios con derechos de administrador local. El mensaje del CISO al equipo de operaciones es breve: "Comprar controles no es lo mismo que operarlos".
:::

## Lo que necesita saber
### Cortafuegos

Los cortafuegos aplican reglas al tráfico entre zonas. Operarlos bien significa:

- **Denegación por defecto**: permitir solo lo necesario y denegar todo lo demás.
- **Documentación de reglas**: cada regla tiene un responsable, una justificación de negocio, un ticket y, cuando sea posible, una fecha de caducidad.
- **Revisiones de reglas**: eliminar según un calendario las reglas no usadas, duplicadas, ocultas por otras y demasiado amplias. NIST SP 800-41 recomienda políticas basadas en el riesgo y revisiones periódicas.
- **Control de cambios**: los cambios en las reglas siguen el proceso de cambios.
- **Registro**: enviar al SIEM el tráfico denegado y el tráfico permitido relevante.

Los tipos van desde los filtros de paquetes y los cortafuegos con estado hasta los proxies de aplicación, los cortafuegos de nueva generación y los cortafuegos de aplicaciones web.

### IDS e IPS

Los sistemas de detección de intrusiones generan alertas; los sistemas de prevención de intrusiones bloquean en línea. La operación incluye actualizar las firmas, ajustar para reducir los falsos positivos, colocarlos donde el tráfico sea visible (incluido el tráfico descifrado cuando la política lo permita) y un plan para pasar las reglas del modo de detección al modo de prevención después de probarlas, en lugar de dejar todo el sistema en modo de detección para siempre.

### Listas de permitidos y listas de denegados

| Enfoque | Cómo funciona | Fortaleza | Debilidad |
|---|---|---|---|
| Lista de denegados (lista de bloqueo) | Bloquear elementos maliciosos conocidos: hashes de malware, dominios maliciosos, IP | Fácil de empezar; poca fricción para el negocio | No detecta amenazas nuevas ni desconocidas |
| Lista de permitidos | Permitir solo elementos buenos conocidos: aplicaciones y destinos aprobados | Fuerte frente a amenazas desconocidas | Necesita mantenimiento; puede bloquear trabajo legítimo |

La lista blanca de aplicaciones en los servidores y en los equipos finales críticos es uno de los controles más eficaces contra el malware. Las listas necesitan responsables y revisiones periódicas.

### Servicios de seguridad de terceros

Las organizaciones suelen usar servicios de seguridad gestionados: detección y respuesta gestionadas (MDR), cortafuegos gestionados, protección frente a DDoS, seguridad del correo y pasarelas web seguras entregadas desde la nube. Aun así, operarlos requiere supervisión: SLA claros, acceso a registros y alertas, escalado definido y autoridad de respuesta, y revisión periódica del rendimiento del proveedor.

### Sandboxing

Un **sandbox** ejecuta archivos o enlaces sospechosos en un entorno aislado y observa su comportamiento antes de permitir la entrega. Los sandboxes detectan malware que las firmas no ven, pero los atacantes intentan evadirlos con retrasos y comprobaciones del entorno. Las listas de excepciones, como los dominios de remitentes "de confianza", los debilitan.

### Honeypots y honeynets

Un **honeypot** es un sistema señuelo diseñado para atraer atacantes, de modo que cualquier interacción es sospechosa por definición. Una honeynet es una red de honeypots. Los **honeytokens** son credenciales o registros falsos colocados donde solo un intruso los usaría. Proporcionan alertas de alta confianza con pocos falsos positivos. Deben estar aislados para que no puedan usarse como punto de partida, y no deben inducir al delito: detectan, pero no animan a cometer delitos que de otro modo no se cometerían.

### Antimalware

El antimalware ha evolucionado desde el antivirus basado en firmas hasta las **plataformas de protección de endpoints** y el **EDR**, que combinan firmas, análisis de comportamiento, prevención de explotación y acciones de respuesta. NIST SP 800-83 cubre la prevención y el manejo de malware. La operación incluye vigilar la cobertura (cada dispositivo tiene un agente sano), la protección contra manipulación para que los usuarios no puedan desactivarlo, actualizaciones oportunas y la investigación de las alertas.

### Herramientas basadas en aprendizaje automático e IA

Muchas herramientas de detección usan **aprendizaje automático** para clasificar archivos, detectar comportamientos anómalos o puntuar riesgos. Pueden detectar amenazas nuevas, pero necesitan buenos datos de entrenamiento, ajuste y revisión humana de los resultados. Los atacantes pueden intentar evadir o envenenar los modelos. Trate sus resultados como señales para los analistas, con tasas medidas de falsos positivos y falsos negativos.

### Mantener los controles eficaces

Todos los controles preventivos y de detección necesitan la misma rutina operativa: comprobaciones de cobertura, monitorización del estado, actualizaciones, ajuste, control de cambios, pruebas (por ejemplo, con simulación de brechas y ataques) y revisión periódica.

### Comprobar que los controles siguen funcionando

Los controles fallan en silencio. Un cambio en una regla del cortafuegos puede abrir un puerto, una actualización del EDR puede dejar de funcionar en algunos dispositivos y un sandbox puede quedarse sin licencia. Las comprobaciones periódicas lo detectan: archivos de prueba inocuos que el antimalware debería detectar, escaneos programados que confirman que solo están abiertos los puertos aprobados, y técnicas de ataque simuladas que deberían generar alertas. Un control que no se ha probado recientemente debe considerarse no demostrado.

## Cómo funciona en la práctica

### El plan operativo de la empresa de logística

```text
Cortafuegos: proyecto de revisión de reglas -> 900 reglas cualquiera-a-cualquiera rastreadas hasta
             sus responsables; 640 eliminadas, 260 acotadas; revisión trimestral; cada regla nueva
             necesita responsable + caducidad
IPS:         bloqueo activado para firmas de alta confianza; la excepción de la aplicación de negocio
             se acota a sus dos servidores; las reglas restantes pasan a bloqueo en 3 oleadas
Sandbox:     se elimina la lista de excepciones de "dominios de confianza"; los socios se analizan como
             todos los demás
EDR:         se quitan los derechos de administrador local a los usuarios; protección contra
             manipulación activada; informe diario de cobertura; los dispositivos sin agente sano
             pierden el acceso a la red mediante NAC
Lista de permitidos: lista blanca de aplicaciones en todos los servidores y en los terminales del almacén
Honeytokens: cuenta de administrador falsa y un "passwords.xlsx" falso en los servidores de archivos;
             cualquier uso -> alerta de gravedad 1
MDR:         contrato del proveedor actualizado con escalado en 15 minutos para las alertas críticas
             y autoridad para aislar los endpoints
```

### Medir el estado de los controles

| Medida | Objetivo |
|---|---|
| Endpoints con agente EDR sano | >= 99 % |
| Reglas de cortafuegos con responsable y fecha de revisión | 100 % |
| Firmas del IPS en modo bloqueo (alta confianza) | 100 % |
| Entradas en la lista de excepciones del sandbox | 0 sin excepción documentada |

:::predict El agente de un equipo de almacén informa que está en buen estado, pero su última comunicación con el sistema central fue hace cuatro días. ¿Qué debe concluir el analista?
El estado de protección del equipo no está verificado. Compruebe el servicio de administración y la conectividad del equipo, confirme el estado de la directiva local y de las firmas mediante registros de estado aprobados, y abra un incidente o una solicitud de mantenimiento si persiste la falta de informes. No cuente el dispositivo como supervisado hasta que la evidencia reciente lo confirme.
:::

Una revisión de controles debe vincular cada herramienta con un propósito de seguridad definido y una persona responsable. En la empresa de logística, una regla del cortafuegos puede proteger un servicio de almacén, mientras que la protección de dispositivos cubre los equipos de trabajo del personal. El equipo debe registrar para cada control el sistema, el comportamiento esperado, el destino de las alertas y la fecha de revisión. Un panel que indique que un agente está instalado no demuestra que informe ni bloquee como se espera. Una validación segura utiliza eventos de prueba aprobados, el estado de salud del proveedor y comprobaciones de configuración documentadas. El analista registra el resultado y abre una solicitud de cambio cuando un control está desactualizado o mal configurado. Esta evidencia también ayuda a distinguir una brecha de cobertura de una brecha de supervisión. Cuando falla un control, la respuesta debe restablecer la protección prevista, evaluar el período de exposición e informar a la persona responsable. Repetir la comprobación después de corregirlo confirma que el cambio correctivo funcionó. El registro resultante respalda las decisiones operativas sin tratar la cantidad de herramientas como medida de protección.

:::warning Errores comunes
- **Proliferación de reglas.** Los cortafuegos acumulan reglas amplias y sin uso; revíselas y hágalas caducar.
- **Dejar el IPS en modo solo detección para siempre.** Ajuste y pase a prevención paso a paso.
- **Listas de excepciones para socios "de confianza".** Las partes de confianza también se comprometen.
- **Permitir que los usuarios desactiven la protección de los endpoints.** Use protección contra manipulación y quite los derechos de administrador local.
- **Desplegar honeypots que puedan atacar a otros.** Aíslelos con cuidado.
- **Confiar a ciegas en los resultados del aprendizaje automático.** Mídalos y revíselos.
:::

:::exam-lens Enfoque del examen
- Describa cómo operar cortafuegos, IDS e IPS de forma eficaz.
- Compare las listas de permitidos y las listas de denegados.
- Explique el sandboxing, los honeypots y los honeytokens y sus límites.
- Describa la supervisión necesaria para los servicios de seguridad de terceros.
- Explique el papel y los límites de las herramientas antimalware y de aprendizaje automático.
:::

## Resumen

- Los controles solo funcionan cuando se operan: se mantienen, se ajustan, se monitorizan y se revisan.
- Los cortafuegos necesitan denegación por defecto, reglas con responsable y limpieza periódica.
- El IPS debe bloquear las amenazas de alta confianza, no solo alertar.
- Las listas de permitidos detienen amenazas desconocidas; las listas de denegados solo detienen las conocidas.
- Los sandboxes, los honeypots y los honeytokens añaden profundidad a la detección.
- La protección de endpoints necesita cobertura completa y protección contra manipulación; las herramientas de aprendizaje automático necesitan revisión humana.
