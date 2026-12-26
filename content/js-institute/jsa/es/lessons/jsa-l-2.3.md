---
id: jsa-l-2.3
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-2.3
lang: es
title: Relacionar las clases con la mecánica de constructores y prototypes
summary: Explique cómo las clases se reducen a funciones constructoras y prototypes, cuándo difiere la semántica de clase y cómo inspeccionar
  la estructura de una clase en ejecución.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes
  title: Classes (MDN)
  checked: 2026-12-09
  expect:
  - class
  - constructor
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/prototype
  title: Object.prototype (MDN)
  checked: 2026-12-09
  expect:
  - prototype
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/class
  title: Class declarations (MDN)
  checked: 2026-12-09
  expect:
  - class declarations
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
Una ingeniera hereda una biblioteca que mezcla clases, funciones constructoras y asignaciones manuales al prototype para los mismos objetos. Un comentario de revisión afirma que las clases son un sistema separado, sin conexión con los prototypes, y sigue un error cuando un método añadido al prototype de un constructor no aparece en instancias de clase de una subclase. El ticket pide una explicación unificada de clases como constructoras, dónde la semántica de clase añade reglas estrictas, e inspecciones que revelan la estructura.
:::

## Lo que necesita saber

### Ideas centrales

**Clases como constructoras**: Un valor de clase es una función marcada para uso como constructor, con una propiedad prototype cuyos métodos se instalan no enumerables. Llamarlo con new sigue el modelo de las funciones constructoras, más reglas de campos y modo estricto. Por eso las técnicas con prototypes funcionan alrededor de los cuerpos de clase. Describa una clase como una función constructora estricta con semántica añadida.

**Instalación de métodos en el prototype**: Los métodos del cuerpo de clase van en el prototype con writable y configurable en true y enumerable en false. Asignaciones manuales como Ctor.prototype.method = fn crean en cambio propiedades propias enumerables en ese prototype. La enumerabilidad revela así el estilo de definición que creó el método. Compare la enumerabilidad del descriptor para revelar ese estilo.

**Vínculo estático**: Los miembros estáticos son propiedades propias del objeto función de clase, y las subclases se vinculan al objeto de clase padre para heredarlos. Los prototypes de instancia se vinculan aparte, por la cadena de instancias. Esas dos cadenas explican por qué lo estático se hereda sin volverse método de instancia. Trace por separado ambas cadenas.

### Cómo encajan las piezas

**Restricciones solo de clase**: Las clases corren en modo estricto, rechazan construir sin new, no se elevan y lanzan error con ciertos duplicados o construcciones heredadas. Campos privados y reglas de super en derivadas tampoco tienen equivalente en funciones constructoras simples. Son añadidos sobre mecánica compartida, no un modelo nuevo. Enumere las reglas más estrictas de clase como añadidos a la mecánica de constructores.

**Inspección en ejecución**: Object.getOwnPropertyDescriptor en un prototype revela la enumerabilidad, typeof en una clase devuelve function, y Function.prototype.toString muestra su texto fuente. Object.getPrototypeOf en una instancia recorre la cadena de la búsqueda. Esos comandos zanjan con hechos las disputas sobre estilos. Inspeccione tipo, descriptores y vínculos antes de discutir modelos.

**Mezclar estilos con seguridad**: Añadir un método al prototype de una clase ya declarada funciona mediante búsqueda, mientras sustituir el objeto prototype separa a instancias anteriores de miembros nuevos. Las cadenas de subclases pasan por cada prototype en orden, así que adiciones a un prototype padre siguen visibles. Mezclar es seguro si identidad y vínculo permanecen estables. Añada a prototypes existentes en lugar de sustituir objetos prototype.

| Característica | Función constructora | Clase |
|---|---|---|
| Llamada sin new | permitida con efectos secundarios | lanza error |
| Modo estricto | solo si se solicita | siempre |
| Campos de clase | asignación manual | declarados en el cuerpo |
| Métodos enumerables | depende del estilo de asignación | no enumerables |

### Comprobar su comprensión

Traduzca un ejemplo breve de función constructora a una clase y de vuelta a una función en un cuaderno de laboratorio, enumerando qué debe escribirse distinto en cada paso. La traducción expone qué rasgos son azúcar, como la colocación de métodos, y cuáles son añadidos semánticos, como los campos privados, el momento de los campos y el requisito de new. Inspeccione descriptores antes y después de traducir para atrapar diferencias de enumerabilidad que oculta la salida simple. Un segundo ejercicio añade un método a un prototype padre cuando ya existen instancias de subclase y confirma que la búsqueda aún lo encuentra, mientras que sustituir el objeto prototype rompe esa visibilidad para instancias anteriores. Esos dos resultados separan añadir a un vínculo de sustituir un vínculo, distinción que las preguntas de escenario exploran con cuidado.

