---
id: jsa-l-4.2
exam: jsa
lang: es
title: "Closures, captura de ámbito y patrones IIFE"
summary: "Explique el ámbito léxico y los closures sobre variables capturadas, construya factorías de estado privado y reconozca las expresiones de función invocadas inmediatamente."
---

## Escenario

Una factoría de contadores debe devolver funciones que compartan un conteo oculto por contador creado, pero que nunca lo expongan directamente. Una versión basada en bucle crea manejadores que informan todos del valor final del bucle en lugar del valor en el momento de creación. También se necesita un bloque aislado de inicialización para que variables temporales no se filtren al ámbito circundante del script. El ticket pide reglas de captura de closures, enlace por iteración con let y el patrón IIFE para código de preparación acotado.

## Lo que necesita saber

### Ideas centrales

**Ámbito léxico**: Las variables se resuelven según dónde se escribe el código, mediante la cadena de ámbitos envolventes hasta el ámbito global. Las funciones llevan consigo su cadena de ámbito de definición cuando salen de ese ámbito, fundamento de los closures. El lugar de llamada en ejecución no cambia la cadena capturada para la resolución ordinaria de variables. Resuelva los nombres mediante la cadena de ámbito de definición, no mediante el código llamador.

**Closures sobre variables**: Un closure es una función que conserva referencias a variables de su entorno de definición después de que ese entorno habría terminado en otro caso. Los contadores construidos así mantienen estado privado alcanzable solo mediante funciones devueltas. Cada invocación de factoría crea un entorno nuevo, así que contadores creados por separado no comparten variables capturadas. Cree un entorno por llamada de factoría para estado privado independiente.

**Captura compartida en bucles**: Una sola variable de bucle declarada con var es un enlace compartido entre iteraciones, así que todos los closures creados en el bucle leen el valor final. Let con ámbito de bloque crea un enlace nuevo por iteración, y da a cada closure su propio valor capturado. El tipo de declaración decide así si los manejadores ven valores de iteración o el estado final. Use let en bucles cuando los closures deban capturar valores por iteración.

### Cómo encajan las piezas

**Estructura IIFE**: Una expresión de función invocada inmediatamente crea una función y la llama en la misma expresión, normalmente envuelta entre paréntesis en posición de sentencia. Las variables declaradas dentro permanecen acotadas a esa invocación y no se filtran hacia fuera. El patrón aportó históricamente aislamiento estilo módulo antes de que el ámbito de bloque fuera rutinario. Use una IIFE para inicialización acotada de una sola vez en código estilo script.

**Captura por referencia**: Los closures capturan variables por referencia en lugar de copias de valor congeladas, así que asignaciones posteriores por cualquier vía son visibles en la siguiente llamada al closure. Los incrementos de contador demuestran directamente el comportamiento de enlace vivo. Quien espera semántica de instantánea predice valores obsoletos donde ocurren actualizaciones vivas. Trate las variables capturadas como enlaces vivos, no instantáneas.

**Ámbito y privacidad**: Las funciones closure devueltas son la única superficie sobre el estado capturado, lo que aporta privacidad sin campos privados de clase. Varias funciones devueltas de una factoría comparten intencionalmente ese único entorno, como funciones de incrementar y leer. La privacidad por closure es así una elección de diseño de ámbito con reglas claras de compartición. Comparta deliberadamente un entorno de factoría entre funciones devueltas que cooperen.

| Declaración en bucle | Enlaces creados | Qué lee el closure |
|---|---|---|
| var i | un enlace compartido | el valor final en los manejadores |
| let i | uno por iteración | el valor de su iteración por manejador |
| Variable de factoría | uno por llamada | el estado privado de esa llamada |

### Comprobar su comprensión

