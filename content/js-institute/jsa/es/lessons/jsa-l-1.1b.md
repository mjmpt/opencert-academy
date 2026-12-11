---
id: jsa-l-1.1b
exam: jsa
lang: es
title: "Claves de propiedad, pruebas de pertenencia y patrones de acceso seguro"
summary: "Convierta las claves a cadenas de forma predecible, compruebe la pertenencia propia y heredada y lea campos que quizá falten sin errores accidentales."
---

## Escenario

Un cargador de configuración combina valores predeterminados con ajustes del usuario. Un ajuste llamado `2fa` y otro llamado `true` llegan como datos, y el cargador debe guardarlos sin colisiones. Un segundo módulo comprueba si existe una marca leyendo su valor, y una marca en false explícito se confunde con una ausente. Un tercer sitio lee un ajuste anidado por una cadena de objetos posibles y falla si falta un objeto intermedio. El ticket exige una explicación única y coherente de conversión de claves, pertenencia y lectura segura de opcionales en objetos planos.

## Lo que necesita saber

### Ideas centrales

**Claves de propiedad**: Las claves son cadenas o símbolos, y las numéricas se convierten en cadenas al usarse en un objeto. Así, 1 y "1" se dirigen a la misma propiedad en un objeto plano, a diferencia de un Map, donde son distintas. Por eso las claves procedentes de datos deben tratarse como texto aunque parezcan numéricas. Indique que en objetos planos las claves se vuelven cadenas; en Map conservan su tipo.

**Propiedades propias frente a heredadas**: Una propia pertenece al objeto; una heredada se encuentra recorriendo la cadena de prototype. El acceso alcanza lo heredado de forma transparente y oculta la diferencia hasta usar pertenencia o enumeración. Los métodos de Object.prototype, como toString, son alcanzables en objetos planos por esa razón. Distinga lo alcanzable por acceso de lo que pertenece al objeto.

**El operador in**: El operador in informa de si una propiedad existe en algún punto de la cadena de prototype, propia o heredada. Responde la pregunta de existencia que una lectura de valor no responde, incluso si la propiedad vale undefined o false. Su amplitud es su límite: nombres heredados como toString dan true en objetos ordinarios. Use in cuando la presencia heredada cuente como presencia.

### Cómo encajan las piezas

**Object.hasOwn**: Object.hasOwn informa solo de la presencia propia e ignora la cadena de prototype. Sirve para validación que debe saber si los datos aportaron el campo, en vez de heredarlo como predeterminado. Comparar in y hasOwn en el mismo objeto muestra la distinción en un experimento. Use hasOwn cuando solo cuenten los campos del propio objeto.

**Nombres de propiedad calculados**: Los nombres calculados de un literal, con corchetes alrededor de una expresión, evalúan esa expresión al crear el objeto y la usan de clave. Así se crean propiedades conocidas solo mientras corre el literal, como un nombre leído de un formulario. El resultado sigue las reglas normales de conversión para la propiedad nueva. Use nombres calculados cuando la clave se decida al crear el literal.

**Lecturas con encadenamiento opcional**: El encadenamiento opcional con ?. detiene la cadena y produce undefined si un valor intermedio es null o undefined. Evita el fallo común de leer una propiedad de un objeto ausente y deja intactos los valores presentes. No crea propiedades ausentes ni convierte undefined en un predeterminado. Use encadenamiento opcional para proteger la cadena y maneje undefined explícitamente.

| Prueba o acceso | Ve lo heredado | Ve solo lo propio | Resultado si falta |
|---|---|---|---|
| obj.key | sí |  | undefined |
| "key" in obj | sí |  | false |
| Object.hasOwn(obj, "key") |  | sí | false |
| Object.keys(obj) |  | sí | arreglo vacío |

### Comprobar su comprensión

Construya una tabla pequeña de pertenencia para un objeto con una marca propia false, una propia undefined y ningún campo más. Para cada marca registre el valor leído, los resultados de in y hasOwn, y si la clave aparece en Object.keys. La marca false se lee false y supera ambas pruebas de presencia; la marca undefined se lee undefined y también las supera; una ausente de verdad falla ambas. Esa tabla facilita luego el patrón del examen: el valor describe contenido, la pertenencia describe presencia y la enumeración, las claves propias presentes. Una segunda pasada con toString muestra el cuidado que exigen los nombres heredados en pruebas pensadas para validar datos aportados.

Compruebe desde quien llama, no desde la definición. Una función puede parecer correcta al declararla y fallar cuando quien llama la extrae, la pasa como callback o la invoca con otro receptor. Ejecute el mismo código por otra vía de llamada siempre que una lección trate contexto, herencia o finalización asíncrona, porque esos temas se definen por cómo se invoca, no por cómo se escribe.

## Cómo funciona en la práctica

El ejemplo guarda claves con forma numérica y booleana, contrasta pertenencia con prototype y solo propia, y lee un campo anidado inexistente.

```js
const settings = { 2: "two", true: "yes" };
settings[1] = "none";
const hasTwo = "2" in settings;
const ownMissing = Object.hasOwn(settings, "toString");
const nested = settings.ui?.theme;
console.log(settings["2"], hasTwo, ownMissing, nested);
console.log(Object.keys(settings));
```

Las claves 2 y 1 quedan como cadenas "2" y "1": leer settings["2"] devuelve two y la pertenencia de "2" es true. Object.hasOwn da false para toString aunque settings.toString sea alcanzable por el prototype, lo que prueba que acceso y propiedad responden preguntas distintas. La cadena opcional settings.ui?.theme da undefined en lugar de TypeError porque ui falta, y quien llama aún debe decidir qué significa undefined al mostrar. Object.keys confirma las claves como cadenas. El examen explota cada capa por separado (conversión de claves, alcance heredado, pertenencia propia, lectura protegida), y mezclarlas produce respuestas incorrectas seguras.

## Errores comunes

- **Suponer que las claves numéricas quedan numéricas.** En objetos planos se vuelven cadenas: 1 y "1" colisionan.
- **Usar una lectura de valor como prueba de presencia.** false y undefined son valores guardados que una lectura no separa de la ausencia.
- **Olvidar los nombres heredados en comprobaciones con in.** Los nombres de Object.prototype existen aunque los datos no los aportaran.
- **Esperar que el encadenamiento opcional dé predeterminados.** Solo detiene la cadena; quien llama debe sustituir undefined si necesita un valor visible.
- **Crear claves dinámicas con punto.** El acceso calculado necesita corchetes en literales y en lecturas y escrituras ordinarias.

## Enfoque del examen

- Prediga la clave guardada cuando un número o booleano es clave de un objeto plano.
- Elija entre el operador in y Object.hasOwn según si la presencia heredada debe contar.
- Lea un opcional anidado sin TypeError e indique el resultado si falta un objeto intermedio.
- Explique por qué un false guardado está presente aunque la veracidad lo trate como ausencia.

## Resumen

- **Claves de propiedad**: Indique que en objetos planos las claves se vuelven cadenas; en Map conservan su tipo.
- **Propiedades propias frente a heredadas**: Distinga lo alcanzable por acceso de lo que pertenece al objeto.
- **El operador in**: Use in cuando la presencia heredada cuente como presencia.
- **Object.hasOwn**: Use hasOwn cuando solo cuenten los campos del propio objeto.
- **Nombres de propiedad calculados**: Use nombres calculados cuando la clave se decida al crear el literal.
- **Lecturas con encadenamiento opcional**: Use encadenamiento opcional para proteger la cadena y maneje undefined explícitamente.
