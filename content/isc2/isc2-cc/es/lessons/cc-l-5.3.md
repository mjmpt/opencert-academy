---
id: cc-l-5.3
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-5.3
lang: es
title: 'Respuesta a incidentes: preparación, detección, contención, recuperación y lecciones aprendidas'
summary: Qué es un incidente de seguridad, el ciclo de vida de la respuesta a incidentes desde la preparación hasta la detección y el análisis, la contención, la erradicación y la recuperación, y la revisión posterior, además de los roles, la comunicación y el manejo de evidencias que hacen que funcione.
sources:
- url: https://csrc.nist.gov/glossary/term/incident
  title: Incident (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - incident
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)
  checked: 2026-11-24
  expect:
  - incident response
---

:::brief Una alerta de ransomware activa una respuesta coordinada
A las 08:40 de un martes, la mesa de ayuda de una corredora de seguros regional recibe tres llamadas: las carpetas compartidas muestran archivos con una extensión extraña y un archivo de texto que exige un pago. A las 09:30 ya están afectados más departamentos. Nadie sabe quién está al mando, alguien apaga un servidor de archivos (perdiendo la evidencia en memoria), y el CEO se entera por un cliente. Tras la recuperación, la junta pide al responsable de seguridad que monte una capacidad real de respuesta a incidentes.
:::

## Seguir preparación, detección, contención, recuperación y lecciones aprendidas

### Eventos e incidentes

- Un **evento** es cualquier suceso observable en un sistema o una red, como un inicio de sesión, un cambio de archivo o un bloqueo del cortafuegos. La mayoría son normales.
- Un **evento adverso** tiene una consecuencia negativa, como la caída de un sistema o la ejecución de malware.
- Un **incidente de seguridad** es un suceso que real o potencialmente pone en riesgo la confidencialidad, la integridad o la disponibilidad de la información o de los sistemas, o que incumple las políticas de seguridad. El ransomware, una fuga de datos y un inicio de sesión administrativo no autorizado son incidentes.
- Una **brecha** es un incidente en el que se confirma que los datos fueron accedidos o divulgados sin autorización. Las brechas suelen activar obligaciones legales de notificación.

### Por qué un plan

Los incidentes son estresantes y rápidos. Sin un plan, las personas toman decisiones que destruyen evidencia, extienden el daño o retrasan la recuperación. Un **plan de respuesta a incidentes (IRP)** define de antemano los roles, los procedimientos y la comunicación.

### El ciclo de vida de la respuesta a incidentes

La guía de NIST (SP 800-61) vincula ahora la respuesta a incidentes con las funciones del Marco de Ciberseguridad, pero las fases clásicas siguen siendo la forma más clara de aprenderla:

1. **Preparación**: políticas, el plan de respuesta, un equipo capacitado, listas de contactos, herramientas (EDR, SIEM, kits forenses), guías de actuación (*playbooks*) para los incidentes comunes, copias de seguridad y ejercicios. La preparación también incluye reducir el riesgo para que ocurran menos incidentes.
2. **Detección y análisis**: identificar señales de un incidente a partir de alertas, registros, usuarios o terceros. Determinar si es un incidente real, su alcance, los sistemas afectados y su severidad. **Priorizar** según el impacto en el negocio. Registrar todo con las horas.
3. **Contención**: detener la propagación del daño. La contención **a corto plazo** aísla rápidamente los sistemas afectados (desconectarlos de la red, deshabilitar cuentas, bloquear direcciones). La contención **a largo plazo** aplica soluciones temporales mientras se prepara una reconstrucción limpia. Las decisiones de contención equilibran detener el daño con preservar la evidencia.
4. **Erradicación**: eliminar la causa: malware, cuentas del atacante, puertas traseras, vulnerabilidades explotadas.
5. **Recuperación**: restaurar los sistemas desde copias limpias o reconstrucciones, parchear, vigilar de cerca las señales de regreso y volver a la operación normal por etapas.
6. **Actividad posterior al incidente (lecciones aprendidas)**: en los días siguientes, revisar qué pasó, qué funcionó y qué no, y actualizar los controles, los planes y la capacitación. Conservar el informe final.

En la práctica, las fases se superponen: la contención, la erradicación y la recuperación suelen repetirse en bucle.

