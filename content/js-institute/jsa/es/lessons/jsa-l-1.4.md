---
id: jsa-l-1.4
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-1.4
lang: es
title: Funciones factoría y funciones constructoras
summary: Cree objetos con funciones factoría y funciones constructoras, fije métodos en el prototype y devuelva o ignore instancias correctamente.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/new
  title: new operator (MDN)
  checked: 2026-12-09
  expect:
  - new operator
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object
  title: Object (MDN)
  checked: 2026-12-09
  expect:
  - Object
  - properties
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/assign
  title: Object.assign() (MDN)
  checked: 2026-12-09
  expect:
  - Object.assign
  - target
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
Un módulo de pago necesita muchos objetos de descuento con el mismo comportamiento y tasas distintas. Una función factoría devuelve un literal nuevo en cada llamada y funciona para la primera versión. Una refactorización introduce una función constructora para compartir métodos, e instancias creadas sin new contaminan ahora el objeto global en modo descuidado. Un constructor también devuelve un objeto explícito de sustitución, que reemplaza a la instancia preparada. El ticket pide ambos patrones de creación, el papel de new y las condiciones en que los objetos devueltos toman el mando.
:::

## Lo que necesita saber

### Ideas centrales

**Funciones factoría**: Una factoría es una función ordinaria que construye y devuelve un objeto nuevo, normalmente desde parámetros capturados por instancia. Cada llamada crea closures y objetos de método nuevos, lo que mantiene independientes a las instancias a costa de duplicar valores de función. Las factorías no necesitan palabra clave especial y se combinan bien con literales y funciones auxiliares. Use una factoría cuando el estado capturado por instancia sea el objetivo.

**Funciones constructoras**: Una función constructora está diseñada para invocarse con new, asigna campos a this y suele apoyarse en un prototype compartido para los métodos. El operador new crea la instancia, enlaza this a ella, ejecuta el cuerpo y la devuelve, salvo que el cuerpo devuelva un objeto. La mayúscula es solo convención; la forma de invocación lleva el significado real. Describa los constructores por la invocación con new, no por la mayúscula.

**Los pasos del operador new**: Con new, el motor crea un objeto nuevo vinculado al prototype del constructor, enlaza this a ese objeto, ejecuta el cuerpo y devuelve el objeto si no se suministra un resultado de objeto. Un valor primitivo devuelto se ignora y se devuelve la instancia preparada. Un retorno explícito de objeto sustituye por completo a la instancia, patrón deliberado de sustitución. Enumere los pasos de new y nombre la sustitución por retorno de objeto.

### Cómo encajan las piezas

**Métodos compartidos en el prototype**: Asignar métodos a Constructor.prototype comparte un valor de función entre todas las instancias y ahorra memoria frente a métodos de factoría por instancia. La búsqueda en la instancia encuentra esos métodos por la cadena de prototype, y cada instancia aún puede ocultarlos con propiedades propias. Los métodos compartidos que dependen de this operan así sobre la instancia que reciba la llamada. Ponga el comportamiento compartido en el prototype y los datos de cada instancia en la instancia.

**Llamar un constructor sin new**: Llamar un constructor como función ordinaria pone this en otro lugar: el objeto global en modo descuidado o undefined en modo estricto, donde asignar un campo lanza error. Módulos y clases imponen comportamiento más estricto, y las clases rechazan por completo las llamadas simples. El hábito seguro es reservar los constructores exclusivamente para la invocación con new. Trate las llamadas simples a constructores como patrón de error, no como forma alternativa de creación.

**Sustitución por retorno del constructor**: Devolver un objeto desde el cuerpo de un constructor sustituye a la instancia preparada automáticamente, mientras que devolver un primitivo no tiene efecto. Devolver una función también sustituye, porque las funciones son objetos para esta regla. Los retornos de sustitución sirven para factorías de estilo singleton, pero sorprenden a quien espera siempre una instancia preparada. Compruebe los retornos explícitos de objeto antes de predecir la forma de una instancia.

| Patrón | Se crea con | Ubicación de métodos | Necesita new |
|---|---|---|---|
| Función factoría | literal devuelto | closures por instancia | no |
| Función constructora | invocación con new | a menudo en el prototype | sí |
| Clase (lección posterior) | invocación con new | en el prototype | sí |

### Comprobar su comprensión

