---
id: jse-l-3.2
exam: jse
lang: es
title: "Interacción con el usuario mediante alert, confirm y prompt"
summary: "Cómo los cuadros de diálogo del navegador alert, confirm y prompt muestran mensajes y recogen datos, qué devuelve cada uno (undefined, un booleano, una cadena o null), y cómo validar y convertir la respuesta."
---

## Escenario

El sitio de reservas tiene una herramienta interna rápida para el personal: pide el nombre de un cliente, pregunta si cancelar una reserva y después muestra un mensaje de que la acción está hecha. El jefe dice: "Manténgalo sencillo. Use los cuadros de diálogo integrados, sin bibliotecas." Los tres cuadros de diálogo integrados del navegador son `alert`, `confirm` y `prompt`. Tomas los usa, y descubre que cancelar un prompt hace que el código falle, y que escribir un número da texto. Para manejar la entrada correctamente, necesita saber exactamente qué devuelve cada cuadro de diálogo.

## Lo que necesita saber

### Los cuadros de diálogo pertenecen al navegador

`alert`, `confirm` y `prompt` son métodos del objeto `window` del navegador, así que existen en una página del navegador y **no en Node.js**. Llamar a `alert("hi")` en Node.js lanza un `ReferenceError`. Como `window` es el objeto global, puede escribir `alert()` o `window.alert()`.

Los tres cuadros de diálogo son **modales** y **bloqueantes**. La página no puede usarse mientras hay un cuadro de diálogo abierto, y el script se detiene en la llamada hasta que el usuario lo cierra. Esto los hace fáciles de aprender, pero poco adecuados para productos reales, que usan formularios en la página. Para el examen, debe conocer cómo funciona cada uno.

### alert()

`alert(message)` muestra un cuadro de diálogo con el mensaje y un botón de Aceptar. Devuelve `undefined`. No tiene nada que devolver, porque el usuario solo puede cerrarlo.

```js
alert("Booking saved");
const result = alert("Booking saved");
console.log(result);
```

El cuadro de diálogo muestra el texto `Booking saved`, y la última línea imprime `undefined`. Un valor que no es una cadena se convierte primero en texto, así que `alert(42)` muestra `42`.

### confirm()

`confirm(message)` muestra un cuadro de diálogo con el mensaje y dos botones: Aceptar y Cancelar. Devuelve un **booleano**: `true` si el usuario pulsa Aceptar, y `false` para Cancelar (o al cerrar el cuadro de diálogo).

```js
const sure = confirm("Cancel this booking?");
if (sure) {
  console.log("Cancelled");
} else {
  console.log("Kept");
}
```

Si el usuario pulsa Aceptar, la salida es `Cancelled`. Si el usuario pulsa Cancelar, es `Kept`. Como el resultado ya es un booleano, puede usarlo directamente en un `if`.

### prompt()

`prompt(message, defaultValue)` muestra un cuadro de diálogo con el mensaje, un campo de texto, y los botones Aceptar y Cancelar. El segundo argumento es opcional y rellena el campo de antemano. El valor devuelto depende de lo que haga el usuario.

|| Acción del usuario | Valor devuelto |
||---|---|
|| Escribe texto y pulsa Aceptar | El texto, como **cadena** |
|| Pulsa Aceptar con el campo vacío | Una cadena vacía `""` |
|| Pulsa Cancelar o cierra el cuadro de diálogo | `null` |

Dos puntos se deducen de la tabla. Primero, el resultado de `prompt` es **siempre una cadena**, incluso si el usuario escribe dígitos, así que use `Number()` para convertirlo. Segundo, debe tratar `null` antes de llamar a cualquier método de cadena, porque `null.trim()` lanza un `TypeError`.

```js
const answer = prompt("How many seats?", "1");
console.log(typeof answer);
const seats = Number(answer);
console.log(seats + 1);
```

Si el usuario acepta el valor por defecto `1`, la salida es `string` y `2`. Sin `Number()`, la suma sería el texto `"11"`.

### Validar la respuesta

Una rutina completa de entrada hace cuatro cosas: tratar `null` (Cancelar), eliminar los espacios del texto, comprobar si la cadena está vacía, y convertir y comprobar el número.

```js
function askSeats() {
  const answer = prompt("How many seats?");
  if (answer === null) {
    return "cancelled";
  }
  const text = answer.trim();
  if (text === "") {
    return "empty";
  }
  const seats = Number(text);
  if (Number.isNaN(seats)) {
    return "not a number";
  }
  return seats;
}
```

