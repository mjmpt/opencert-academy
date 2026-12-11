---
id: jsa-l-1.3
exam: jsa
lang: es
title: "Métodos, contexto this y llamadas según el receptor"
summary: "Defina métodos de objeto, explique cómo se enlaza this al llamar y prediga los resultados cuando los métodos se extraen o se llaman sin receptor."
---

## Escenario

Un objeto contador expone un método increment que actualiza su campo count mediante this. Llamado como counter.increment(), el script funciona. Un manejador de botón recibe después la función extraída y la llama sin receptor, y la actualización del conteo falla. Un segundo ejemplo toma prestado el mismo método en otro objeto con call, y el resultado sorprende al equipo porque el método prestado actualiza el receptor nuevo. El ticket pide una explicación única de definición de métodos, enlace del receptor y extracción, aplicable a cada sitio de llamada.

## Lo que necesita saber

### Ideas centrales

**Métodos como propiedades**: Un método es una propiedad cuyo valor es una función, definida normalmente con la sintaxis concisa de método dentro de un literal de objeto o un cuerpo de clase. El valor de función en sí no captura un objeto al definirse. Todo acoplamiento con un objeto concreto surge después, al llamar, mediante el receptor usado en esa invocación. Defina el método una vez y describa el receptor por separado en cada llamada.

**El enlace de this**: Dentro de una función ordinaria, this se refiere al receptor de la llamada actual, no al lugar donde se escribió la función. Una llamada obj.method() pone this en obj, mientras que una llamada simple setThis() pone this en undefined en modo estricto o en el objeto global en modo descuidado. Esa regla de llamada explica el contador que funciona y el manejador que falla. Prediga this desde la expresión de llamada, nunca desde el sitio de definición.

**Extracción de métodos**: Extraer un método a una variable copia la referencia a la función sin su receptor. Llamar después la variable pierde el contexto del objeto original, aunque el texto de la función mencione campos con this. Extraer es seguro solo si la función no depende de un receptor o si se suministra uno nuevo explícitamente. Trate la extracción como pérdida de contexto, salvo que la función sea independiente del receptor.

### Cómo encajan las piezas

**Receptores explícitos**: Los métodos call y apply invocan una función con un valor this elegido, y bind devuelve una función nueva prefijada con ese receptor. Estas herramientas hacen que métodos prestados funcionen deliberadamente con otro receptor. Son la reparación para la extracción cuando en el sitio de llamada no hay sintaxis directa de método. Use call, apply o bind cuando una función deba ejecutarse con un receptor elegido.

**Funciones flecha y this léxico**: Las funciones flecha no crean su propio enlace this; capturan en su lugar el this del ámbito envolvente al definirse. Sirven para callbacks que deben conservar el receptor circundante. Su contrapartida: no sirven como métodos ordinarios cuando se requiere variación del receptor por llamada. Use flechas para callbacks con receptor capturado, no para métodos con receptor variable.

**Reglas del receptor en modo estricto**: En modo estricto, una llamada simple pasa undefined como this, así que leer this.count lanza un error. En modo descuidado, el objeto global sustituye al receptor ausente y produce asignaciones globales confusas en lugar de un error claro. Los módulos y los cuerpos de clase corren en modo estricto, lo que hace visible pronto la pérdida del receptor. Espere que el modo estricto exponga los receptores perdidos como errores, no como escrituras globales.

| Forma de llamada | Valor de this | Resultado típico |
|---|---|---|
| obj.method() | obj | se actualizan los campos del receptor |
| const f = obj.method y luego f() | sin receptor | falla o usa el objeto global |
| method.call(other) | other | se actualiza el receptor prestado |
| Callback flecha dentro de un método | receptor envolvente | se conserva el contexto capturado |

### Comprobar su comprensión

