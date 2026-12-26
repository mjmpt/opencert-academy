---
id: ghf-l-019
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.3
lang: es
title: Elegir los planes de Copilot según el límite de gobernanza
summary: Adapte los controles del plan de Copilot a las necesidades de políticas centralizadas y administración de puestos de una persona, una
  organización o una empresa.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/get-started/plans
  title: Plans for GitHub Copilot (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Made for organizations and enterprises, this plan offers centralized management and Copilot policy control
  - This plan includes all the features of Copilot Business
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/set-up-copilot
  title: Set up Copilot (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - access to GitHub Copilot through a free or paid plan, or through an organization or enterprise
  - configure it for your environment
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
Una empresa de software tiene 38 desarrolladores que usan suscripciones personales de Copilot. El personal de seguridad no puede controlar el acceso de forma centralizada ni aplicar políticas de la organización, y el área de compras quiere que las licencias se asignen a través de la empresa. Antes de recomendar una implementación, el administrador debe distinguir un plan personal de las ofertas para organizaciones y empresas.
:::

## Lo que necesita saber

### Acceso individual y control de la organización

La selección de un plan de Copilot comienza por determinar quién es titular de la suscripción y quién debe administrarla. Los planes individuales están diseñados para el acceso propio de una persona. Pro ofrece a una persona un acceso más amplio a modelos y una asignación mensual de créditos de IA. Pro+ incluye las funciones de Pro y una asignación mayor. Estos planes son adecuados para un desarrollador que toma una decisión individual, sujeto a las políticas de la organización que puedan aplicarse a su cuenta.

Copilot Business es la opción para organizaciones que necesitan administración centralizada. Los administradores pueden asignar puestos a los miembros de la organización y gestionar los controles de políticas y uso. Esto resulta pertinente cuando las áreas de compras, seguridad e ingeniería necesitan un único límite de gobernanza. La distinción clave es el control administrativo, no la afirmación de que todas las funciones sean diferentes. Business ofrece muchos de los mismos tipos de asistencia para la programación que se encuentran en los planes individuales, y añade control a nivel de organización.

Copilot Enterprise está diseñado para empresas que usan GitHub Enterprise Cloud. Incluye las capacidades de Business y añade capacidades empresariales. El propietario de la empresa toma la decisión sobre el plan para las organizaciones que forman parte de ella. Por lo tanto, un administrador de equipo no debe tratar una implementación empresarial como una compra aislada del equipo cuando la empresa ya gobierna el acceso a Copilot.

### Las políticas forman parte de la decisión

La administración centralizada no significa que todas las funciones estén disponibles automáticamente. La disponibilidad de funciones y modelos puede estar sujeta a las políticas de los administradores y a los controles de gastos. Los administradores deben confirmar qué capacidades están habilitadas, qué reglas de uso se aplican y quién puede asignar puestos. Es posible que los usuarios individuales vean una función limitada por la política de la organización o que no tengan una función disponible con otro plan.

Una comparación fiable separa el alcance del plan de los nombres de las funciones. Pregunte quién paga, quién asigna el acceso, quién establece las políticas y si la organización pertenece a una empresa. Después, compare la elegibilidad de funciones y modelos con la documentación vigente. Evite usar los nombres de los planes como sinónimo de un modelo específico, ya que la disponibilidad cambia y las políticas pueden limitarla aún más.

### Controles de uso y costos

Los planes para organizaciones y empresas tienen facturación basada en puestos y acuerdos de créditos de IA descritos en la documentación vigente de los planes. Esos datos pueden cambiar, por lo que los administradores deben consultar la página de facturación actualizada antes de elaborar un presupuesto. En la práctica, defina las reglas de asignación de puestos y supervise los controles de uso antes de una implementación amplia. Un piloto puede revelar si el modelo de políticas se ajusta a la forma de trabajar de los equipos sin conceder acceso a todos los empleados de una vez.

El límite de la licencia también afecta al soporte. Cuando un usuario deja un equipo, un administrador puede recuperar un puesto administrado por la organización conforme al proceso de esta. La suscripción personal de un usuario la administra ese mismo usuario. Establecer claramente quién es el responsable reduce la incertidumbre durante la baja y las auditorías.

## Cómo funciona en la práctica

La empresa confirma primero que sus repositorios y su organización están alojados en GitHub Enterprise Cloud y, luego, evalúa Business en función de los requisitos de Enterprise. Un administrador revisa la configuración de Copilot de la organización, elige los valores de política predeterminados previstos y concede puestos a un grupo piloto. Los desarrolladores reciben acceso a través de la organización en lugar de comprar suscripciones individuales. Antes de aumentar los puestos asignados, el equipo comprueba los modelos aprobados, los controles de uso y los procedimientos de soporte.

Una comparación para el área de compras debe registrar los criterios concretos de decisión, en lugar de una etiqueta imprecisa:

## Comparación

| Necesidad | Plan individual | Copilot Business | Copilot Enterprise |
| --- | --- | --- | --- |
| La persona elige su propia suscripción | Se ajusta al modelo de titularidad personal | La organización asigna el acceso | La empresa gobierna la elección del plan |
| Política centralizada de la organización | No es el límite principal del plan | Administración centralizada y controles de políticas | Incluye las capacidades de Business |
| Capacidades específicas para empresas | No es la base de selección | Capacidades de organización | Capacidades empresariales adicionales |
| Revisión antes de la implementación | Compruebe la elegibilidad personal y las políticas | Confirme la configuración de la organización y los puestos | Confirme la titularidad y la elegibilidad de la empresa |

Para este escenario, el administrador documenta Business como opción inicial porque la necesidad indicada es controlar los puestos y las políticas en toda la organización. El propietario de la empresa debe comprobar si los requisitos a nivel empresarial o un contrato vigente hacen que Enterprise sea el ámbito adecuado. Nadie debe deducir la respuesta únicamente del número de empleados.

### Traducir los requisitos en una revisión del plan

Una revisión útil comienza por describir los controles necesarios como comprobaciones observables. Por ejemplo, “el área de seguridad debe controlar el acceso” debe convertirse en preguntas sobre quién concede y revoca puestos, dónde se establecen las políticas y si un administrador puede restringir funciones. La “elaboración de informes empresariales” debe validarse con la documentación empresarial vigente, en lugar de darse por sentada a partir del nombre de un plan. Así, la conversación se mantiene vinculada a las necesidades operativas.

La página de comparación de planes es una referencia dinámica. Puede cambiar la matriz de funciones, la disponibilidad de modelos, las asignaciones y las condiciones comerciales. El método de razonamiento estable consiste en identificar primero el límite de la cuenta y, luego, verificar la función que importa actualmente. Si un equipo requiere un modelo específico, el administrador comprueba tanto la elegibilidad del plan como la configuración de las políticas. Si un flujo de trabajo requiere la revisión de código de Copilot, verifica si la combinación del plan y el editor la admite.

Los administradores también deben distinguir la asignación de puestos del acceso a un repositorio. Una licencia de Copilot no concede permisos a repositorios de GitHub. El acceso a los repositorios sigue rigiéndose por los roles y las políticas habituales de la organización o la empresa. Del mismo modo, elegir un plan no exime al equipo de su responsabilidad de revisar los cambios generados, proteger los secretos ni seguir prácticas seguras de desarrollo.

Para un piloto, registre el grupo de prueba, la política prevista, quién es responsable de la aprobación y la fecha de revisión. Pida a los participantes que confirmen que las funciones esperadas aparecen en su editor compatible. Recopile pruebas de la configuración y del uso real, y ajuste las políticas antes de asignar puestos a más personas. Cuando un usuario tenga acceso por varias vías, aclare qué organización es titular del puesto y qué políticas se aplican. Esto evita atribuir el comportamiento de una cuenta al plan equivocado.

Los detalles de precios no son un criterio duradero para elegir un plan. Pueden variar según el método de facturación y cambiar con el tiempo. El objetivo del examen es distinguir los ámbitos individual, Business y Enterprise, además de comprender la función de las políticas. El administrador encargado de la implementación debe consultar las páginas de compra vigentes para conocer los importes exactos y la elegibilidad.

### Diagnóstico práctico: relacionar la necesidad de gobierno con el límite de cuenta

La empresa tiene 38 desarrolladores y quiere que compras asigne y retire accesos de forma centralizada. El número de personas por sí solo no distingue Business de Enterprise. Primero confirma si la organización ya está gobernada por GitHub Enterprise Cloud y si se necesitan capacidades de nivel enterprise o existe un contrato. Si la necesidad concreta es gestionar puestos y políticas en la organización, Business es una opción inicial pertinente. Enterprise entra en la comparación cuando quien posee el enterprise debe gobernar organizaciones o el equipo necesita una capacidad enterprise documentada.

Antes del piloto, anota las comprobaciones observables: quién asigna y retira puestos, dónde se establece la política de funciones, qué capacidades pueden usar los miembros del piloto y cómo se controla el uso. Confirma la combinación de plan y política con la documentación actual antes de prometer acceso a modelos o preparar presupuesto. Los permisos de repository son un control separado; una licencia de Copilot no da acceso a repositorios.

:::predict Evidencia: compras quiere puestos asignados por la organización y una política de funciones gestionada centralmente para 38 desarrolladores. La empresa ya utiliza GitHub Enterprise Cloud, pero el equipo no ha establecido la necesidad de capacidades enterprise adicionales. ¿El número de personas exige Enterprise automáticamente?
No. El tamaño del equipo no establece el límite del plan. Compara Business para las necesidades indicadas de puestos y política a nivel de organización; después pide a quien posee el enterprise confirmar si los requisitos específicos o un contrato existente hacen que Enterprise sea el ámbito adecuado. Antes del despliegue, confirma la elegibilidad actual de funciones y los ajustes de política.
:::

:::warning Errores comunes
- Tratar Pro como una licencia para organizaciones porque lo usan muchos empleados. Distinga la titularidad individual de los puestos asignados de forma centralizada.
- Suponer que Business y Enterprise son intercambiables. Enterprise está destinado a clientes de GitHub Enterprise Cloud e incluye capacidades empresariales adicionales.
- Suponer que todos los modelos o funciones están habilitados de forma predeterminada. Revise las políticas de los administradores y los controles de gastos.
- Elaborar un presupuesto a partir de capturas de pantalla antiguas o precios recordados. Consulte la documentación vigente sobre planes y facturación.
- Conceder acceso a todos los miembros antes de revisar las políticas. Realice un piloto con un grupo definido y verifique la experiencia real.
:::

:::exam-lens Enfoque del examen
- Identifique si la necesidad corresponde al acceso personal, al control de la organización o a capacidades empresariales.
- Reconozca la administración centralizada y el control de políticas como propósitos del plan Business.
- Reconozca que Enterprise incluye las capacidades de Business y añade funciones empresariales.
- Tenga en cuenta las políticas de los administradores y los controles de gastos al evaluar la disponibilidad de funciones.
:::

## Resumen

- Los planes individuales son principalmente propiedad de una persona y los elige esa persona.
- Business permite gestionar puestos de la organización, así como controles de políticas y uso.
- Enterprise añade capacidades empresariales para clientes elegibles de GitHub Enterprise Cloud.
- Los propietarios de empresas toman decisiones sobre los planes para las organizaciones que forman parte de ellas.
- Verifique la elegibilidad, las políticas y los detalles de facturación vigentes antes de la implementación.
