---
id: ghactions-l-026
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-1
lang: es
title: Gobernar flujos de trabajo compartidos en toda una organización
summary: Establezca la política de la organización y el acceso a los repositorios para que la automatización compartida pueda reutilizarse dentro
  de límites explícitos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/organizations/managing-organization-settings/disabling-or-limiting-github-actions-for-your-organization
  title: Disabling or limiting GitHub Actions for your organization
  checked: '2026-12-13'
  expect:
  - You can enable, disable, and limit GitHub Actions for an organization
  - organization owners can enable, disable, and limit GitHub Actions
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/share-with-your-organization
  title: Sharing actions and workflows with your organization
  checked: '2026-12-13'
  expect:
  - You can share an action or reusable workflow with your organization without publishing the action or workflow publicly
  - To grant access to other private repositories in the organization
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
Una organización de software sanitario mantiene los flujos de trabajo de implementación en un repositorio privado de la plataforma. Los equipos de producto necesitan llamar al flujo de trabajo aprobado, mientras que el equipo de seguridad exige una lista acotada de acciones externas. Un equipo informa que su llamada falla aunque el archivo del flujo de trabajo sea válido. El administrador de la plataforma debe distinguir la política de la organización de la configuración para compartir del repositorio privado del flujo de trabajo.
:::

## Lo que necesita saber

### La política de la organización establece el límite general

Los propietarios de la organización pueden habilitar, deshabilitar o limitar GitHub Actions para una organización. En la configuración de la organización, los administradores pueden elegir si todos los repositorios pueden ejecutar Actions y qué acciones o flujos de trabajo reutilizables pueden usar los llamadores. Una política restrictiva puede permitir solo componentes locales o de la organización, o permitir componentes externos seleccionados. Esta configuración determina qué automatización puede ejecutarse en los repositorios.

La política se aplica independientemente de que un archivo de flujo de trabajo específico sea accesible. Por ejemplo, una organización puede permitir solo acciones propiedad de `acme` y, aun así, un flujo de trabajo en un repositorio privado puede no estar disponible para un llamador hasta que se configure la política de acceso del repositorio. A la inversa, compartir un flujo de trabajo privado no anula una política de la organización que lo bloquea. Diagnostique ambas capas en lugar de modificar repetidamente el YAML del llamador.

La política de la organización puede estar sujeta a restricciones de la política empresarial. Si un control no está disponible o los cambios no surten efecto, compruebe si una regla de nivel superior de la empresa rige la organización. La página de nivel del repositorio también indica que una política de la organización o de la empresa puede anular las opciones locales. Los administradores deben registrar el nivel donde se establece la política efectiva y dirigir las solicitudes de excepción a su responsable.

### Los componentes privados necesitan una concesión de acceso

Una acción o un flujo de trabajo reutilizable puede residir en un repositorio privado y compartirse sin hacer público ese repositorio. Su propietario abre la configuración de Actions del repositorio y establece la opción Access para permitir otros repositorios privados de la organización. Esta decisión de acceso es independiente de la política de acciones permitidas de la organización. El flujo de trabajo llamado también debe tener una referencia compatible desde el llamador.

GitHub advierte que los colaboradores externos de los repositorios llamadores pueden acceder indirectamente a un repositorio privado compartido mediante las ejecuciones de flujos de trabajo. Pueden ver los registros cuando se usan esos componentes privados. GitHub proporciona al ejecutor un token de instalación con alcance limitado para que pueda descargar el componente. El token tiene acceso de lectura a ese repositorio y vence automáticamente al cabo de una hora. Por lo tanto, compartir no equivale a conceder a todos los llamadores derechos directos de navegación, pero los registros y la ejecución del flujo de trabajo siguen creando una vía de acceso significativa.

Antes de habilitar el acceso, identifique los repositorios llamadores y sus colaboradores. Evite incluir valores confidenciales en la salida de acciones, los registros o los mensajes de error. Revise qué extrae, carga e imprime el flujo de trabajo compartido. Use un repositorio dedicado para la automatización compartida cuando su límite de acceso difiera del código fuente de la aplicación. Retire el acceso cuando se deje de usar el flujo de trabajo o el llamador ya no lo necesite.

