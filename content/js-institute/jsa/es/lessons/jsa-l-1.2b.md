---
id: jsa-l-1.2b
exam: jsa
lang: es
title: "Estrategias de copia superficial y profunda para objetos"
summary: "Copie objetos con spread y Object.assign conociendo sus límites superficiales, y clone después datos anidados de forma predecible con structuredClone o JSON cuando convenga."
---

## Escenario

Un editor de borradores copia un objeto de documento antes de editarlo, esperando que la versión guardada quede intacta. La copia se hace con un spread superficial y, tras editar un objeto author anidado, la versión guardada también cambia. Un segundo intento copia con serialización JSON, y un campo con valor de función desaparece sin aviso. El ticket exige distinguir copia superficial y profunda, elegir con seguridad para datos planos anidados y explicar qué no puede copiar cada método.

## Lo que necesita saber

### Ideas centrales

**Copia superficial**: Una copia superficial crea un objeto nuevo de nivel superior cuyos valores se copian por referencia en los objetos anidados. Cambiar un objeto anidado a través de la copia cambia también el original anidado, porque ambos apuntan al mismo valor. Las copias superficiales protegen solo las asignaciones del nivel superior, el malentendido de clonación más frecuente en el código de ejercicios. Llame superficiales a spread y Object.assign y espere referencias anidadas compartidas.

**Copias con spread y Object.assign**: El spread de objetos y Object.assign construyen un objeto nuevo copiando propiedades enumerables propias desde las fuentes a un destino. Ninguno recursiona en objetos anidados, y ambos evalúan los getters al copiar. Difieren en manejo de errores y elección del destino, pero su profundidad es la misma. Trate spread y assign como herramientas de copia del nivel superior, no como clonadores profundos.

**Copia profunda de datos planos**: Una copia profunda duplica objetos y arreglos anidados, para que las ediciones posteriores dejen intacto el original en todos los niveles. structuredClone lo hace para muchos tipos de datos incorporados, incluidos datos planos anidados, arreglos, mapas y conjuntos. Elegir una copia profunda es decidir independencia, no solo crear otro nombre de variable. Use structuredClone cuando se requiera independencia anidada en datos compatibles.

### Cómo encajan las piezas

**Clonación por viaje de ida y vuelta con JSON**: Analizar la salida de JSON.stringify crea datos planos independientes, porque la serialización captura valores como texto y el análisis reconstruye objetos nuevos. El viaje elimina funciones y valores undefined, convierte fechas en cadenas y falla con estructuras circulares. Conviene para datos planos con forma JSON que de todos modos deben cruzar una frontera de texto. Use el viaje de ida y vuelta con JSON solo para datos planos y espere pérdidas de tipo.

**Referencias y mutación**: Dos variables pueden referirse a un mismo objeto, así que asignar por sí solo nunca clona nada. La independencia exige crear contenedores nuevos en cada nivel que deba divergir. En comentarios de revisión, la prueba práctica de cualquier expresión de copia es nombrar qué niveles se comparten. Pregunte qué niveles anidados siguen compartiendo referencias tras una copia.

**Estructuras circulares**: Una estructura que se refiere a sí misma no se puede serializar con JSON.stringify y lanza un TypeError. Las herramientas de clonación profunda que admiten ciclos manejan referencias repetidas registrando los objetos ya copiados. Los datos circulares son una señal fuerte para elegir el método de clonación con deliberación, en lugar de recurrir a JSON por hábito. Compruebe si hay ciclos antes de elegir una copia basada en JSON.

| Método | Nuevo en nivel superior | Nuevo en anidados | Pierde o falla con |
|---|---|---|---|
| spread o assign | sí | no | independencia anidada |
| structuredClone | sí | sí | funciones y nodos del DOM |
| Viaje de ida y vuelta con JSON | sí | sí | funciones, undefined, ciclos |

### Comprobar su comprensión

