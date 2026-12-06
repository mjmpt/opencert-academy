---
id: jse-l-2.2d
exam: jse
lang: es
title: "Objetos"
summary: "Literales de objeto, propiedades, acceso con punto y con corchetes, añadir, cambiar y eliminar propiedades, métodos, el operador in, Object.keys y los objetos como referencias."
---

## Escenario

Tomas tiene que guardar un cliente para el sitio de reservas: un nombre, una dirección de correo electrónico, una edad y si el cliente tiene suscripción al boletín. Son cuatro datos que pertenecen juntos. Cuatro variables separadas funcionarían, pero pasarlas de un lado a otro y mantenerlas sincronizadas resulta complicado. Su jefe le dice: "Use un objeto." Esta lección explica cómo un objeto agrupa datos, cómo leerlos y cambiarlos, y qué debe vigilar.

## Lo que necesita saber

### Qué es un objeto

Un **objeto** es una colección de **propiedades**. Cada propiedad tiene una **clave** (un nombre) y un **valor**. Se crea un objeto con un **literal de objeto**: llaves con pares `key: value` separados por comas.

```js
const customer = {
  name: "Ada",
  email: "ada@example.com",
  age: 36,
  subscribed: true
};
console.log(customer);
console.log(typeof customer);
```

La salida es `{ name: 'Ada', email: 'ada@example.com', age: 36, subscribed: true }` y después `object`. Las claves son cadenas de texto (o símbolos), y los valores pueden ser de cualquier tipo, incluidos arrays y otros objetos.

### Leer propiedades

Hay dos formas de leer una propiedad.

- **Notación de punto**: `customer.name`. Úsela cuando conozca la clave y sea un identificador válido.
- **Notación de corchetes**: `customer["name"]`. Úsela cuando la clave esté en una variable o contenga caracteres como espacios o guiones.

```js
const customer = { name: "Ada", "home city": "London" };
const field = "name";
console.log(customer.name);
console.log(customer[field]);
console.log(customer["home city"]);
console.log(customer.phone);
```

La salida es `Ada`, `Ada`, `London` y `undefined`. Leer una clave que no existe devuelve `undefined`, no un error.

### Cambiar, añadir y eliminar

Asigne un valor a una propiedad para cambiarla. Asigne a una clave nueva para añadirla. El operador `delete` elimina una propiedad.

```js
const customer = { name: "Ada", age: 36 };
customer.age = 37;
customer.country = "UK";
delete customer.name;
console.log(customer);
```

La salida es `{ age: 37, country: 'UK' }`. Esto funciona incluso cuando el objeto se declaró con `const`, porque `const` solo impide asignar otro valor a `customer` en sí.

### Comprobar y listar claves

El operador `in` indica si existe una clave. Devuelve `true` aunque el valor sea `undefined`, lo que distingue entre "ausente" y "presente pero vacía". `Object.keys(obj)` devuelve un array con los nombres de las claves propias del objeto, y `Object.values(obj)` devuelve un array con sus valores.

```js
const customer = { name: "Ada", phone: undefined };
console.log("name" in customer);
console.log("phone" in customer);
console.log("email" in customer);
console.log(Object.keys(customer));
console.log(Object.values(customer));
```

La salida es `true`, `true`, `false`, `[ 'name', 'phone' ]` y `[ 'Ada', undefined ]`.

### Métodos

Una propiedad cuyo valor es una función se llama **método**. Puede usar la palabra clave `this` para leer otras propiedades del mismo objeto cuando se llama con notación de punto.

```js
const customer = {
  name: "Ada",
  greet() {
    return "Hello, " + this.name;
  }
};
console.log(customer.greet());
```

La salida es `Hello, Ada`. Ya ha usado métodos en valores integrados, por ejemplo `"abc".toUpperCase()` y `cart.push("pen")`.

### Objetos anidados y arrays

Los valores pueden ser objetos o arrays. Encadene los accesos para llegar a un valor profundo.

```js
const order = {
  id: 7,
  customer: { name: "Ada" },
  items: ["pen", "book"]
};
console.log(order.customer.name);
console.log(order.items[1]);
console.log(order.items.length);
```

La salida es `Ada`, `book` y `2`. Si un objeto en medio de la cadena es `undefined`, el siguiente acceso lanza un `TypeError`, por ejemplo `order.payment.method` cuando falta `payment`. El encadenamiento opcional, `order.payment?.method`, se detiene y devuelve `undefined` en su lugar.