Explore la vivacidad de la captura creando un closure sobre una variable let, cambiando la variable tras crearlo y llamando al closure para observar el valor nuevo. Ese experimento pequeño separa la captura por referencia de la copia de valores en una línea de salida. Después construya tres manejadores de bucle con var y otra vez con let, e imprima sus resultados lado a lado para visualizar enlaces compartidos frente a enlaces por iteración. Termine envolviendo un bloque de preparación en una IIFE y confirme que sus variables temporales son inalcanzables fuera mientras sus efectos sobre objetos externos persisten. Esas tres observaciones cubren los temas de closure que rotan las preguntas de escenario: duración, compartición y aislamiento de ámbito para código de preparación.

Mantenga el hábito de llevar un cuaderno breve de laboratorio: registre el fragmento, el valor predicho, el valor real y una frase que nombre la regla que explique cualquier diferencia. Ese hábito convierte una salida sorprendente en una regla con nombre, la habilidad exacta que miden las preguntas de escenario. Revise las diferencias al día siguiente con un fragmento nuevo construido solo desde la regla, para que esta se recuerde en lugar de solo reconocerse en la página.

## Cómo funciona en la práctica

Dos contadores de factoría mantienen conteos ocultos independientes mediante closures, y los manejadores de bucle acotados con let capturan cada uno su valor de iteración.

```js
function makeCounter(start) {
  let count = start;
  return {
    increment() { count++; return count; },
    value() { return count; }
  };
}
const a = makeCounter(10);
const b = makeCounter(0);
console.log(a.increment(), a.value(), b.value());
const handlers = [];
for (let i = 0; i < 3; i++) {
  handlers.push(() => i);
}
console.log(handlers.map((h) => h()));
```

Incrementar el primer contador dos veces mediante sus funciones devueltas mueve su conteo privado de 10 a 12, mientras el segundo contador permanece en cero, porque las llamadas de factoría crean entornos separados. El arreglo de manejadores devuelve 0, 1 y 2, porque let crea un enlace nuevo por iteración y cada closure flecha captura su propio valor. Sustituir let por var colapsaría los tres resultados a 3 mediante un enlace compartido. Las preguntas del examen presentan exactamente esos arreglos de bucle y factoría y piden secuencias impresas, y el análisis de enlaces decide la respuesta antes de que corra cualquier función. Nombrar cuántos enlaces existen es el paso central para resolverlas.

## Errores comunes

- **Capturar una variable de bucle var en manejadores.** Un enlace compartido hace que cada manejador lea el valor final del bucle.
- **Esperar que los closures hagan instantáneas de valores.** Los enlaces capturados permanecen vivos, y escrituras posteriores se ven en llamadas siguientes.
- **Compartir accidentalmente un entorno de factoría.** Las funciones devueltas juntas comparten estado por diseño y deben agruparse deliberadamente.
- **Declarar variables de preparación al inicio del script sin aislamiento.** Una IIFE o ámbito de bloque impide que nombres temporales se filtren hacia fuera.
- **Suponer que las funciones devueltas exponen las variables capturadas.** La privacidad se mantiene hasta que el código devuelve deliberadamente accesores sobre los enlaces capturados.

## Enfoque del examen

- Prediga resultados de closures para factorías con entornos capturados independientes.
- Distinga la captura con var y con let en bucles que crean manejadores.
- Indique que los closures capturan enlaces vivos resueltos léxicamente.
- Explique el acotamiento con IIFE para código de inicialización aislado.

## Resumen

- **Ámbito léxico**: Resuelva los nombres mediante la cadena de ámbito de definición, no mediante el código llamador.
- **Closures sobre variables**: Cree un entorno por llamada de factoría para estado privado independiente.
- **Captura compartida en bucles**: Use let en bucles cuando los closures deban capturar valores por iteración.
- **Estructura IIFE**: Use una IIFE para inicialización acotada de una sola vez en código estilo script.
- **Captura por referencia**: Trate las variables capturadas como enlaces vivos, no instantáneas.
- **Ámbito y privacidad**: Comparta deliberadamente un entorno de factoría entre funciones devueltas que cooperen.
