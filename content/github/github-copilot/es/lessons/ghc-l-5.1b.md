---
id: ghc-l-5.1b
exam: github-copilot
lang: es
title: "Generación de datos de muestra y modernización de código heredado"
summary: Genere conjuntos de datos sintéticos de muestra de forma segura y modernice o traduzca bases de código heredadas de manera incremental con GitHub Copilot y controles de pruebas.
---

## Escenario

Un equipo de plataforma minorista mantiene dos artefactos con mucha fricción: una utilidad CLI en Perl de hace 15 años que valida archivos de texto de inventario y un monolito heredado en Python 2 y Flask que debe migrar de forma incremental a TypeScript sin detener los lanzamientos semanales de funcionalidades. Al mismo tiempo, QA necesita conjuntos de datos semilla realistas en JSON y SQL que cubran direcciones internacionales, fechas en casos límite y totales de pedido extremos sin tocar jamás datos reales de clientes de producción. Usted necesita un flujo de trabajo seguro para generar datos de muestra y modernizar sistemas heredados con GitHub Copilot.

## Lo que necesita saber

### Generación segura de datos de muestra realistas

Los desarrolladores y evaluadores pierden con frecuencia horas creando a mano cargas JSON, fixtures CSV o scripts de carga inicial para bases de datos. GitHub Copilot destaca al generar datos sintéticos estructurados cuando se le da un esquema claro y requisitos de frontera:

- **Generación sintética centrada en la privacidad**: Nunca pegue información personal identificable (PII) real de clientes, volcados de producción ni registros financieros confidenciales en los prompts para crear datos de prueba. En su lugar, proporcione únicamente su **esquema** (interfaz TypeScript, `CREATE TABLE` de SQL, JSON Schema o definición OpenAPI) y pida a Copilot que sintetice registros ficticios.
- **Cobertura de casos límite en los fixtures**: Solicite explícitamente casos complejos: campos opcionales vacíos, caracteres UTF-8 multibyte, marcas de tiempo de año bisiesto, límites numéricos de cero o máximo y filas malformadas para pruebas negativas.
- **Coherencia entre formatos**: Copilot puede generar semillas SQL `INSERT`, respuestas simuladas JSON y archivos de prueba CSV coherentes a partir de la misma definición de entidad en un solo paso.

### Traducción de código heredado independiente

Para utilidades autónomas (por ejemplo, migrar un script heredado en Perl o Bash a Python o TypeScript porque pocos ingenieros mantienen el lenguaje antiguo), Copilot traduce sintaxis y semántica rápidamente cuando recibe requisitos claros de paridad:

1. **Conserve el comportamiento exacto y la semántica de errores**: Indique explícitamente a Copilot que las entradas, los códigos de salida, los mensajes de error y el manejo de casos límite (como la detección de archivos binarios o la validación de rutas) deben permanecer idénticos.
2. **Adopte los modismos y el tipado del lenguaje destino**: Pida tipos estrictos (interfaces TypeScript, anotaciones de tipo en Python) y equivalentes de la biblioteca estándar en lugar de traducciones literales línea a línea que ignoren la seguridad del lenguaje destino.
3. **Verifique la paridad con pruebas paralelas**: Ejecute tanto el script heredado como el script traducido sobre fixtures idénticos válidos e inválidos y compare stdout, stderr y los códigos de salida.

### Modernización incremental de aplicaciones heredadas grandes

Reescribir de golpe una base de código grande en producción ("reescritura big bang") casi siempre se estanca o interrumpe la entrega de funcionalidades. El flujo de modernización documentado por GitHub utiliza un **enfoque incremental regulado por pruebas**:

- **Traducir primero, rediseñar después**: Mantenga idénticos las API externas, el comportamiento y los algoritmos durante la migración para no mezclar el rediseño de comportamiento con la traducción de lenguaje.
- **Usar un archivo de plan estructurado (`REWRITE_PLAN.md`)**: Registre los módulos por convertir, las convenciones destino y reglas explícitas ("reescribir únicamente la pieza asignada; sustituir la implementación antigua por un envoltorio ligero que llame al código nuevo").
- **Aplicar CI automatizada y conjuntos de reglas de rama**: Las pruebas integrales y de integración existentes en GitHub Actions se ejecutan en cada solicitud de incorporación de cambios, y las reglas de protección de rama bloquean las fusiones hasta que las pruebas pasan y un ingeniero humano revisa el diff.
- **Gestionar frameworks y versiones obsoletas**: Al actualizar versiones de frameworks (por ejemplo, de Java 8 a Java 21 o de .NET Framework a .NET moderno), combine flujos de IDE o agente con restricciones explícitas de versión objetivo en `.github/copilot-instructions.md`.

