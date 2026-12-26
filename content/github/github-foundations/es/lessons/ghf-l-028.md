---
id: ghf-l-028
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-6.3
lang: es
title: Gobernar las identidades administradas y las políticas de Copilot
summary: Elija Enterprise Managed Users cuando los límites de identidad lo requieran y determine cómo se combinan las políticas de Copilot de
  la empresa y la organización.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/concepts/enterprise-fundamentals/choose-an-enterprise-type
  title: Choosing an enterprise type for GitHub Enterprise Cloud
  checked: '2026-12-13'
  expect:
  - Enterprise Managed Users
  - personal accounts
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/managing-iam/understanding-iam-for-enterprises/abilities-and-restrictions-of-managed-user-accounts
  title: Abilities and restrictions of managed user accounts
  checked: '2026-12-13'
  expect:
  - identity provider
  - private and internal repositories
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-organization/manage-policies
  title: Managing policies and features for GitHub Copilot in your organization
  checked: '2026-12-13'
  expect:
  - cannot override
  - organization owners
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
Un banco regional está trasladando sus equipos de ingeniería a GitHub Enterprise Cloud. Su equipo de identidad exige cuentas controladas por la empresa, mientras que dos equipos siguen contribuyendo a proyectos públicos de código abierto. Por separado, el equipo de seguridad quiere habilitar las funciones de Copilot para un grupo piloto sin permitir que una configuración de la organización debilite una decisión de la empresa.
:::

## Lo que necesita saber

### Enterprise Managed Users establece un límite de identidad

Enterprise Managed Users (EMU) permite que una empresa administre las cuentas de sus miembros mediante un proveedor de identidad (IdP). El proveedor de identidad controla el ciclo de vida y la autenticación del usuario. Este diseño es adecuado para organizaciones que necesitan identidades gobernadas de forma centralizada y quieren que la pertenencia a la empresa determine dónde pueden contribuir esas identidades.

Las cuentas administradas tienen restricciones importantes. Pueden contribuir a repositorios privados e internos dentro de su empresa y a sus propios repositorios privados. Tienen acceso de solo lectura al resto de la comunidad de GitHub. No se las puede invitar a organizaciones ni repositorios fuera de la empresa. Tampoco pueden crear repositorios públicos, gists ni sitios de GitHub Pages visibles externamente. Estas restricciones afectan los planes de colaboración, no solo el inicio de sesión.

Por lo tanto, el requisito de contribuir públicamente constituye un punto de control del diseño. No se puede conceder simplemente a una cuenta administrada acceso a un repositorio público ajeno. Un desarrollador que necesite tanto el trabajo administrado por la empresa como la colaboración externa quizá necesite una cuenta personal independiente, con procedimientos claros para cambiar de cuenta y gestionar los datos. La selección del tipo de empresa también tiene implicaciones para la migración. Una empresa existente que use cuentas personales no se puede convertir a EMU en el mismo sitio; adoptar EMU requiere una cuenta de empresa nueva y planificar la migración.

EMU no significa que todas las configuraciones de la empresa sean seguras automáticamente. Los propietarios de la empresa siguen configurando la identidad, la pertenencia a organizaciones, la visibilidad de los repositorios y las políticas de acceso. Evalúe el modelo de colaboración previsto antes de seleccionar este tipo de cuenta. Una restricción puede evitar una divulgación accidental, pero también puede bloquear un flujo de trabajo legítimo si los equipos dependen de repositorios públicos, bifurcaciones externas o la participación en la comunidad.

### La política de Copilot tiene un nivel de empresa y otro de organización

La disponibilidad de GitHub Copilot puede regirse en los niveles de empresa y organización. Los propietarios de la organización pueden configurar políticas y funciones para su organización cuando el plan permite la administración de la organización. Sin embargo, una organización no puede invalidar una política específica seleccionada por el propietario de la empresa. Si la empresa exige que una función esté habilitada, deshabilitada o habilitada solo para determinadas organizaciones, un control de nivel inferior de la organización no puede contradecir esa decisión.

Esta jerarquía es importante al solucionar problemas. Si una opción de Copilot no está disponible en la configuración de la organización, determine primero si la controla una política de empresa. Después, compruebe el plan de la organización, las licencias asignadas y la política de nivel de organización. Que una configuración sea visible en un nivel no significa necesariamente que ese nivel tenga autoridad para cambiar el resultado efectivo.

El alcance de las políticas también varía según la función. Las páginas de políticas de organización de GitHub distinguen entre disponibilidad de funciones y disponibilidad de modelos. Una política de funciones controla si los usuarios con licencia que reúnen los requisitos pueden usar la función. Los controles de modelos determinan qué modelos están disponibles. En Copilot en la nube, el acceso a los repositorios puede limitar aún más cuáles se incluyen. Un equipo puede tener una licencia y, aun así, tener restringido por una política el acceso a una capacidad o un repositorio determinados.

### Distinga las preguntas sobre identidad, licencia y autorización

Cuando un usuario informa que un flujo de trabajo está bloqueado, clasifique el control antes de cambiarlo. La autenticación responde quién es la persona. EMU vincula el ciclo de vida de esa identidad con un IdP. Las licencias determinan si el usuario tiene asignado un producto de Copilot que reúne los requisitos. Las políticas de empresa y organización determinan qué capacidades están habilitadas. Los permisos del repositorio controlan si el usuario puede leer o escribir en el repositorio de destino. Estos controles responden preguntas diferentes y no se sustituyen entre sí.

Por ejemplo, conceder acceso de escritura a un repositorio no concede una licencia de Copilot. Asignar una licencia no hace que una función deshabilitada por la empresa esté disponible. Habilitar una función de Copilot no amplía los permisos del usuario en el repositorio. Mantener estas comprobaciones separadas evita que un administrador amplíe el acceso para solucionar un problema causado por una política de nivel superior.

