---
id: ghf-l-007
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.7
lang: es
title: Elija un cliente de GitHub según el trabajo que tenga por delante
summary: Seleccione Desktop para las operaciones en repositorios locales y Mobile para revisar, clasificar y recibir notificaciones cuando no
  esté en una estación de trabajo.
origin: ai-draft
sources:
- url: https://docs.github.com/en/desktop/overview/about-github-desktop
  title: About GitHub Desktop
  checked: '2026-12-13'
  expect:
  - GitHub Desktop helps you work with projects hosted on GitHub
  - Use GitHub Desktop to download a GitHub repository to your computer and create a new branch
- url: https://docs.github.com/en/get-started/using-github/github-mobile
  title: GitHub Mobile
  checked: '2026-12-13'
  expect:
  - Triage, collaborate, and manage your work on GitHub from your mobile device
  - Read, review, and collaborate on issues and pull requests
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
Un equipo regional de soporte gestiona cambios en repositorios desde una estación de trabajo protegida de la oficina y clasifica problemas urgentes mientras viaja. El personal ha empezado a editar archivos de producción desde sus teléfonos porque confunde la colaboración móvil con un flujo completo de desarrollo de escritorio. El responsable del servicio necesita una regla clara para elegir entre GitHub Desktop, GitHub Mobile o un navegador sin debilitar los controles de revisión.
:::

## Lo que necesita saber

### GitHub Desktop es un cliente de Git local

GitHub Desktop ofrece una forma gráfica de trabajar con repositorios alojados en GitHub y otros servicios de alojamiento de Git. Permite clonar un repositorio, crear ramas y cambiar de una a otra, mostrar los cambios locales, ayudar a seleccionar las líneas modificadas para una confirmación, y confirmar e insertar cambios. Un desarrollador puede seguir usando un editor o herramientas de línea de comandos junto con él. Desktop está disponible para Windows y macOS, por lo que se adapta a un flujo de trabajo aprobado en una estación de trabajo con esos sistemas.

La distinción importante es el trabajo en repositorios locales. Un clon es una copia completa de los datos del repositorio, incluido el historial de archivos y carpetas. Desktop permite inspeccionar y preparar cambios en esa copia y, luego, enviar confirmaciones a un repositorio remoto. La interfaz muestra las acciones de Git, pero no determina si un cambio es seguro, no satisface una revisión obligatoria ni concede accesos que el usuario no tenga ya. La protección de ramas y los permisos del repositorio siguen rigiendo lo que se puede combinar.

### GitHub Mobile facilita la colaboración remota de alto impacto

GitHub Mobile está disponible para Android e iOS. Admite la clasificación de notificaciones, la revisión de problemas y solicitudes de incorporación de cambios, la colaboración, la edición de archivos en solicitudes de incorporación de cambios, la exploración de repositorios y organizaciones, y la búsqueda de código en un repositorio. También puede servir para tareas de seguridad de la cuenta, como la autenticación de dos factores y la verificación de intentos de inicio de sesión desde dispositivos no reconocidos. Esto resulta útil cuando un administrador necesita responder a una mención, revisar una corrección propuesta o encontrar un archivo mientras no está en una estación de trabajo.

El acceso móvil no significa que todas las tareas de desarrollo deban hacerse desde un teléfono. Un cambio que requiera una compilación, un entorno local de pruebas, una inspección compleja de diferencias o la edición de varios archivos suele gestionarse mejor desde una estación de trabajo con las herramientas habituales del proyecto. Siga las políticas de dispositivos y los requisitos de revisión de la organización. Responder rápidamente en un problema no es lo mismo que aprobar un cambio de código arriesgado sin las pruebas requeridas.

### Elija según la tarea y el entorno

| Necesidad | Cliente adecuado | Motivo |
|---|---|---|
| Clonar un proyecto e inspeccionar las diferencias locales | GitHub Desktop | Muestra visualmente los cambios y el historial de Git local |
| Preparar líneas seleccionadas y crear una confirmación | GitHub Desktop | Expone estas operaciones de Git en un flujo gráfico |
| Clasificar menciones durante una interrupción del servicio | GitHub Mobile | Ofrece notificaciones y acceso a problemas o solicitudes de incorporación de cambios desde un teléfono |
| Revisar una solicitud de incorporación de cambios mientras viaja | GitHub Mobile | Permite leer, revisar y colaborar en solicitudes de incorporación de cambios |
| Ejecutar un conjunto local de pruebas o depurar una compilación | Herramientas de la estación de trabajo, con Desktop si se desea | Un cliente móvil no sustituye el entorno de ejecución local del proyecto |
| Usar un sistema operativo no compatible | Navegador u otro cliente de Git aprobado | GitHub Desktop solo está disponible para Windows y macOS |

