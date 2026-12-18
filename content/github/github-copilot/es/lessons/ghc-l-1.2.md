---
id: ghc-l-1.2
exam: github-copilot
lang: es
title: "Validación de código y resultados generados por IA"
summary: "Valide código, pruebas y explicaciones de GitHub Copilot mediante comprobaciones funcionales, análisis estático, auditorías de dependencias y verificación de intención."
---

## Escenario

Una startup de logística acelera la entrega de funcionalidades adoptando GitHub Copilot en sus servicios de Python y TypeScript. Dos sprints después, una interrupción afecta a producción: un asistente de paginación generado por Copilot compila y supera las pruebas básicas del camino feliz, pero descarta silenciosamente el último elemento cuando el límite de página coincide con un múltiplo exacto de 25 e introduce una dependencia transitiva con una vulnerabilidad conocida. El responsable de ingeniería le pide establecer un flujo de validación repetible que cada desarrollador deba ejecutar antes de abrir un pull request.

## Lo que necesita saber

### Por qué los resultados de IA siempre requieren validación

GitHub Copilot genera código plausible al predecir secuencias de tokens condicionadas por su prompt y el contexto circundante. No demuestra formalmente equivalencia funcional, no comprueba distribuciones de datos reales en producción ni garantiza el cumplimiento de su arquitectura interna a menos que herramientas externas verifiquen el resultado. Incluso cuando Copilot usa agent mode para ejecutar un comando de prueba, las propias pruebas podrían haber sido generadas por IA y reflejar la misma suposición errónea que la implementación.

Por tanto, la validación protege cuatro dimensiones distintas de la calidad del software:

1. **Corrección funcional**: ¿El código compila, maneja condiciones de contorno y satisface los requisitos de negocio en lugar de solo el caso ideal?
2. **Adecuación arquitectónica y contextual**: ¿El cambio reutiliza las abstracciones del repositorio, los tipos de error y las convenciones de registro existentes en lugar de inventar ayudantes paralelos?
3. **Seguridad e higiene de dependencias**: ¿El fragmento evita fallos de inyección, secretos codificados, control de acceso roto o bibliotecas de terceros riesgosas?
4. **Rendimiento y mantenibilidad**: ¿La solución escala con un volumen de datos realista sin consultas N+1, fugas de memoria ni anidamiento ilegible?

### La canalización de validación multicapa

GitHub recomienda combinar herramientas deterministas automatizadas con revisión humana estructurada, comenzando por comprobaciones funcionales rápidas antes de una inspección arquitectónica más profunda.

- **Compilador, comprobador de tipos y linter**: Ejecute primero comprobación estricta de tipos (`tsc --noEmit`, `mypy`, `go vet`) y linters del proyecto. Estas herramientas detectan firmas de métodos alucinadas, variables no utilizadas e incompatibilidades de tipos en segundos.
- **Pruebas unitarias e de integración automatizadas**: Nunca dependa únicamente de pruebas escritas junto con el código sin inspeccionar sus aserciones. Compruebe valores límite (cero, negativos, colecciones vacías, tamaños de página desplazados por uno, entradas nulas) y confirme que los estados de fallo lanzan los errores esperados.
- **Pruebas de seguridad de aplicaciones estáticas (SAST) y calidad de código**: Herramientas como CodeQL y GitHub Code Quality detectan flujos de contaminación (inyección SQL, XSS, cruce de rutas), problemas de mantenibilidad y brechas de cobertura que una lectura manual superficial suele pasar por alto.
- **Análisis de dependencias y secretos**: Herramientas como Dependabot y secret scanning señalan paquetes recién introducidos con CVE conocidos o claves de API codificadas antes de que el código alcance la rama predeterminada.
- **Revisión de intención y suposiciones**: Pregunte si el código resuelve el requisito real del ticket, si se inventaron suposiciones de negocio ocultas y si las utilidades existentes del repositorio ya realizan el mismo trabajo.

### Uso del propio Copilot como revisor secundario

Aunque Copilot nunca debe ser el único validador de su propia salida, puede usar Copilot Chat y Copilot code review para sacar a la luz puntos ciegos durante la validación. Pedir a Copilot en un hilo de chat nuevo que inspeccione un diff en busca de casos límite faltantes, riesgos de concurrencia o fallos de seguridad obliga al modelo a evaluar el código de forma crítica en lugar de justificar su autocompletado anterior. Combinar esa retroalimentación de IA con herramientas deterministas (pruebas, CodeQL, linters) le aporta tanto clasificación rápida como prueba verificable.

