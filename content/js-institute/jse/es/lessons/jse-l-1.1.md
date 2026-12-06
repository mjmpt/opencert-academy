---
id: jse-l-1.1
exam: jse
lang: es
title: "Interpretado o compilado, cliente o servidor"
summary: "Qué significa que JavaScript sea un lenguaje interpretado que los motores modernos también compilan al vuelo, y dónde se ejecuta JavaScript: en el navegador (lado cliente) y en un servidor con Node.js."
---

## Escenario

Priya es una desarrolladora junior de un equipo pequeño que gestiona un sitio web de reservas en línea. Su primera tarea dice: "El formulario de registro acepta un correo electrónico sin el signo @. Corríjalo." Abre el proyecto y encuentra dos lugares que validan el correo. Uno es un script que se ejecuta en el navegador del visitante. El otro es un archivo de Node.js en el servidor de la empresa. Su responsable indica que ambos deben conservarse. Priya hace la pregunta evidente: "¿Por qué comprobamos dos veces lo mismo, y por qué es el mismo lenguaje en ambos lugares?"

Para responder, necesita dos ideas que el examen también espera. Primero, cómo se ejecuta realmente el código de JavaScript: ¿es interpretado, compilado o ambas cosas? Segundo, dónde puede ejecutarse JavaScript: en el lado cliente (el navegador) y en el lado servidor (Node.js). Esta lección presenta ambas ideas, con pequeños ejemplos que puede ejecutar en una consola.

## Lo que necesita saber

### Código compilado e interpretado

Un procesador de computadora no entiende JavaScript, C++ ni Python. Entiende código máquina. Algo tiene que traducir el código que usted escribe a instrucciones que el procesador pueda ejecutar. Hay dos formas clásicas de hacerlo.

- **Compilación.** Un programa llamado **compilador** lee primero todo el código fuente y produce un archivo separado con código máquina. Ese archivo se ejecuta después. Lenguajes como C++, Rust y Go funcionan de esta manera. Si el compilador encuentra un error, usted lo recibe antes de que el programa comience.
- **Interpretación.** Un programa llamado **intérprete** lee el código fuente y lo ejecuta mientras lo lee, de arriba abajo. No se genera un archivo de salida aparte. Las páginas de aprendizaje de MDN describen los lenguajes interpretados como aquellos en los que el código se ejecuta de arriba abajo y el resultado se devuelve de inmediato.

MDN califica a JavaScript como un lenguaje interpretado ligero. Esa es la respuesta que espera el examen cuando pregunta "¿JavaScript es interpretado o compilado?". En términos sencillos: usted entrega el texto fuente a un motor de JavaScript, y el motor lo ejecuta. No necesita un paso de compilación previo para probar un script pequeño.

### Los motores modernos también compilan

Hay un detalle que distingue a un principiante de un estudiante cuidadoso. MDN señala que la mayoría de los intérpretes modernos de JavaScript usan una técnica llamada **just-in-time (JIT) compiling** para mejorar el rendimiento. El código fuente se compila a una forma binaria más rápida mientras el script se ejecuta, para que pueda correr lo más rápido posible. El glosario de MDN describe los dos estilos comunes de compilación: **ahead-of-time (AOT)**, en el que toda la traducción ocurre antes de que el programa se ejecute, y **just-in-time (JIT)**, en el que la traducción ocurre durante la ejecución.

Por lo tanto, el resumen preciso es este. JavaScript se describe como un lenguaje interpretado. Sus motores pueden compilar partes de él entre bastidores. Como programador, usted nunca invoca el compilador directamente. Para el examen, recuerde tres hechos: el código fuente de JavaScript no lo compila usted antes de ejecutarlo, un motor ejecuta el código de arriba abajo, y la compilación JIT es una optimización del motor, no un paso de su flujo de trabajo.

### Qué significa esto para los errores

Como el motor lee su script al cargarlo, los errores aparecen en dos momentos distintos.