### Los flujos de trabajo reutilizables y las acciones resuelven problemas de reutilización distintos

Un flujo de trabajo reutilizable agrupa la orquestación a nivel de trabajo. Un llamador lo invoca desde un trabajo con `uses`, y el flujo de trabajo llamado puede definir trabajos, permisos y selección de ejecutores, sujeto a las reglas de flujos de trabajo. Una acción personalizada agrupa el comportamiento a nivel de paso. Un trabajo llama a la acción desde un paso individual. Elija el componente cuyo alcance coincida con el código que se comparte. En cambio, una plantilla de repositorio proporciona a los equipos una copia inicial que pueden modificar de forma independiente. No se mantiene actualizada centralmente como un componente compartido.

Los flujos de trabajo reutilizables son archivos ubicados en `.github/workflows` en el repositorio llamado. El repositorio debe poner el flujo de trabajo a disposición del llamador conforme a sus reglas de visibilidad y acceso. Los repositorios privados necesitan una política de acceso explícita. La organización del llamador debe permitir el uso de ese componente. Una plantilla no invoca otro flujo de trabajo durante la ejecución, y compartir un repositorio no hace que un flujo de trabajo arbitrario sea reutilizable a menos que su declaración admita llamadas.

### Políticas acotadas y mantenimiento

Permitir solo acciones seleccionadas reduce el conjunto de código de terceros que pueden ejecutar los flujos de trabajo. Una política puede permitir acciones de propietarios especificados o de repositorios individuales, y puede imponer requisitos de referencia, como fijar la referencia al SHA completo de la confirmación. Endurecer la política puede bloquear flujos de trabajo que antes funcionaban, así que inventaríe las dependencias y pruebe repositorios representativos antes de aplicarla. Mantenga un proceso de excepción para las dependencias justificadas y elimine periódicamente las entradas que no use ningún flujo de trabajo.

El acceso a los flujos de trabajo reutilizables debe seguir el mismo principio de acceso mínimo. Conceda acceso al alcance previsto de la organización o empresa y luego verifique la lista de llamadores. Las restricciones de la organización y el uso compartido a nivel de repositorio se complementan. Una lista de permitidos de la organización expresa qué componentes se pueden usar. La configuración Access del repositorio llamado expresa qué otros repositorios pueden recuperar su contenido privado.

| Control | Responsable o ubicación | Pregunta que responde |
|---|---|---|
| Política de Actions de la organización | Configuración de la organización, Actions, General | ¿Qué acciones y flujos de trabajo reutilizables se pueden ejecutar? |
| Configuración Access del repositorio privado | Configuración del repositorio llamado, Actions, General | ¿Qué repositorios pueden acceder a este componente privado? |
| Referencia al flujo de trabajo del llamador | Archivo de flujo de trabajo del llamador | ¿Qué componente y referencia invoca este trabajo? |
| Política empresarial | Configuración empresarial | ¿Puede la organización o el repositorio restringir o cambiar la regla heredada? |

## Cómo funciona en la práctica

El equipo de plataforma publica `.github/workflows/deploy.yml` en un repositorio privado `acme/automation`. Un repositorio de producto lo llama desde un trabajo:

```yaml
jobs:
  deploy:
    uses: acme/automation/.github/workflows/deploy.yml@v3
    with:
      environment_name: staging
```

La referencia identifica el propietario, el repositorio, la ruta del flujo de trabajo y la referencia. El repositorio llamado debe conceder acceso a los repositorios privados pertinentes. La política de la organización también debe permitir este flujo de trabajo reutilizable. El equipo de plataforma documenta el contrato de entradas y mantiene la referencia `v3` conforme a su proceso de publicación.

Ante un fallo, el administrador comprueba lo siguiente en este orden. Primero, inspecciona el mensaje de la ejecución y confirma que Actions esté habilitado para el llamador. Segundo, inspecciona la política efectiva de la organización o de la empresa para el flujo de trabajo reutilizable. Tercero, inspecciona la configuración General de Actions del repositorio llamado y la sección Access. Cuarto, verifica la ruta del flujo de trabajo, la referencia y la sintaxis de llamada. Esta secuencia permite distinguir los fallos de autorización de una referencia mal formada o un error del flujo de trabajo.

