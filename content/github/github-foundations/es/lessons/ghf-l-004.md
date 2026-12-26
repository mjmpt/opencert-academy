---
id: ghf-l-004
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.4
lang: es
title: Elija el límite de cuenta de GitHub que se ajuste al equipo
summary: Compare las cuentas de usuario, organización y empresa para ubicar la identidad, la propiedad compartida y la administración en el nivel
  adecuado.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/learning-about-github/types-of-github-accounts
  title: Types of GitHub accounts
  checked: '2026-12-13'
  expect:
  - Every person who uses GitHub signs in to a user account
  - an enterprise account allows central management of multiple organizations
- url: https://docs.github.com/en/get-started/learning-about-github/githubs-plans
  title: GitHub's plans
  checked: '2026-12-13'
  expect:
  - GitHub Enterprise includes two deployment options
  - GitHub Free for organizations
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
Una empresa regional de ingeniería tiene ocho grupos de productos, cada uno con sus propios repositorios, propietarios y proceso de lanzamiento. El director de seguridad necesita políticas y facturación centralizadas para esos grupos, mientras que los desarrolladores necesitan que sus contribuciones individuales se atribuyan correctamente. El administrador de la plataforma debe identificar qué tipos de cuenta proporcionan cada límite antes de trasladar los repositorios.
:::

## Lo que necesita saber


### La persona está representada por una cuenta de usuario

Cada persona inicia sesión en una cuenta de usuario. Las acciones, como abrir una incidencia o revisar una solicitud de incorporación de cambios, se atribuyen a la cuenta de esa persona. Una cuenta de usuario puede ser propietaria directa de repositorios y otros recursos, y una persona también puede participar en varias organizaciones. Esta distinción es importante durante las auditorías: una organización no es un inicio de sesión compartido, y sus miembros no inician sesión como la organización.

### Una organización agrupa a personas y trabajo compartido

Una organización es propietaria de repositorios, paquetes y proyectos para un equipo. Los miembros reciben roles que otorgan distintos niveles de acceso. Los equipos pueden representar grupos como ingeniería de plataformas o documentación, y simplificar la administración del acceso. Los propietarios de la organización administran la configuración y el acceso de la organización. Por lo tanto, un repositorio puede pertenecer a un límite de equipo duradero aunque cambien sus colaboradores.

### Una cuenta de empresa coordina organizaciones

Una cuenta de empresa es una capa administrativa para varias organizaciones. Proporciona un lugar central para que los administradores de la empresa gestionen las políticas y la facturación de esas organizaciones. No reemplaza a las organizaciones como propietarias de sus repositorios. Este modelo se adapta a una empresa con unidades de negocio independientes que necesitan autonomía dentro de límites de protección administrados de forma centralizada.

### Cloud y Server son opciones de implementación

GitHub Enterprise Cloud está alojado por GitHub. GitHub Enterprise Server está autoalojado por el cliente. Las funciones Enterprise incluyen controles más amplios de seguridad, cumplimiento, autenticación e implementación. El conjunto exacto de funciones y la configuración dependen del plan y la implementación. Evalúe primero el requisito de administración y luego confirme los detalles actuales del plan, en lugar de suponer que cada tipo de cuenta incluye todas las funciones.

### Las cuentas personales y las cuentas de usuario administradas son diferentes

Una cuenta personal la crea la persona. Una cuenta Enterprise Managed User la aprovisiona una empresa para la persona y se rige por los controles de la empresa. GitHub documenta restricciones para las cuentas de usuario administradas, entre ellas que no pueden crear contenido público ni contribuir fuera de la empresa. Una empresa que elija usuarios administrados debe tener en cuenta esos límites antes de invitar a colaboradores externos.

## Cómo funciona en la práctica

La empresa debe asignar por separado la identidad, la propiedad y el control. Un desarrollador inicia sesión con una cuenta de usuario personal o administrada. Los repositorios de una división se encuentran en la organización de esa división. La cuenta de empresa coordina las políticas y la facturación entre organizaciones. La siguiente tabla registra la asignación prevista antes de la migración:

