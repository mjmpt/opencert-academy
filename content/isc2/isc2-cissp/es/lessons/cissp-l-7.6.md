---
id: cissp-l-7.6
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.6
lang: es
title: Gestionar incidentes de seguridad
summary: 'Cómo dirigir un incidente desde la detección hasta las lecciones aprendidas: preparación, detección y análisis, respuesta y mitigación,
  notificación, recuperación, remediación y mejora, con roles, niveles de gravedad y comunicación.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations (NIST)
  checked: 2026-11-25
  expect:
  - incident response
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
A las 02:40 de un domingo, la consola EDR de una empresa de ingeniería muestra que el cifrado de archivos empieza en tres servidores de archivos. La analista de guardia es nueva. No sabe si puede desconectar servidores sin preguntar a alguien, a quién debe preguntar ni si debe llamar al CEO. Cuando el responsable del incidente contesta a su tercera llamada, el 40 por ciento de las unidades compartidas ya están cifradas. La revisión posterior al incidente no encuentra falta de herramientas, sino falta de preparación: no hay niveles de gravedad, no hay autoridad para contener, no hay lista de contactos y no hay un playbook probado. Esta lección explica cómo debe funcionar la gestión de incidentes, paso a paso.
:::

## Lo que necesita saber
### Eventos, alertas e incidentes

Un **evento** es cualquier suceso observable, como un inicio de sesión o un cambio en un archivo. Una **alerta** es una notificación de que un evento puede ser relevante. Un **incidente de seguridad** es un suceso que compromete real o inminentemente la confidencialidad, la integridad o la disponibilidad de la información o de los sistemas, o que vulnera la política de seguridad. La clasificación inicial (triaje) convierte las alertas en incidentes o las cierra.

### La gestión de incidentes como parte de la gestión de riesgos

NIST SP 800-61 Rev. 3 sitúa la respuesta a incidentes dentro de la gestión general de riesgos de ciberseguridad de la organización, alineada con las funciones del NIST Cybersecurity Framework 2.0: gobernar, identificar, proteger, detectar, responder y recuperar. Las ediciones anteriores describían un ciclo de vida de preparación; detección y análisis; contención, erradicación y recuperación; y actividades posteriores al incidente. El temario del CISSP nombra los pasos que siguen, que encajan con ambas visiones.

### Preparación

La preparación ocurre antes de cualquier incidente: una política y un plan de respuesta a incidentes, un equipo definido con roles (responsable del incidente, analistas, comunicación, jurídico, operaciones de TI, patrocinador ejecutivo), **niveles de gravedad** con reglas de escalado, **autoridad previamente aprobada** para contener (por ejemplo, la analista de guardia puede aislar equipos), listas de contactos, playbooks para escenarios habituales como ransomware, phishing y pérdida de datos, herramientas listas para usar y ejercicios periódicos.

### Detección

Los incidentes se detectan mediante herramientas de monitorización (SIEM, EDR, IDS), mediante avisos de usuarios y de la mesa de ayuda, y mediante terceros como clientes, socios, investigadores o las fuerzas de seguridad. Una buena detección depende del programa de registro y monitorización.

### Respuesta y análisis

El equipo confirma el incidente, determina su alcance (qué sistemas, cuentas y datos están afectados), fija la gravedad y abre un **registro del incidente** con una cronología de cada acción. Las evidencias se preservan desde el principio, porque el caso puede acabar en una acción legal o en reclamaciones a un seguro.

### Mitigación (contención)

La **contención** limita el daño y la propagación. La contención a corto plazo actúa rápido: aislar equipos, desactivar cuentas comprometidas, bloquear dominios maliciosos. La contención a largo plazo mantiene el negocio en marcha mientras se prepara la solución completa, por ejemplo, trasladando a los usuarios a sistemas limpios. Las decisiones de contención equilibran el daño, el impacto en el negocio y la preservación de las evidencias, y por eso la autoridad debe acordarse de antemano.

### Notificación

La notificación tiene una parte interna y otra externa. Internamente: escalar según la gravedad a la dirección y a los directivos. Externamente: reguladores, autoridades de protección de datos, clientes, aseguradoras, fuerzas de seguridad y socios pueden tener que ser informados, a menudo dentro de plazos legales. Los equipos jurídico y de comunicación coordinan qué se dice, quién lo dice y cuándo.

### Recuperación

La **recuperación** devuelve los sistemas y los servicios al funcionamiento normal: reconstruir a partir de imágenes de confianza, restaurar los datos desde copias limpias, restablecer las credenciales y vigilar de cerca los indicios de que el atacante vuelve. Los sistemas regresan a producción en un orden de prioridad acordado con el negocio.

### Remediación

La **remediación** elimina la causa raíz y el punto de apoyo del atacante para que el incidente no se repita: parchear la vulnerabilidad explotada, eliminar los mecanismos de persistencia, corregir la mala configuración y reforzar el control que falló. La remediación puede llevar más tiempo que la recuperación.

### Lecciones aprendidas

Una **revisión posterior al incidente** (sin culpables, siempre que sea posible) pregunta qué pasó, qué salió bien, qué no salió bien y qué hay que cambiar. Las acciones reciben responsables y fechas. Las lecciones alimentan la preparación: playbooks, reglas de detección, formación y arquitectura.

