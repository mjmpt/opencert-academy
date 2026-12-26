---
id: ghactions-l-029
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-4
lang: es
title: Grupos de ejecutores como límite de acceso
summary: Limite los grupos de ejecutores a los repositorios aprobados y use el estado y los registros de los ejecutores para aislar problemas
  de programación, conectividad y servicio.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/manage-access
  title: Managing access to self-hosted runners using groups
  checked: '2026-12-13'
  expect:
  - You can use policies to limit access to self-hosted runners
  - Assign a policy for repository access
- url: https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/monitor-and-troubleshoot
  title: Monitoring and troubleshooting self-hosted runners
  checked: '2026-12-13'
  expect:
  - 'Idle: The runner is connected to GitHub and is ready to execute jobs'
  - 'Offline: The runner is not connected to GitHub'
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
Una empresa de software médico mantiene un conjunto de ejecutores autohospedados que puede acceder a una red de pruebas con registros sintéticos de pacientes. El flujo de trabajo de un repositorio nuevo permanece en cola, mientras un desarrollador solicita agregar todos los repositorios al grupo por conveniencia. El equipo de la plataforma debe conceder únicamente el acceso necesario y, después, distinguir una denegación de política de un ejecutor no disponible.
:::

## Lo que necesita saber

### Los grupos combinan máquinas con políticas

Un ejecutor autohospedado es una máquina registrada en GitHub Actions. Un grupo de ejecutores establece un límite administrativo alrededor de los ejecutores registrados y define qué repositorios y, en algunas configuraciones, qué flujos de trabajo pueden usarlos. Un grupo no instala ni repara la aplicación del ejecutor. Tampoco concede a un flujo de trabajo permiso para acceder a secretos arbitrarios del repositorio. Trate el límite de ejecución del ejecutor y los permisos del token del flujo de trabajo como controles independientes.

Las organizaciones tienen un grupo de ejecutores predeterminado. Un ejecutor registrado sin un grupo explícito se incorpora a ese grupo predeterminado, por lo que los procedimientos de incorporación deben verificar el grupo después del registro. Los administradores pueden crear un grupo personalizado, aplicar una política de acceso a repositorios y trasladar ejecutores a él. Si una empresa comparte un grupo con una organización, ambos niveles de acceso deben permitir esa ruta. Es posible que una política de la empresa hacia la organización bloquee un repositorio que no puede ver el grupo, incluso si un administrador del repositorio modificó el archivo YAML local del flujo de trabajo.

La política más restrictiva suele ser una lista de repositorios seleccionados. Úsela cuando solo los repositorios de implementación o integración deban acceder a un ejecutor especializado. Una política para todos los repositorios es más fácil de mantener, pero amplía el conjunto de flujos de trabajo que pueden ejecutarse en las máquinas. Revise el modelo de confianza antes de ampliar esa lista. GitHub advierte específicamente que los flujos de trabajo de bifurcaciones de repositorios públicos pueden ejecutar código no confiable en infraestructura autohospedada. Una máquina con acceso a sistemas internos convierte esa preocupación en un problema operativo, no teórico.

### Diagnostique el síntoma en la capa correcta

Un trabajo en cola que especifica una etiqueta de autohospedado puede indicar que ningún ejecutor en línea tiene todas las etiquetas solicitadas, que el grupo no es accesible para el repositorio o que todos los ejecutores coincidentes están ocupados. Las etiquetas son criterios de coincidencia. La expresión `runs-on` debe coincidir con el sistema operativo y las etiquetas personalizadas del ejecutor. El acceso al grupo es un filtro independiente. Un trabajo que se acepta y comienza antes de fallar es un caso distinto de uno que permanece en cola.

La página de configuración de los ejecutores muestra los nombres, las etiquetas y el estado de los ejecutores registrados. Inactivo significa que está conectado y disponible. Activo significa que está ejecutando un trabajo. Sin conexión significa que el ejecutor no está conectado a GitHub. Si una máquina está sin conexión, compruebe si el host está encendido, si el servicio del ejecutor está en ejecución y si funciona la comunicación de red con GitHub. Si un trabajo comienza y luego falla, use el registro del trabajo para encontrar el paso que falla. No deduzca que hay un problema con la política del grupo a partir de un fallo en una prueba de la aplicación.

### El ciclo de vida del grupo tiene restricciones operativas