Compare memoria e independencia creando dos descuentos con cada patrón y sustituyendo después el método de una instancia por una función propia. Los productos de factoría poseen su método, así que sustituir uno deja intacto el otro. Los de constructor comparten el método del prototype, pero asignar un método propio a una instancia oculta la entrada del prototype solo para esa instancia. Hacer ambas sustituciones e imprimir resultados hace tangible la diferencia entre ocultar y poseer. Una segunda variación añade un retorno explícito de objeto dentro del constructor y observa que new produce ese objeto devuelto en lugar de la instancia preparada, lo que fija la regla de sustitución que a las preguntas de escenario les encanta probar con código estilo singleton.

Mantenga el hábito de llevar un cuaderno breve de laboratorio: registre el fragmento, el valor predicho, el valor real y una frase que nombre la regla que explique cualquier diferencia. Ese hábito convierte una salida sorprendente en una regla con nombre, la habilidad exacta que miden las preguntas de escenario. Revise las diferencias al día siguiente con un fragmento nuevo construido solo desde la regla, para que esta se recuerde en lugar de solo reconocerse en la página.

## Cómo funciona en la práctica

La factoría construye un literal con método propio, mientras que el constructor se apoya en un método del prototype, y la comparación final muestra que ambos valores de método difieren.

```js
function makeDiscount(rate) {
  return { rate, apply(price) { return price-price*this.rate; } };
}
function Discount(rate) { this.rate = rate; }
Discount.prototype.apply = function(price) { return price-price*this.rate; };
const a = makeDiscount(0.1);
const b = new Discount(0.2);
console.log(a.apply(100), b.apply(100), a.apply === b.apply);
```

Ambos patrones producen un método apply funcional: 90 en el producto de factoría y 80 en el de constructor, con precio 100. Los valores de método no son idénticos, porque la factoría crea una función nueva por llamada mientras que la vía del constructor comparte una función del prototype. Llamar Discount sin new asignaría rate al receptor equivocado, algo que el patrón del prototype no impide por sí solo. Las preguntas del examen usan ese contraste para probar si el comportamiento compartido va en el prototype, si new está presente y si un retorno explícito sustituye a la instancia preparada. Nombrar esas tres comprobaciones resuelve la mayoría de los escenarios de patrones de creación.


### Diagnóstico práctico: un retorno explícito de objeto reemplaza la instancia creada con new

Un constructor de descuentos asigna una tasa a this, pero una instancia nueva no tiene la propiedad rate. El cuerpo también devuelve un objeto literal. Al usar new, el motor prepara una instancia vinculada al prototipo del constructor, ejecuta el cuerpo y devuelve el objeto explícito porque es un objeto. La instancia preparada se descarta del resultado que recibe quien llama. Si el constructor devuelve un valor primitivo o no devuelve nada, new entrega la instancia preparada.

El ejemplo aislado compara una función factoría, un constructor normal con un método compartido en el prototipo y un constructor con un retorno explícito de objeto. La factoría y el constructor de prototipo calculan descuentos, pero la identidad de sus métodos difiere: cada llamada a la factoría crea un método por instancia, mientras que las instancias del constructor comparten una función de prototipo. El objeto de reemplazo tiene kind y no tiene rate, lo que demuestra por qué importa la regla del retorno explícito. La mayúscula inicial del nombre del constructor es solo una convención; la invocación con new establece el receptor de la instancia.

Para el módulo de pago, decida si cada llamada necesita un objeto nuevo con estado capturado o instancias con métodos compartidos. Si usa el patrón de constructor, coloque los datos de instancia en this, el comportamiento compartido en el prototipo e invoque con new. Use una factoría cuando sea más claro devolver un objeto literal construido deliberadamente. Añada una prueba para cualquier retorno de objeto porque cambia la forma visible de la instancia; no dependa de una llamada simple al constructor, cuyo comportamiento difiere entre el modo estricto y el no estricto.

```js
function makeDiscount(rate) {
  return { rate, apply(price) { return price * (1-this.rate); } };
}
function Discount(rate) { this.rate = rate; }
Discount.prototype.apply = function(price) { return price * (1-this.rate); };
function OverrideDiscount(rate) { this.rate = rate; return { kind: "override" }; }
const factory = makeDiscount(0.1);
const instance = new Discount(0.2);
const replacement = new OverrideDiscount(0.3);
console.log(factory.apply(100), instance.apply(100), factory.apply === instance.apply);
console.log(replacement.kind, replacement.rate);
```

```text
90 80 false
override undefined
```

:::predict Evidencia: new Discount(0.3) devuelve un objeto con kind, pero rate es undefined aunque el cuerpo asignó this.rate. ¿Por qué?
El constructor devolvió explícitamente un objeto, que reemplaza la instancia preparada por new. Elimine ese retorno involuntario o use una factoría si el reemplazo es deliberado.
:::

