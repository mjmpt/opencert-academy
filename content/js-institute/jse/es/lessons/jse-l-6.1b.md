---
id: jse-l-6.1b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-6.1]
lang: es
title: "Depuración y resolución de problemas"
summary: "Cómo distinguir un error de sintaxis, un error en tiempo de ejecución y un error lógico, cómo leer un mensaje de la consola, cómo imprimir valores con los métodos de console, y cómo usar el depurador y un método paso a paso."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/Scripting/What_went_wrong
    title: "What went wrong? (MDN)"
    checked: 2026-12-06
    expect: ["syntax error", "logic error"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/debugger
    title: "debugger (MDN)"
    checked: 2026-12-06
    expect: ["debugger", "breakpoint"]
  - url: https://developer.mozilla.org/en-US/docs/Web/API/console
    title: "console (MDN)"
    checked: 2026-12-06
    expect: ["console", "log"]
  - url: https://developer.mozilla.org/en-US/docs/Web/API/console/error_static
    title: "console.error() (MDN)"
    checked: 2026-12-06
    expect: ["error"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: total de compra incorrecto con la consola vacía
Llegan dos tickets la misma mañana. El primero dice: "el total de la compra es incorrecto", y la consola está vacía. La página muestra un número, pero es muy pequeño, y no aparece ningún error en ninguna parte. El segundo dice: "la página está en blanco", y la consola muestra una sola línea con la palabra `SyntaxError` y un número de línea. Tomás conoce el segundo tipo de problema de la lección 6.1, pero el primero es más difícil: el código se ejecuta, nada protesta y el resultado simplemente es erróneo. Depurar es un conjunto de habilidades, no cuestión de suerte: leer el mensaje, imprimir los valores, pausar el código en el lugar adecuado y cambiar una cosa cada vez. Esta lección trata sobre esas habilidades.
:::

## Clasificar errores y usar herramientas de depuración

### Tres tipos de error

Un problema en un script es de uno de tres tipos, y el tipo determina cómo buscarlo.

| Tipo | Lo que se ve | De dónde viene |
|---|---|---|
| Error de sintaxis | el script no se ejecuta en absoluto; la consola muestra un mensaje y una línea | código que incumple las reglas del lenguaje |
| Error en tiempo de ejecución | el script se detiene en una línea con un mensaje de error | un valor de tipo incorrecto, un nombre que falta, un argumento incorrecto |
| Error lógico | el script llega hasta el final y da un resultado erróneo | una fórmula incorrecta, una condición incorrecta, un límite de bucle incorrecto |

Un error de sintaxis se encuentra antes de ejecutar el código, así que no ocurre nada en absoluto. Un error en tiempo de ejecución detiene el código en la línea que falló, como describió la lección 6.1. Un error lógico es el más difícil, porque el código hace lo que usted escribió, no lo que usted pretendía.

### Leer el mensaje de la consola

Cuando el motor informa un error, la consola muestra tres datos útiles: el **tipo** del error, el **mensaje** y el **archivo y número de línea** donde ocurrió. Léalos en ese orden. El tipo le indica qué clase de error es. El mensaje le indica qué valor fue incorrecto. El número de línea le lleva al lugar.

La consola también conserva una **traza de pila**, la lista de llamadas que llevaron al error, con la más profunda al final. Cuando el error viene de una función que usted llamó, la traza muestra el camino: su código llamó a un auxiliar, y el auxiliar falló. Abra la primera línea que pertenece a su propio código.

```js
const seats = null;
console.log(seats.row);
```

Este bloque lanza `TypeError: Cannot read properties of null (reading 'row')`. El mensaje nombra el valor (`null`) y la propiedad (`row`), y el número de línea apunta a la llamada. La solución no es añadir un `try`; es averiguar por qué `seats` es `null`.

### Imprimir valores con la consola

`console.log` imprime valores en la consola. Es la primera herramienta a la que hay que recurrir, y funciona en todas partes, incluso en un teléfono donde las herramientas no están disponibles.

Imprima una etiqueta junto con el valor, para saber qué está viendo:

`console.log("total:", total)`

Imprima el valor en cada paso de un bucle, para ver dónde se equivoca. Imprima también el tipo cuando el valor pueda ser de un tipo incorrecto: `console.log(typeof value)`. El hábito que ahorra tiempo es imprimir las **entradas** y el **resultado** de la función que da la respuesta incorrecta, y compararlos con lo que espera.

Elimine las líneas de depuración antes de fusionar. Un archivo lleno de llamadas a `console.log` es ruido para el siguiente lector.

`console.error` imprime un mensaje con nivel de error. La consola lo muestra en su color de error, lo que lo hace destacar entre las demás líneas, y no detiene el código. Úselo para un problema que quiera notar, y para los errores que capture en un bloque `catch`, como mostró la lección 6.1.

`console.error("seat map is null", err)` imprime el mensaje y el objeto de error juntos.

`console.table` imprime un array de objetos como una cuadrícula, con una fila por elemento y una columna por cada propiedad. Es la forma más rápida de revisar una lista de registros, como las entradas de una función, en lugar de leer una línea larga por elemento.

`console.table(tickets)` muestra el índice, y luego `show` y `seats` como columnas. Úselo mientras depura y elimínelo junto con el resto del código de depuración.

### La sentencia debugger

La sentencia `debugger` indica al motor que pause el código en ese punto. Funciona **solo cuando las herramientas para desarrolladores están abiertas**. Con las herramientas cerradas, la sentencia no hace nada y el código se ejecuta de principio a fin.

Escriba `debugger;` en la línea anterior al código que quiere inspeccionar, ejecute la página con las herramientas abiertas, y el código se detendrá allí. Entonces puede mirar las variables, avanzar por las líneas siguientes, y cerrar la página o eliminar la sentencia cuando termine. Es una forma rápida de detenerse en un único lugar sin hacer clic en las herramientas.

### Puntos de interrupción y avance paso a paso

Un **punto de interrupción** es una pausa que usted establece en las herramientas para desarrolladores, en lugar de en el código. Abra el archivo en el panel de fuentes, haga clic en el número de línea, y la línea quedará marcada. Cuando el código llegue a ella, se pausará antes de ejecutar esa línea.

Mientras el código está en pausa puede:

- **pasar por encima** (step over), que ejecuta la línea actual y se detiene en la siguiente, sin entrar en una llamada a función;
- **entrar** (step into), que entra en la función que llama la línea actual;
- **salir** (step out), que termina la función actual y se detiene donde fue llamada;
- **reanudar**, que continúa hasta el siguiente punto de interrupción.

Las herramientas muestran los valores de las variables en ámbito en ese momento, y usted puede cambiar un valor y continuar, para probar una idea sin editar el archivo. El panel de la pila de llamadas muestra qué funciones están esperando a cuáles.

### Un método que funciona

1. **Reproducir.** Haga que el problema vuelva a ocurrir, con los mismos pasos y los mismos datos. Un error que no puede reproducir es un error que no puede corregir.
2. **Aislar.** Reduzca el código al fragmento más pequeño que todavía muestre el problema. Quite lo que no interviene.
3. **Inspeccionar los valores.** Imprímalos o obsérvelos en el momento del error. Compárelos con lo que esperaba.
4. **Corregir.** Cambie una sola cosa, la que indiquen los valores.
5. **Volver a probar.** Ejecute los mismos pasos que encontraron el error, y añada una prueba que lo habría detectado.

:::predict Prediga el comportamiento: usted coloca `debugger;` en un script de producción y abre la página sin abrir las herramientas para desarrolladores. ¿Se pausa la página?
No. La sentencia `debugger` pausa la ejecución únicamente cuando las herramientas para desarrolladores están abiertas; en caso contrario el motor la ignora y continúa con normalidad.
:::

## Recorrido práctico: seguir errores lógicos paso a paso

El primer ticket es el total incorrecto. Tomás lo reproduce: un precio de 100 con un descuento del 20 por ciento da un total muy por debajo de cero.

```js
function withDiscount(price, percent) {
  return price-price*percent;
}
console.log(withDiscount(100, 20));
```

La salida es `-1900`. Ningún error, ningún mensaje, solo un número incorrecto: un error lógico.

Aísla el problema imprimiendo las partes del cálculo.

```js
function withDiscount(price, percent) {
  const cut = price * percent;
  console.log("price " + price + " percent " + percent + " cut " + cut);
  return price-cut;
}
console.log(withDiscount(100, 20));
```

La salida es `price 100 percent 20 cut 2000` y `-1900`. La línea impresa muestra el error de inmediato: `percent` es 20, no 0.20, así que el recorte es veinte veces mayor. La fórmula necesita la división entre 100.

```js
function withDiscount(price, percent) {
  const cut = price * percent / 100;
  console.log("price " + price + " percent " + percent + " cut " + cut);
  return price-cut;
}
console.log(withDiscount(100, 20));
```

La salida es `price 100 percent 20 cut 20` y `80`. Un solo cambio, probado de nuevo con los mismos pasos, y el total es correcto. Tomás elimina la línea de depuración y conserva una prueba que comprueba que `withDiscount(100, 20)` da `80`.

El segundo ticket es un promedio incorrecto. La página muestra `NaN` y no aparece ningún error.

```js
function average(list) {
  let total = 0;
  for (let i = 0; i <= list.length; i++) {
    total += list[i];
  }
  return total / list.length;
}
console.log(average([10, 20, 30]));
```

La salida es `NaN`. La condición del bucle usa `<=`, así que la última pasada lee `list[3]`, que no existe, y sumar `undefined` a un número da `NaN`. Es el error de desplazamiento en uno (off-by-one) de la lección 4.1c, y es un error lógico, porque el código llega hasta el final.

```js
function average(list) {
  let total = 0;
  for (let i = 0; i < list.length; i++) {
    total += list[i];
  }
  return total / list.length;
}
console.log(average([10, 20, 30]));
```

La salida es `20`. Tomás pone un punto de interrupción en la línea `total +=`, avanza por las tres pasadas y observa `i` y `total`, y así vio venir la cuarta pasada. Escribe en el ticket la regla para el equipo: cuando el resultado sea `NaN`, imprima los valores dentro del bucle antes de cambiar nada.

:::warning Errores comunes de depuración
- **Dejar código de depuración en el archivo.** Elimine las líneas `console.log` y `debugger` antes de fusionar, o el siguiente lector pagará por ellas.
- **Leer solo las primeras palabras del mensaje.** El archivo y el número de línea son la parte útil, y la traza de pila muestra el camino que llevó hasta allí.
- **Suponer que la ausencia de error significa que no hay fallo.** Un error lógico llega hasta el final y da un resultado incorrecto. Compare el resultado con lo que espera.
- **Cambiar varias cosas a la vez.** Corrija una cosa, vuelva a probar, y luego siga. Si no, no sabrá qué funcionó.
- **Adivinar en lugar de inspeccionar.** Imprima el valor en el momento del error, u obsérvelo en un punto de interrupción. Una suposición cuesta más tiempo que una impresión.
- **Esperar que `debugger` funcione con las herramientas cerradas.** La sentencia no hace nada hasta que las herramientas para desarrolladores estén abiertas.
- **Perseguir un error de sintaxis con `try...catch`.** El script nunca se ejecuta, así que ningún bloque puede capturarlo. La lección 6.1 explica por qué.
:::

:::exam-lens Qué evalúa JSE-6.1 (depuración)
- Distinga un error de sintaxis, un error en tiempo de ejecución y un error lógico, y diga qué ve en cada caso.
- Lea un mensaje de la consola y use el tipo, el mensaje y el número de línea.
- Use `console.log` y `console.error` para inspeccionar valores mientras depura.
- Explique que la sentencia `debugger` pausa solo cuando las herramientas para desarrolladores están abiertas.
- Describa qué hacen pasar por encima, entrar y salir en un punto de interrupción.
- Siga el método: reproducir, aislar, inspeccionar los valores, corregir una cosa y volver a probar.
:::

## Repaso rápido

- Un error de sintaxis detiene el script antes de ejecutarlo, un error en tiempo de ejecución lo detiene en una línea, y un error lógico da un resultado incorrecto.
- El mensaje de la consola da el tipo de error, el mensaje y el número de línea; la traza de pila muestra las llamadas.
- `console.log` imprime valores, `console.error` los imprime en el color de error, y `console.table` muestra una lista como cuadrícula.
- La sentencia `debugger` pausa el código solo cuando las herramientas para desarrolladores están abiertas.
- Un punto de interrupción pausa en una línea que usted marca, y el avance paso a paso le permite ejecutar una línea cada vez mientras los valores son visibles.
- Trabaje en orden: reproducir, aislar, inspeccionar, corregir una cosa, volver a probar.
