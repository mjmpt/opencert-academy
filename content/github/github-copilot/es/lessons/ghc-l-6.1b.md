---
id: ghc-l-6.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.1
lang: es
title: Propiedad de las salidas, protecciones contractuales y limitaciones
summary: Comprenda la propiedad de las sugerencias de GitHub Copilot, la responsabilidad del cliente sobre el código generado y los requisitos
  de elegibilidad bajo el Copilot Copyright Commitment.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/training/modules/github-copilot-management-and-customizations/
  title: Management and customization considerations with GitHub Copilot (Microsoft Learn)
  checked: 2026-12-18
  expect:
  - contractual protections in github copilot
  - disabling matching public code
  - github copilot plans
- url: https://docs.github.com/en/site-policy/github-terms/github-terms-for-additional-products-and-features
  title: GitHub Terms for Additional Products and Features (GitHub Docs)
  checked: 2026-12-18
  expect:
  - github generative ai services terms
  - microsoft's product terms
  - section j
- url: https://docs.github.com/en/copilot/responsible-use/inline-suggestions
  title: 'Application card: GitHub Copilot inline suggestions (GitHub Docs)'
  checked: 2026-12-18
  expect:
  - public code matching
  - limitations
  - human review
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
La asesoría jurídica de un proveedor de software empresarial revisa su despliegue de Copilot Business antes de aprobar su uso en toda la compañía. Plantea tres preguntas directas: si GitHub reclama derechos de autor o propiedad de licencia sobre el código producido con sugerencias de Copilot, qué ocurre si un autor de código abierto reclama que Copilot generó código similar a su repositorio y qué ajustes técnicos deben permanecer activados para que la organización conserve la protección contractual de propiedad intelectual. Usted debe explicar con precisión la propiedad de las salidas, la responsabilidad del cliente y las protecciones contractuales.
:::

## Lo que necesita saber

### Propiedad y responsabilidad sobre las salidas de Copilot

En todos los planes de GitHub Copilot, los términos de GitHub siguen dos principios fundacionales:

1. **Usted conserva la propiedad de su código y de las sugerencias que acepta**: GitHub **no** reclama propiedad sobre las sugerencias de Copilot ni sobre el código resultante en sus repositorios. La salida generada en respuesta a sus prompts e incorporada en su proyecto le pertenece a usted (regida por los GitHub Generative AI Services Terms aplicables, los Microsoft Product Terms cuando se adquiere a través de Microsoft o la Section J de los GitHub Terms of Service para planes individuales).
2. **Usted sigue siendo responsable de lo que publica**: Dado que las salidas generativas son probabilísticas y usted es propietario de la base de código final, **usted conserva toda la responsabilidad** de verificar la exactitud del código, la seguridad, la compatibilidad de licencias y el cumplimiento con los requisitos del proyecto antes de fusionar o distribuir software.

### Protecciones contractuales y el Copilot Copyright Commitment

Bajo el **Copilot Copyright Commitment** de Microsoft y GitHub (parte de las protecciones contractuales de indemnización por propiedad intelectual para los servicios comerciales de Copilot):

- **Qué cubre**: Si un tercero demanda a un cliente comercial elegible por infracción de derechos de autor (o propiedad intelectual cubierta) basada en el uso de GitHub Copilot o en la salida que genera, GitHub/Microsoft defiende al cliente y cubre las sentencias adversas o acuerdos resultantes conforme a los términos comerciales aplicables.
- **Quién es elegible**: La protección aplica a **planes comerciales y empresariales de pago** (como **Copilot Business** y **Copilot Enterprise**) regidos por términos comerciales de IA generativa o de producto. **No** cubre niveles gratuitos (como Copilot Free) ni el uso de consumo no gestionado fuera de los términos comerciales.
- **Mitigaciones requeridas (las barreras deben permanecer activadas)**: Para mantener la elegibilidad de indemnización de propiedad intelectual, los clientes **no deben deshabilitar los filtros de seguridad integrados ni las mitigaciones exigidas**, manteniendo específicamente activado (`Block`) el filtro **Suggestions matching public code**, respetando los filtros de contenido y **sin solicitar intencionadamente a Copilot que reproduzca obras de terceros protegidas por derechos de autor o infractoras** ni aportando entradas sobre las que carezcan de derechos de uso.

### Limitaciones prácticas de las salidas y salvaguardas legales