## Cómo funciona en la práctica

Antes del despliegue, el banco documenta dos grupos: empleados que trabajan únicamente en repositorios de la empresa y responsables de mantenimiento que contribuyen a proyectos públicos. El equipo de identidad confirma si el segundo grupo puede usar cuentas personales independientes conforme a un proceso aprobado. Si la contribución pública debe realizarse con la misma identidad administrada, EMU no cumple ese requisito. La decisión de arquitectura se registra antes de aprovisionar las cuentas.

Para Copilot, el administrador comienza por la política de empresa y anota la decisión efectiva para la función piloto. Después, el propietario de la organización consulta la página de políticas de la organización y confirma que sea coherente con la decisión de la empresa. El equipo verifica que los usuarios piloto previstos tengan licencias y que el acceso a los repositorios incluya únicamente los repositorios aprobados.

```text
Enterprise policy: Copilot feature enabled for selected organizations
Organization policy: Copilot feature enabled
Organization license: assigned to pilot developers
Repository access: selected repositories only

Effective review:
1. Is this organization included by the enterprise policy?
2. Is the user assigned an eligible license?
3. Is the feature enabled at the organization level?
4. Is the repository included and accessible to the user?
```

El administrador navega hasta la organización, abre **Settings** y selecciona **Copilot** en **Code, planning, and automation**. **Policies** controla las funciones y las opciones de políticas relacionadas con la privacidad; **Models** controla la disponibilidad de modelos. En una función en la nube, la página de políticas pertinente también puede ofrecer una opción de acceso a los repositorios. Las etiquetas pueden cambiar con el tiempo, por lo que el operador sigue la página actual de GitHub Docs y registra la decisión sobre la política, no solo una captura de pantalla.

Antes de habilitar un grupo más amplio, el banco prueba una cuenta piloto con un repositorio aprobado y otro excluido. Confirma que el usuario pueda acceder a la capacidad prevista únicamente en el contexto permitido. La prueba distingue los problemas de licencia de los de políticas y acceso a los repositorios. El registro del cambio identifica a la persona responsable que puede revertir la configuración y la política de empresa que la restringe.

| Control | Pregunta a la que responde | Ejemplo de comprobación administrativa |
|---|---|---|
| Proveedor de identidad y EMU | ¿Qué identidad administrada por la empresa está iniciando sesión? | Confirme que la cuenta pertenece a la empresa y sigue el ciclo de vida del IdP. |
| Licencia de Copilot | ¿Tiene el usuario asignado un plan de Copilot que reúne los requisitos? | Compruebe la asignación de licencia del usuario piloto. |
| Política de empresa | ¿Qué opciones de nivel de organización están permitidas? | Compruebe si la organización está incluida y qué valor es obligatorio. |
| Política de organización | ¿Qué funciones y modelos están habilitados localmente? | Revise las páginas Policies y Models de Copilot de la organización. |
| Permiso y alcance del repositorio | ¿Puede el usuario acceder a este repositorio y está incluido en el alcance de la función? | Compare el acceso al repositorio con la prueba del repositorio piloto y el excluido. |

:::predict Evidencia: una persona del piloto tiene una licencia Copilot válida y puede leer el repository aprobado, pero la política enterprise excluye esa organización de la función; los ajustes de organización la muestran habilitada. ¿Qué control explica el resultado y puede la organización anularlo?
Respuesta: la política enterprise controla la disponibilidad efectiva de la función y la organización no puede anular esa decisión enterprise específica. Confirma la inclusión enterprise antes de cambiar el ajuste de nivel inferior.
:::

:::warning Errores comunes
- **Seleccionar EMU solo porque se desea un inicio de sesión centralizado.** Determine las necesidades de contribución pública, colaboración externa, gists y Pages antes de elegir el tipo de empresa.
- **Suponer que una cuenta administrada es una cuenta personal ordinaria.** Compruebe sus límites de contribución, restringidos a la empresa, y planifique el cambio de cuenta cuando se requiera trabajo externo.
- **Cambiar una configuración de la organización para contradecir una política de empresa.** Identifique primero la decisión del propietario de la empresa, porque una decisión específica de la empresa no se puede invalidar desde un nivel inferior.
- **Tratar una licencia de Copilot como una autorización completa.** Compruebe por separado el alcance de la política y el acceso al repositorio.
- **Deshabilitar una política para solucionar el problema de un usuario.** Compare primero la licencia del usuario, su pertenencia a la organización, el permiso del repositorio y la política efectiva de la empresa.
:::

:::exam-lens Enfoque del examen
- Reconozca EMU como cuentas administradas por un proveedor de identidad, con límites de colaboración dentro de la empresa.
- Identifique cuándo la colaboración pública o externa entra en conflicto con las restricciones de las cuentas administradas.
- Explique que una política específica de Copilot de la empresa prevalece sobre la configuración de la organización.
- Distinga las políticas de funciones, la disponibilidad de modelos, la asignación de licencias y el acceso a los repositorios.
- Determine la política efectiva antes de cambiar una configuración de nivel de organización.
:::

## Resumen

- EMU vincula las cuentas de miembros de la empresa con un proveedor de identidad y restringe dónde pueden contribuir.
- Las contribuciones públicas y la colaboración externa requieren un diseño cuidadoso cuando se usa EMU.
- Las decisiones de la empresa sobre Copilot limitan lo que puede configurar una organización.
- Las licencias, las políticas y los permisos de repositorio son comprobaciones independientes.
- Pruebe un repositorio permitido y otro excluido antes de ampliar el despliegue de Copilot.