| Paso | Pregunta clave | Resultado de ejemplo |
|---|---|---|
| Preparación | ¿Estamos listos? | Plan, roles, playbooks, autoridad, ejercicios |
| Detección | ¿Algo va mal? | Alerta o aviso |
| Respuesta | ¿Qué está pasando y qué tan grave es? | Alcance, gravedad, registro del incidente |
| Mitigación | ¿Cómo detenemos el daño? | Equipos aislados, cuentas desactivadas |
| Notificación | ¿Quién debe saberlo? | Informe para la dirección, aviso al regulador |
| Recuperación | ¿Cómo restauramos el servicio? | Sistemas reconstruidos, datos restaurados |
| Remediación | ¿Cómo evitamos una repetición? | Causa raíz corregida |
| Lecciones aprendidas | ¿Qué mejoramos? | Lista de acciones con responsables |

### Comunicación durante un incidente

Durante un incidente, la comunicación falla más a menudo que la tecnología. Fije un ritmo de actualizaciones, por ejemplo cada hora en un incidente de gravedad 1, aunque no haya novedades. Use un canal que el atacante no pueda leer: si el correo o el chat pueden estar comprometidos, pase a una llamada separada o a una herramienta fuera de banda. Mantenga a una persona responsable de las declaraciones externas, coordinada con jurídico, para que los clientes y los reguladores reciban un mensaje único y coherente.

## Cómo funciona en la práctica

### El playbook de ransomware, primera hora

```text
T+0     Alerta EDR: cifrado masivo de archivos en servidores de archivos (gravedad 1 por definición)
T+5     La analista de guardia aísla los servidores afectados mediante EDR (autoridad previamente
        aprobada); desactiva la cuenta que se vio ejecutando el proceso de cifrado
T+10    Se avisa al responsable del incidente; se abre la llamada de coordinación; se inicia el
        registro del incidente
T+20    Alcance: identificar el paciente cero, otros equipos con los mismos indicadores,
        comprobar que las copias están intactas y que la copia sin conexión no se ha visto afectada
T+30    Se informa al CISO y a jurídico; jurídico inicia la evaluación de la notificación
T+45    Bloquear los dominios de comando y control del atacante en el proxy y en el DNS
T+60    Informe ejecutivo: impacto, acciones y hora de la próxima actualización
```

### Después del incidente

La recuperación restaura las carpetas compartidas desde copias inmutables, reconstruye los servidores a partir de imágenes y restablece todas las contraseñas de administrador. La remediación parchea el dispositivo VPN que usó el atacante y exige MFA resistente al phishing en el acceso remoto. La revisión lleva a definiciones de gravedad más claras, a una matriz de autoridad por escrito y a un ejercicio de mesa trimestral sobre ransomware.

:::predict Un analista observa actividad de cifrado en varios servidores de archivos, pero el plan de respuesta no indica quién puede aislar un servidor y el responsable del incidente no contesta. ¿Qué debería haber establecido la organización antes de este evento?
El plan de incidentes debe nombrar a una persona decisora de guardia, definir la gravedad y la escalación, y otorgar al analista autoridad preaprobada para tomar medidas de contención proporcionales, como aislar un equipo afectado confirmado. También debe indicar cómo conservar la evidencia, registrar la decisión y avisar a operaciones para que la contención no cause perjuicios evitables a la empresa. En el incidente actual, el analista debe seguir la vía de emergencia documentada, conservar la alerta y la cronología, y ejercer únicamente la autoridad que la política ya le concedió. El equipo no debe esperar a que esté disponible un directivo si se requiere una medida urgente aprobada. Después, la revisión debe identificar la brecha de autoridad, asignar una persona responsable y una fecha límite, y poner a prueba el procedimiento actualizado. Una autoridad clara convierte una alerta de herramienta en una respuesta oportuna y con responsables identificados.
:::

:::warning Errores comunes
- **No tener autoridad previamente acordada para contener.** Las demoras mientras se espera un permiso permiten que el daño crezca.
- **Borrar sistemas antes de recoger las evidencias.** Conserve primero lo que necesita.
- **Restaurar antes de expulsar al atacante.** Los atacantes vuelven por el mismo punto de apoyo.
- **Olvidar los plazos legales.** Los plazos de notificación regulatoria pueden empezar en el momento del descubrimiento.
- **Tratar la recuperación como el final.** Sin remediación y lecciones aprendidas, el incidente se repite.
- **Culpar a personas en las revisiones.** La culpa oculta los fallos de proceso que hay que corregir.
:::

:::exam-lens Enfoque del examen
- Distingue eventos, alertas e incidentes.
- Ordene los pasos de la gestión de incidentes y describa cada uno.
- Elija acciones de contención y equilibre su efecto con el impacto en el negocio y con las evidencias.
- Explique las obligaciones de notificación internas y externas.
- Distingue la recuperación de la remediación y explica las lecciones aprendidas.
:::

## Resumen

- La preparación determina lo bien que sale todo lo demás.
- La detección procede de las herramientas, de las personas y de terceros.
- La respuesta delimita y clasifica el incidente y preserva las evidencias.
- La mitigación contiene el daño con rapidez bajo una autoridad previamente aprobada.
- La recuperación restaura el servicio; la remediación elimina la causa raíz.
- Las lecciones aprendidas devuelven las mejoras a la fase de preparación.