```oca-lab
{
  "id": "jsa-l-1.4-constructor-return",
  "type": "branch",
  "title": "Diagnosticar un resultado inesperado del constructor",
  "prompt": "Use la forma del objeto devuelto y el comportamiento del método para elegir un patrón de creación.",
  "start": "return",
  "nodes": {
    "return": {
      "prompt": "new OverrideDiscount(0.3) tiene kind pero no rate, aunque el cuerpo asignó this.rate. ¿Qué explica el objeto observado?",
      "choices": [
        {
          "label": "El objeto explícito que devolvió el constructor reemplazó la instancia creada por new.",
          "verdict": "best",
          "outcome": "La forma del objeto devuelto coincide con la traza.",
          "explain": "Un retorno de objeto reemplaza la instancia preparada; se ignora un retorno primitivo.",
          "next": "pattern"
        },
        {
          "label": "La mayúscula inicial de OverrideDiscount impidió que new asignara campos.",
          "verdict": "avoid",
          "outcome": "La mayúscula es una convención y no implementa la semántica del constructor.",
          "explain": "La forma de invocación y la regla de retorno explícito determinan el resultado."
        },
        {
          "label": "Los métodos del prototipo se copian como propiedades propias y eliminan rate.",
          "verdict": "avoid",
          "outcome": "La búsqueda en el prototipo no elimina un campo propio asignado.",
          "explain": "Inspeccione el cuerpo del constructor para encontrar un retorno explícito de objeto."
        }
      ]
    },
    "pattern": {
      "prompt": "El componente necesita muchos descuentos con tasas propias y comportamiento compartido. ¿Qué diseño encaja?",
      "choices": [
        {
          "label": "Coloque la tasa mutable en el prototipo compartido para que todas las instancias usen el mismo valor.",
          "verdict": "avoid",
          "outcome": "Las instancias compartirían un estado que debería variar por descuento.",
          "explain": "Mantenga los datos propios en cada objeto."
        },
        {
          "label": "Use new Discount(rate), guarde rate en cada instancia y coloque apply en el prototipo; pruebe dos tasas.",
          "verdict": "best",
          "outcome": "Los objetos mantienen tasas independientes y comparten una función de método.",
          "explain": "Compruebe ambos cálculos y que la identidad del método de prototipo sea compartida."
        },
        {
          "label": "Llame al constructor como función normal y confíe en la mayúscula inicial para asignar this.",
          "verdict": "avoid",
          "outcome": "Una llamada simple no recibe la instancia creada por new.",
          "explain": "Use la forma de invocación prevista o una función factoría."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Llamar un constructor sin new.** Las asignaciones de campos caen en el objeto global en modo descuidado o lanzan error en modo estricto.
- **Devolver un objeto desde un constructor sin querer.** El objeto devuelto sustituye a la instancia preparada y los campos esperados pueden desaparecer.
- **Poner estado por instancia en el prototype.** Datos mutables compartidos en el prototype filtran cambios a todas las instancias.
- **Suponer que los métodos de factoría y constructor son el mismo valor.** Las factorías duplican funciones; los métodos del prototype se comparten.
- **Confiar en la mayúscula para imponer la llamada constructora.** Solo la forma de invocación y las reglas de clase protegen de verdad.
:::

:::exam-lens Enfoque del examen
- Distinga los retornos de factoría de la creación de instancias con constructor, y dónde viven los métodos en cada patrón.
- Trace los pasos del operador new, incluidas las reglas para retornos primitivos y de objeto.
- Prediga el resultado de llamar una función constructora como función simple.
- Explique cómo las propiedades propias ocultan métodos del prototype en instancias concretas.
:::

## Resumen

- **Funciones factoría**: Use una factoría cuando el estado capturado por instancia sea el objetivo.
- **Funciones constructoras**: Describa los constructores por la invocación con new, no por la mayúscula.
- **Los pasos del operador new**: Enumere los pasos de new y nombre la sustitución por retorno de objeto.
- **Métodos compartidos en el prototype**: Ponga el comportamiento compartido en el prototype y los datos de cada instancia en la instancia.
- **Llamar un constructor sin new**: Trate las llamadas simples a constructores como patrón de error, no como forma alternativa de creación.
- **Sustitución por retorno del constructor**: Compruebe los retornos explícitos de objeto antes de predecir la forma de una instancia.