La función devuelve `"cancelled"`, `"empty"`, `"not a number"` o un número, de modo que cubre todas las acciones del usuario.

### Elegir el cuadro de diálogo correcto

|| Cuadro de diálogo | Botones | Devuelve | Úselo para |
||---|---|---|---|
|| `alert(msg)` | Aceptar | `undefined` | Informar al usuario de algo |
|| `confirm(msg)` | Aceptar, Cancelar | `true` o `false` | Hacer una pregunta de sí o no |
|| `prompt(msg, default)` | Aceptar, Cancelar, campo de texto | cadena o `null` | Pedir un valor |

## Cómo funciona en la práctica

Tomas construye la herramienta del personal en tres pasos. En cada paso, el resultado del cuadro de diálogo dirige un `if`. El código siguiente se ejecuta en una página del navegador.

```js
const name = prompt("Customer name?");
if (name === null || name.trim() === "") {
  alert("No name given. Nothing was changed.");
} else {
  const cancel = confirm("Cancel the booking for " + name.trim() + "?");
  if (cancel) {
    alert("Booking cancelled for " + name.trim());
  } else {
    alert("Booking kept for " + name.trim());
  }
}
```

Supongamos que el usuario escribe `Ada` y pulsa Aceptar. El segundo cuadro de diálogo pregunta `Cancel the booking for Ada?`. Si el usuario pulsa Aceptar, el último cuadro de diálogo muestra `Booking cancelled for Ada`. Si el usuario pulsa Cancelar en el primer cuadro de diálogo, `name` es `null`, y la herramienta muestra `No name given. Nothing was changed.`

La primera versión de la herramienta tenía un error, que Tomas ya puede explicar. Llamaba a `name.trim()` directamente. Cuando el usuario cancelaba, `name` era `null`, y el código lanzaba `TypeError: Cannot read properties of null`. Comprobar primero `name === null`, en una condición de cortocircuito, evita el error, porque `||` omite el lado derecho si el izquierdo es verdadero.

Para el número de asientos, reutiliza la función de validación y después realiza un cálculo con el número.

```js
const seats = askSeats();
if (typeof seats === "number") {
  const total = seats * 12.5;
  alert("Total: " + total + " EUR");
} else {
  alert("Please try again: " + seats);
}
```

Si el usuario escribe `4`, el cuadro de diálogo muestra `Total: 50 EUR`. Si el usuario escribe `four`, la función devuelve `"not a number"` y el cuadro de diálogo muestra `Please try again: not a number`. La comprobación con `typeof` separa un número real de las palabras de error.

El equipo mantiene los cuadros de diálogo para esta herramienta interna y deja constancia en el wiki de que las páginas de clientes usan campos de formulario reales con scripts `defer`, porque los cuadros de diálogo bloquean toda la página y no pueden darse estilo.

## Errores comunes

- **Tratar el resultado de `prompt` como un número.** Es una cadena. Convierta con `Number()`.
- **Llamar a un método de cadena cuando el prompt fue cancelado.** El resultado es `null`. Compruebe primero `null`.
- **Confundir vacío con cancelado.** `""` significa Aceptar sin nada escrito, `null` significa Cancelar.
- **Usar los cuadros de diálogo en Node.js.** Son métodos del navegador y lanzan un `ReferenceError` en otros entornos.
- **Esperar que `alert` devuelva algo útil.** Devuelve `undefined`.
- **Usar cuadros de diálogo en una página pública.** Bloquean toda la página y no pueden tener estilo. Use un formulario.

## Enfoque del examen

- Indique qué muestra cada cuadro de diálogo y qué devuelve: `undefined`, booleano, cadena o `null`.
- Prediga el resultado de `prompt` para Aceptar con texto, Aceptar sin texto y Cancelar.
- Convierta y valide la respuesta de un `prompt` antes de usarla en operaciones aritméticas.
- Use el resultado de un `confirm` en una condición.
- Sepa que los cuadros de diálogo son modales, bloqueantes y solo existen en el navegador.

## Resumen

- `alert(message)` muestra un mensaje con un botón de Aceptar y devuelve `undefined`.
- `confirm(message)` devuelve `true` para Aceptar y `false` para Cancelar.
- `prompt(message, default)` devuelve el texto escrito, `""` para Aceptar vacío y `null` para Cancelar.
- El resultado de `prompt` es siempre texto, así que convierta los números con `Number()`.
- Trate `null` antes de usar métodos de cadena.
- Los cuadros de diálogo bloquean la página y solo existen en los navegadores.