| Requisito | Límite de cuenta | Pregunta de validación |
|---|---|---|
| Atribuir las revisiones a una persona | Cuenta de usuario | ¿Cada miembro del personal usa su propio inicio de sesión? |
| Mantener juntos los repositorios del equipo | Organización | ¿Qué propietarios mantienen el acceso y la configuración? |
| Establecer políticas para todas las divisiones | Cuenta de empresa | ¿Qué políticas se rigen de forma centralizada? |
| Ejecutar GitHub en la infraestructura del cliente | Enterprise Server | ¿Quién aplica parches, opera y crea copias de seguridad de la implementación? |

Haga un inventario de la propiedad actual de los repositorios y de los propietarios de la organización antes de cualquier transferencia. Identifique a los colaboradores externos y las integraciones que dependan de los nombres o identificadores actuales de las organizaciones. Pruebe la configuración de destino con una organización no crítica, verifique el inicio de sesión y el acceso, y luego documente la secuencia de migración. En el caso de los usuarios administrados, pruebe tareas representativas, como contribuir a un repositorio público externo, ya que esas cuentas tienen restricciones documentadas. Revise los detalles del plan para confirmar las capacidades necesarias, porque las funciones de los planes cambian con el tiempo. No seleccione un tipo de cuenta solo porque el nombre de un producto contenga “Enterprise”; adapte el plano de control al requisito.

Una revisión útil del acceso comienza con un mapa de quién es propietario de cada recurso y quién puede administrarlo. Registre la organización propietaria de cada repositorio, sus propietarios y los equipos que conceden acceso. Luego identifique qué controles deben ser uniformes entre las divisiones y cuáles se mantienen en el ámbito local. La cuenta de empresa es pertinente para la primera categoría, mientras que los roles de organización y los permisos del repositorio gestionan el trabajo delegado. Esta separación evita un error de diseño común: la centralización no significa que cada administrador de empresa deba realizar el trabajo habitual de revisión en todos los repositorios. Vincule las contribuciones diarias a cuentas humanas identificadas por nombre para que los registros de auditoría identifiquen a la persona responsable. Cuando un contratista se marche, elimine o cambie su membresía y sus credenciales en vez de cambiar una contraseña compartida. En una implementación de usuarios administrados, defina también cómo se gestiona el ciclo de vida de las cuentas mediante el proceso de identidad de la empresa. Estas son consecuencias operativas del modelo de cuentas, no motivos para usar una organización como si fuera una persona.

 Por ejemplo, un propietario de organización puede resolver un problema de membresía sin pedirle a un desarrollador que comparta sus credenciales. Los administradores de empresa pueden establecer directrices entre organizaciones y, al mismo tiempo, preservar el trabajo delegado en los repositorios.



## Comparación

Una empresa de ingeniería ha crecido mediante adquisiciones. Cada división ya tiene una organización con propietarios de repositorios y responsables de mantenimiento locales. Durante una revisión de acceso, el equipo de seguridad descubre que la facturación y varias políticas se administran por separado. Una propuesta sugiere convertir cada organización en una identidad de usuario compartida. Eso dificultaría la atribución y el uso de cuentas individuales, y no crearía la capa de administración central prevista. El mejor diseño conserva las cuentas de usuario personales para las personas, mantiene las organizaciones como propietarias de los recursos divisionales y utiliza una cuenta de empresa para coordinar las organizaciones. Antes de adoptar usuarios administrados, la empresa debe comprobar si las restricciones sobre las contribuciones públicas se ajustan a las necesidades de sus equipos de código abierto.

| Tipo de cuenta | Propósito principal | Propietario o administrador habitual | Ejemplo de uso |
|---|---|---|---|
| Usuario | Identidad de la persona y actividad atribuida | Persona, o empresa en el caso de usuarios administrados | Un desarrollador revisa una solicitud de incorporación de cambios |
| Organización | Límite de recursos compartidos y colaboración | Propietarios de la organización | El equipo de producto es propietario de los repositorios |
| Cuenta de empresa | Administración central de varias organizaciones | Administradores de empresa | La empresa aplica políticas entre organizaciones |
| Enterprise Server | Implementación Enterprise autoalojada | Administradores del cliente | La empresa opera la infraestructura de GitHub |
| Enterprise Cloud | Implementación Enterprise alojada por GitHub | Administradores de GitHub y del cliente | La organización utiliza controles Enterprise alojados |

