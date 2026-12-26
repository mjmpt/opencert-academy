---
id: ghf-l-016
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-3.4
lang: es
title: Elija una opción para compartir código y documentación de proyectos
summary: Compare Gists, los wikis de repositorios y GitHub Pages cuando un equipo necesite compartir fragmentos, mantener guías de proyectos o
  publicar un sitio estático.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/writing-on-github/editing-and-sharing-content-with-gists/creating-gists
  title: Creating gists
  checked: '2026-12-13'
  expect:
  - Gists provide a simple way to share code snippets
- url: https://docs.github.com/en/communities/documenting-your-project-with-wikis/about-wikis
  title: About wikis
  checked: '2026-12-13'
  expect:
  - host documentation for your repository in a wiki
- url: https://docs.github.com/en/pages/getting-started-with-github-pages/about-github-pages
  title: What is GitHub Pages?
  checked: '2026-12-13'
  expect:
  - static site hosting service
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
Durante una semana de lanzamiento, un pequeño proveedor de software recibe tres solicitudes. El equipo de soporte quiere un ejemplo breve de un comando reproducible, los ingenieros necesitan una guía duradera sobre la arquitectura del servicio y el equipo de marketing quiere un sitio público con información sobre el estado y los productos. El equipo debe elegir una función de GitHub para compartir cada elemento sin tratar una URL pública como un control de acceso.
:::

## Lo que necesita saber

### Gists permiten compartir archivos específicos

Un Gist es adecuado para uno o varios fragmentos de código, notas o archivos pequeños que se benefician de una página que se pueda compartir directamente. GitHub documenta que cada Gist es un repositorio de Git, por lo que se puede clonar y bifurcar. Esto permite conservar el historial de revisiones y reutilizar el contenido sin convertir el fragmento en un repositorio de proyecto completo. Un ingeniero de soporte puede publicar una reproducción mínima y luego actualizar el mismo Gist cuando cambie el ejemplo.

GitHub distingue entre Gists públicos y secretos. Los Gists públicos aparecen en Discover y son visibles para otros usuarios. Un Gist secreto no aparece allí, pero cualquier persona que conozca o reciba su URL puede verlo. Por lo tanto, «secreto» significa que no aparece en los listados, no que sea privado. No incluya credenciales, registros de clientes, hallazgos de seguridad ni código fuente confidencial en un Gist secreto. Para material sensible, utilice un repositorio privado aprobado u otro sistema controlado.

Un Gist no es un portal de documentación general. Funciona bien para un ejemplo pequeño y autónomo. Es menos adecuado para un manual mantenido con navegación, responsables y varios temas relacionados. Antes de compartir un ejemplo de código, quite los tokens y los nombres de host internos, compruebe que los valores de muestra sean seguros y explique el entorno esperado.

### Los wikis mantienen guías extensas del proyecto junto al repositorio

Un wiki de repositorio está diseñado para la documentación de ese proyecto. Los equipos pueden usarlo para instrucciones de uso, notas de diseño o principios que excedan el contenido del README. El README ofrece una orientación rápida; el wiki puede contener material más extenso. Las páginas del wiki utilizan edición y contribuciones respaldadas por Git, lo que ofrece a los responsables de mantenimiento un lugar conocido para revisar el conocimiento compartido del proyecto.

Un wiki está asociado con su repositorio, lo que aclara la relación para los colaboradores que ya trabajan allí. Esa asociación no garantiza que la información esté actualizada. Asigne una persona responsable, revise las páginas operativas después de los lanzamientos y agregue desde el README enlaces a las páginas que necesita un nuevo colaborador. Un wiki no es automáticamente un sitio de producto renderizado con una arquitectura de información personalizada. Considere un marco de documentación independiente o un sitio de Pages cuando la audiencia y las necesidades de publicación sean distintas de las de los colaboradores del repositorio.

### Pages publica sitios web estáticos a partir del contenido del repositorio