Trace los valores del receptor en una tabla, una fila por expresión de llamada. En cada fila escriba la expresión, el receptor que suministra y el campo que tocará el cuerpo. Las filas de llamada extraída simple muestran sin receptor; las de llamada a método, el objeto antes del punto; las de call, el argumento suministrado. Construir esa tabla para el contador revela por qué el mismo texto de función puede actualizar objetos distintos. Una variación valiosa: sustituya el método ordinario por una propiedad de función flecha y repita la tabla. La flecha extraída conserva al contador capturado como receptor, lo que sorprende a quien espera que la extracción se comporte igual siempre. Nombrar el tipo de función antes de trazar la llamada evita esa sorpresa.

Trabaje en orden fijo en cada ejercicio: escriba primero el ejemplo ejecutable más pequeño, prediga la salida antes de ejecutarlo y cambie un detalle cada vez. Las respuestas de JavaScript suelen depender de una sola distinción, como propiedad propia frente a heredada o llamada a método frente a referencia extraída. Aislarla en un script mínimo evita que un ejemplo grande oculte la regla exacta que examina el examen, y le da una comprobación repetible tras cada edición.

## Cómo funciona en la práctica

El contador incrementa con una llamada normal a método, la función extraída se invoca después con receptor explícito y, por último, el mismo método se toma prestado en un segundo objeto.

```js
const counter = {
  count: 0,
  increment() { this.count++; }
};
counter.increment();
const extracted = counter.increment;
extracted.call(counter);
console.log(counter.count);
const other = { count: 10 };
counter.increment.call(other);
console.log(other.count);
```

La primera llamada pone this en counter y lleva count a 1. La extracción sola perdería ese receptor, así que extracted.call(counter) suministra counter explícitamente y cuenta llega a 2. Tomar el método prestado con call(other) actualiza después el segundo objeto a 11, lo que prueba que el cuerpo sigue al receptor que suministre la llamada. Ninguna línea cambia la función guardada, y aun así ocurren tres resultados de receptor distintos: esa es la lección central. Los escenarios del examen presentan exactamente estas formas y preguntan qué contiene un campo después, así que trazar el receptor en cada llamada resuelve la pregunta sin adivinar desde la definición.

## Errores comunes

- **Suponer que this queda fijo al definir.** Las funciones ordinarias reciben this en cada llamada; la expresión de llamada decide el receptor.
- **Extraer métodos a callbacks sin bind.** Se pierde el receptor y las lecturas de campos fallan o apuntan al objeto equivocado.
- **Usar funciones flecha como métodos con receptor variable.** Las flechas capturan el receptor envolvente e ignoran contextos posteriores de llamada.
- **Esperar ayuda de la sustitución global en modo descuidado.** Oculta la pérdida del receptor escribiendo en el objeto global en lugar de fallar con claridad.
- **Olvidar que call suministra el receptor explícitamente.** Los métodos prestados actualizan el objeto suministrado, no aquel junto al que se escribieron.

## Enfoque del examen

- Prediga this en llamadas a método, llamadas simples, llamadas extraídas e invocaciones con call o apply.
- Explique por qué extraer un método rompe el acceso a campos que depende del receptor.
- Contraste el enlace this de métodos ordinarios con la captura léxica de las funciones flecha.
- Indique el resultado en modo estricto cuando se llama sin receptor a una función dependiente del receptor.

## Resumen

- **Métodos como propiedades**: Defina el método una vez y describa el receptor por separado en cada llamada.
- **El enlace de this**: Prediga this desde la expresión de llamada, nunca desde el sitio de definición.
- **Extracción de métodos**: Trate la extracción como pérdida de contexto, salvo que la función sea independiente del receptor.
- **Receptores explícitos**: Use call, apply o bind cuando una función deba ejecutarse con un receptor elegido.
- **Funciones flecha y this léxico**: Use flechas para callbacks con receptor capturado, no para métodos con receptor variable.
- **Reglas del receptor en modo estricto**: Espere que el modo estricto exponga los receptores perdidos como errores, no como escrituras globales.