:::predict Tres equipos necesitan que un proyecto tenga un propietario compartido aunque se vaya quien lo mantiene ahora. Cada persona contribuidora necesita una identidad individual. ¿Qué cuenta debe ser propietaria de los repositorios?
Usa una organización para la propiedad compartida y concede acceso a las personas mediante sus propias cuentas. Mantén separadas las identidades individuales para que una salida cambie la pertenencia, no la propiedad del proyecto.
:::

```oca-lab
{
  "id": "ghf-004-review",
  "type": "branch",
  "title": "Planificar la propiedad para otro equipo",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Un proyecto nuevo debe durar más que su primera persona mantenedora. Dos equipos lo administrarán juntos. ¿Dónde deben crearlo?",
      "choices": [
        {
          "label": "Crea el repository en su organización compartida.",
          "verdict": "best",
          "outcome": "El grupo conserva la propiedad.",
          "explain": "Los equipos pueden gestionar el acceso sin depender del repository de una sola persona empleada.",
          "next": "second"
        },
        {
          "label": "Usa el repository personal de la primera persona mantenedora y comparte la contraseña.",
          "verdict": "avoid",
          "outcome": "El proyecto depende de una credencial personal compartida.",
          "explain": "Ese acuerdo oculta quién realiza cada acción y complica las salidas."
        }
      ]
    },
    "second": {
      "prompt": "Una persona contratista termina su asignación. El resto del equipo debe continuar trabajando. ¿Qué debe revisar quien tiene la propiedad?",
      "choices": [
        {
          "label": "Revisa el acceso directo y de equipo de la persona contratista y elimina los permisos que ya no necesite.",
          "verdict": "best",
          "outcome": "La revisión se limita a la persona que se va.",
          "explain": "Las cuentas individuales permiten cambiar el acceso sin sustituir el proyecto."
        },
        {
          "label": "Traslada el repository a la cuenta personal de la siguiente persona mantenedora.",
          "verdict": "avoid",
          "outcome": "El traslado crea otra dependencia de propiedad individual.",
          "explain": "Un cambio de personal no obliga a abandonar la propiedad compartida."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Tratar una organización como un inicio de sesión. Las personas inician sesión con sus propias cuentas de usuario, y sus acciones siguen atribuyéndose a esas cuentas.
- Usar una cuenta de empresa como propietaria del repositorio. Las organizaciones son propietarias de los repositorios del equipo; la cuenta de empresa administra varias organizaciones de forma centralizada.
- Suponer que los usuarios administrados se comportan como las cuentas personales. Confirme si se necesitan contribuciones externas y publicación pública.
- Suponer que todos los planes incluyen todas las funciones Enterprise. Consulte la documentación actual del plan y de la implementación.
- Otorgar el rol de propietario de organización a todos los líderes de equipo. Use los roles de organización y los equipos para asignar solo el acceso administrativo necesario.
:::

:::exam-lens Enfoque del examen
- Distinga las responsabilidades de las cuentas de usuario, organización y empresa.
- Elija una organización cuando un equipo necesite propiedad compartida y administración del acceso.
- Reconozca las cuentas de empresa como la capa de administración central de varias organizaciones.
- Compare Enterprise Cloud y Enterprise Server en el nivel de implementación.
- Identifique por qué las restricciones de los usuarios administrados afectan la colaboración externa.
:::

## Resumen

- Una cuenta de usuario identifica a una persona y atribuye sus acciones.
- Las organizaciones son propietarias de repositorios compartidos y coordinan a sus miembros mediante roles y equipos.
- Las cuentas de empresa administran de forma centralizada las políticas y la facturación de varias organizaciones.
- Enterprise Cloud está alojado; Enterprise Server es autoalojado.
- Las restricciones de las cuentas de usuario administradas deben contrastarse con las necesidades de colaboración.