| Tarea | Alcance | Estrategia clave con Copilot | Salvaguarda esencial |
| --- | --- | --- | --- |
| Generación de datos de muestra | Fixtures, semillas SQL, API simuladas | Proporcione esquema + criterios de frontera (`null`, UTF-8, máximos) | Nunca suministre PII de producción; valide contra el esquema |
| Traducción de código en un solo archivo | Script heredado en Perl, Bash o Python 2 | Exija paridad de comportamiento exacta + tipos idiomáticos destino | Comparación lado a lado con pruebas doradas (stdout/código de salida) |
| Modernización de aplicación grande | Migración de monolito multimódulo | Piezas incrementales vía `REWRITE_PLAN.md` + envoltorios ligeros | Suite de pruebas CI integral + reglas de rama + revisión humana |

## Cómo funciona en la práctica

Primero, genere datos de muestra sintéticos seguros a partir de un esquema sin exponer ningún registro real de clientes:

```text
Using the schema in #file:db/schema/orders.sql, generate 8 SQL INSERT statements and matching JSON API test fixtures.
Include:
- 2 normal multi-line-item orders in USD and EUR.
- 2 orders with null optional discount codes and UTF-8 customer names (no real names; use fictional placeholders).
- 2 boundary orders: one with total_cents = 0 and one at maximum integer price.
- 2 malformed JSON payloads (negative quantity, invalid ISO currency) for negative validation tests.
```

Segundo, traduzca un script heredado manteniendo estrictas las comprobaciones de paridad:

```text
Convert #file:scripts/legacy_count.pl from Perl to TypeScript (Node.js 22 with strict types).
Requirements:
- Preserve exact path-validation checks, binary-file rejection, and stdout/error messages.
- Use Node `fs/promises` and `path` modules instead of external npm packages.
- Write a verification shell script that runs both the Perl script and compiled TypeScript version on 4 test files (missing, binary, empty, multi-line) and compares outputs.
```

Tercero, para una reescritura heredada multimódulo, confirme un archivo `REWRITE_PLAN.md` en la raíz del repositorio para que los agentes de Copilot o los desarrolladores conviertan un módulo pequeño por solicitud de incorporación de cambios:

```markdown
# Rewrite plan: Python to TypeScript

## Rules
- Translate first, redesign later: preserve API payloads, status codes, and edge-case rounding.
- Rewrite one module per PR; keep a thin compatibility wrapper until callers migrate.
- Do not mix unrelated bug fixes or schema changes into translation PRs.
- Every PR must pass `npm test` and existing end-to-end integration checks before human review.
```

Al aislar cada pieza migrada detrás de un envoltorio ligero y ejecutar las pruebas de integración existentes en cada PR, el equipo lanza funcionalidades nuevas de forma continua mientras reduce el código heredado con seguridad.

## Errores comunes

- **Pegar filas reales de producción para pedir "más datos de muestra como estos"**: Copiar PII de producción o registros financieros en el chat genera exposición de privacidad y cumplimiento; genere prompts a partir de esquemas y restricciones sintéticas.
- **Intentar una reescritura big bang en un solo prompt o PR**: Las reescrituras gigantes mezclan cambios arquitectónicos con errores de traducción y resultan imposibles de revisar con seguridad para un humano.
- **Mezclar rediseño con traducción**: Cambiar la lógica de negocio o la forma de las API mientras se traducen lenguajes rompe las pruebas de paridad y oculta regresiones.
- **Olvidar comprobaciones de seguridad en casos límite durante la traducción heredada**: Los scripts antiguos suelen contener validaciones específicas contra traversal de rutas o binarios; verifique que cada salvaguarda defensiva sobreviva a la traducción.
- **Modernizar sin pruebas integrales establecidas**: Sin pruebas de integración automatizadas que filtren las fusiones, las desviaciones sutiles de comportamiento llegan a producción sin ser detectadas.

## Enfoque del examen

- Sepa cómo pedir a Copilot **datos de muestra sintéticos** usando esquemas y restricciones de frontera sin exponer PII real.
- Comprenda las mejores prácticas para **traducción de código** (conservar funcionalidad exacta, semántica de errores y comprobaciones de seguridad; verificar con pruebas de paridad).
- Recuerde los principios de GitHub para la **modernización incremental de código heredado**: `REWRITE_PLAN.md`, **"traducir primero, rediseñar después"**, PR pequeñas pieza por pieza con envoltorios ligeros, pruebas automatizadas de CI y reglas de rama.

## Resumen

- Genere fixtures de prueba, respuestas JSON simuladas y semillas SQL directamente a partir de esquemas y reglas de casos límite usando valores puramente sintéticos.
- Traduzca scripts heredados independientes especificando paridad de comportamiento estricta, modismos del lenguaje destino y verificación automatizada lado a lado.
- Modernice bases de código heredadas grandes de forma incremental: traduzca primero, mantenga el comportamiento idéntico detrás de envoltorios ligeros y condicione cada PR a pruebas automatizadas y revisión humana.