El propietario de la organización puede inspeccionar Settings, Actions, General y luego Policies para ver los componentes permitidos por la organización. Si una empresa permite solo acciones propias, pero necesita una acción de un proveedor, el propietario puede añadir una excepción de alcance limitado tras revisarla. Habilitar todas las acciones públicas solo para resolver una dependencia ausente amplía innecesariamente el límite de confianza. Si la política empresarial anula la configuración, solicite el cambio al responsable de la política empresarial en lugar de editar cada repositorio.

A continuación, el propietario del repositorio de la plataforma concede acceso solo a la organización prevista. Antes de guardar, revisa si los colaboradores externos de los repositorios llamadores podrían ver los registros de las ejecuciones que usan el componente compartido. Los encargados del mantenimiento se aseguran de que no se muestren secretos y evitan incluir rutas internas confidenciales en la salida. El equipo prueba desde un repositorio privado llamador representativo y comprueba en los registros de ejecución que aparezca el flujo de trabajo de origen esperado.

Cuando ya no se necesite el componente, retire su concesión de acceso y actualice los llamadores para que usen una alternativa mantenida. Luego revise las entradas de la política de la organización para eliminar reglas obsoletas de la lista de permitidos. Mantenga un registro breve del repositorio, la ruta del componente, la referencia admitida, el equipo responsable y la fecha de revisión. Esto facilita las auditorías posteriores y la respuesta a incidentes.

:::predict Evidencia: la política de la organización solo permite actions propiedad de la organización, se necesita una action de proveedor revisada y un repository privado de action compartida debe atender solo a dos repositorios internos. ¿Qué deben cambiar los administradores?
Respuesta: añade una excepción de proveedor de alcance reducido después de revisarla y concede al componente privado acceso solo a la organización o los repositorios previstos mediante los ajustes de acceso admitidos.
:::

:::warning Errores comunes
- **Cambiar solo el archivo del llamador.** Una línea `uses` válida no puede eludir la política de la organización o de la empresa. Inspeccione la configuración efectiva antes de editar las referencias.
- **Suponer que privado significa inaccesible para los llamadores.** Una concesión de acceso permite recuperar el componente, y los colaboradores externos pueden ver los registros de ejecución. Revise la vía de visibilidad indirecta.
- **Conceder acceso a un alcance más amplio del necesario.** Comparta con la organización o empresa prevista y valide los llamadores.
- **Permitir todas las acciones públicas para resolver una dependencia bloqueada.** Use una entrada acotada de la lista de permitidos, sujeta a revisión, cuando la política lo permita.
- **Confundir una plantilla con un flujo de trabajo reutilizable.** Las plantillas crean copias independientes; los flujos de trabajo reutilizables se llaman durante una ejecución y se mantienen de forma centralizada.
- **Ignorar las anulaciones empresariales.** Los controles de la organización pueden estar sujetos a restricciones de nivel superior. Determine quién es el responsable efectivo antes de intentar una excepción local.
:::

:::exam-lens Enfoque del examen
- Distinga la política de acciones de la organización del acceso para compartir componentes privados.
- Identifique qué configuración del repositorio concede a otros repositorios acceso a un flujo de trabajo privado.
- Explique cómo la política empresarial puede restringir la configuración de la organización.
- Elija entre un flujo de trabajo reutilizable, una acción personalizada y una plantilla de repositorio según el alcance de reutilización.
- Tenga en cuenta los registros de flujos de trabajo y el acceso de descarga con alcance limitado al compartir automatización privada.
:::

## Resumen

- La política de la organización controla qué acciones y flujos de trabajo reutilizables se pueden ejecutar.
- Un componente privado compartido también necesita una concesión Access en su propio repositorio.
- La configuración empresarial puede anular o restringir las opciones de la organización.
- Compartir un flujo de trabajo privado crea una vía indirecta mediante ejecutores y registros que requiere revisión.
- Las plantillas, los flujos de trabajo reutilizables y las acciones tienen distintos comportamientos en tiempo de ejecución y mantenimiento.
