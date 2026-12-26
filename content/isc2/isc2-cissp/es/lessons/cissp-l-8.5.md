---
id: cissp-l-8.5
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-8.5
lang: es
title: Definir y aplicar directrices y estándares de codificación segura
summary: Debilidades habituales del código fuente, prácticas de codificación segura como la validación de entradas, la codificación de salidas
  y las consultas parametrizadas, el diseño seguro de API y la seguridad definida por software, convertidos en estándares que los desarrolladores
  pueden seguir y las herramientas pueden comprobar.
origin: ai-draft
sources:
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10 (OWASP)
  checked: 2026-11-25
  expect:
  - web application security risks
- url: https://owasp.org/API-Security/
  title: OWASP API Security Project (OWASP)
  checked: 2026-11-25
  expect:
  - api security
- url: https://cheatsheetseries.owasp.org/cheatsheets/Input_Validation_Cheat_Sheet.html
  title: Input Validation Cheat Sheet (OWASP)
  checked: 2026-11-25
  expect:
  - input validation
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
Los tres equipos de desarrollo de una empresa minorista escriben el código cada uno a su manera. Una revisión de seguridad de sus aplicaciones encuentra consultas SQL construidas por concatenación de cadenas en el código de un equipo, entrada de usuario escrita directamente en las páginas web en otro, y una API que devuelve el pedido de cualquier cliente si se cambia el número de pedido en la URL. El responsable de ingeniería pide a la arquitecta de seguridad que escriba un único estándar de codificación segura para todos los equipos, lo bastante corto para leerlo, lo bastante concreto para que las herramientas lo comprueben y respaldado por ejemplos. Esta lección cubre las debilidades habituales, las prácticas que las previenen y cómo convertirlas en un estándar.
:::

## Lo que necesita saber
### Por qué un estándar

Los desarrolladores cometen los mismos errores en todas partes porque los mismos patrones son fáciles de equivocar. Un **estándar de codificación segura** fija reglas para los lenguajes y los frameworks en uso, ofrece patrones seguros y ejemplos, y se aplica mediante la revisión de código y herramientas automáticas. El OWASP Top 10 es un documento de concienciación sobre los riesgos más críticos de seguridad en aplicaciones web y es un punto de partida habitual, aunque por sí solo no es un estándar completo.

### Debilidades habituales del código fuente

| Debilidad | Qué sale mal | Prevención |
|---|---|---|
| Inyección (SQL, de comandos, LDAP) | La entrada no confiable se trata como código | Consultas parametrizadas, API seguras, validación de entradas |
| Cross-site scripting (XSS) | La entrada no confiable se muestra en el navegador como script | Codificación de salida según el contexto, plantillas que escapan por defecto, política de seguridad de contenido |
| Control de acceso roto | Los usuarios actúan fuera de sus permisos, por ejemplo, leyendo los registros de otros | Comprobaciones de autorización en el servidor en cada petición, denegación por defecto |
| Fallos criptográficos | Cifrado débil o ausente, mala gestión de claves | Algoritmos y bibliotecas aprobados, TLS, gestión de claves |
| Diseño inseguro | Faltan controles de seguridad desde el diseño | Modelado de amenazas, patrones de diseño seguro |
| Configuración incorrecta de seguridad | Valores por defecto, errores detallados, almacenamiento abierto | Configuraciones endurecidas, comprobaciones automáticas |
| Componentes vulnerables | Bibliotecas desactualizadas con fallos conocidos | SCA, política de actualizaciones |
| Fallos de autenticación | Contraseñas débiles, gestión de sesiones rota | Frameworks probados, MFA, gestión segura de sesiones |
| Fallos de integridad | Actualizaciones o deserialización no confiables | Artefactos firmados, deserialización segura |
| Falsificación de petición del lado del servidor (SSRF) | El servidor accede a URL elegidas por el atacante | Listas de permitidos para las peticiones salientes, controles de red |

