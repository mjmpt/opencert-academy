---
id: ghf-l-034
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.4
lang: es
title: GitHub Marketplace como punto de extensión controlado
summary: Marketplace ayuda a los equipos a descubrir extensiones de GitHub.
origin: ai-draft
sources:
- url: https://docs.github.com/en/apps/github-marketplace/github-marketplace-overview/about-github-marketplace-for-apps
  title: About GitHub Marketplace for apps
  checked: '2026-12-13'
  expect:
  - GitHub Marketplace connects you to developers who want to extend and improve their GitHub workflows
- url: https://docs.github.com/en/apps/using-github-apps/installing-a-github-app-from-github-marketplace-for-your-organizations
  title: Installing a GitHub App from GitHub Marketplace for your organizations
  checked: '2026-12-13'
  expect:
  - During the installation process, GitHub will tell you which permissions the GitHub App requested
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
Un equipo de operaciones de software quiere una integración de análisis de código de GitHub Marketplace. La persona responsable de seguridad pregunta a qué repositorios puede acceder y quién aprueba la instalación. El equipo debe entender Marketplace como una forma de descubrir herramientas y el flujo de instalación como una decisión de acceso.
:::

## Lo que necesita saber

### Propósito de Marketplace

GitHub Marketplace es un catálogo donde los desarrolladores pueden descubrir extensiones para los flujos de trabajo de GitHub. Sus listados de aplicaciones incluyen GitHub Apps y aplicaciones OAuth, mientras que Actions son componentes de automatización reutilizables. Un listado de Marketplace ayuda al equipo a encontrar una herramienta y revisar su descripción, editor y detalles de configuración. No certifica que la herramienta sea adecuada para todas las organizaciones. La persona compradora sigue siendo responsable de evaluar al editor, el acceso solicitado, el tratamiento de los datos, el soporte y la adecuación a las políticas. Un listado es un canal de descubrimiento y distribución, no un sustituto de la revisión técnica.

### Aplicaciones y Actions

Una GitHub App se integra con GitHub mediante una instalación en una cuenta o una organización. La instalación otorga a la aplicación los permisos que se muestran durante la configuración y puede limitar el acceso a los repositorios. Una aplicación OAuth sigue un modelo de autorización que le permite actuar en nombre de un usuario dentro de los ámbitos concedidos. Una GitHub Action es código que se usa en la automatización de flujos de trabajo y que a menudo se referencia desde un archivo de flujo de trabajo. Todos estos productos pueden ampliar el trabajo en GitHub, pero su configuración, identidad y permisos son distintos. Un equipo que busca un paso para un flujo de trabajo puede evaluar una Action; un servicio que responde a eventos de repositorio puede ser una GitHub App.

### Marketplace no reemplaza la gobernanza

Las políticas de la organización determinan quién puede instalar o aprobar herramientas. Una persona que puede explorar un listado quizá no tenga permiso para instalarlo. Para una instalación en una organización, quien instala selecciona una cuenta, revisa los precios y las condiciones, si corresponde, elige todos los repositorios o un subconjunto seleccionado cuando se ofrece esa opción, e inspecciona los permisos solicitados. Una aplicación puede solicitar permisos de organización además de permisos de repositorio. Revise el conjunto completo de permisos y el uso previsto antes de aprobar. Conceda acceso solo a los repositorios necesarios para el caso de uso cuando el flujo de instalación admita esa opción.

### Revisión operativa

Trate una integración como una dependencia con una persona responsable. Identifique qué eventos recibe, qué datos puede leer, qué escrituras puede realizar y cómo se elimina su acceso. Compruebe si el proveedor documenta la retención de datos y la gestión de incidentes. Establezca una fecha de renovación o revisión periódica para los planes de pago y los permisos. Si la integración ya no es necesaria, desinstálela y verifique que se retiren las credenciales o los webhooks asociados. Marketplace facilita el descubrimiento y la comparación, pero no gestiona el proceso de cambios de la organización.

### Adecuación y límites

Marketplace resulta útil cuando un equipo quiere encontrar una extensión mantenida que cuente con una ruta de integración documentada con GitHub. Puede reducir el trabajo necesario para descubrir herramientas, comparar opciones de configuración y gestionar algunas compras. No garantiza la seguridad, la compatibilidad, el tiempo de actividad ni el soporte del proveedor. Las funciones pueden cambiar y los planes pueden variar. La decisión pertinente es si la función de la herramienta y el acceso solicitado se ajustan a una necesidad documentada. Prefiera una integración con permisos limitados y una persona responsable del servicio identificada, en lugar de una instalación amplia por comodidad.

## Cómo funciona en la práctica

Se pide a una persona de ingeniería de seguridad que instale una aplicación de revisión de código para una prueba piloto. La solicitud indica tres repositorios, pero la pantalla de instalación ofrece acceso a todos los repositorios o a un subconjunto seleccionado. La persona de ingeniería registra quién es responsable del negocio y compara los permisos de lectura y escritura solicitados por la aplicación con la tarea del piloto. Si la aplicación solo necesita informar de hallazgos, un permiso de escritura que no esté relacionado con los informes requiere una explicación antes de la aprobación.

La persona operadora abre el listado, lee la información del editor y los detalles de configuración, elige la cuenta de la organización y revisa los permisos solicitados. Selecciona solo los repositorios del piloto cuando esa opción está disponible. Luego, el equipo registra a la persona responsable de la instalación y la fecha de revisión. Después del piloto, la persona responsable comprueba si la integración sigue siendo necesaria y elimina el acceso si la prueba finaliza. Este flujo convierte el descubrimiento en Marketplace en una decisión de instalación controlada.

