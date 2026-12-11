---
id: jsa-l-1.4b
exam: jsa
lang: es
title: "Object.create y cadenas de prototype"
summary: "Cree objetos con prototypes elegidos mediante Object.create, lea a través de la cadena de prototype y oculte valores heredados con seguridad."
---

## Escenario

Un sistema de temas define un objeto base de ajustes y muchos objetos derivados que heredan valores predeterminados y sustituyen algunos campos. Asignar la base directamente crea un alias, así que las ediciones se filtran a todas partes. Se propone Object.create para vincular cada derivado a la base sin copiar, y el equipo debe predecir qué valores devuelve una lectura tras una sustitución, qué claves informa la enumeración y qué ocurre cuando la base es null. El ticket pide un ejemplo de creación basada en prototype con reglas explícitas de ocultación.

## Lo que necesita saber

### Ideas centrales

**Fundamentos de Object.create**: Object.create(proto) crea un objeto nuevo vacío cuyo prototype interno es el objeto suministrado. El objeto nuevo empieza sin propiedades propias, salvo que un segundo argumento de descriptores las añada. Vincular, y no copiar, es el comportamiento definitorio, así que los cambios posteriores en los valores del prototype siguen visibles por la cadena. Describa create como vincular un objeto nuevo a un prototype elegido.

**Búsqueda en la cadena de prototype**: Las lecturas de propiedades recorren desde el objeto hacia su prototype y hacia arriba hasta encontrar un valor o hasta que la cadena termina en null. Las escrituras crean o actualizan normalmente propiedades propias en el receptor, en lugar de modificar el prototype, salvo que intervenga un setter en la cadena. Esta asimetría entre leer a través y escribir en local explica la ocultación. Indique que las lecturas buscan hacia arriba mientras las escrituras suelen quedarse en local.

**Ocultar valores heredados**: Asignar una propiedad en un objeto derivado crea una propiedad propia que oculta cualquier valor heredado con el mismo nombre. Las lecturas posteriores devuelven el valor propio, mientras que el valor del prototype queda intacto para otros derivados. Eliminar la propiedad propia revela de nuevo el valor heredado, lo que prueba que ocultar superpone capas en lugar de sustituir. Use la asignación para ocultar y delete para revelar de nuevo los valores heredados.

### Cómo encajan las piezas

**Objetos con prototype nulo**: Object.create(null) produce un objeto sin prototype, así que ningún nombre heredado como toString es alcanzable. Tales objetos sirven para diccionarios puros donde cada propiedad visible se suministró explícitamente. También carecen de métodos de conveniencia, así que cualquier comportamiento necesario debe aportarse como propiedad propia. Use un prototype nulo para diccionarios de datos limpios sin nombres heredados.

**Enumeración con prototypes**: Object.keys informa solo de claves enumerables propias, así que los predeterminados heredados vinculados por un prototype no aparecen en listas de claves. Un bucle for in sin protección sí enumera nombres heredados enumerables, lo que puede sorprender a los informes. Elegir la herramienta de enumeración decide así si los predeterminados se listan. Separe el listado propio de la visibilidad heredada al informar.

**Cambiar un vínculo de prototype**: Object.setPrototypeOf puede cambiar el prototype de un objeto tras crearlo, mientras que create fija el vínculo en el momento de creación para el objeto nuevo. Los métodos incorporados suelen leer la cadena actual, así que un objeto revinculado se comporta según sus ancestros nuevos. Para objetos nuevos en ejemplos didácticos, vincular al crear resulta más claro. Prefiera create al nacer frente a revincular después, por claridad.

| Operación | Objeto propio | Objeto prototype |
|---|---|---|
| Leer una clave propia ausente | devuelve valor heredado | sin cambios |
| Asignar la misma clave | crea una sombra propia | sin cambios |
| Eliminar la clave propia | el valor heredado vuelve a verse | sin cambios |
| Object.keys | solo claves propias | no se lista |

### Comprobar su comprensión

