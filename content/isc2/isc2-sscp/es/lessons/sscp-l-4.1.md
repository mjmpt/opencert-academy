---
id: sscp-l-4.1
exam: isc2-sscp
lang: es
title: "Ciclo de vida de respuesta a incidentes: preparar, detectar, contener, erradicar y recuperar"
summary: "['La preparación decide roles, manuales y deberes de evidencia antes del primer incidente.', 'La detección y el análisis convierten alertas en un incidente declarado con gravedad y alcance.', 'La contención limita el daño preservando la evidencia necesaria para la erradicación.', 'La erradicación retira la causa, y la recuperación restaura el servicio con monitorización reforzada.', 'Las lecciones aprendidas cierran el bucle hacia controles, detecciones y capacitación.']"
---

## Escenario

A las 09:10 la mesa de ayuda informa de que varias personas del personal no pueden abrir archivos compartidos y de que los nombres de archivo llevan un sufijo desconocido. A las 09:25 la persona analista de guardia sospecha ransomware, las personas ejecutivas piden una restauración instantánea y una administración bienintencionada propone borrar el primer servidor infectado antes de que nadie capture registros. La persona líder del incidente debe secuenciar decisiones de contención, preservación de evidencia, comunicación y recuperación bajo presión. Esta lección recorre las fases del ciclo de vida con ese reloj en marcha, para que la rapidez nunca destruya el conocimiento necesario para recuperarse con seguridad.

## Lo que necesita saber

### Preparación antes de que algo se rompa

La preparación es la fase que las organizaciones compran en tiempo sereno. Asigna roles de incidente como líder, comunicaciones, personal técnico respondedor y enlace legal, con suplencias para noches y vacaciones. Los manuales ensayan escenarios habituales: ransomware, compromiso de cuenta, fuga de datos, denegación de servicio y dispositivo perdido. Las herramientas se preparan en paralelo: reenvío de registros fuera de los hosts, capacidad de aislamiento de endpoints, canales de comunicación fuera de banda por si el correo está comprometido, y copias de seguridad sin conexión cuya restauración se ha probado. Las listas de contactos, los números de soporte contratado y las reglas de manejo de evidencia se imprimen donde quienes responden puedan alcanzarlas cuando las redes estén caídas. Los ejercicios exponen brechas mientras son baratas. Los enunciados de examen sobre incidentes que empiezan en el caos suelen apuntar a una preparación ausente. La inversión correcta es roles, manuales ensayados, copias probadas y vías de comunicación decididos antes de la alerta, porque improvisar durante el daño gasta el recurso más escaso, que es el pensamiento claro.

### Detección, análisis y declaración

La detección hace aflorar eventos candidatos mediante monitorización, informes de usuarios y advertencias de socios. El análisis decide si un evento es un incidente, qué gravedad tiene y qué alcance sugiere la evidencia. La declaración activa roles y autoridad: la persona líder puede aislar sistemas, pausar servicios, notificar a personas ejecutivas y recurrir al asesoramiento jurídico o a autoridades regulatorias dentro de relojes definidos. La gravedad pondera impacto en personas, servicios y datos, más la velocidad de propagación. Un ransomware que se extiende por servidores de archivos puntúa alto incluso antes de que el cifrado termine, porque el retraso multiplica el daño. El análisis preserva también el primer conjunto de evidencia: marcas temporales, hosts afectados, cuentas implicadas, indicadores vistos y acciones ya tomadas por personal bienintencionado. Las buenas personas líderes congelan la escena lo bastante para aprender, mientras contienen la propagación lo bastante para proteger. Las opciones de examen que saltan directo a reconstruir omiten la autoridad de declaración y el alcance, de modo que las decisiones posteriores descansan en conjeturas. Declare con un motivo de gravedad y después actúe dentro de la autoridad que conceda la declaración.

### Contención, erradicación y recuperación

La contención limita el daño adicional preservando la evidencia. La contención a corto plazo podría aislar hosts, desactivar cuentas comprometidas y bloquear direcciones indicadoras, aceptando dolor en el servicio. La contención a largo plazo mantiene el negocio en marcha en segmentos limpios mientras las zonas infectadas se reconstruyen. La erradicación retira la causa: malware eliminado o hosts reconstruidos, cuentas de atacante y persistencia retiradas, entrada vulnerable parcheada y credenciales rotadas donde se sospeche exposición. Borrar antes de capturar evidencia destruye el conocimiento que la erradicación necesita, incluidos el punto de entrada y los mecanismos de persistencia que sobreviven a una reconstrucción parcial. La recuperación restaura el servicio por etapas, a menudo primero a segmentos limpios, con monitorización reforzada porque los atacantes pueden volver. Restaurar desde copias exige confianza en que las copias preceden al compromiso y han sido escaneadas. Cada fase puede volver atrás: la monitorización de recuperación que encuentra una reinfección devuelve el incidente a contención. Los enunciados de examen ponen a prueba la secuencia sin piedad. Evidencia antes del borrado, retirada de la causa antes de la restauración y monitorización tras la restauración son el orden que resiste el escrutinio.