## Cómo funciona en la práctica

La función constructora asigna un método enumerable en el prototype, mientras que la clase instala un método no enumerable, y ambas implementaciones de greet funcionan mediante búsqueda en la instancia.

```js
function Old(name) { this.name = name; }
Old.prototype.greet = function() { return "hi " + this.name; };
class Fresh {
  constructor(name) { this.name = name; }
  greet() { return "hi " + this.name; }
}
console.log(typeof Fresh, Object.keys(Fresh.prototype));
console.log(Object.keys(Old.prototype));
console.log(new Fresh("Ada").greet(), new Old("Ada").greet());
```

Ambos objetos saludan bien, porque la búsqueda recorre el prototype de la instancia en cualquier estilo. Los listados difieren: Fresh.prototype no informa claves de método enumerables, mientras Old.prototype lista greet por el estilo de asignación. Esa inspección prueba que ambos modelos comparten la búsqueda y difieren en predeterminados de descriptor. Fresh sin new lanzaría error, mientras Old sin new se comportaría mal en silencio: la regla estricta de clase en acción. El examen pide traducir entre estilos y predecir enumerabilidad, llamadas y visibilidad, y el modelo unificado responde a todo desde una cadena.

### Diagnóstico resuelto: la sintaxis de clase conserva la mecánica de funciones constructoras

Una persona revisora inspecciona `class Receipt { total() { return this.amount; } }` y espera que `total` aparezca como propiedad propia enumerable en cada instancia. Las comprobaciones del tiempo de ejecución muestran lo contrario: el método se encuentra mediante `Receipt.prototype` y no es enumerable del mismo modo que una asignación como `receipt.extra = ...`. Esto concuerda con que la sintaxis de clase use la mecánica de constructor y prototipo, a la vez que conserva reglas propias como el modo estricto y la obligación de usar `new`. Compare `Object.hasOwn(receipt, "amount")` con `Object.hasOwn(receipt, "total")` y luego inspeccione `Object.getPrototypeOf(receipt) === Receipt.prototype`. Estas comprobaciones distinguen los campos de instancia de los métodos compartidos sin tratar las clases como simples alias textuales de las funciones constructoras antiguas.

:::predict Una instancia de `Receipt` tiene su propio campo `amount`, pero `Object.hasOwn(receipt, "total")` es false y `receipt.total()` funciona. ¿Dónde se debe encontrar el método?
El método se comparte en `Receipt.prototype`, que forma parte de la cadena de prototipos de la instancia. Confírmelo con `Object.getPrototypeOf(receipt) === Receipt.prototype`; el campo es una propiedad propia de la instancia, mientras que el método de clase no lo es.
:::

:::warning Errores comunes
- **Afirmar que las clases no tienen prototypes.** Sus instancias usan búsqueda en el prototype como las constructoras.
- **Esperar métodos de clase en Object.keys.** Son propiedades no enumerables del prototype.
- **Sustituir un objeto prototype para añadir comportamiento.** Las anteriores conservan la cadena vieja y pierden los miembros nuevos.
- **Suponer que en funciones faltan las restricciones de clase.** Allí siguen disponibles llamadas simples, elevación y modo descuidado.
- **Mezclar las cadenas paralelas en una imagen.** La herencia estática sigue vínculos de clase; el envío de métodos, vínculos de prototype de instancia.
:::

:::exam-lens Enfoque del examen
- Explique una clase como constructora estricta con métodos en el prototype.
- Prediga la enumerabilidad de métodos asignados frente a métodos del cuerpo de clase.
- Trace la herencia estática y el envío de instancia como cadenas paralelas.
- Indique las restricciones de clase: sin new, modo estricto y orden de declaración.
:::

## Resumen

- **Clases como constructoras**: Describa una clase como constructora estricta con semántica añadida.
- **Instalación de métodos en el prototype**: Compare la enumerabilidad del descriptor para revelar el estilo de definición.
- **Vínculo estático**: Trace por separado ambas cadenas.
- **Restricciones solo de clase**: Enumere las reglas de clase más estrictas como añadidos a la mecánica de constructores.
- **Inspección en ejecución**: Inspeccione tipo, descriptores y vínculos antes de discutir modelos.
- **Mezclar estilos con seguridad**: Añada a prototypes existentes en lugar de sustituir objetos prototype.