Otras debilidades clásicas incluyen los **desbordamientos de búfer** en lenguajes sin seguridad de memoria, las **condiciones de carrera** (tiempo de comprobación frente a tiempo de uso), las **credenciales codificadas en el código**, el **manejo inadecuado de errores** que filtra detalles y las **puertas traseras** que quedan en el código.

### Validación de entradas

La hoja de referencia de validación de entradas de OWASP recomienda validar la entrada lo antes posible, en el servidor, usando **listas de permitidos** que definan qué es aceptable (tipo, longitud, formato, rango) en lugar de intentar bloquear patrones malos conocidos. La validación reduce el riesgo, pero no sustituye a la codificación de salida ni a las consultas parametrizadas; es una capa más.

### Codificación de salida

Los datos que se escriben en HTML, en JavaScript, en URL u otros contextos deben codificarse para ese contexto concreto, de modo que el navegador los trate como datos y no como código. Los frameworks modernos hacen gran parte de esto por defecto; el estándar debe prohibir saltárselo sin revisión.

### Diseño seguro de API

Las API exponen directamente la lógica de la aplicación. El proyecto OWASP API Security destaca riesgos como la **autorización rota a nivel de objeto** (acceder a objetos cambiando un ID, como en el escenario), la autenticación rota, la exposición excesiva de datos, la falta de límites de frecuencia y el inventario inadecuado de versiones de la API. Controles:

- autorizar en el servidor cada petición para cada objeto;
- autenticar con protocolos estándar (OAuth 2.0 y OpenID Connect);
- devolver solo los campos necesarios;
- aplicar límites de frecuencia y cuotas;
- validar la entrada contra un esquema;
- mantener un inventario de todas las versiones de la API y retirar las antiguas.

### Prácticas de codificación segura

Más allá de debilidades concretas, se aplican prácticas generales: mínimo privilegio para el código y las cuentas de servicio, fallo seguro (los errores deniegan el acceso), evitar la seguridad por oscuridad, usar bibliotecas probadas en lugar de escribir la propia criptografía, guardar los secretos en gestores de secretos, registrar los sucesos de seguridad sin datos sensibles y mantener el código sencillo y revisado.

### Seguridad definida por software

La **seguridad definida por software** significa que los controles de seguridad se definen y se aplican en código y en configuración: políticas como código, infraestructura como código con comprobaciones de seguridad, barreras automáticas en los pipelines y grupos de seguridad definidos en plantillas. El estándar de codificación también se extiende a este código: se revisa, se prueba y se controla por versiones igual que el código de la aplicación.

### Hacer que el estándar funcione

- Mantenlo corto y específico para la pila tecnológica; enlaza las guías detalladas.
- Incluya ejemplos de "haga esto, no aquello".
- Haga cumplir las reglas con linters y reglas SAST en el IDE y en el pipeline.
- Forme a los desarrolladores y use campeones de seguridad.
- Revíselo y actualícelo a medida que cambian los frameworks y las amenazas.

## Cómo funciona en la práctica

### Extractos del estándar de la empresa minorista

```text
Regla DB-1: todo acceso a la base de datos usa consultas parametrizadas o las API seguras del ORM.
           La concatenación de cadenas con entrada de usuario en las consultas hace fallar la
           compilación (regla SAST).

  No permitido:  query("SELECT * FROM orders WHERE id = " + orderId)
  Obligatorio:   query("SELECT * FROM orders WHERE id = ?", [orderId])

Regla WEB-2: usar las plantillas con escape automático del framework. La salida HTML sin escapar
            requiere un comentario de revisión de seguridad y aprobación.

Regla API-1: todo endpoint que recibe un ID de objeto comprueba que quien llama puede acceder a
            ese objeto. Las pruebas deben incluir una prueba de acceso entre usuarios.

Regla IN-1: validar toda la entrada en el servidor con una lista de permitidos (tipo, longitud,
            formato, rango). Las comprobaciones en el cliente son solo para la usabilidad.

Regla SEC-3: ningún secreto en el código ni en los archivos de configuración. Usar el gestor de
            secretos. El escaneo de secretos bloquea las confirmaciones.

Regla IAC-1: las plantillas de infraestructura deben superar las comprobaciones de políticas
            (sin almacenamiento público, cifrado activado, sin puertos de administración abiertos)
            antes de fusionar.
```