### Los objetos se comparten por referencia

Al igual que los arrays, los objetos se almacenan por referencia. Asignar un objeto a otra variable no lo copia, y comparar dos objetos con `===` compara su identidad.

```js
const a = { n: 1 };
const b = a;
b.n = 2;
console.log(a.n);
console.log(a === { n: 2 });
```

La salida es `2` y `false`. Para hacer una copia superficial, use la sintaxis de propagación (spread) para copiar las propiedades en un objeto nuevo: `const c = { ...a };`.

|| Tarea | Sintaxis | Resultado |
||---|---|---|
|| Leer | `obj.key` o `obj["key"]` | El valor, o `undefined` |
|| Añadir o cambiar | `obj.key = value` | La propiedad queda asignada |
|| Eliminar | `delete obj.key` | La propiedad desaparece |
|| Comprobar una clave | `"key" in obj` | `true` o `false` |
|| Listar claves | `Object.keys(obj)` | Array de cadenas de texto |

## Cómo funciona en la práctica

Tomas guarda el cliente del ticket, añade una función que genera una etiqueta corta y añade una lectura segura para un campo que falta.

```js
const customer = {
  name: "Ada",
  email: "ada@example.com",
  age: 36,
  subscribed: true,
  label() {
    return `${this.name} <${this.email}>`;
  }
};

customer.subscribed = false;
customer.plan = "basic";
console.log(customer.label());
console.log(customer.plan);
console.log(customer.phone);
console.log(Object.keys(customer).length);
```

La salida es `Ada <ada@example.com>`, `basic`, `undefined` y `6`. Hay seis claves: `name`, `email`, `age`, `subscribed`, `label` y `plan`.

Después escribe un bucle sobre las claves del objeto para generar una línea de depuración para el equipo de soporte.

```js
const customer = { name: "Ada", age: 36, plan: "basic" };
const parts = [];
for (const key of Object.keys(customer)) {
  parts.push(`${key}=${customer[key]}`);
}
console.log(parts.join(", "));
```

La salida es `name=Ada, age=36, plan=basic`. Usa notación de corchetes porque la clave está guardada en la variable `key`. La notación de punto buscaría una propiedad llamada literalmente `key`.

Por último, corrige un error en el que dos pantallas modificaban el mismo cliente sin querer. Ambas recibían el mismo objeto. La solución es dar a la segunda pantalla una copia.

```js
const original = { name: "Ada", plan: "basic" };
const copy = { ...original };
copy.plan = "premium";
console.log(original.plan);
console.log(copy.plan);
```

La salida es `basic` y `premium`. La copia es independiente, así que la segunda pantalla ya no puede afectar a la primera. La copia con propagación es superficial: los objetos anidados dentro siguen compartidos.

## Errores comunes

- **Usar notación de punto con una variable.** `obj.key` busca una propiedad llamada `key`. Use `obj[key]` cuando el nombre esté en una variable.
- **Leer una propiedad profunda de un objeto que falta.** `a.b.c` lanza un `TypeError` si `a.b` es `undefined`. Compruébelo antes, o use `?.`.
- **Suponer que `const` congela el objeto.** Las propiedades aún pueden cambiar.
- **Comparar objetos con `===`.** Dos objetos con el mismo contenido no son iguales. Compare sus propiedades.
- **Copiar con `=`.** Crea un segundo nombre para el mismo objeto. Use propagación o copie de forma deliberada.
- **Escribir la clave con mayúsculas distintas.** `Name` y `name` son claves diferentes. La incorrecta se lee como `undefined`.

## Enfoque del examen

- Escriba y lea literales de objeto, con notación de punto y de corchetes.
- Añada, cambie y elimine propiedades, y prediga el resultado.
- Use `in` y `Object.keys()` para inspeccionar claves.
- Prediga qué ocurre cuando dos nombres se refieren al mismo objeto.
- Sepa que una propiedad que falta es `undefined`.

## Resumen

- Un objeto agrupa propiedades como pares `key: value` dentro de llaves.
- Lea con `obj.key` o `obj["key"]`. Una clave que falta da `undefined`.
- Asigne un valor para añadir o cambiar una propiedad, y use `delete` para eliminarla.
- `in` comprueba si existe una clave, y `Object.keys()` lista las claves.
- Una función guardada en una propiedad es un método y puede usar `this`.
- Los objetos se comparten por referencia. La propagación crea una copia superficial.
