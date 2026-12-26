---
id: ghf-l-033
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.3
lang: es
title: Seguir a las personas y organizaciones detrás de los proyectos
summary: Identifique cómo seguir a usuarios y organizaciones de GitHub muestra actividad pública y puede facilitar el descubrimiento continuo
  de proyectos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/exploring-projects-on-github/following-people
  title: Following people
  checked: '2026-12-13'
  expect:
  - receive notifications about their activity
  - public activity on your personal dashboard
- url: https://docs.github.com/en/get-started/exploring-projects-on-github/following-organizations
  title: Following organizations
  checked: '2026-12-13'
  expect:
  - public activity on your personal dashboard
  - currently in public preview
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
Un equipo municipal de TI depende de un conjunto de herramientas de accesibilidad de código abierto y de un proyecto de registro nativo de la nube. El personal necesita una forma sencilla de conocer la actividad pública de los proyectos de responsables de mantenimiento y organizaciones de confianza. El equipo también quiere evitar confundir un flujo de actualizaciones con un canal formal de alertas de soporte o seguridad.
:::

## Lo que necesita saber

### Qué hace la opción de seguir
Seguir a una persona en GitHub permite que un usuario reciba notificaciones sobre la actividad de esa persona y descubra proyectos en sus comunidades. GitHub documenta que la actividad pública de los usuarios seguidos aparece en el panel personal de quien los sigue. Si alguien a quien sigue marca con una estrella un repositorio público, GitHub podría recomendar ese repositorio a quien lo sigue. Por lo tanto, seguir es una función para descubrir y mantenerse al tanto, no una forma de acceder a trabajos privados ni de recibir todos los eventos de todos los repositorios.

Seguir a una organización puede mostrar su actividad pública en el panel de quien la sigue. La documentación de GitHub describe actividades como nuevas conversaciones, patrocinios y repositorios. La documentación indica que la función para seguir organizaciones está en versión preliminar pública, lo que significa que su disponibilidad o comportamiento podrían cambiar. Los equipos deberían confirmar cómo funciona la interfaz actual antes de redactar un procedimiento destinado a perdurar.

La relación de seguimiento es personal para el usuario que inició sesión. No suscribe a toda una empresa, no cambia los permisos del repositorio ni crea una relación administrativa. Tampoco hace que la persona seguida sea responsable de una solicitud. Si el equipo necesita una notificación confiable para un evento concreto de un repositorio, use la configuración de notificaciones del repositorio o el proceso de supervisión aprobado por la organización.

### Seguir como señal para descubrir proyectos
Seguir a determinados responsables de mantenimiento puede ayudar a los estudiantes a ver los proyectos y comunidades que comentan o en los que contribuyen. Seguir a una organización puede ofrecer una vista de sus repositorios públicos y de la actividad de su comunidad. Más adelante, el usuario puede dejar de seguir una cuenta si la actividad ya no le resulta útil. Una lista de cuentas seguidas que sea fácil de gestionar debería reflejar intereses de aprendizaje u operativos específicos, en vez de incluir todas las cuentas que se encuentren.

Los flujos de actividad son selectivos y contextuales. Un panel puede ayudar a un usuario a detectar actualizaciones públicas pertinentes, pero no debe tratarse como un registro de auditoría completo. Antes de actuar a partir de una actualización, los usuarios deberían visitar el repositorio o el perfil para obtener contexto. Marcar con una estrella, seguir o recibir una recomendación no equivale a una revisión de seguridad. Un proyecto puede estar activo y aun así no cumplir los requisitos de licencia, soporte o riesgo de la organización.

### Selección personal y uso organizacional
Un miembro del personal puede mantener una lista personal de cuentas seguidas para aprender. Un equipo de plataforma puede compartir una lista escrita de las organizaciones de origen que quiere supervisar, pero el flujo personal de cada miembro sigue siendo una experiencia separada. Para garantizar la continuidad, registre los proyectos importantes en un inventario de dependencias propiedad del equipo y defina quién revisa las versiones y los avisos de seguridad. Ese inventario es más duradero que depender del panel de un solo empleado.

