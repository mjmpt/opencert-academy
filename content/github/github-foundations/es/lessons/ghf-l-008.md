---
exam: github-foundations
lang: es
id: ghf-l-008
title: Asigne funciones operativas distintas a los archivos del repositorio
summary: Use los archivos README, LICENSE, CONTRIBUTING, CODEOWNERS y SECURITY para explicar un proyecto, establecer expectativas,
  dirigir las revisiones e informar vulnerabilidades.
---

## Escenario

Una cooperativa de software está preparando un repositorio público para una herramienta interna que quizá acepte contribuciones externas más adelante. Los nuevos usuarios pueden encontrar el código fuente, pero no saben cómo instalarlo, qué permisos otorga su licencia, dónde informar vulnerabilidades ni qué equipo revisa un cambio. La persona responsable del mantenimiento necesita un pequeño conjunto de archivos del repositorio que responda esas preguntas en el lugar donde los colaboradores ya buscan.

## Lo que necesita saber

### Un repositorio es más que una carpeta de código

Un repositorio de GitHub contiene archivos y su historial de revisiones. También puede contener contexto de colaboración, incluidas incidencias y solicitudes de incorporación de cambios. Los archivos de un repositorio se versionan junto con el proyecto, por lo que un cambio en las indicaciones para colaboradores se puede revisar y rastrear igual que un cambio en el código. Los archivos de metadatos habituales resuelven problemas distintos. Son útiles en conjunto, pero ninguno sustituye a los demás.

Un README presenta el proyecto y ofrece a los lectores los primeros pasos prácticos. Puede describir el propósito, los requisitos previos, la instalación, el uso básico, las vías de soporte y los enlaces a documentación más detallada. Un README debería responder rápidamente si el proyecto es pertinente y cómo empezar. No constituye una concesión de licencia vinculante, un proceso completo para incidentes de seguridad ni una política exhaustiva para colaboradores.

Un archivo LICENSE comunica las condiciones bajo las cuales otras personas pueden usar, modificar y distribuir el proyecto. Sin una licencia claramente seleccionada, los visitantes no deberían inferir que tienen permiso para reutilizar material protegido por derechos de autor solo porque el repositorio sea público. La persona responsable del mantenimiento debería seleccionar una licencia adecuada para el proyecto y la organización, e incluir el texto de la licencia según lo que esta requiera. Una frase en el README como «puede usarlo libremente» no sustituye la selección y publicación de las condiciones reales.

Las indicaciones de CONTRIBUTING explican cómo proponer cambios. Pueden abarcar el informe de incidencias, las expectativas para ramas y solicitudes de incorporación de cambios, las pruebas, las convenciones de código, la documentación y la revisión. Reducen las dificultades al hacer que el proceso esperado esté disponible antes de que un colaborador envíe su trabajo. Las indicaciones deberían reflejar el flujo de trabajo real del proyecto. Una instrucción obsoleta para ejecutar un comando de pruebas inexistente dificulta las contribuciones y debilita la confianza.

### La propiedad y la seguridad tienen propósitos distintos

Un archivo CODEOWNERS identifica a las personas o los equipos responsables de las rutas del código. GitHub puede usar esta información para solicitar revisiones a los responsables del código cuando una solicitud de incorporación de cambios modifica archivos incluidos, según la configuración del repositorio y la protección de ramas. Es un mecanismo de asignación. Por sí solo, no concede acceso de escritura, no aprueba un cambio ni garantiza que haya una persona revisora disponible. Mantenga los patrones y los nombres de equipos alineados con la propiedad real, y evite asignar a un único equipo sobrecargado la responsabilidad de todas las rutas sin una razón operativa.

Un archivo SECURITY, normalmente llamado SECURITY.md, indica a las personas cómo informar una vulnerabilidad. Puede dirigir a quienes informan a un canal privado y establecer expectativas para la divulgación responsable. Una incidencia pública suele ser un lugar inadecuado para divulgar una vulnerabilidad sin corregir, ya que los detalles podrían exponer a los usuarios antes de que haya una solución. Una política de seguridad debería proporcionar una vía operativa y mantenerse actualizada cuando cambie el equipo o el proceso de respuesta. No demuestra que el proyecto sea seguro, no reemplaza el desarrollo seguro ni promete un plazo de respuesta, salvo que el equipo de mantenimiento pueda cumplirlo.

| Archivo | Pregunta principal del lector | Qué no sustituye |
|---|---|---|
| README | ¿Qué es este proyecto y cómo empiezo? | Las condiciones de la licencia o una política detallada para informar sobre seguridad |
| LICENSE | ¿Qué permisos y condiciones se aplican a la reutilización? | Las instrucciones de instalación o el flujo de trabajo para colaboradores |
| CONTRIBUTING | ¿Cómo debería proponer y validar un cambio? | El control de acceso o una aprobación automática |
| CODEOWNERS | ¿Quién debería revisar los cambios en estas rutas? | Los roles del repositorio o la protección de ramas |
| SECURITY | ¿Cómo puedo informar una vulnerabilidad de forma responsable? | Las pruebas de seguridad o la capacidad de respuesta ante incidentes |

