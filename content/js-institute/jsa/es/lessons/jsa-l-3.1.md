---
id: jsa-l-3.1
exam: jsa
lang: es
title: "Números, cadenas y fechas en scripts cotidianos"
summary: "Maneje la conversión numérica y sus límites, la inspección y el corte de cadenas, y la creación, el formato y la comparación de fechas con seguridad."
---

## Escenario

Un script de facturas suma importes que llegan como cadenas, formatea un nombre de cliente y calcula un vencimiento treinta días tras la emisión. El total se vuelve cadena concatenada en una rama, un corte atraviesa un par subrogado en un dato de prueba, y dos fechas a medianoche en zonas distintas se comparan de forma inesperada. El ticket exige conversiones numéricas predecibles, métodos de cadena por índices con sus límites, y fechas desde marcas de tiempo con zona explícita.

## Lo que necesita saber

### Ideas centrales

**Conversión numérica**: Number(valor) convierte cadenas, booleanos y null con reglas fijas, y devuelve NaN si el texto no es un número. Los operadores convierten operandos antes de operar, excepto la suma, que concatena si un operando es cadena. Esa excepción explica totales convertidos en texto en datos mezclados. Convierta explícitamente antes de operar y nunca confíe en la suma con tipos mezclados.

**Límites numéricos y enteros**: Los números de JavaScript son de doble precisión: enteros fuera del rango seguro pierden exactitud y resultados muy grandes o pequeños se vuelven Infinity. Number.isSafeInteger identifica enteros aún representados con exactitud. El código monetario debe contar con ese límite, no suponer precisión arbitraria. Compruebe el rango seguro antes de operar con enteros exactos.

**Longitud e indexación de cadenas**: La longitud cuenta unidades de código UTF-16, y los corchetes devuelven la unidad en una posición, no un carácter percibido. Caracteres fuera del plano multilingüe básico ocupan dos unidades, y un corte ingenuo puede partirlos. Slice opera sobre posiciones de unidad de código y hereda esa advertencia. Trate los índices como posiciones de unidad de código, no de grafema.

### Cómo encajan las piezas

**Métodos comunes de cadena**: Slice extrae por posiciones de unidad de código, e includes, startsWith, indexOf, trim, split y replace inspeccionan y limpian a diario. Cada método devuelve una cadena nueva y el receptor queda intacto. Encadenarlos es común, porque cada resultado alimenta la operación siguiente. Use métodos inmutables en cadenas y conserve el valor original por separado.

**Construcción de fechas**: Una Date es una marca en milisegundos desde la época Unix: hora actual, número de marca o cadena analizada. Los getters locales aplican la zona del anfitrión; los UTC exponen el instante sin desplazamiento. Analizar sin designador de zona sigue reglas de implementación, así que guardar marcas explícitas es más seguro. Guarde instantes como marcas y formatee con getters explícitos para la zona necesaria.

**Aritmética de fechas**: Sumar días ajusta el campo de día o suma milisegundos; meses y años exigen cuidado a fin de mes. Comparar fechas compara marcas mediante valueOf, y los relacionales trabajan sobre instantes, no texto formateado. Formatee al final, tras calcular sobre instantes. Calcule con marcas de tiempo y formatee solo para presentar.

| Tipo de valor | Precaución | Herramienta más segura |
|---|---|---|
| Suma mezclada | concatenación de cadenas | conversión explícita con Number |
| Enteros grandes | pérdida de precisión | comprobación con Number.isSafeInteger |
| Caracteres astrales | dos unidades de código | iteración consciente del punto de código |
| Fechas en zonas | desplazamiento del getter local | getters UTC o zona explícita |

### Comprobar su comprensión

Ejecute una tabla de conversión con las cadenas "10", "10px", la cadena vacía, null y true. Para cada valor registre Number(valor), el resultado de sumar 1 con el operador más y el de restar 1 con el menos. La tabla revela que el más se comporta distinto de otros operadores aritméticos cuando participa una cadena, raíz del error del total de factura. Un ejercicio paralelo de cadenas usa un nombre con carácter acentuado y un emoji, e imprime longitud, índices individuales y un resultado de slice. Observar directamente conteos de unidades de código evita confusiones posteriores cuando el corte para mostrar encuentra texto internacional en datos reales.

Compruebe desde quien llama, no desde la definición. Una función puede parecer correcta al declararla y fallar cuando quien llama la extrae, la pasa como callback o la invoca con otro receptor. Ejecute el mismo código por otra vía de llamada siempre que una lección trate contexto, herencia o finalización asíncrona, porque esos temas se definen por cómo se invoca, no por cómo se escribe.

## Cómo funciona en la práctica

Los importes se convierten explícitamente con un respaldo para texto inválido, un nombre se corta y pasa a mayúsculas, y una fecha UTC avanza treinta días antes del formato ISO.

```js
const amounts = ["10", "2.5", "bad"];
let total = 0;
for (const a of amounts) { total += Number(a) || 0; }
const name = "Ada Lovelace";
const short = name.slice(0, 3).toUpperCase();
const due = new Date(Date.UTC(2026, 0, 31));
due.setUTCDate(due.getUTCDate() + 30);
console.log(total, short, due.toISOString().slice(0, 10));
```

El total es 12.5: cada cadena se convierte antes de sumar y la inválida aporta cero por el respaldo. El nombre muestra el prefijo de tres unidades de código en mayúsculas, semántica de posiciones de slice en texto plano. El vencimiento parte de una marca UTC, avanza con getters y setters UTC e imprime 2026-03-02 como prefijo ISO, sin desplazamientos del anfitrión al calcular. El examen combina trampas de conversión, índices y fechas con zona en un script, y cada trampa se evita nombrando la representación en uso: número, índice de unidad de código o instante.

## Errores comunes

- **Sumar cadenas esperando sumas numéricas.** El operador más concatena cuando participa una cadena, así que convierta antes.
- **Sumar texto numérico inválido sin respaldo.** Number da NaN, y NaN envenena todo total posterior.
- **Suponer que los índices de cadena cuentan caracteres visibles.** Cuentan unidades UTF-16: lo astral ocupa dos posiciones.
- **Analizar para guardar cadenas de fecha sin zona.** La interpretación local desplaza instantes entre anfitriones; las marcas son absolutas.
- **Comparar texto de fecha formateado.** Lo relacional trabaja sobre marcas: formatee solo tras calcular.

## Enfoque del examen

- Prediga resultados de más y menos con operandos mezclados de cadena y número.
- Indique Number para texto inválido, vacío, null y booleanos.
- Explique la indexación por unidad de código en slice y corchetes.
- Calcule desfases sobre marcas con métodos UTC y formatee al final.

## Resumen

- **Conversión numérica**: Convierta explícitamente antes de operar y nunca confíe en la suma con tipos mezclados.
- **Límites numéricos y enteros**: Compruebe el rango seguro antes de operar con enteros exactos.
- **Longitud e indexación de cadenas**: Trate los índices de cadena como posiciones de unidad de código, no de grafema.
- **Métodos comunes de cadena**: Use métodos inmutables en cadenas y conserve el valor original.
- **Construcción de fechas**: Guarde instantes como marcas y formatee con getters explícitos de zona.
- **Aritmética de fechas**: Calcule con marcas de tiempo y formatee solo para presentar.