Incluso con protección contractual de propiedad intelectual en planes comerciales, los equipos de ingeniería deben conocer los límites prácticos de las salidas:

- **Sin garantía de originalidad en fragmentos cortos**: Los modismos estándar (como un bucle `for` de 5 líneas o un comparador estándar de ordenación) aparecen de forma natural e idéntica en miles de proyectos; el filtro de duplicación de aproximadamente 150 caracteres apunta a coincidencias textuales o casi textuales sustanciales y no a expresiones triviales.
- **Superficies sin filtrar o bloqueo deshabilitado**: Si una organización cambia `Suggestions matching public code` a `Allow`, o usa una superficie o herramienta donde no se aplica el modo `Block`, los desarrolladores deben inspeccionar las citas `[Public Code References]` y verificar la compatibilidad de licencias (por ejemplo, GPL frente a MIT/Apache) antes de aceptar bloques coincidentes.
- **La legislación de derechos de autor varía según la jurisdicción**: Aunque GitHub no reclama derechos sobre sus salidas, el texto generado íntegramente por IA sin suficiente autoría humana puede conllevar matices jurisdiccionales respecto al registro de derechos de autor; el diseño de ingeniería, la edición y la curación humanas siguen siendo fundamentales.

| Tema | Comercial Business / Enterprise | Individual Free / Pro | Requisito operativo |
| --- | --- | --- | --- |
| ¿GitHub es dueño de la salida de Copilot? | No; el cliente es dueño de "Your Code" | No; el usuario es dueño de "Your Code" | El usuario/org sigue siendo responsable de la revisión y QA |
| Copilot Copyright Commitment / indemnización IP | Cubierto bajo términos comerciales | No cubierto por indemnización comercial empresarial | Adquirir mediante acuerdo comercial Business/Enterprise |
| Filtro de coincidencia con código público (`Block`) | Mitigación obligatoria para indemnización | Configurable por el usuario (se recomienda `Block` para código propietario) | Mantener en `Block` a nivel de política de empresa/org |
| Infracción intencional / entradas de mala fe | Excluido de la protección | Prohibido por Uso Aceptable / Términos | Formar a los desarrolladores para nunca pedir código protegido textual |

## Cómo funciona en la práctica

Asegure que su organización conserve la protección contractual completa y registros claros de propiedad con cuatro pasos concretos de gobernanza:

1. **Bloquee `Suggestions matching public code` en `Blocked` a nivel de empresa**: Abra **Enterprise > AI controls > Copilot > Policies** y seleccione **Disabled** (lo que significa que el código público coincidente queda bloqueado y ninguna organización individual puede permitirlo). Esto garantiza que la mitigación exigida permanezca activa en cada licencia.
2. **Mantenga intactos los filtros de seguridad y contenido**: No intente eludir los filtros de proxy o de toxicidad ni habilite envoltorios de terceros no aprobados que enruten prompts fuera de las salvaguardas gestionadas de Copilot en GitHub.
3. **Forme a los desarrolladores en prompts aceptables**: Documente en las guías internas de ingeniería que los ingenieros nunca deben pegar código propietario de terceros para el cual no tengan licencia de uso ni pedir a Copilot "reproduce la biblioteca X textualmente".
4. **Verifique la exposición de licencias al probar `Allow` en entornos sandbox de código abierto**: Si una organización aparte de laboratorio de código abierto usa intencionadamente el modo `Allow`, exija a los ingenieros inspeccionar los registros `[Public Code References]` y confirmar la compatibilidad de licencia antes de confirmar bloques sugeridos.

Documente estos cuatro controles en su informe de aprobación jurídica y de seguridad, referenciando el enlace exacto de los términos aplicables (`GitHub Generative AI Services Terms` o `Microsoft Product Terms` según el canal de facturación) junto con su instantánea de auditoría de políticas empresariales (`action:copilot`).

### Diagnóstico guiado: separar la titularidad de la salida de la responsabilidad de revisión

El equipo debe hacer dos afirmaciones cuando Copilot contribuye a un cambio: quién es titular del código aceptado según las condiciones aplicables y quién responde por comprobarlo antes de publicarlo. La titularidad de la salida y la responsabilidad del desarrollador son principios distintos. Decir que el usuario es titular de la salida no demuestra que el código sea correcto, seguro, compatible con la licencia del proyecto ni apto para publicar. La revisión no transfiere la titularidad a la herramienta.