Puede registrar un ejecutor en un grupo con nombre mediante el parámetro `--runnergroup` del script de configuración, o trasladar un ejecutor existente desde la configuración. Si el nombre del grupo está mal escrito o no existe, el registro falla. Antes de quitar un grupo, traslade o quite sus ejecutores. Cambiar el nombre de un grupo modifica su nombre administrativo; después de ese cambio, compruebe que el flujo de trabajo se dirija al ejecutor correcto y que la política de acceso sea la adecuada.

| Síntoma | Capa probable que se debe inspeccionar | Evidencia útil |
|---|---|---|
| El trabajo espera un ejecutor coincidente | Etiquetas, disponibilidad, política de acceso del grupo a repositorios | Detalles del trabajo en cola y lista de ejecutores |
| El ejecutor aparece sin conexión | Servicio del host o ruta de red | Estado del ejecutor, registros del servicio, comprobación de conectividad |
| El trabajo comienza y un comando finaliza con un código distinto de cero | Flujo de trabajo o paso de la aplicación | Registro del trabajo y salida del comando |
| El registro del ejecutor rechaza el grupo | Nombre del grupo o ámbito de registro | Salida del comando de configuración y ajustes del grupo |

## Cómo funciona en la práctica

El responsable de la plataforma recibe una solicitud de un ejecutor que pueda acceder a una subred de integración aislada. El repositorio es `octo-org/payments-deploy`; los repositorios de compilación general no deben tener acceso a este ejecutor. Primero, el responsable crea un grupo de ejecutores de la organización llamado `integration-network`. En Configuración de la organización, abre Actions y luego Grupos de ejecutores, crea el grupo y establece el acceso a repositorios como repositorios seleccionados. Selecciona únicamente el repositorio de implementación y guarda la política. Si el grupo de ejecutores está administrado por la empresa, el propietario de la empresa también permite que la organización use el grupo y verifica allí el ámbito del repositorio.

A continuación, el administrador del host registra la máquina en ese grupo mediante un token de registro de corta duración obtenido siguiendo el proceso documentado:

```bash
./config.sh --url https://github.com/octo-org --token TOKEN --runnergroup integration-network
```

El marcador de posición del token no es un valor que deba confirmar en el repositorio ni compartir. El propietario de la organización comprueba el grupo y las etiquetas del ejecutor en Configuración. Un flujo de trabajo puede dirigirse a etiquetas como `self-hosted` y `linux`; no debe suponer que especificar una etiqueta evita la política del grupo. El equipo ejecuta un trabajo controlado desde el repositorio aprobado y confirma que se asigne a la máquina prevista.

Luego, un segundo repositorio informa que el mismo flujo de trabajo está en cola. Antes de cambiar el archivo YAML, el propietario comprueba la lista de repositorios de `integration-network`. El repositorio no está incluido, así que es normal que el trabajo esté en cola. El propietario confirma que el repositorio tiene una necesidad empresarial aprobada, lo agrega a la lista seleccionada y pide a quien hizo la solicitud que vuelva a intentarlo. Si la solicitud no se aprueba, el grupo sigue siendo restrictivo y el trabajo se dirige a un conjunto general de ejecutores sin acceso a la red de integración.

Otro día, el trabajo aprobado permanece en cola aunque el repositorio esté incluido en la lista. El propietario comprueba las etiquetas de los ejecutores y observa que la única máquina tiene la etiqueta personalizada solicitada, pero está sin conexión. La respuesta es inspeccionar el host del ejecutor, su servicio y su ruta de red, no agregar más repositorios al grupo. Si el estado es inactivo y el trabajo sigue esperando, compare todos los requisitos de `runs-on` con las etiquetas registradas y verifique que el grupo esté disponible en el nivel de organización del repositorio. Anote en el ticket del incidente el estado observado y el cambio realizado.

### Evidencia antes de cambiar el acceso

Una solicitud de runner debe incluir repository, workflow, etiquetas, alcance de red y propósito empresarial. «El job está en cola» no demuestra que la política del grupo sea incorrecta. En el ejemplo, la persona responsable de plataforma comprueba por separado la lista de repositorios seleccionados y el estado del runner. Así, un cambio de política no sustituye el diagnóstico de un host offline. También registra qué nivel es propietario del grupo. El uso compartido a nivel enterprise puede añadir una restricción superior que la organización no puede cambiar localmente.

