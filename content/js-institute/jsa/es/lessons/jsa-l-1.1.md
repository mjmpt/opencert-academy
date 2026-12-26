---
id: jsa-l-1.1
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-1.1
lang: es
title: Crear, leer, actualizar y eliminar propiedades de objetos
summary: Cree y cambie propiedades de objetos planos, elija correctamente la notación con punto o con corchetes y elimine propiedades con delete.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object
  title: Object (MDN)
  checked: 2026-12-09
  expect:
  - Object
  - properties
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/in
  title: in operator (MDN)
  checked: 2026-12-09
  expect:
  - in operator
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/delete
  title: delete operator (MDN)
  checked: 2026-12-09
  expect:
  - delete operator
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
Un script de tienda construye un objeto de carrito desde campos de formulario. Dos campos tienen nombres fijos, como quantity y coupon, mientras que un nombre llega desde una clave de configuración del servidor, como `promo-2026` o `tax rate`. La primera versión usa solo puntos y no se analiza para los nombres dinámicos. Una versión posterior lee coupon ausente e imprime undefined como si el cupón existiera vacío. El ticket pide un fragmento corregido que cree, lea, actualice y elimine propiedades con criterio, y que indique cuándo hacen falta los corchetes.
:::

## Lo que necesita saber

### Ideas centrales

**Objetos y propiedades**: Un objeto es una colección de propiedades con nombre, cada una con un valor, más un enlace interno a su prototype para la búsqueda. Los literales crean esa colección directamente, y las propiedades se pueden añadir después por asignación. Los valores pueden ser primitivos, funciones, arreglos u otros objetos, sin registro especial. Nombre la propiedad creada y su valor siempre que describa una asignación.

**Notación con punto**: La notación con punto, como `cart.quantity`, funciona cuando el nombre es un identificador válido conocido en el texto fuente. Es concisa y legible para campos fijos, y no expresa nombres con espacios, guiones o calculados en ejecución. Elegirla afirma que el nombre es fijo y tiene forma de identificador. Úsela solo para identificadores fijos escritos en el código.

**Notación con corchetes**: La notación con corchetes, como `cart[field]`, evalúa la expresión entre corchetes y la convierte en clave. Es la forma correcta para nombres dinámicos, con puntuación y claves numéricas de los datos. También sirve para nombres fijos con un literal de cadena, aunque el punto se lee mejor ahí. Use corchetes cuando la clave sea una variable o el nombre no sea un identificador simple.

### Cómo encajan las piezas

**Leer una propiedad que falta**: Leer una propiedad que el objeto no posee da undefined, salvo que la cadena de prototype proporcione un valor. Ese undefined cubre tanto una propiedad ausente como una asignada explícitamente a undefined, y ambas situaciones difieren en comprobaciones posteriores. Si el código debe distinguir la ausencia, debe probar la pertenencia, no solo comparar con undefined. Trate el undefined de una lectura como señal para comprobar la pertenencia antes de decidir.

**Actualizar una propiedad**: Asignar a una propiedad existente sustituye su valor sin cambiar la identidad del objeto. Asignar un nombre nuevo crea la propiedad como propia. Ese mecanismo único explica actualizaciones y agregados, y por eso los scripts sencillos no necesitan declaración aparte para mutar objetos. Diga que la asignación actualiza un valor o crea una propiedad propia nueva.

**Eliminar una propiedad**: El operador delete elimina una propiedad propia y devuelve true si la eliminación funciona o si la propiedad ya faltaba. No elimina heredadas, porque pertenecen al prototype y no al objeto. Asignar undefined mantiene la clave presente; delete la retira de la enumeración posterior. Use delete para quitar una clave y undefined solo para borrar un valor.

| Tarea | Forma con punto | Forma con corchetes |
|---|---|---|
| Leer un campo fijo | cart.quantity | cart["quantity"] |
| Leer un campo dinámico | no disponible | cart[fieldName] |
| Establecer un campo nuevo | cart.coupon = code | cart[fieldName] = value |
| Eliminar un campo | delete cart.coupon | delete cart[fieldName] |

### Comprobar su comprensión

Escriba el mismo código del carrito dos veces, solo con puntos y solo con corchetes, y compare qué versión sobrevive a un cambio de nombres de campo en los datos. La versión con puntos falla al analizarse ante un nombre con guion; la de corchetes sigue ejecutándose, pero se lee peor en campos fijos. De ahí la convención: los puntos señalan campos fijos y los corchetes, acceso calculado. Segundo ejercicio: imprima una propiedad, compruébela con in, asígnele undefined y compruébela de nuevo. Ver que la enumeración mantiene la clave tras asignar undefined, pero no tras delete, fija la diferencia entre borrar un valor y quitar la propiedad.

Trabaje en orden fijo en cada ejercicio: escriba primero el ejemplo ejecutable más pequeño, prediga la salida y cambie luego un detalle cada vez. Las respuestas de JavaScript suelen depender de una distinción, como propia frente a heredada o llamada frente a referencia extraída. Aislar esa distinción en un script mínimo evita que un ejemplo grande oculte la regla que examina el examen, y le da una comprobación repetible tras cada edición.