Practique dibujando el grafo de referencias antes y después de cada copia, en lugar de leer solo la sintaxis. Dibuje cajas para el objeto del nivel superior y para cada objeto anidado, y flechas para cada propiedad que apunta a una caja anidada. Una copia superficial añade una caja superior nueva pero reutiliza las mismas flechas anidadas, mientras que una profunda añade cajas nuevas en todos los niveles. Con ese hábito, las preguntas sobre copias con JSON también se concretan: la serialización aplana el grafo a texto y el análisis reconstruye un grafo nuevo sin cajas compartidas, a costa de lo que el texto no representa. Ese modelo mental se transfiere directamente a depurar mutaciones compartidas accidentales en programas mayores.

Prefiera leer los valores con las mismas operaciones que usará el examen: acceso a propiedades, iteración, llamadas explícitas a métodos en instancias y salida de consola de typeof o de resultados de Object.keys. Cuando un resultado sorprenda, reduzca el fragmento hasta que quede un solo mecanismo, como búsqueda en el prototype, coerción o enlace del receptor. Los experimentos pequeños con una sola pieza móvil resuelven estas preguntas más rápido que releer una definición.

## Cómo funciona en la práctica

La copia superficial comparte el objeto author anidado, mientras que la copia con structuredClone recibe un author independiente, y las líneas de consola prueban la diferencia.

```js
const saved = { title: "Draft", author: { name: "Ada" } };
const shallow = { ...saved };
shallow.author.name = "Grace";
console.log(saved.author.name, shallow.author.name);
const deep = structuredClone(saved);
deep.author.name = "Lin";
console.log(saved.author.name, deep.author.name);
```

Tras el spread superficial, editar shallow.author.name cambia también saved.author.name a Grace, porque ambos objetos superiores referencian un solo objeto author. La copia con structuredClone, hecha después, recibe su propio author, así que poner su nombre en Lin deja el guardado en Grace. Ese par de salidas es la distinción completa entre superficial y profundo en miniatura. Un viaje de ida y vuelta con JSON también habría dado independencia para estos datos planos, pero habría convertido fechas en cadenas y descartado campos con funciones. Las preguntas del examen suelen esconder la referencia anidada compartida tras una inocente copia superior, así que rastrear qué objetos se comparten es el paso fiable para resolverlas.

## Errores comunes

- **Llamar clonación a asignar un alias.** Asignar una variable de objeto a otra crea un segundo nombre del mismo objeto, sin cambiar su independencia.
- **Esperar que spread clone objetos anidados.** Spread copia referencias en niveles anidados, y las ediciones vuelven al original.
- **Usar copias con JSON para valores ricos.** Las funciones desaparecen, las fechas se vuelven cadenas y las estructuras circulares lanzan errores.
- **Ignorar arreglos compartidos dentro de objetos copiados.** Los arreglos son objetos, así que los anidados también se comparten en copias superficiales.
- **Recurrir a la clonación profunda por defecto.** Muchas actualizaciones necesitan solo una copia superficial y sustituir explícitamente el objeto anidado cambiado.

## Enfoque del examen

- Prediga si editar una propiedad anidada en una copia con spread cambia el objeto original.
- Elija structuredClone para datos planos anidados independientes y nombre los valores que no puede clonar.
- Indique qué elimina, convierte o rechaza un viaje de ida y vuelta con JSON en los datos copiados.
- Explique por qué una asignación simple crea un alias en lugar de una copia.

## Resumen

- **Copia superficial**: Llame superficiales a spread y Object.assign y espere referencias anidadas compartidas.
- **Copias con spread y Object.assign**: Trate spread y assign como herramientas de copia del nivel superior, no como clonadores profundos.
- **Copia profunda de datos planos**: Use structuredClone cuando se requiera independencia anidada en datos compatibles.
- **Clonación por viaje de ida y vuelta con JSON**: Use el viaje de ida y vuelta con JSON solo para datos planos y espere pérdidas de tipo.
- **Referencias y mutación**: Pregunte qué niveles anidados siguen compartiendo referencias tras una copia.
- **Estructuras circulares**: Compruebe si hay ciclos antes de elegir una copia basada en JSON.