GitHub Pages aloja un sitio web directamente desde un repositorio. El servicio publica archivos HTML, CSS y JavaScript, y puede ejecutar opcionalmente un proceso de compilación. Esto permite crear un sitio de proyecto, personal u organización. Un equipo puede mantener los archivos fuente bajo control de versiones y usar un flujo de trabajo de implementación para publicar un sitio estático generado.

Pages está destinado al contenido estático. El código del navegador puede hacer que un sitio sea interactivo, pero Pages no ejecuta una aplicación del lado del servidor ni proporciona una base de datos. No diseñe una consola privada de soporte ni un servicio que gestione credenciales para que funcione únicamente como sitio de Pages. Elija un host de aplicaciones para el procesamiento del lado del servidor. Compruebe la visibilidad del repositorio y la configuración de publicación de Pages antes de incluir material en un sitio, y revise el resultado publicado como visitante externo.

Las tres funciones se parecen porque todas pueden exponer información relacionada con un proyecto. Decida según la forma y el ciclo de vida del contenido: un fragmento, un manual del proyecto o un sitio web. En todos los casos, utilice los permisos del repositorio y el sistema de alojamiento adecuado para proteger la información que no debe ser pública.

## Cómo funciona en la práctica

La persona responsable de soporte tiene un ejemplo que muestra cómo llamar a una API pública. La persona responsable de ingeniería mantiene el manual de implementación. El equipo de marketing mantiene un sitio estático con notas de lanzamiento y enlaces. Una decisión práctica sobre dónde publicar cada contenido sería la siguiente:

| Necesidad | Función adecuada | Pregunta de revisión |
|---|---|---|
| Un ejemplo específico o un archivo pequeño | Gist | ¿Es seguro compartir cada valor con cualquier persona que obtenga la URL? |
| Guías extensas para colaboradores del repositorio | Wiki | ¿Quién se responsabiliza de la precisión después de cada lanzamiento? |
| Un sitio estático con navegación | GitHub Pages | ¿El resultado es estático y la fuente de publicación es la prevista? |

Para el ejemplo de soporte, cree un Gist solo después de reemplazar las credenciales reales y los identificadores de clientes por valores claramente ficticios. Elija la visibilidad pública si es apropiado que el contenido pueda descubrirse ampliamente. Elija la visibilidad secreta solo cuando baste con que la URL no aparezca en los listados; no la trate como un límite de autorización. Envíe el enlace con una breve explicación de los requisitos previos que se probaron.

Para el manual de implementación, agregue una página del wiki organizada en torno a las tareas operativas del equipo. Incluya un enlace desde el README y agregue en el cuerpo la versión de lanzamiento o la fecha de revisión. Pida a otra persona responsable de mantenimiento que verifique los comandos con la implementación actual. Si un cambio afecta a un comando, actualice el wiki durante el mismo periodo de cambios que el código o la nota de lanzamiento.

Para el sitio de marketing, almacene el código fuente del sitio en un repositorio y configure Pages para publicar la rama prevista o el resultado del flujo de trabajo. Revise los enlaces, recursos y contenido generados en la URL publicada. Un sitio estático también puede contener información desactualizada o expuesta por accidente, por lo que sigue siendo necesario revisar lo que se publica.

:::predict Un equipo tiene un ejemplo reutilizable pequeño, un manual interno de mantenimiento y un sitio de documentación público. ¿Deben publicarse los tres en un Gist público?
No. Un Gist puede servir para el ejemplo compartible. Mantén el manual en un espacio de proyecto con acceso controlado y publica solo material público aprobado mediante Pages. Verifica por separado el acceso a cada destino.
:::