Estos archivos pueden enlazarse entre sí. El README puede enlazar a la licencia, la guía para colaboradores y la política de seguridad. Una guía para colaboradores puede explicar que CODEOWNERS genera solicitudes automáticas de revisión y señalar que la aprobación obligatoria se configura por separado. Los enlaces deberían usar rutas que funcionen desde la raíz del repositorio y revisarse cuando se muevan los archivos.

## Cómo funciona en la práctica

La cooperativa crea una lista de revisión para la primera versión del repositorio. El README indica que la herramienta recopila comprobaciones del estado de los servicios, especifica las plataformas compatibles y proporciona una forma segura de configurarla localmente. Enlaza a la guía de implementación en lugar de duplicar todos los detalles operativos. El archivo LICENSE contiene el texto de la licencia seleccionada después de que la organización confirma que tiene autoridad para publicar esa elección. CONTRIBUTING explica cómo abrir una incidencia, crear una rama, ejecutar el formateo y las pruebas, y enviar una solicitud de incorporación de cambios.

El equipo es responsable de `src/api/`, mientras que el equipo de plataforma es responsable de `deploy/`. Un archivo CODEOWNERS puede expresar esas rutas y equipos, por ejemplo:

```text
/src/api/       @cooperative/api-maintainers
/deploy/        @cooperative/platform
```

Los identificadores exactos de los equipos deben existir y estar visibles para el repositorio. La persona administradora comprueba que la configuración de revisión del repositorio exija la aprobación prevista, si ese es un objetivo de la política. Añadir CODEOWNERS por sí solo no convierte todas las revisiones solicitadas en aprobaciones obligatorias. Luego, el equipo añade SECURITY.md con una vía privada de información que supervisa. Antes de publicar, las personas responsables del mantenimiento prueban todos los enlaces y confirman que el contacto de seguridad no exponga un buzón personal o abandonado.

Esta configuración ofrece una primera acción útil a distintos lectores. Un usuario lee el README. Un desarrollador que busca reutilizar el proyecto lee LICENSE. Un colaborador sigue CONTRIBUTING. Una persona revisora entiende la propiedad mediante CODEOWNERS. Un investigador de seguridad usa SECURITY. También proporciona un registro de auditoría: los cambios en estos archivos aparecen en confirmaciones habituales y se pueden revisar durante una solicitud de incorporación de cambios.

### Mantenga las indicaciones veraces

Revise los archivos cuando cambien las responsabilidades, haya versiones importantes y cambien los procesos. Por ejemplo, cuando un repositorio se traslada a un monorepositorio, los patrones antiguos de CODEOWNERS pueden dejar de coincidir silenciosamente con las rutas previstas. Cuando un proyecto cambia las herramientas de pruebas, actualice el comando para colaboradores. Si cambia el canal de respuesta, actualice SECURITY.md antes de retirar la vía anterior. Cada archivo debería describir un proceso que alguien pueda seguir realmente hoy.

## Errores comunes

- **Tratar la visibilidad pública como si fuera una licencia.** Publique una licencia explícita cuando se pretenda permitir la reutilización.
- **Incluir todos los detalles de configuración en el README.** Mantenga útil la presentación y enlace a guías técnicas actualizadas.
- **Suponer que CODEOWNERS exige aprobación por sí solo.** Configure las protecciones de revisión del repositorio para exigir aprobaciones.
- **Publicar una política de seguridad sin una vía supervisada.** Verifique que el canal privado de información llegue a un equipo responsable.
- **Copiar instrucciones para colaboradores de otro proyecto.** Valide los comandos y las expectativas con el flujo de trabajo real de este repositorio.

## Enfoque del examen

- Distinga el público y el propósito de README, LICENSE, CONTRIBUTING, CODEOWNERS y SECURITY.
- Reconozca que CODEOWNERS dirige las solicitudes de revisión, mientras que la configuración del repositorio controla las aprobaciones obligatorias.
- Identifique por qué la visibilidad pública no concede derechos de reutilización sin las condiciones de una licencia.
- Asocie las indicaciones para informar vulnerabilidades con SECURITY.md, no con un proceso general para colaboradores.

## Resumen

- Los archivos de metadatos del repositorio responden preguntas distintas de usuarios, sobre aspectos legales, de colaboración, propiedad y seguridad.
- Mantenga cada archivo conciso, preciso y enlazado desde el README cuando resulte útil.
- CODEOWNERS facilita la asignación de revisiones; por sí solo no concede acceso ni exige aprobación.
- SECURITY.md debería proporcionar una vía privada y utilizable para informar vulnerabilidades.