### Corregir los tres hallazgos

La concatenación SQL se sustituye por consultas parametrizadas y una nueva regla SAST la bloquea. El XSS se corrige cambiando a plantillas con escape automático. El fallo de la API se corrige con una comprobación de autorización a nivel de objeto, y se añade una prueba entre usuarios al conjunto de pruebas para que no pueda volver a aparecer.

:::predict La API minorista pasa el análisis estático, pero el nuevo endpoint de pedidos no tiene una prueba que demuestre que un cliente no pueda obtener el pedido de otro. ¿Cuál es el resultado correcto de la revisión?
El requisito de autorización sigue sin verificarse. Agregue y ejecute en el endpoint una prueba de acceso entre clientes, confirme que el servidor deniega el acceso no autorizado y registre el resultado para la publicación. Un análisis estático limpio no demuestra la autorización a nivel de objeto.
:::

Una regla de codificación debe describir la condición insegura, el patrón seguro requerido y cómo puede verificarlo quien revisa. Por ejemplo, una regla sobre registros de clientes puede exigir una comprobación de autorización en el límite del servicio y una prueba con la cuenta de otro usuario. Una regla sobre acceso a bases de datos puede indicar la interfaz de consulta aprobada y bloquear la concatenación insegura en el análisis automatizado. Los equipos deben especificar cuándo se permite una excepción, quién la aprueba y qué control compensatorio se aplica. De lo contrario, bajo presión de calendario, el personal de desarrollo podría crear formas informales de eludir los controles. La capacitación debe usar ejemplos del marco de trabajo del equipo para que el método seguro sea práctico en las tareas diarias. Las comprobaciones automatizadas detectan patrones repetibles, mientras que la revisión sigue siendo importante para el diseño y la lógica empresarial. Un resultado satisfactorio de una herramienta no demuestra que el usuario correcto pueda acceder a un registro concreto. La norma también necesita una persona responsable de su mantenimiento que revise los cambios del marco de trabajo, los defectos recurrentes y la eficacia de las herramientas. Así las reglas se mantienen vigentes y la lista de comprobación no reemplaza el criterio de ingeniería.

:::warning Errores comunes
- **Confiar solo en el filtrado de la entrada.** Use también consultas parametrizadas y codificación de salida.
- **Listas de bloqueo de caracteres malos.** Los atacantes encuentran formas de saltárselas; use listas de permitidos.
- **Autorización solo en la interfaz de usuario.** Las API deben comprobar cada petición en el servidor.
- **Escribir la propia criptografía.** Use bibliotecas revisadas y algoritmos estándar.
- **Estándares que nadie puede comprobar.** Haga las reglas comprobables con herramientas y revisiones.
- **Olvidar el código de infraestructura y de políticas.** La seguridad definida por software necesita la misma disciplina.
:::

:::exam-lens Enfoque del examen
- Identifique las debilidades habituales del código fuente y su prevención.
- Explique la validación de entradas con listas de permitidos, la codificación de salidas y las consultas parametrizadas.
- Describa el diseño seguro de API, sobre todo la autorización a nivel de objeto.
- Explique la seguridad definida por software y las políticas como código.
- Describa cómo crear, aplicar y mantener un estándar de codificación segura.
:::

## Resumen

- Un estándar de codificación segura ofrece reglas claras y comprobables para la pila tecnológica en uso.
- La inyección, el XSS, el control de acceso roto y los componentes vulnerables son las debilidades principales.
- Valide la entrada con listas de permitidos, codifique la salida según su contexto y use consultas parametrizadas.
- Las API necesitan autorización en el servidor para cada objeto, autenticación estándar y límites de frecuencia.
- La seguridad definida por software trata las políticas y la infraestructura como código revisado y probado.
- Haga cumplir el estándar con formación, revisiones, linters y comprobaciones del pipeline.