- Un **error de sintaxis** (por ejemplo, un corchete de cierre que falta) se detecta cuando el motor analiza el archivo. El script no arranca. No se ejecuta nada del archivo.
- Un **error en tiempo de ejecución** (por ejemplo, llamar a una función que no existe) se detecta solo cuando la ejecución llega a esa línea. Las líneas anteriores ya se han ejecutado, y sus efectos permanecen.

Por eso un script puede imprimir tres líneas y luego detenerse con un error en la cuarta. También explica por qué es importante probar cada rama de su código: un error tipográfico dentro de una rama `if` que nunca se ejecuta permanecerá oculto hasta el día en que se ejecute.

### ECMAScript y motores

JavaScript está definido por un estándar llamado **ECMAScript**, documentado en la especificación ECMA-262. El estándar describe el lenguaje en sí: variables, operadores, funciones, bucles, etc. Los navegadores y otros programas lo implementan mediante un software llamado **motor**. SpiderMonkey (Firefox) y V8 (Chrome) son dos motores muy conocidos, y Node.js usa V8. Como el lenguaje está estandarizado, el mismo bucle `for` o la misma función flecha se comporta igual en cualquier motor conforme.

La especificación de ECMAScript no describe el Document Object Model (DOM). El DOM, el árbol de elementos de la página que un script puede leer y modificar, pertenece al navegador. Esa distinción es la clave de la siguiente sección.

### Lado cliente y lado servidor

**JavaScript del lado cliente** se ejecuta dentro del navegador del visitante. Reacciona a los clics, valida los campos del formulario antes de enviarlos, cambia lo que muestra la página y se comunica con el DOM mediante objetos como `document` y `window`. El código se descarga junto con la página y se ejecuta en el dispositivo del propio visitante.

**JavaScript del lado servidor** se ejecuta en un servidor, fuera de cualquier navegador. El entorno más popular para esto es **Node.js**. El código de Node.js puede leer archivos, escuchar peticiones de red y comunicarse con bases de datos. MDN señala que JavaScript en el servidor puede responder a peticiones personalizadas enviadas por código que se ejecuta en el navegador. No hay una página en el servidor, así que allí no existe `document`.

|| Pregunta | Lado cliente (navegador) | Lado servidor (Node.js) |
||---|---|---|
|| ¿Quién ejecuta el código? | El navegador del visitante | Un servidor que es propiedad del equipo |
|| Función típica | Responder a clics, validar un formulario, actualizar la página | Leer datos, responder peticiones, guardar pedidos |
|| ¿Está disponible el DOM? | Sí: `document`, `window` | No |
|| ¿Puede el visitante cambiar el código? | Sí, puede abrir las herramientas de desarrollo | No, el código permanece en el servidor |
|| ¿Se puede confiar en él para las comprobaciones de seguridad? | No | Sí |

El mismo lenguaje se usa en ambos lugares, y las reglas del lenguaje (variables, bucles, funciones) son idénticas. Lo que cambia es el conjunto de objetos que proporciona el entorno.

### Por qué el equipo de Priya valida dos veces

La validación en el navegador ofrece al visitante una respuesta inmediata: aparece un mensaje en rojo en cuanto falta el signo @, y no se necesita un viaje por la red. La validación en el servidor es el control real, porque cualquiera puede desactivar o editar el código del navegador y enviar una petición directamente. La validación del navegador es una comodidad, y la del servidor es la regla. Esta división entre un cliente rápido y amigable y un servidor estricto es la razón cotidiana por la que los desarrolladores se preocupan por la diferencia.

## Cómo funciona en la práctica

Priya quiere comprobar por sí misma en qué entorno se encuentra. Escribe un script pequeño que pregunta si existe el objeto `document` del navegador, y lo ejecuta en dos lugares.

```js
// check-env.js
console.log(typeof document);
console.log(typeof process);
```

Ejecute este archivo con Node.js en el servidor:

```text
$ node check-env.js
undefined
object
```