```oca-lab
{
  "id": "ghf-016-review",
  "type": "branch",
  "title": "Elegir un destino de documentación",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Quienes mantienen el proyecto necesitan una colección de páginas de referencia editables asociadas a él. El repository tiene Wikis habilitado. ¿Qué opción encaja?",
      "choices": [
        {
          "label": "Usa la Wiki del repository y verifica quién puede leerla y editarla.",
          "verdict": "best",
          "outcome": "Quienes mantienen el proyecto tienen un espacio de referencia.",
          "explain": "Una Wiki puede organizar varias páginas relacionadas con navegación entre ellas.",
          "next": "second"
        },
        {
          "label": "Coloca todo el manual en un fragmento público no relacionado.",
          "verdict": "avoid",
          "outcome": "El manual pierde el contexto de su proyecto previsto.",
          "explain": "Un fragmento público no satisface las necesidades indicadas de acceso y organización."
        }
      ]
    },
    "second": {
      "prompt": "Se aprobó una guía de release separada para el público. El equipo quiere un sitio estático generado desde el contenido del repository. ¿Qué servicio debe evaluar?",
      "choices": [
        {
          "label": "Usa una asignación de issue para publicar el sitio estático.",
          "verdict": "avoid",
          "outcome": "La asignación registra la responsabilidad solamente.",
          "explain": "Una issue puede seguir la tarea de publicación, pero no genera el sitio."
        },
        {
          "label": "Evalúa GitHub Pages y comprueba el sitio publicado como persona lectora.",
          "verdict": "best",
          "outcome": "La guía de release tiene una vía de publicación.",
          "explain": "Pages sirve contenido estático. Comprobar la URL resultante verifica lo que recibe el público."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Tratar un Gist secreto como privado. Cualquier persona que tenga la URL puede verlo, así que utilice una ubicación con control de acceso real para el contenido confidencial.
- Colocar un manual de varias páginas en fragmentos desconectados. Utilice el wiki del repositorio o un sitio de documentación mantenido que incluya navegación.
- Esperar que Pages ejecute código de backend. Publique allí recursos estáticos y aloje el comportamiento del lado del servidor en otro lugar.
- Suponer que la asociación con el repositorio mantiene actualizado el contenido del wiki. Asigne una persona responsable y revíselo después de los cambios pertinentes.
- Publicar el resultado generado de Pages desde una fuente no prevista. Confirme la rama configurada o el artefacto del flujo de trabajo antes de habilitar la publicación.
- Compartir ejemplos antes de quitar los secretos. Revise los fragmentos y archivos estáticos para detectar credenciales, datos de clientes y detalles solo para uso interno.

Antes de elegir, pregunte quién debe mantener el material y cómo llegarán los lectores a él. Un fragmento suele aparecer en una respuesta de soporte y debe ser lo bastante breve para entenderse sin tener que recorrer todo el proyecto. Una página del wiki es más fácil de encontrar junto al código fuente y puede crecer a medida que los responsables de mantenimiento agreguen procedimientos. Un sitio de Pages es más adecuado cuando los lectores necesitan una entrada pública deliberada, con navegación y una presentación coherente. Estas son distinciones operativas, no garantías de corrección ni de confidencialidad. Un enlace puede seguir vigente después de que caduque el ticket original, y un sitio público puede indexarse o copiarse. Indique claramente en el contenido quién es la audiencia prevista, evite publicar información que debería caducar y establezca un proceso de revisión para el material que guíe el trabajo de producción. Si la documentación incluye un comando que modifica la infraestructura, exija el mismo rigor de revisión que para un cambio de código. Si solo explica un concepto estable, puede bastar con una revisión editorial menos rigurosa. En ambos casos, compruebe los enlaces y los ejemplos después de que cambie la función subyacente.
:::

:::exam-lens Enfoque del examen
- Asocie un ejemplo de código pequeño y fácil de compartir con Gists.
- Distinga un Gist secreto que no aparece en los listados de un recurso privado con control de acceso.
- Identifique el wiki de un repositorio como un lugar para documentación extensa y específica del proyecto.
- Reconozca Pages como alojamiento de sitios web estáticos a partir del contenido de un repositorio.
- Seleccione una función según el tamaño del contenido, la audiencia y el comportamiento de publicación.
:::

## Resumen

- Los Gists son repositorios de Git para compartir archivos y fragmentos específicos.
- Los Gists públicos se pueden descubrir; los secretos son accesibles para cualquier persona que tenga su URL.
- Los wikis contienen documentación más extensa asociada con un repositorio.
- Pages publica sitios web estáticos a partir de archivos de un repositorio, opcionalmente después de una compilación.
- Ninguna de estas opciones reemplaza los controles de acceso para el material confidencial.