## Cómo funciona en la práctica

El script crea un literal, añade un campo dinámico con corchetes, actualiza uno fijo con puntos, lee un campo ausente, elimina un campo y muestra las claves restantes.

```js
const cart = { quantity: 2, coupon: "SAVE10" };
const field = "promo-2026";
cart[field] = "EXTRA5";
cart.quantity = 3;
console.log(cart.quantity, cart[field], cart.discount);
delete cart.coupon;
console.log("coupon" in cart, Object.keys(cart));
```

La actualización sustituye 2 por 3 en el mismo objeto, mientras que los corchetes crean la propiedad promo-2026 con guion que el punto no podía expresar. Leer cart.discount da undefined porque no existe propiedad discount propia ni heredada, distinto de un discount asignado a undefined. Tras delete cart.coupon, in informa false para coupon y Object.keys muestra solo quantity y el campo dinámico. Una persona revisora separa así tres afirmaciones: cambió el valor, se creó la clave, se eliminó coupon. Las opciones del examen las difuminan al tratar asignar undefined como eliminar, así que decir si la clave sigue presente es el hábito decisivo.


### Diagnóstico práctico: un cupón vacío sigue siendo una propiedad presente

Un informe de compra muestra undefined en el campo del cupón. El objeto de origen indica que el cupón se inicializó deliberadamente con undefined mientras se preparaba el carrito. El script de soporte interpreta esa lectura como prueba de que la clave no existe y omite una línea de auditoría requerida. Son estados distintos: una propiedad ausente y una propiedad propia cuyo valor es undefined producen la misma lectura, pero las pruebas de pertenencia y la enumeración los distinguen.

El ejemplo aislado usa el campo fijo quantity y una clave promocional calculada. Comprueba el cupón antes y después de delete, y luego muestra las claves propias restantes. La primera comprobación es verdadera aunque el valor sea undefined. Después de eliminar la propiedad, es falsa y la clave desaparece de Object.keys. La decisión del código debe ser explícita: use Object.hasOwn cuando el informe pregunte si el propio carrito proporcionó un campo; compare el valor cuando la pregunta trate sobre el contenido almacenado. Se necesita la notación de corchetes para promo-2026 porque la clave contiene un guion y está guardada en una variable.

Para corregirlo, actualice los nombres fijos habituales con notación de punto y los nombres que llegan como datos con corchetes. Añada una prueba de regresión para valores ausentes, falsos, indefinidos y presentes, de modo que la veracidad no los reduzca a un único resultado. Si la propiedad se hereda de un prototipo, compruebe que sea propia cuando se exigen datos suministrados por el usuario. Así, el comportamiento del carrito y el informe de auditoría permanecen alineados.

```js
const cart = { quantity: 2, coupon: undefined };
const field = "promo-2026";
cart[field] = "EXTRA5";
cart.quantity = 3;
console.log(Object.hasOwn(cart, "coupon"), cart.coupon);
delete cart.coupon;
console.log("coupon" in cart, Object.keys(cart).join(","));
```

```text
true undefined
false quantity,promo-2026
```

:::predict Evidencia: leer cart.coupon devuelve undefined, pero Object.hasOwn(cart, "coupon") devuelve true. ¿Qué debe distinguir el informe?
La clave está presente y su valor es undefined. Use una prueba de pertenencia para distinguirla de una ausencia, y use delete solo cuando deba eliminarse la clave.
:::

:::warning Errores comunes
- **Usar el punto para claves dinámicas.** Una variable tras un punto es un nombre literal, así que el campo calculado lee la propiedad equivocada en silencio.
- **Tratar undefined como prueba de ausencia.** Una propiedad presente puede valer undefined; pertenencia y lectura responden preguntas distintas.
- **Asignar undefined para eliminar.** La clave permanece y aparece al enumerar, lo que puede romper la salida posterior.
- **Esperar que delete quite heredadas.** Actúa solo sobre propias; los valores del prototype pueden reaparecer en la búsqueda.
- **Leer mal escrito un campo fijo.** El resultado es undefined, no un error, y esa salida silenciosa es un fallo frecuente.
:::

:::exam-lens Enfoque del examen
- Prediga el valor leído con punto y con corchetes cuando la clave viene de una variable.
- Distinga una propiedad en undefined de una eliminada con delete mediante pertenencia y enumeración.
- Decida si los corchetes son necesarios con guiones, espacios o valores en ejecución.
- Indique qué devuelve delete y qué no puede eliminar de la cadena de prototype.
:::

## Resumen

- **Objetos y propiedades**: Nombre la propiedad creada y su valor siempre que describa una asignación.
- **Notación con punto**: Úsela solo para identificadores fijos escritos en el código.
- **Notación con corchetes**: Use corchetes cuando la clave sea una variable o el nombre no sea un identificador simple.
- **Leer una propiedad que falta**: Trate el undefined de una lectura como señal para comprobar la pertenencia.
- **Actualizar una propiedad**: Diga que la asignación actualiza un valor o crea una propiedad propia nueva.
- **Eliminar una propiedad**: Use delete para quitar una clave y undefined solo para borrar un valor.