Ahora pegue las mismas dos líneas en la consola de una página del navegador. La consola imprime `object` para `document` y, en un navegador normal, `undefined` para `process`. El lenguaje no cambió. Solo cambió el entorno. El operador `typeof` devuelve una cadena que indica el tipo de su operando, y devuelve `"undefined"` para un nombre que no existe en absoluto, sin generar un error.

A continuación, observa el orden en que un motor ejecuta un archivo, para ver la interpretación de arriba abajo.

```js
console.log("step 1");
console.log("step 2");
console.log(missingFunction());
console.log("step 4");
```

El motor ejecuta las dos primeras líneas y las imprime. En la línea tres, `missingFunction` no está definida, así que se lanza un `ReferenceError` y el script se detiene. La línea cuatro nunca se ejecuta. La salida es:

```text
step 1
step 2
ReferenceError: missingFunction is not defined
```

Compare esto con un paréntesis de cierre que falta en la línea cuatro. Un error de sintaxis se detecta mientras se analiza el archivo, así que ni siquiera se imprime `step 1`. Priya anota ambos casos en sus notas. Añade una tercera nota para su responsable: la protección `typeof document` puede usarse en código que debe funcionar en ambos lugares, por ejemplo, una pequeña función auxiliar que registra un mensaje en Node.js y muestra una alerta en un navegador.

Finalmente, corrige la tarea. En el script del navegador comprueba que el correo contenga `@` y muestra un mensaje si no lo contiene. En el archivo de Node.js repite la comprobación y rechaza la petición. Su responsable lo aprueba, porque el visitante recibe una respuesta rápida y el servidor sigue siendo quien manda.

## Errores comunes

- **Decir "yo compilo JavaScript".** No existe un paso de compilación que usted ejecute antes de un script. Los motores pueden usar compilación JIT internamente, pero usted entrega texto fuente.
- **Pensar que una validación en el navegador basta.** Los visitantes pueden editar o desactivar el código del lado cliente. Toda regla que proteja datos también debe ejecutarse en el servidor.
- **Usar `document` o `window` en Node.js.** No existen allí. Usarlos genera un `ReferenceError`. Proteja el código con `typeof document !== "undefined"` cuando deba ejecutarse en ambos lugares.
- **Confundir Java con JavaScript.** Son lenguajes distintos con usos diferentes. El nombre parecido es una casualidad histórica.
- **Pensar que el estándar y el motor son lo mismo.** ECMAScript es el estándar escrito. V8 y SpiderMonkey son motores que lo implementan.
- **Esperar que un error en tiempo de ejecución detenga el archivo antes de comenzar.** Solo lo hacen los errores de sintaxis. Los errores en tiempo de ejecución detienen el script en la línea que falla, después de que las líneas anteriores ya se hayan ejecutado.

## Enfoque del examen

- Sepa decir que JavaScript es un lenguaje interpretado, y que los motores modernos usan compilación just-in-time para acelerarlo.
- Distinga la ejecución compilada de la interpretada: cuándo ocurre la traducción y cuándo aparecen los errores.
- Nombre los contextos de lado cliente y de lado servidor, y dé una tarea para cada uno, además del entorno principal para el código del lado servidor, Node.js.
- Sepa que `document` y `window` pertenecen al navegador, no al estándar del lenguaje.
- Reconozca ECMAScript como el estándar que implementan los motores.

## Resumen

- JavaScript se describe como un lenguaje interpretado: un motor ejecuta el código fuente de arriba abajo.
- Los motores modernos usan compilación just-in-time entre bastidores. Usted no ejecuta un paso de compilación.
- Un error de sintaxis detiene un script antes de que comience. Un error en tiempo de ejecución lo detiene en la línea que falla.
- ECMAScript es el estándar (ECMA-262). Motores como V8 y SpiderMonkey lo implementan.
- El JavaScript del lado cliente se ejecuta en el navegador y trabaja con el DOM. El JavaScript del lado servidor se ejecuta en Node.js y no tiene DOM.
- Las validaciones del lado cliente ofrecen retroalimentación. Las del lado servidor aplican las reglas.