Seguir también es diferente de marcar con una estrella. Seguir a una persona o una organización muestra la actividad de esa cuenta. Marcar con una estrella un repositorio o tema lo guarda y puede ayudar a descubrir trabajos relacionados. Los usuarios pueden combinar ambas acciones: seguir a responsables de mantenimiento para ver su actividad y marcar con estrellas los repositorios que planean volver a consultar. Cada acción facilita el descubrimiento; ninguna sustituye las suscripciones a incidencias, un proceso de gestión de vulnerabilidades ni la aprobación interna.

## Cómo funciona en la práctica

El responsable del equipo identifica dos cuentas de responsables de mantenimiento y una organización relacionadas con el software que utiliza. Cada ingeniero revisa los perfiles y confirma que sean las cuentas correctas. En la página del perfil, el ingeniero selecciona Seguir. Para la organización, el ingeniero abre su página y usa el control Seguir si la función está disponible para su cuenta.

Luego, el equipo distingue el flujo personal de los controles operativos. Un ingeniero marca con una estrella el repositorio del conjunto de herramientas como recordatorio para evaluarlo durante la próxima revisión de la plataforma. La persona responsable de las dependencias se suscribe a las notificaciones pertinentes del repositorio mediante sus controles de notificación. Un proceso interno independiente revisa los avisos de seguridad del proveedor y valida las nuevas versiones antes de implementarlas.

Una breve nota de revisión puede registrar el propósito sin convertir la acción de seguir en una política:

```text
Account: upstream-tooling
Follow reason: observe public project announcements
Repository to assess: accessibility-toolkit
Operational owner: Web Platform
Release review: dependency update process
Security monitoring: approved advisory workflow
```

Cuando el panel muestra un repositorio o una conversación nuevos, el ingeniero abre la página original y comprueba la fecha, el autor y la pertinencia. Si el elemento trata sobre una función planificada, el ingeniero puede leer la conversación y decidir si participa. Si parece tratar sobre una vulnerabilidad, el ingeniero la verifica mediante los avisos oficiales o la información de versiones del proyecto y el proceso de seguridad de la organización. El flujo sirve como aviso para investigar, no como evidencia definitiva.

## Comparación

| Función | Qué muestra o guarda | Uso habitual |
|---|---|---|
| Seguir a una persona | Actividad pública y descubrimiento de proyectos relacionados | Mantenerse al tanto del trabajo público de un responsable de mantenimiento |
| Seguir a una organización | Actividad pública de la organización en un panel personal | Detectar repositorios y actividad de la comunidad |
| Marcar un repositorio con una estrella | Repositorio o tema guardado | Volver a consultar trabajos y descubrir proyectos relacionados |
| Notificaciones del repositorio | Eventos de repositorios seleccionados | Seguir el trabajo pertinente a un proyecto específico |
| Inventario interno de dependencias | Registro propiedad del equipo y responsables de revisión | Gestionar decisiones operativas y de seguridad |

:::predict Evidencia: una persona ingeniera sigue a quien mantiene el kit de accesibilidad y ve una publicación pública en su dashboard, mientras el equipo necesita una alerta fiable para un release de seguridad del repository. ¿Qué demuestra el feed y dónde debe definir el equipo la alerta?
Respuesta: el feed ofrece conocimiento selectivo de actividad pública, no un registro completo de eventos ni una alerta de seguridad formal. Usa los ajustes de notificación del repository o el proceso de monitorización aprobado y registra el proyecto en el inventario de dependencias del equipo.
:::