Un ticket útil registra el estado inicial y el cambio previsto. Incluye el slug del repository, el nombre del grupo, la política de acceso actual, las etiquetas solicitadas, el estado del runner y la URL del job. Si se aprueba el acceso, registra quién lo aprobó y por qué este repository necesita la red aislada. Si se deniega, ofrece un grupo de runners con un límite adecuado para que quien hizo la solicitud pueda seguir completando builds ordinarias. Después del cambio, verifica tanto una ruta permitida como otra representativa que deba denegarse. La segunda comprobación ayuda a detectar una configuración accidental para todos los repositorios o una política enterprise más amplia de lo previsto.

El acceso al grupo de runners no es un diseño de aislamiento completo. Un workflow de un repository permitido todavía puede ejecutar código con acceso al workspace y a la red del runner. Limita el host runner a los segmentos de red necesarios, no coloques allí credenciales no relacionadas y trata el acceso de escritura al repository como parte de la revisión de confianza. Las pull requests de repositorios públicos requieren atención especial porque las personas colaboradoras pueden proponer cambios al workflow. El acceso administrativo debe seguir los controles de la organización para contribuciones de confianza e infraestructura self-hosted.

Cuando un job está en cola, inspecciona el valor exacto de `runs-on` y compara cada etiqueta solicitada con las del runner. Después comprueba si el runner está online e inactivo y verifica la autorización del repository para su grupo. Cambia una condición pertinente cada vez y vuelve a probar con un workflow controlado. Esta secuencia da al registro del incidente una causa y resolución útiles en vez de indicar solo que el job acabó ejecutándose.

:::predict Evidencia: `octo-org/payments-deploy` aparece en los repositorios seleccionados para `integration-network`; el único runner coincidente está offline y el job en cola solicita `self-hosted`, `linux` e `integration`. ¿Qué debe investigar primero la persona responsable y qué evidencia justificaría ampliar el acceso al repository?
Respuesta: investiga el servicio del host y la ruta de red porque el repository ya está autorizado y el runner coincidente está offline. Amplía el acceso solo cuando otro repository tenga una necesidad aprobada y la política del grupo sea el impedimento observado.
:::

:::warning Errores comunes
- **Tratar las etiquetas como controles de acceso.** Las etiquetas seleccionan ejecutores compatibles, mientras que las políticas del grupo limitan qué repositorios o flujos de trabajo pueden usarlos. Compruebe ambos aspectos.
- **Dejar ejecutores sensibles en el grupo predeterminado.** El registro puede colocar un ejecutor en el grupo predeterminado si no se especifica ningún grupo. Revise su ubicación durante la incorporación.
- **Conceder acceso a todos los repositorios para vaciar la cola rápidamente.** Primero identifique el repositorio necesario y revise el límite de confianza del código. El acceso amplio aumenta la cantidad de personas que pueden ejecutar código de flujo de trabajo en la máquina.
- **Depurar el código del flujo de trabajo mientras el ejecutor está sin conexión.** Confirme el estado y la conectividad del servicio antes de interpretar un trabajo que nunca comenzó.
- **Eliminar un grupo antes de vaciarlo.** Primero traslade o quite los ejecutores registrados y, después, elimine el grupo vacío.
:::

:::exam-lens Enfoque del examen
- Distinga la política de acceso a repositorios del grupo de ejecutores de las etiquetas del ejecutor y los permisos del flujo de trabajo.
- Determine si un trabajo en cola apunta a un problema de acceso al grupo, coincidencia de etiquetas o disponibilidad del ejecutor.
- Use el estado del ejecutor y el registro del trabajo para diferenciar los fallos de conectividad de los fallos en los pasos.
- Elija una política restrictiva de repositorios seleccionados para un conjunto de ejecutores sensibles.
:::

## Resumen

- Los grupos de ejecutores agrupan máquinas registradas con una política de acceso.
- Las políticas aplicables de la organización y la empresa deben permitir el acceso del repositorio.
- Las etiquetas hacen coincidir un trabajo con un ejecutor; no conceden acceso al repositorio.
- Los estados inactivo, activo y sin conexión ayudan a localizar la capa del fallo.
- Revise la confianza antes de permitir que los flujos de trabajo de repositorios públicos se ejecuten en máquinas autohospedadas.