Ante una pregunta sobre un plan comercial, verifica el plan y las condiciones aplicables antes de invocar el Copyright Commitment. Confirma que sigan habilitadas las mitigaciones requeridas para la coincidencia con código público y las demás salvaguardas indicadas; remite la interpretación legal al asesor designado de la organización. No prometas que el compromiso cubre todas las salidas, planes, jurisdicciones o disputas. Mantén la nota operativa factual: tipo de plan, estado de la política, evidencia de revisión y referencia a las condiciones. No registres suposiciones como garantías contractuales.

La revisión del código puede centrarse después en el artefacto. Inspecciona el diff, las pruebas generadas, las dependencias, las referencias a código público cuando estén disponibles y los hallazgos de seguridad. Pide a la persona autora que explique el comportamiento que no esté respaldado por pruebas. Si el equipo experimenta deliberadamente con Allow en un entorno de pruebas de código abierto separado, mantén esa actividad aparte del trabajo con código propietario y sigue su proceso de revisión de licencias. Así se conectan los controles contractuales con las comprobaciones de ingeniería humana sin tratar unos como sustitutos de las otras.

:::predict Evidencia: un asiento comercial tiene bloqueado el filtro de código público, pero el diff no incluye una prueba para una rama de autorización y la persona autora dice que la empresa es titular del código, por lo que está listo. ¿Qué conclusión está respaldada?
La evidencia de la política aborda una mitigación indicada, pero no demuestra que el código sea correcto ni esté listo. Revisa el comportamiento de autorización y sus pruebas antes de fusionarlo. La titularidad y las protecciones contractuales no sustituyen la responsabilidad del desarrollador de verificar el código.
:::

:::warning Errores comunes
- **Configurar `Suggestions matching public code` en `Allow` en una org comercial Business/Enterprise asumiendo que la indemnización IP sigue aplicando sin condiciones**: Deshabilitar el filtrado exigido de código público anula una condición clave del Copilot Copyright Commitment.
- **Usar Copilot Free o licencias Pro personales para trabajo de producto comercial**: Los planes de consumo y gratuitos carecen de controles administrativos empresariales y de indemnización contractual comercial de propiedad intelectual.
- **Pensar que GitHub es propietario del código generado por Copilot**: GitHub renuncia explícitamente a la propiedad sobre las sugerencias generadas; la responsabilidad de probar, licenciar y publicar recae en el cliente.
- **Asumir que el Copilot Copyright Commitment cubre la infracción intencional**: Pedir a Copilot que copie una base de código específica protegida o introducir entradas sin licencia descalifica la protección.
- **Ignorar las citas de licencia en superficies donde `Allow` está activo**: Aceptar coincidencias marcadas como GPL-3.0 dentro de un repositorio propietario cerrado genera contaminación de licencia evitable.
:::

:::exam-lens Enfoque del examen
- Sepa que **los clientes conservan la propiedad** del código generado por Copilot y **toda la responsabilidad** de validarlo, probarlo y publicarlo.
- Comprenda el **Copilot Copyright Commitment** y las protecciones contractuales de IP: aplica a niveles comerciales de pago (**Copilot Business** y **Copilot Enterprise**), no a niveles gratuitos o de consumo, y exige mantener activadas las **mitigaciones de seguridad integradas** (en especial el bloqueo de sugerencias coincidentes con código público) sin uso indebido intencional.
- Identifique qué términos rectores aplican en los distintos planes (`GitHub Generative AI Services Terms`, `Microsoft Product Terms` y `Section J` de los GitHub Terms of Service).
:::

## Resumen

- GitHub no reclama propiedad sobre las sugerencias de Copilot ni sobre su código resultante; los desarrolladores y las organizaciones siguen siendo responsables de cada línea publicada.
- Los planes comerciales (Copilot Business y Enterprise) incluyen protección contractual de propiedad intelectual bajo el Copilot Copyright Commitment cuando las barreras exigidas permanecen activas.
- Mantener la coincidencia con código público en `Block` y evitar infracciones intencionales son condiciones esenciales para la cobertura de indemnización.
- Combine siempre las protecciones contractuales con controles técnicos: exclusiones de contenido, CodeQL, revisión de dependencias y revisión humana entre pares.