| Necesidad | Función de GitHub adecuada | Relación con el origen |
|---|---|---|
| Encontrar una extensión | Listado de Marketplace | Canal de descubrimiento y configuración |
| Automatizar un paso del flujo de trabajo | GitHub Action | Se referencia desde la configuración del flujo de trabajo |
| Integrar un servicio externo | GitHub App | Se instala con permisos revisados |

### Marketplace como contexto de adquisición

Marketplace también puede integrar las compras y la configuración en un flujo reconocible. Un listado puede ofrecer un plan gratuito o de pago, y una compra puede estar asociada a una cuenta. El equipo debe determinar si una instalación propuesta crea una dependencia recurrente o un compromiso financiero. La persona responsable técnica y la responsable del presupuesto pueden ser distintas. Registre ambas responsabilidades antes de que un piloto se convierta en una integración de producción. El catálogo es útil para comparar las extensiones disponibles, pero no determina el umbral de adquisición ni la cadena de aprobación de la organización.

Quien revisa también debe distinguir entre la persona propietaria del listado y la organización que instala la aplicación. El editor mantiene el producto. La organización que instala elige el contexto de la cuenta, el ámbito de los repositorios y el acceso concedido. Si el proveedor cambia el producto o los requisitos de permisos, la organización necesita una forma de reevaluar la decisión. Una entrada breve en el inventario puede incluir el listado, la persona responsable de la instalación, los repositorios, la finalidad aprobada y la fecha de revisión. Así es más fácil planificar futuras eliminaciones o cambios de ámbito.

### Ejemplo de revisión de permisos

Suponga que un asistente para solicitudes de cambios pide permiso para leer código y escribir comentarios en solicitudes de cambios. Esos permisos podrían corresponder a la función de proporcionar comentarios de revisión en línea. Si también solicita acceso a los miembros de la organización o a la administración del repositorio, quien revisa debe preguntar qué función del producto requiere esas capacidades. La respuesta debe ser específica y estar documentada. Si la explicación no se corresponde con el permiso solicitado, detenga el proceso y solicite una configuración más limitada o una herramienta alternativa. El entusiasmo de un usuario por una función no demuestra que sea necesario conceder un acceso amplio.

Algunas integraciones solicitan acceso a todos los repositorios porque así la configuración es más sencilla. La comodidad debe sopesarse frente a la exposición. Una instalación con acceso a repositorios seleccionados puede reducir el alcance del impacto si una aplicación está mal configurada o se ve comprometida. Empiece con un repositorio piloto, verifique el comportamiento esperado y amplíe el acceso solo cuando la persona responsable tenga pruebas de que se necesita acceso adicional. Este es un control administrativo general, no una afirmación de que todas las aplicaciones admitan todas las opciones de ámbito.

### El contexto de la cuenta importa

Una instalación personal no es intercambiable con una instalación en una organización. El destino de la instalación determina qué repositorios y ajustes de la cuenta quedan dentro del ámbito. Para una organización, puede que una persona necesite autoridad adecuada en la organización para instalar la aplicación. Las políticas de facturación y aprobación también pueden diferir del uso personal. Verifique el selector de cuentas antes de completar la configuración. Incluso una aplicación adecuada, si se instala en la cuenta equivocada, puede crear un problema de acceso o facturación.

En una aplicación OAuth, el paso de autorización concede a la aplicación la capacidad de actuar en nombre del usuario dentro de los ámbitos solicitados. Es posible instalar una aplicación sin autorizarla, y autorizarla sin instalarla. Mantenga clara esta distinción al investigar una solicitud de integración. Pregunte qué recursos necesita la integración y si funciona como instalación o como usuario. Así se evita que el equipo trate todas las pantallas de configuración de Marketplace como si siguieran el mismo modelo de permisos.

:::predict Evidencia: una herramienta de pull requests propuesta necesita leer código y escribir comentarios de revisión, pero su ficha también solicita acceso a miembros de organización y administración de repositorios sin una necesidad de producto indicada. El piloto incluye tres repositorios. ¿Cuál es una decisión de instalación adecuada?
Respuesta: pausa para verificar quién publica y pedir una justificación concreta o una configuración de permisos más reducida; después limita una instalación aprobada a los tres repositorios piloto si se admite. No confundas aparecer en Marketplace con una certificación de seguridad.
:::

:::warning Errores comunes
- **Suponer que un listado garantiza la seguridad.** Revise el editor y los permisos antes de la instalación.
- **Conceder acceso a todos los repositorios por defecto.** Limite el acceso a la tarea cuando sea posible.
- **Confundir instalación con autorización de usuario.** Revise cada paso de acceso por separado.
- **Dejar una integración sin responsable.** Asigne un equipo y una fecha de revisión.
:::

:::exam-lens Enfoque del examen
- Identifique Marketplace como un catálogo de GitHub Apps y Actions.
- Distinga la instalación de una aplicación de su autorización.
- Evalúe el ámbito de los repositorios y los permisos solicitados.
:::

## Resumen

- Marketplace ayuda a los equipos a descubrir extensiones de GitHub.
- Los listados no sustituyen la revisión de seguridad y políticas.
- El ámbito de instalación y los permisos deben corresponder a la tarea.
- Asigne a una persona responsable de revisar el acceso continuo.