Dibuje la cadena como cajas vinculadas antes de ejecutar cualquier ejemplo con prototypes: el derivado a la izquierda, su prototype a la derecha y una flecha entre ambos. Marque las propiedades propias dentro de cada caja y las heredadas solo en la caja que las posee. Simule luego cada operación en el dibujo: una lectura busca de izquierda a derecha, una asignación escribe en la caja más a la izquierda y una eliminación borra solo de esa caja. Este método evita el error común de creer que una escritura actualizó el prototype. Repetir el ejercicio con Object.create(null) muestra una sola caja sin flecha hacia adelante, lo que explica en una imagen los nombres heredados ausentes.

Prefiera leer los valores con las mismas operaciones que usará el examen: acceso a propiedades, iteración, llamadas explícitas a métodos en instancias y salida de consola de typeof o de resultados de Object.keys. Cuando un resultado sorprenda, reduzca el fragmento hasta que quede un solo mecanismo, como búsqueda en el prototype, coerción o enlace del receptor. Los experimentos pequeños con una sola pieza móvil resuelven estas preguntas más rápido que releer una definición.

## Cómo funciona en la práctica

El objeto derivado hereda theme, oculta font, lista solo su clave propia, revela el font heredado tras la eliminación, y un diccionario con prototype nulo no tiene toString heredado.

```js
const base = { theme: "dark", font: 14 };
const derived = Object.create(base);
derived.font = 16;
console.log(derived.theme, derived.font, base.font);
console.log(Object.keys(derived));
delete derived.font;
console.log(derived.font);
const dict = Object.create(null);
dict.ready = true;
console.log("toString" in dict, dict.ready);
```

El primer par de lecturas devuelve dark por herencia y 16 por la sombra propia, mientras base.font sigue en 14 porque la escritura quedó en local. Object.keys lista solo font, lo que prueba que theme heredado es alcanzable sin ser poseído ni enumerado. Eliminar el font propio retira la sombra, y la siguiente lectura devuelve otra vez el 14 heredado. El diccionario con prototype nulo informa false para la pertenencia de toString, lo que confirma que una cadena vacía termina la búsqueda de inmediato. Las preguntas del examen ensamblan exactamente estas observaciones: create vincula, la asignación oculta en local, la eliminación revela y la enumeración informa solo de claves propias. Trazar esa secuencia responde la mayoría de los escenarios con prototypes sin memorizar.

## Errores comunes

- **Asignar como alias un objeto base en lugar de crear un derivado.** Asignar comparte un objeto; create vincula un objeto nuevo a la base.
- **Creer que las escrituras actualizan el prototype.** La asignación ordinaria crea una sombra propia y deja intactos los valores del prototype.
- **Esperar que Object.keys liste predeterminados heredados.** Las herramientas de enumeración informan de claves propias, así que los predeterminados quedan ocultos en las listas.
- **Eliminar una sombra y esperar ausencia.** El valor heredado vuelve a verse tras quitar la propiedad propia.
- **Suponer que todo objeto tiene toString disponible.** Los objetos con prototype nulo no tienen ningún nombre heredado.

## Enfoque del examen

- Prediga lecturas a través de vínculos de Object.create antes y después de asignaciones que ocultan.
- Indique qué informa Object.keys para un objeto derivado con propiedades heredadas.
- Explique el efecto de eliminar una propiedad propia que oculta sobre lecturas posteriores.
- Describa un objeto con prototype nulo y qué nombres heredados desaparecen.

## Resumen

- **Fundamentos de Object.create**: Describa create como vincular un objeto nuevo a un prototype elegido.
- **Búsqueda en la cadena de prototype**: Indique que las lecturas buscan hacia arriba mientras las escrituras suelen quedarse en local.
- **Ocultar valores heredados**: Use la asignación para ocultar y delete para revelar de nuevo los valores heredados.
- **Objetos con prototype nulo**: Use un prototype nulo para diccionarios de datos limpios sin nombres heredados.
- **Enumeración con prototypes**: Separe el listado propio de la visibilidad heredada al informar.
- **Cambiar un vínculo de prototype**: Prefiera create al nacer frente a revincular después, por claridad.