```oca-lab
{
  "id": "ghf-l-033-follow-vs-monitor",
  "type": "branch",
  "title": "Usar descubrimiento personal sin perder alertas operativas",
  "prompt": "Usa la evidencia sintética de dashboard y release para distinguir conocimiento de monitorización fiable.",
  "start": "dashboard-signal",
  "nodes": {
    "dashboard-signal": {
      "prompt": "Una persona del equipo sigue a quien mantiene un kit de accesibilidad y ve una actividad pública en su dashboard. El equipo pregunta si eso prueba que notará cada release de seguridad. ¿Cuál es la interpretación correcta?",
      "choices": [
        {
          "label": "Trata el elemento del dashboard como prueba de que la empresa está suscrita a todos los eventos de seguridad del proyecto.",
          "verdict": "avoid",
          "outcome": "El equipo confunde un feed personal con un control de monitorización de toda la organización.",
          "explain": "La relación de seguimiento pertenece a la persona que inició sesión y no es un flujo completo de eventos."
        },
        {
          "label": "Trátalo como conocimiento personal selectivo, abre el repository para obtener contexto y no uses el feed como auditoría o canal de alertas completo.",
          "verdict": "best",
          "outcome": "El equipo usa el dashboard para descubrir actividad sin exagerar lo que puede esperar operativamente.",
          "explain": "Seguir puede mostrar actividad pública, pero no entrega todos los eventos de cada repository.",
          "next": "reliable-alert"
        }
      ]
    },
    "reliable-alert": {
      "prompt": "La dependencia es importante para el negocio y el equipo debe revisar los releases de seguridad aunque la persona del equipo esté ausente. ¿Qué debe establecer?",
      "choices": [
        {
          "label": "Añade el proyecto al inventario de dependencias del equipo, nombra una persona revisora de releases y usa notificaciones del repository o el proceso de monitorización aprobado para los eventos necesarios.",
          "verdict": "best",
          "outcome": "La responsabilidad y las alertas sobreviven a los cambios en el dashboard de una sola persona.",
          "explain": "El inventario y el proceso aprobado aportan continuidad más allá de la selección personal."
        },
        {
          "label": "Pide a quien mantiene el proyecto que publique cada actualización de seguridad y usa como único registro el dashboard de la persona seguida.",
          "verdict": "avoid",
          "outcome": "El equipo depende de un feed personal y selectivo y de una obligación no acordada para quien mantiene el proyecto.",
          "explain": "Seguir no crea un compromiso de servicio ni garantiza notificaciones completas."
        }
      ]
    }
  }
}
```

:::warning Errores frecuentes
- **Tratar un flujo personal como una suscripción de la empresa.** La relación de seguimiento de cada usuario es personal; documente por separado la responsabilidad del equipo.
- **Suponer que aparecen todos los eventos del proyecto.** Use notificaciones del repositorio y supervisión formal para las señales necesarias.
- **Tratar las recomendaciones como avales.** Evalúe por separado la licencia, la seguridad, el mantenimiento y la idoneidad.
- **Confundir seguir con marcar con una estrella.** Seguir se refiere a la actividad de una cuenta; las estrellas guardan repositorios o temas.
- **Depender de una función preliminar como si fuera un control fijo.** Consulte la documentación actual porque el comportamiento de la versión preliminar podría cambiar.
:::

:::exam-lens Enfoque del examen
- Explique qué permite hacer seguir a personas en relación con la actividad pública y el descubrimiento de proyectos.
- Identifique la actividad de organizaciones que puede aparecer en un panel personal.
- Distinga entre seguir a usuarios y organizaciones y marcar repositorios con estrellas.
- Reconozca que seguir no concede acceso ni sustituye las notificaciones del repositorio y la supervisión formal.

### Gestión de señales y atención
Una lista útil de cuentas seguidas es selectiva. Si un ingeniero sigue a decenas de cuentas sin un interés claro, se vuelve más difícil revisar la actividad del panel. El equipo puede eliminar periódicamente las cuentas que ya no se relacionen con sus objetivos de aprendizaje o sus dependencias mantenidas. Esta es una selección personal, no una revisión de acceso: dejar de seguir no elimina permisos del repositorio, revoca tokens ni modifica la pertenencia a una organización.

Para mantener la continuidad operativa, anote el proyecto de origen específico y el rol del equipo responsable de revisar los cambios. El flujo de actividad de la cuenta puede ayudar a esa persona a detectar un anuncio, pero otra persona debería poder continuar el trabajo a partir del inventario de dependencias y del proceso de supervisión establecido. Esta distribución facilita el descubrimiento y mantiene las obligaciones de respuesta necesarias en sistemas que el equipo controla.
:::

## Resumen

- Seguir a personas muestra su actividad pública y puede revelar proyectos de sus comunidades.
- Seguir a organizaciones puede mostrar su actividad pública en un panel personal.
- Las estrellas guardan repositorios y temas para descubrirlos más adelante.
- Las listas de cuentas seguidas son herramientas personales para descubrir contenido, no canales completos de auditoría ni de alertas de seguridad.
- Los equipos deberían mantener la responsabilidad operativa y las notificaciones necesarias en procesos duraderos.