El cliente es una elección de flujo de trabajo, no un límite de permisos. La identidad de la cuenta, la visibilidad del repositorio, el rol del equipo, las políticas de la organización y las reglas de las ramas determinan qué acciones están disponibles. Un cliente móvil también puede tener limitaciones del entorno. Por ejemplo, GitHub documenta que GitHub Mobile podría no funcionar con una empresa que requiera acceso por VPN, y que las notificaciones móviles de Enterprise Server pueden retrasarse debido a la actualización en segundo plano. Verifique la vía de acceso admitida por la organización antes de depender del teléfono durante un incidente.

## Cómo funciona en la práctica

Un desarrollador recibe una solicitud para actualizar el tiempo de espera de una comprobación de estado. En una estación de trabajo Windows aprobada, abre GitHub Desktop, clona el repositorio si es necesario y crea una rama de corta duración. Abre el proyecto en el editor aprobado, modifica la configuración, ejecuta el comando de prueba documentado por el proyecto y vuelve a Desktop para inspeccionar las diferencias. Si solo se pretende cambiar una línea, comprueba que no se incluya ningún archivo generado que no guarde relación con el cambio. El desarrollador crea una confirmación con un mensaje útil e inserta la rama. Luego, una solicitud de incorporación de cambios lleva el cambio por las comprobaciones y la revisión requeridas por el equipo.

Durante el mismo periodo de cambios, el responsable del servicio recibe una notificación móvil de que un revisor ha solicitado pruebas. Usa GitHub Mobile para abrir la solicitud de incorporación de cambios, leer el comentario y responder con el resultado de las pruebas. No la combina desde el teléfono solo para quitar la notificación si la política requiere una comprobación de implementación desde la estación de trabajo. La acción móvil mantiene la colaboración en marcha, mientras que el flujo del repositorio sigue siendo responsable de la validación y la autorización.

Ante un problema urgente, un encargado de respuesta puede usar Mobile para localizar el repositorio, inspeccionar un problema relacionado y mencionar al equipo de guardia. Si la solución propuesta es una corrección de documentación de una sola línea y el proyecto permite editar un archivo en una solicitud de incorporación de cambios, Mobile puede bastar para realizar la edición. Si la solución modifica el comportamiento de la aplicación, el encargado debe usar el entorno de desarrollo admitido y completar las pruebas habituales. La frase «puede editar archivos» describe una capacidad, no una excepción recomendada a los controles de cambios.

### Un traspaso práctico

Al transferir una tarea del teléfono a una estación de trabajo, deje un registro duradero. Incluya un enlace al problema o a la solicitud de incorporación de cambios, describa el síntoma observado e indique qué pruebas faltan. No copie secretos ni datos de clientes en un comentario para facilitar la revisión móvil. Use el canal de incidentes aprobado del repositorio para los detalles operativos sensibles. Un traspaso claro evita correcciones duplicadas y permite que otro operador reproduzca el razonamiento.

:::predict Una persona mantenedora lejos de su estación de trabajo debe clasificar una issue ahora y más tarde revisar cambios sin commit en un portátil. ¿Qué cliente sirve para cada tarea?
Usa GitHub Mobile para revisar y derivar la issue. Usa GitHub Desktop en el portátil para inspeccionar cambios del repository local. Una notificación de issue no puede mostrar archivos que nunca salieron del directorio de trabajo.
:::

:::warning Errores frecuentes
- **Tratar un cliente gráfico como una comprobación de seguridad.** Desktop hace visibles los cambios, pero una persona debe inspeccionarlos y seguir los controles de revisión.
- **Suponer que Mobile solo permite ver notificaciones.** También admite la colaboración en problemas y solicitudes de incorporación de cambios, la edición de archivos en solicitudes de incorporación de cambios, la exploración de repositorios y la búsqueda de código.
- **Suponer que Mobile sustituye una estación de trabajo de desarrollo.** Use el entorno habitual del proyecto cuando una tarea requiera compilaciones, pruebas o ediciones extensas.
- **Suponer que la disponibilidad garantiza la compatibilidad de red.** Confirme los requisitos de VPN, versión empresarial y políticas de la organización antes de depender del acceso móvil.
- **Confirmar juntas todas las líneas modificadas.** Revise las diferencias y prepare solo el cambio previsto cuando haya trabajo no relacionado.
:::

:::exam-lens Enfoque del examen
- Relacione Desktop con los flujos de trabajo en repositorios locales y las operaciones visuales de Git.
- Relacione Mobile con las notificaciones, la colaboración en problemas y solicitudes de incorporación de cambios, la exploración y las ediciones de archivos admitidas.
- Distinga las capacidades del cliente de los permisos del repositorio y las políticas de ramas.
- Elija un flujo de trabajo en una estación de trabajo cuando la tarea requiera herramientas locales o una validación sustancial.
:::

## Resumen

- GitHub Desktop facilita el trabajo en repositorios locales mediante un flujo gráfico de Git.
- GitHub Mobile facilita la clasificación y la colaboración desde Android e iOS.
- Ninguno de los dos clientes anula los permisos, las revisiones obligatorias ni la protección de ramas.
- Seleccione el cliente según la tarea, la política de dispositivos y la validación requerida.