### Roles

- **Equipo de respuesta a incidentes (CSIRT/CIRT)**: personal de seguridad que dirige la respuesta técnica.
- **Responsable o gestor del incidente**: coordina, toma decisiones y da seguimiento a las acciones.
- **Operaciones de TI**: aíslan, restauran y reconstruyen los sistemas.
- **Dirección**: aprueba las decisiones mayores, como apagar un servicio.
- **Legal y cumplimiento**: obligaciones de notificación, evidencias, contratos, cuerpos policiales.
- **Comunicación / relaciones públicas** y **RR. HH.**: mensajes internos y externos; temas del personal.
- **Socios externos**: especialistas forenses, la aseguradora cibernética, la policía, el proveedor de internet.

### Comunicación

El plan define quién informa a quién, cuándo y cómo. Use canales **fuera de banda** (teléfonos, un chat separado) si el correo o la red pueden estar comprometidos. Las obligaciones legales pueden exigir notificar a los reguladores y a las personas afectadas en plazos determinados. La información que sale del equipo se comparte solo según la necesidad de conocer.

### Manejo de evidencias

Si el incidente puede terminar en acciones legales, reclamaciones de seguro o sanciones disciplinarias, maneja las evidencias con cuidado:

- Capture primero los **datos volátiles** (memoria, procesos en ejecución, conexiones de red) antes de apagar, si es seguro hacerlo.
- Haga **copias forenses** (imágenes) y verifíquelas con hashes.
- Lleve un registro de **cadena de custodia**: quién recogió cada elemento, cuándo, dónde se guardó y quién lo accedió.

### Guías de actuación (playbooks)

Los **playbooks** dan acciones paso a paso para los tipos de incidente comunes: ransomware, phishing con robo de credenciales, laptop perdida, fuga de datos, DDoS. Hacen que la primera hora sea más rápida y más consistente.

### Severidad y escalamiento

No todo incidente requiere a todo el equipo a las 3 a. m. Una **escala de severidad** ajusta la respuesta al impacto:

- **Crítica**: se detienen las operaciones del negocio, se exponen datos sensibles o se propaga malware. Equipo completo; ejecutivos informados en menos de una hora.
- **Alta**: sistemas importantes afectados o datos en riesgo. Gestor del incidente y líderes técnicos.
- **Media**: impacto limitado, contenido en unos pocos usuarios o sistemas. Atendido en horario laboral por el SOC.
- **Baja**: incumplimientos menores de la política o ataques fallidos. Registrados y revisados.

Las reglas de escalamiento indican cuándo un incidente sube de nivel, por ejemplo cuando un segundo departamento resulta afectado o cuando se confirma que hay datos personales involucrados.

### Aprender de los casi incidentes

Los eventos que casi se convierten en incidentes, como un correo de phishing que un usuario estuvo a punto de abrir, también merecen una revisión breve. Muestran debilidades sin el costo de un daño real.

```oca-lab
{
  "id": "cc-l-5-3-ir-triage",
  "type": "branch",
  "title": "Clasificar un compromiso activo en un endpoint",
  "prompt": "Una alerta informa tráfico saliente sospechoso y cifrado rápido de archivos en un equipo de finanzas. Elija los pasos de respuesta.",
  "trademark": "Simulación en navegador alineada con el esquema oficial del examen ISC2 Certified in Cybersecurity (CC). ISC2 y Certified in Cybersecurity son marcas comerciales de ISC2, Inc. OpenCert Academy no está afiliada a ISC2.",
  "start": "contain",
  "nodes": {
    "contain": {
      "prompt": "El cifrado podría extenderse a unidades de red compartidas. ¿Qué hace primero el equipo de respuesta?",
      "choices": [
        {
          "label": "Aislar la estación de la red manteniéndola encendida para preservar evidencia volátil si está autorizado",
          "next": "lessons",
          "verdict": "best",
          "outcome": "Se detiene la propagación lateral conservando artefactos forenses",
          "explain": "La contención limita daños sin destruir pruebas necesarias para hallar la causa raíz."
        },
        {
          "label": "Formatear el disco de inmediato y devolver el portátil al usuario",
          "verdict": "avoid",
          "outcome": "Se pierde la evidencia forense y el vector inicial sigue abierto",
          "explain": "Borrar prematuramente impide averiguar cómo entró el atacante y qué más está afectado."
        }
      ]
    },
    "lessons": {
      "prompt": "Tras erradicar la amenaza y recuperar desde copias limpias, ¿qué completa el ciclo del incidente?",
      "choices": [
        {
          "label": "Realizar una revisión de lecciones aprendidas sin culpa y actualizar controles y guías",
          "verdict": "best",
          "outcome": "El equipo cierra causas raíz y mejora la respuesta futura",
          "explain": "La revisión posterior convierte los hallazgos en controles preventivos y detectivos más sólidos."
        },
        {
          "label": "Omitir la revisión porque los sistemas ya están en línea",
          "verdict": "avoid",
          "outcome": "La misma debilidad puede provocar otro incidente similar",
          "explain": "Las lecciones aprendidas son esenciales para la mejora continua."
        }
      ]
    }
  }
}
```