| Capa de validación | Qué detecta | ¿Determinista? | Herramientas / práctica principal |
| --- | --- | --- | --- |
| Compilación y tipos estáticos | API alucinadas, tipos de parámetros erróneos | Sí | Compilador, `tsc`, `mypy`, `eslint` |
| Pruebas unitarias y de integración | Lógica desplazada por uno, casos límite rotos | Sí | `pytest`, `jest`, `go test`, Playwright |
| Análisis de seguridad y dependencias | Fallos de inyección, claves expuestas, paquetes vulnerables | Sí | CodeQL, Dependabot, secret scanning |
| Crítica asistida por IA | Escenarios de prueba faltantes, deriva arquitectónica | No (orientativa) | Revisión en Copilot Chat nuevo, Copilot code review |
| Revisión humana entre pares | Lógica de negocio errónea, suposiciones silenciosas, mantenibilidad | Criterio humano | Revisión de pull request frente a requisitos y README |

## Cómo funciona en la práctica

Utilice un flujo de validación estructurado en dos etapas siempre que acepte sugerencias no triviales de Copilot o revise un pull request generado por un agente.

La etapa 1 ejecuta comprobaciones locales deterministas inmediatamente después de aceptar o generar código:

```sh
# Run type checks, linter, and test suite with coverage
npx tsc --noEmit
npm run lint
npm test -- --coverage

# Check for newly added or vulnerable dependencies
npm audit --audit-level=moderate
```

La etapa 2 verifica el contexto, la intención y las suposiciones ocultas usando prompts enfocados en un hilo limpio de Copilot Chat antes de solicitar revisión humana entre pares. Observe cómo cada prompt pide evidencia y casos faltantes en lugar de preguntar "¿este código es bueno?":

```text
Review the diff in #file:src/pagination.ts against our API conventions in #file:docs/api-standards.md:
1. List every assumption this code makes about sort order, total count, and empty pages.
2. Identify boundary conditions (page=0, pageSize=1, exact multiple of pageSize, empty result) that are not covered by #file:tests/pagination.test.ts.
3. Check for any security or performance issues such as unbounded queries.
```

Una vez que Copilot enumere los casos límite faltantes, escriba o inspeccione usted mismo las aserciones de prueba correspondientes y confirme que la prueba falla si rompe deliberadamente el límite desplazado por uno. Eso demuestra que la prueba verifica realmente la invariante en lugar de validar ciegamente un error.

## Errores comunes

- **Confiar en pruebas generadas por IA sin leer las aserciones**: Si Copilot escribe tanto una función con errores como pruebas unitarias que afirman el comportamiento erróneo, la suite de pruebas pasa mientras producción falla. Verifique siempre los resultados esperados desde los principios básicos.
- **Omitir CodeQL o la revisión de dependencias en diffs pequeños**: Incluso un ayudante de cinco líneas puede introducir un patrón de denegación de servicio por expresiones regulares, una plantilla sin escapar o un paquete npm sin revisar.
- **Validar en el mismo hilo de chat saturado**: Preguntar a Copilot "¿cometiste algún error?" dentro del mismo hilo que acaba de generar el código fomenta el sesgo de confirmación. Abra una sesión limpia o use Copilot code review.
- **Comprobar solo la sintaxis y la ejecución del caso ideal**: Código que se ejecuta limpiamente con tres registros de muestra puede fallar con arreglos vacíos, entrada Unicode, cambios de zona horaria o límites exactos de lote.
- **Confundir las pistas de seguridad de Copilot Chat con un SAST completo**: Copilot Chat detecta patrones comunes como XSS por `innerHTML`, pero GitHub advierte explícitamente no depender solo del chat para un análisis de seguridad exhaustivo.

## Enfoque del examen

- Explique por qué la salida de IA generativa debe validarse incluso cuando compila y tiene aspecto idiomático.
- Ordene el flujo de validación: comience por comprobaciones funcionales (compilación, pruebas, análisis estático con CodeQL y Dependabot) y luego verifique contexto, intención de negocio y alineación arquitectónica.
- Reconozca la limitación de validar código de IA únicamente con pruebas generadas por IA o en el mismo hilo conversacional.
- Identifique qué herramientas automatizadas de GitHub complementan la revisión humana (CodeQL, Dependabot, secret scanning, GitHub Code Quality).

## Resumen

- La IA generativa predice código plausible sin verificar la lógica de negocio, las dependencias en vivo ni las invariantes en tiempo de ejecución, lo que hace obligatoria la validación.
- Una validación efectiva comienza con comprobaciones funcionales deterministas: compilación, linting, pruebas centradas en límites, CodeQL y auditorías de dependencias.
- Los ingenieros deben verificar el contexto y la intención para confirmar que el código sigue la arquitectura del proyecto y no inventa suposiciones de negocio.
- Copilot Chat y Copilot code review ayudan a descubrir pruebas faltantes y errores sutiles, mientras que las puertas deterministas de CI y los revisores humanos aportan la garantía final.
