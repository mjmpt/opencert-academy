---
id: ghc-l-3.1
exam: github-copilot
lang: es
title: Gestión de datos, flujo e intercambio en los planes de Copilot
summary: Sigue cómo GitHub Copilot transmite, almacena y conserva las instrucciones, el contexto del código y el historial de sesiones en los planes Individual, Business y Enterprise.
---

## Escenario

Durante una revisión de protección de datos en un proveedor de atención sanitaria europeo, el responsable de protección de datos plantea tres preguntas antes de aprobar GitHub Copilot Business: ¿GitHub conserva fragmentos de código fuente propietario enviados desde VS Code para entrenar futuros modelos fundacionales?, ¿por qué los hilos de chat en GitHub.com siguen visibles durante varios días mientras que las sugerencias del IDE no?, y ¿dónde almacena Copilot CLI los registros de sesiones locales en los portátiles de los desarrolladores? Necesitas un mapa claro del flujo de datos y su conservación en los distintos planes y superficies.

## Lo que debes saber

### Cómo se mueven y se comparten los datos entre las superficies de Copilot

Cada interacción con Copilot comienza con una transmisión cifrada mediante **HTTPS** desde el cliente (extensión del IDE, Copilot CLI, aplicación Copilot, GitHub.com o GitHub Mobile) a los servicios de Copilot gestionados por GitHub y a los endpoints de LLM alojados. Lo que sucede después con las instrucciones, los fragmentos de código y las sugerencias depende de dos factores: **el plan de Copilot** que tengas y **la superficie** que utilices.

- **Sugerencias de código insertadas en línea en el IDE**: En Copilot Business y Copilot Enterprise (y cuando los suscriptores de Individual desactivan el intercambio de datos de telemetría y entrenamiento), las instrucciones y el contexto del código utilizados para generar sugerencias de código en línea se **descartan inmediatamente** cuando se devuelve la sugerencia. **Nunca se utilizan para entrenar los modelos fundacionales de GitHub**.
- **Copilot Chat del IDE y Copilot CLI (Business y Enterprise)**: De forma predeterminada, en Copilot Business y Copilot Enterprise, GitHub **no conserva** las instrucciones ni las respuestas en sus servidores una vez entregada la respuesta.
- **Copilot en GitHub.com y GitHub Mobile**: Como las conversaciones de chat web y móvil persisten entre dispositivos y sesiones, GitHub conserva las instrucciones y sugerencias durante **un máximo de 28 días** de forma predeterminada en Copilot Business y Copilot Enterprise (sujeto a las políticas de la empresa y del centro de confianza).
- **Planes Individual (Free, Student, Pro, Pro+, Max)**: Los suscriptores de Individual pueden desactivar, en la configuración personal de GitHub Copilot, el intercambio con GitHub de instrucciones y fragmentos para mejorar los modelos. Cuando un usuario Individual se incorpora a una organización de Copilot Business o Copilot Enterprise, su suscripción individual se cancela y las protecciones de gestión de datos de la organización se aplican automáticamente a su licencia.

### Almacenamiento de sesiones local y en la nube

Los flujos de trabajo modernos de Copilot registran **datos de sesión** (instrucciones, respuestas, llamadas a herramientas y diferencias de archivos) para que los desarrolladores puedan reanudar, bifurcar, rebobinar o inspeccionar el trabajo entre tareas:

- **Sesiones locales de CLI y de la aplicación Copilot**: Copilot CLI y la aplicación GitHub Copilot escriben registros completos de sesiones locales en `~/.copilot/session-state/`, junto con un almacén SQLite local de sesiones que permite consultar el historial de sesiones y usar `/chronicle`. Las extensiones de chat del IDE guardan el historial de conversaciones localmente mediante el almacenamiento del espacio de trabajo específico del editor. De forma predeterminada, las sesiones locales de CLI y de la aplicación pueden sincronizarse con la cuenta de GitHub para dar continuidad personal; la sincronización no comparte las sesiones con otros usuarios.
- **Sesiones en la nube en GitHub Actions**: Las sesiones en la nube iniciadas mediante la asignación de una incidencia o las menciones de `@Copilot` en PR se ejecutan en un **entorno efímero** alojado por GitHub. Al terminar la tarea, se destruye el entorno de ejecución, mientras que el registro de la sesión permanece visible en GitHub.com para los usuarios que tengan acceso al repositorio.
- **Sesiones en la nube en entornos aislados**: Las sesiones interactivas en entornos aislados en la nube se ejecutan en un entorno aislado alojado por GitHub, que conserva una instantánea del estado cuando se detiene para que puedas reanudar el trabajo con los archivos intactos. De forma predeterminada, las sesiones en entornos aislados en la nube no se comparten.

### Telemetría y señales de participación del usuario

Independientemente de la conservación de instrucciones y código, Copilot recopila datos operativos de telemetría limitados (si se aceptó, editó o descartó una sugerencia, métricas de latencia y diagnósticos de errores) para medir la fiabilidad y la adopción. Los propietarios de la organización controlan si los usuarios ven las solicitudes **Opt in to user feedback collection** en Copilot Business y Enterprise.

