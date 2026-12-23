---
id: jse-l-1.1
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-1.1]
lang: es
title: "Interpretado o compilado, cliente o servidor"
summary: "Qué significa que JavaScript sea un lenguaje interpretado que los motores modernos también compilan al vuelo, y dónde se ejecuta JavaScript: en el navegador (lado cliente) y en un servidor con Node.js."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/Scripting/What_is_JavaScript
    title: "What is JavaScript? (MDN)"
    checked: 2026-12-06
    expect: ["interpreted", "just-in-time compiling", "server-side"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Compile
    title: "Compile (MDN glossary)"
    checked: 2026-12-06
    expect: ["just-in-time", "ahead-of-time"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Introduction
    title: "JavaScript Guide: Introduction (MDN)"
    checked: 2026-12-06
    expect: ["ECMAScript", "Node.js"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: validación duplicada de correo entre navegador y servidor
Priya es desarrolladora junior en un equipo pequeño que mantiene un sitio de reservas en línea. Su primera tarea indica: "El formulario de registro acepta un correo sin signo @. Corríjalo". Abre el repositorio y encuentra dos lugares que verifican el correo. Uno es un script que se ejecuta en el navegador del visitante. El otro es un archivo Node.js en el servidor de la empresa. Su líder le dice que ambos deben permanecer. Priya hace la pregunta obvia: "¿Por qué validamos la misma entrada dos veces y por qué funciona el mismo lenguaje en ambos lugares?"
:::

## Ejecución interpretada frente a compilada

Un procesador de computadora no entiende JavaScript, C++ ni Python. Ejecuta código máquina. Algún programa debe traducir el texto fuente a instrucciones que el procesador pueda ejecutar. Existen dos modelos clásicos para esa traducción.

- **Compilación anticipada (AOT, ahead-of-time).** Un programa llamado **compilador** lee todo el código fuente primero y produce un archivo ejecutable separado de código máquina. Ese binario se ejecuta después. Lenguajes como C++, Rust y Go siguen este modelo. Si el compilador detecta un error gramatical o de tipos, la compilación falla antes de que el programa pueda iniciar.
- **Interpretación.** Un programa llamado **intérprete** lee el código fuente y lo ejecuta de arriba abajo sin pedirle que genere antes un archivo de salida separado. MDN describe los lenguajes interpretados como aquellos donde el código se ejecuta de arriba abajo y los resultados aparecen de inmediato.

MDN llama a JavaScript un lenguaje interpretado ligero. Esa es la respuesta central que espera el examen cuando pregunta si JavaScript es interpretado o compilado. Usted entrega texto fuente a un motor JavaScript y este lo ejecuta directamente. No invoca un compilador aparte solo para probar un script pequeño.

### Compilación just-in-time dentro de los motores modernos

Los motores JavaScript modernos hacen más que leer texto línea por línea. MDN señala que la mayoría de los intérpretes modernos usan **compilación just-in-time (JIT)** para mejorar el rendimiento. Mientras el script se ejecuta, el motor compila las rutas de código frecuentes a una forma binaria más rápida en segundo plano. El glosario de MDN contrasta dos estilos de compilación: **ahead-of-time (AOT)**, donde toda la traducción termina antes de iniciar la ejecución, y **just-in-time (JIT)**, donde la traducción ocurre durante la ejecución.

El resumen práctico es directo. JavaScript se clasifica como un lenguaje interpretado y sus motores pueden compilar partes de forma interna para ganar velocidad. Como desarrollador, usted sigue entregando texto fuente y nunca ejecuta un paso manual de compilación.

```oca-walkthrough
{
  "id": "jse-l-1-1-engine-flow",
  "mode": "flow",
  "platform": "Canalización del motor ECMAScript",
  "title": "Del texto fuente de JavaScript a la ejecución en tiempo real",
  "caption": "Cómo un motor JavaScript analiza el código fuente, detecta errores de sintaxis pronto y aplica compilación JIT en segundo plano.",
  "trademark": "Diagrama de ejecución ilustrativo. JavaScript es una marca registrada de Oracle Corporation. ECMAScript es un estándar de Ecma International. Node.js es una marca de OpenJS Foundation.",
  "nodes": [
    { "id": "src", "role": "Entrada", "label": "Fuente (.js)" },
    { "id": "parse", "role": "Etapa 1", "label": "Analizador y sintaxis" },
    { "id": "jit", "role": "Etapa 2", "label": "Intérprete y JIT" },
    { "id": "host", "role": "API del entorno", "label": "DOM del navegador / Node.js" }
  ],
  "edges": [
    { "from": "src", "to": "parse", "label": "leer fuente" },
    { "from": "parse", "to": "jit", "label": "AST / bytecode" },
    { "from": "jit", "to": "host", "label": "llamadas host" }
  ],
  "steps": [
    {
      "label": "1. Analizar el código antes de ejecutar la línea 1",
      "note": "El motor escanea y analiza todo el script primero. Un paréntesis o llave faltante produce un SyntaxError aquí y no se ejecuta ninguna línea.",
      "activeNodes": ["src", "parse"],
      "activeEdge": "src->parse",
      "states": { "parse": "revisión SyntaxError" },
      "badge": "Sin salida si falla el análisis"
    },
    {
      "label": "2. Interpretar y compilar JIT rutas calientes",
      "note": "Las sentencias se ejecutan de arriba abajo. Los motores modernos compilan funciones frecuentes just-in-time a código máquina nativo.",
      "activeNodes": ["parse", "jit"],
      "activeEdge": "parse->jit",
      "states": { "jit": "JIT activo" },
      "badge": "No se requiere comando de compilación manual"
    },
    {
      "label": "3. Llamar a las API del entorno anfitrión",
      "note": "Las reglas del lenguaje núcleo son idénticas en todas partes. El navegador ofrece document y window, mientras que Node.js ofrece process y API de archivos.",
      "activeNodes": ["jit", "host"],
      "activeEdge": "jit->host",
      "states": { "host": "llamada al entorno" },
      "badge": "Los errores en ejecución detienen solo la línea que falla"
    }
  ]
}
```

### Cuándo aparecen los errores de sintaxis y los de ejecución

Como el motor analiza el script al cargarlo, los fallos aparecen en dos momentos distintos.

- Un **error de sintaxis** (por ejemplo, un paréntesis de cierre faltante) se detecta mientras el motor analiza el archivo. La ejecución nunca comienza y no se ejecuta nada en el archivo.
- Un **error en tiempo de ejecución** (por ejemplo, llamar a una función que no existe) se detecta solo cuando la ejecución alcanza esa línea exacta. Todas las líneas anteriores ya se ejecutaron y sus efectos permanecen.

Esto explica por qué un script puede imprimir dos mensajes y luego fallar en la tercera línea. También explica por qué las ramas no probadas ocultan errores: una errata dentro de una rama `if` que nunca se ejecuta permanece invisible hasta el día en que esa condición se cumple en producción.

:::predict Prediga antes de ejecutar: si la línea 1 imprime `step 1` y la línea 4 tiene un paréntesis sin cerrar, ¿qué aparece en la consola?
No aparece nada. Un paréntesis faltante es un `SyntaxError` detectado durante el análisis sintáctico, antes de que el motor ejecute la línea 1.
:::

## El estándar ECMAScript y los motores JavaScript

JavaScript se define mediante un estándar llamado **ECMAScript**, publicado como ECMA-262. El estándar especifica el lenguaje central: variables, operadores, tipos de datos, control de flujo, funciones y manejo de errores. Los navegadores y entornos de servidor implementan ese estándar dentro de un software llamado **motor**. SpiderMonkey (Firefox) y V8 (Chrome) son dos motores muy conocidos, y Node.js incorpora V8. Como los motores siguen la misma especificación, un bucle `for` o una función flecha produce el mismo resultado en todo entorno compatible.

La especificación ECMAScript no define el Document Object Model (DOM). El DOM, el árbol de elementos de página que los scripts inspeccionan y actualizan, pertenece al entorno anfitrión del navegador. Esa separación permite que el mismo lenguaje funcione en entornos completamente distintos sin cambiar su gramática.

## JavaScript del lado cliente frente al lado servidor

**JavaScript del lado cliente** se ejecuta dentro del navegador del visitante. Responde a clics, valida campos de formulario antes del envío, modifica elementos de la página e interactúa con el DOM mediante globales como `document` y `window`. El navegador descarga el código fuente junto con la página y lo ejecuta en el dispositivo del visitante.

**JavaScript del lado servidor** se ejecuta en un servidor fuera de cualquier navegador. El entorno más común es **Node.js**. El código del servidor lee archivos, atiende solicitudes HTTP y consulta bases de datos. MDN señala que JavaScript en el servidor puede responder a solicitudes personalizadas enviadas desde el código del navegador. Como no existe una página HTML en el servidor, no existen `document` ni `window`.

| Pregunta | Lado cliente (navegador) | Lado servidor (Node.js) |
|---|---|---|
| ¿Quién ejecuta el código? | El navegador del visitante | Un servidor controlado por el equipo |
| Tareas típicas | Reaccionar a clics, validar formularios, actualizar el DOM | Leer archivos, responder HTTP, guardar datos |
| ¿DOM disponible? | Sí: `document`, `window` | No |
| ¿Puede el visitante alterar el código? | Sí, mediante las herramientas de desarrollo | No, el código fuente queda en el servidor |
| ¿Sirve como única barrera de seguridad? | No | Sí |

### Por qué el equipo de Priya valida en ambos lugares

La comprobación en el navegador ofrece respuesta inmediata al visitante: aparece un mensaje rojo en cuanto falta el signo `@`, sin viaje de red. La comprobación en el servidor es la puerta autoritativa, porque cualquiera puede desactivar scripts del navegador, editar el código cliente en las herramientas de desarrollo o enviar una solicitud HTTP directamente. El cliente aporta experiencia de usuario y el servidor aporta integridad de datos y seguridad.

## Pruebas de diferencias de entorno y orden de ejecución

Priya verifica qué entorno anfitrión se ejecuta comprobando si existen `document` y `process`.

```js
// check-env.js
console.log(typeof document);
console.log(typeof process);
```

Al ejecutar este archivo con Node.js se imprime:

```text
undefined
object
```

En la consola normal de un navegador, las mismas dos líneas imprimen `object` para `document` y `undefined` para `process`. El lenguaje no cambió; solo cambió el entorno anfitrión. El operador `typeof` devuelve de forma segura `"undefined"` para un nombre global no declarado sin lanzar un `ReferenceError`.

Después, Priya sigue el orden de arriba abajo con un fallo en tiempo de ejecución:

```js
console.log("step 1");
console.log("step 2");
console.log(missingFunction());
console.log("step 4");
```

El motor ejecuta las líneas 1 y 2, imprime `step 1` y `step 2`, y se detiene en la línea 3 con `ReferenceError: missingFunction is not defined`. La línea 4 nunca se ejecuta. Compare esto con un paréntesis faltante en la línea 4, que detiene todo el archivo durante el análisis antes de imprimir `step 1`.

Priya documenta la comprobación `typeof document !== "undefined"` para scripts auxiliares compartidos que necesitan detectar su entorno. Luego actualiza ambas validaciones: el formulario del navegador muestra retroalimentación instantánea cuando falta `@`, y el manejador de Node.js rechaza cualquier solicitud sin `@`. Su líder aprueba la corrección.

:::warning Errores conceptuales frecuentes en revisiones de código
- **Afirmar que JavaScript exige compilación manual.** Los motores pueden aplicar compilación JIT de forma interna, pero el desarrollador entrega texto fuente directamente al entorno.
- **Confiar solo en la validación del lado cliente para seguridad.** Los visitantes controlan el navegador y pueden saltarse los scripts cliente. Aplique siempre las reglas en el servidor.
- **Usar `document` o `window` dentro de Node.js.** Esos objetos pertenecen a los navegadores. Acceder a ellos directamente en Node.js lanza un `ReferenceError`.
- **Confundir Java con JavaScript.** Son lenguajes distintos con ecosistemas y objetivos diferentes.
:::

:::exam-lens Qué evalúa JSE-1.1
Espere preguntas sobre si JavaScript es interpretado o compilado (lenguaje interpretado cuyos motores modernos también usan compilación JIT), cuándo aparecen los errores de sintaxis frente a los de ejecución, qué estandariza ECMAScript frente a lo que aporta el DOM del navegador, y cómo difiere la ejecución cliente de la ejecución servidor con Node.js.
:::

## Repaso rápido

- JavaScript es un lenguaje interpretado que un motor ejecuta de arriba abajo. Los motores modernos también aplican compilación just-in-time (JIT) en segundo plano.
- La compilación ahead-of-time (AOT) traduce todo el programa a un binario separado antes de ejecutar; JavaScript no exige ese paso manual.
- Un error de sintaxis cancela el análisis antes de ejecutar la línea 1. Un error de ejecución detiene el script solo al llegar a la línea afectada.
- ECMAScript (ECMA-262) define el estándar del lenguaje; motores como V8 y SpiderMonkey lo implementan.
- JavaScript en el navegador accede al DOM (`document`, `window`). Node.js ejecuta JavaScript del lado servidor sin DOM.