## Contener la propagación sin destruir evidencia forense volátil

La nueva configuración del responsable de seguridad:

```text
Plan de respuesta aprobado por el CEO; gestor del incidente de guardia 24/7 (turnos)
Niveles de severidad: 1 (crítico, negocio detenido) a 4 (bajo)
Playbook: ransomware
  Detección: alerta de EDR o reporte de un usuario -> triaje del SOC en 15 min
  Contención: aislar los endpoints afectados mediante EDR (no apagar);
              deshabilitar las cuentas comprometidas; bloquear las direcciones C2 conocidas
  Evidencia: captura de memoria de 2 equipos; imágenes de disco; formulario de cadena de custodia
  Notificar: gestor del incidente -> CEO, legal, línea de la aseguradora en menos de 1 h
  Erradicar: eliminar el malware, restablecer credenciales, parchear el punto de entrada
  Recuperar: restaurar desde copias inmutables; vigilar 14 días
  Lecciones aprendidas: reunión dentro de 5 días hábiles; informe a la junta
Ejercicios: ejercicio de mesa cada trimestre; un simulacro técnico al año
Fuera de banda: árbol telefónico y un espacio de mensajería separado
```

### El siguiente incidente

Seis meses después, el EDR detecta comportamiento de ransomware en una PC a las 14:05. El SOC la aísla a distancia a las 14:12, se captura la memoria, y el gestor del incidente informa a la dirección antes de las 14:40. El punto de entrada fue un adjunto de phishing; se restablece la contraseña del usuario y se mejora la regla del filtro de correo. Solo se reconstruye una PC, y el informe de lecciones aprendidas agrega un nuevo tipo de adjunto a la lista de bloqueo.

:::predict Una estación muestra cifrado activo de ransomware. ¿Debe borrarse y reinstalarse el disco como primer paso?
No. Primero conviene aislar el equipo para frenar la propagación y preservar evidencia antes de erradicar y recuperar.
:::

:::warning No formatear un equipo infectado antes de preservar pruebas
- **Apagar los sistemas primero** y perder la evidencia volátil, cuando bastaba con aislarlos.
- **No tener un gestor de incidentes claro**, así que las decisiones se estancan.
- **Restaurar desde copias de seguridad que también están infectadas.**
- **Saltarse las lecciones aprendidas** una vez que los sistemas vuelven a funcionar.
- **Usar el correo comprometido** para coordinar la respuesta.
:::

:::exam-lens Secuenciar correctamente la respuesta bajo presión de tiempo
- Distinguir eventos, incidentes y brechas.
- Ordenar las fases de la respuesta a incidentes y saber qué hace cada una.
- Describir las opciones de contención y el manejo de evidencias, incluida la cadena de custodia.
- Identificar los roles de la respuesta a incidentes y las necesidades de comunicación.

Puntos clave:

- Un incidente amenaza la CIA o incumple la política; una brecha confirma el acceso no autorizado a datos.
- Fases: preparación, detección y análisis, contención, erradicación, recuperación, lecciones aprendidas.
- Contén rápido sin perder la evidencia.
- Los roles, las rutas de comunicación y los playbooks se definen antes de que ocurran los incidentes.
- Las lecciones aprendidas convierten cada incidente en mejores controles.
:::