### Comunicación, lecciones y cierre

Los incidentes fallan socialmente antes de fallar técnicamente. Las partes interesadas necesitan información oportuna y honesta: qué se conoce, qué se desconoce, qué servicios están afectados y cuándo llega la próxima actualización. Los deberes legales y regulatorios pueden imponer relojes de notificación para brechas de datos personales, a cargo del asesoramiento jurídico con hechos técnicos de quienes responden. Clientes y personal reciben orientación que previene daño secundario, como advertencias de phishing que suplantan a TI durante el evento. El cierre exige confirmación de erradicación, verificación de recuperación, retención de evidencia para investigación o seguros, y una revisión de lecciones aprendidas que produzca acciones con responsable: correcciones del proceso de parcheo, adiciones de detección, cambios de capacitación y actualizaciones de manuales. La revisión sin culpas no significa sin consecuencias. Significa hechos primero, correcciones de sistema asignadas y mala conducta deliberada tratada por canales apropiados. Las respuestas de examen deben incluir cadencia de comunicación, responsabilidad de notificación y un bucle de lecciones. Las heroicidades técnicas sin control de partes interesadas recrean la confusión que frenó la respuesta.

## Cómo funciona en la práctica

La respuesta al ransomware se registra por fases. El extracto siguiente muestra las dos primeras horas con los deberes de evidencia preservados.

```text
Incident timeline, shared file encryption reports
09:10 Detection: help desk reports locked files and renamed documents on shares
09:18 Analysis: 3 workstations show encryption behaviour, server shares affected
09:25 Declaration: severity 1, incident lead authorised isolation and comms
09:31 Containment: affected hosts isolated, compromised service account disabled
  Evidence preserved: memory notes, file lists, firewall and auth logs forwarded
09:47 Eradication planning: entry point hunt across VPN and email logs underway
  No hosts wiped yet, disk images started for the first infected workstation
10:05 Communication: staff told to avoid shares, executives briefed, next update 11:00
10:40 Recovery preparation: backup from two days earlier verified clean in lab
Lessons review scheduled within 5 working days, actions to be owned and dated
```

La secuencia protegió tanto el servicio como el conocimiento. El aislamiento detuvo la propagación en minutos desde la declaración, mientras la obtención de imágenes y el reenvío de registros preservaron la evidencia del punto de entrada que un borrado apresurado habría borrado. La preparación de recuperación usó una copia anterior verificada, porque la copia más nueva podría contener datos cifrados o comprometidos. La cadencia de comunicación sustituyó el rumor por hechos programados. Para el examen, recorra las fases en orden y rechace las opciones que reconstruyen antes de erradicar, restauran antes de verificar la limpieza de la copia o cierran sin lecciones ni notificaciones. La rapidez importa dentro de la secuencia, no en su lugar.

### Comparación

| Fase | Decisiones tomadas | Evidencia preservada |
| --- | --- | --- |
| Preparación | Roles, manuales, copias y contactos listos | Registros de ejercicios y prueba de restauración probada |
| Detección y análisis | Incidente declarado con gravedad y alcance | Primeras marcas temporales, hosts, cuentas e indicadores |
| Contención | Propagación limitada, negocio protegido cuando es posible | Acciones de aislamiento registradas antes de borrar nada |
| Erradicación | Causa retirada, persistencia y entrada cerradas | Imágenes y registros que muestran verificación de la retirada |
| Recuperación | Servicio restaurado por etapas con monitorización | Prueba de copia limpia y resultados de vigilancia tras la restauración |

El orden es evidencia, después contención, después retirada de la causa y después recuperación por etapas. La comunicación y las lecciones atraviesan todas las fases, con responsabilidad desde el inicio.

## Errores comunes

- Borrar el primer host infectado antes de capturar registros, imágenes o evidencia del punto de entrada.
- Restaurar desde la copia más nueva sin probar que precede al compromiso y está limpia.
- Saltar la declaración para que las decisiones de aislamiento y notificación carezcan de autoridad.
- Permitir que personas ejecutivas o el rumor marquen el ritmo mientras quienes responden improvisan sin fases.
- Cerrar tras la recuperación sin acciones de lecciones que alimenten controles y capacitación.

## Enfoque del examen

- Prepare roles, manuales, comunicaciones fuera de banda y copias probadas antes de los incidentes.
- Declare incidentes con un motivo de gravedad que concede autoridad de contención.
- Contenga la propagación preservando la evidencia, y después erradique la causa y la persistencia.
- Recupere por etapas desde copias limpias verificadas con monitorización reforzada.
- Comunique con cadencia, cumpla los deberes de notificación y ejecute las lecciones aprendidas.

## Resumen

- La preparación decide roles, manuales y deberes de evidencia antes del primer incidente.
- La detección y el análisis convierten alertas en un incidente declarado con gravedad y alcance.
- La contención limita el daño preservando la evidencia necesaria para la erradicación.
- La erradicación retira la causa, y la recuperación restaura el servicio con monitorización reforzada.
- Las lecciones aprendidas cierran el bucle hacia controles, detecciones y capacitación.