| Plan / superficie | Conservación de instrucciones y sugerencias (predeterminada) | ¿Se utiliza para entrenar modelos fundacionales? | Modelo de persistencia de sesiones |
| --- | --- | --- | --- |
| Business / Enterprise: sugerencias insertadas en línea en el IDE | Se descartan inmediatamente después de la respuesta | No | Ninguna en el servidor; efímeras en memoria |
| Business / Enterprise: Chat del IDE y CLI local | GitHub no las conserva de forma predeterminada | No | Almacenamiento local (`~/.copilot/session-state/` para CLI y la aplicación) |
| Business / Enterprise: GitHub.com y Mobile | Se conservan hasta `28` días de forma predeterminada | No | Historial de sesiones en la nube o instantánea del entorno aislado |
| Agente en la nube en GitHub Actions | El registro de la sesión se conserva en la vista de PR/sesión del repositorio | No | El ejecutor efímero se destruye al finalizar la ejecución; se comparte con quienes tienen acceso de lectura al repositorio |
| Individual (Free / Pro / Pro+ / Max) | Sujeta a la configuración de privacidad personal | Configurable mediante la opción personal de exclusión | IDE/CLI local y configuración de la cuenta personal |

## Cómo funciona en la práctica

Antes del despliegue, verifica y configura las medidas de protección para el intercambio de datos y el almacenamiento de sesiones, tanto en la configuración de la organización como en las estaciones de trabajo de los desarrolladores.

Primero, verifica los controles de datos de la organización en GitHub.com:

1. Abre **Enterprise > AI controls** u **Organization Settings > Copilot > Policies**.
2. Confirma que todos los desarrolladores utilicen licencias asignadas mediante **Copilot Business** o **Copilot Enterprise** (y bloquea los endpoints personales de Copilot en el proxy/firewall corporativo si la política prohíbe el uso de cuentas personales en portátiles administrados).
3. Mantén desactivada la opción **Opt in to user feedback collection** si las normas de cumplimiento prohíben enviar muestras explícitas de conversaciones con valoraciones positivas o negativas, y mantén desactivada la opción **Editor preview features** en los equipos regulados.

En segundo lugar, inspecciona el almacenamiento de sesiones locales y la configuración de CLI en una estación de trabajo de desarrollo Linux o macOS:

```sh
# Inspect local Copilot CLI session-state directory and permissions
ls -la ~/.copilot/session-state/

# Verify which Copilot CLI configuration keys are set
copilot config
```

En tercer lugar, comprueba la separación de endpoints en las redes corporativas. Como Copilot separa los endpoints según la SKU, los administradores de red pueden consultar la referencia de permitidos de Copilot y asegurarse de que los firewalls corporativos enruten el tráfico solo para licencias regidas por las políticas de la empresa, en lugar de cuentas personales.

## Errores frecuentes

- **Suponer que las sugerencias insertadas en línea en el IDE se guardan durante 28 días**: Las sugerencias en línea se descartan después de devolverse; el periodo de conservación predeterminado de 28 días se aplica al historial de chat de Copilot en GitHub.com y GitHub Mobile con Business/Enterprise.
- **Suponer que los archivos locales de `~/.copilot/session-state/` aparecen en el registro de auditoría de la empresa**: Los archivos de sesión locales de CLI e IDE permanecen en la estación de trabajo del desarrollador (o en el almacenamiento personal sincronizado) y no aparecen en el registro de auditoría de la empresa.
- **Permitir que los desarrolladores trabajen con cuentas personales de Copilot Free/Pro en repositorios de la empresa**: Las cuentas personales no heredan las garantías corporativas de ausencia de entrenamiento, las exclusiones de contenido ni los bloqueos de políticas, a menos que se sustituyan por licencias Business o Enterprise.
- **Confundir las sesiones en entornos aislados en la nube con las sesiones de GitHub Actions**: De forma predeterminada, las sesiones en la nube basadas en Actions se comparten con los colaboradores del repositorio, mientras que las sesiones en entornos aislados en la nube no se comparten.
- **Suponer que al activar las funciones en vista previa se mantienen los mismos SLA que en GA**: Las funciones en vista previa pueden tener condiciones o comportamientos distintos; evalúalas antes de habilitarlas en toda la organización.

## Enfoque del examen

- Compara la conservación de datos entre superficies en **Copilot Business** y **Copilot Enterprise**: las sugerencias del IDE se descartan inmediatamente, el Chat del IDE y CLI no se conservan de forma predeterminada, y GitHub.com y Mobile se conservan hasta **28 días** de forma predeterminada.
- Recuerda que las instrucciones y los fragmentos de código de Business y Enterprise **no** se utilizan para entrenar los modelos fundacionales de GitHub, y que los suscriptores de Individual controlan el intercambio mediante la opción personal de exclusión.
- Distingue dónde se almacenan los datos de sesión (`~/.copilot/session-state/` localmente, ejecutores efímeros de Actions o entornos aislados en la nube que se pueden reanudar).
- Comprende por qué la gobernanza corporativa combina licencias Business/Enterprise con controles de red y firewall para bloquear los planes personales de Copilot no administrados.

## Resumen

- Todo el tráfico de Copilot viaja mediante HTTPS, mientras que las reglas de conservación y entrenamiento dependen del nivel del plan y de la superficie.
- En Business y Enterprise, las sugerencias del IDE se descartan inmediatamente, el chat del IDE/CLI no se conserva en GitHub de forma predeterminada y el chat web/móvil se conserva hasta 28 días de forma predeterminada, sin utilizarse para entrenar modelos fundacionales.
- Las sesiones locales de CLI y de la aplicación guardan registros en `~/.copilot/session-state/`, mientras que las sesiones en la nube se ejecutan en entornos efímeros de Actions o en entornos aislados que se pueden reanudar.
- Pasar a los desarrolladores de licencias Individual a licencias Business/Enterprise garantiza la aplicación uniforme de las políticas de privacidad corporativas.
