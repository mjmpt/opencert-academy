---
id: sap-l-2.3
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.3
lang: es
title: Gobernanza multicuenta con AWS Organizations y landing zones con Control Tower
summary: AWS Organizations agrupa cuentas bajo UO gobernadas por SCP. Control Tower automatiza barandillas y líneas base de landing zone. Los
  controles preventivos deniegan; los detectivos informan deriva. La creación de cuentas debe aplicar registro, identidad y etiquetas automáticamente.
  La cuenta de gestión es la cuenta más sensible de la organización.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/organizations/latest/userguide/what-is-aws-organizations.html
  title: AWS Organizations (AWS)
  checked: 2026-12-10
  expect:
  - aws organizations
- url: https://docs.aws.amazon.com/controltower/latest/userguide/welcome.html
  title: AWS Control Tower (AWS)
  checked: 2026-12-10
  expect:
  - control tower
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (AWS Organizations)
  checked: 2026-12-10
  expect:
  - service control polic
- url: https://docs.aws.amazon.com/ram/latest/userguide/what-is.html
  title: AWS Resource Access Manager (AWS)
  checked: 2026-12-10
  expect:
  - resource access manager
  - ram
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
  title: Policy evaluation logic (AWS IAM)
  checked: 2026-12-10
  expect:
  - policy evaluation logic
  - explicit deny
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
Un grupo se expande de una cuenta a 40 cuentas creadas por equipos distintos durante dos años. Nadie puede decir qué cuentas guardan datos de producción, el registro difiere por cuenta, y tres equipos inventaron cada uno sus reglas de etiquetado y nombres. La dirección quiere una landing zone con barandillas centrales, administración delegada, y una forma repetible de crear cuentas que lleguen conformes. Usted necesita un diseño de organización construido en torno a unidades organizativas y controles preventivos.
:::

## Lo que necesita saber

### Estructura de la organización y unidades organizativas

AWS Organizations agrupa varias cuentas de AWS bajo una cuenta de gestión, con unidades organizativas, o UO, anidadas bajo la raíz de la organización. Las políticas de control de servicios se adjuntan a nivel de raíz, UO o cuenta y afectan a cada principal en alcance. Los recursos compartidos se conceden entre cuentas con AWS Resource Access Manager, como transit gateways, reglas de Route 53 Resolver y configuraciones de licencias. Las personas administradoras delegadas permiten que una cuenta miembro administre un servicio concreto para la organización, como IAM Identity Center o los trails de organización de CloudTrail, sin entregar la cuenta de gestión. La propia cuenta de gestión no aloja cargas, porque su usuario raíz elude la mayoría de restricciones SCP y su compromiso afecta a toda la organización.

Las UO deben reflejar la intención de gobernanza más que solo el organigrama. Una forma común separa cuentas de seguridad y archivo de registros, una cuenta de red, servicios compartidos, UO de carga de producción por unidad de negocio, y una UO sandbox con controles más laxos pero aún acotados. Las SCP se adjuntan arriba en el árbol para denegaciones de toda la organización y más abajo para restricciones de entorno como límites de Region en sandbox. Crear una cuenta por sí solo no concede nada útil hasta que conjuntos de permisos de Identity Center, registro y barandillas aterricen en ella, razón por la cual la creación de cuentas debe ser una canalización automatizada con comprobaciones de línea base en lugar de un ejercicio manual en consola repetido por cada equipo.

El diseño de organización también tiene modos de fallo que aparecen solo a escala. Un árbol de UO construido sobre el organigrama actual de equipos se vuelve una camisa de fuerza de políticas cuando los equipos se reorganizan, porque las SCP se adjuntan a UO y una reorganización exige entonces mover cuentas entre UO con secuencia cuidadosa para evitar una ventana con controles equivocados. Diseñar UO según clases de gobernanza como producción, no producción, herramientas de seguridad y sandbox sobrevive a cambios de equipos porque las clases persisten. Las elecciones de persona administradora delegada necesitan cuidado similar: delegar un servicio a una cuenta de carga que después se retira deja la administración varada hasta mover la delegación, así que las herramientas de seguridad pertenecen a cuentas miembro duraderas con responsables. El cierre de cuentas y las restricciones de abandono, las políticas de etiquetas y el ciclo de vida de conjuntos de permisos se benefician todos de tratarse como infraestructura versionada en la base de código de la landing zone en lugar de ajustes en consola. Finalmente, la cuenta de gestión exige disciplina de sucesión, porque su usuario raíz elude la mayoría de barandillas y sus credenciales son el único punto de compromiso catastrófico para la organización, razón por la cual el MFA de hardware, el almacenamiento en bóveda y custodios nombrados son requisitos de landing zone en lugar de buenas intenciones.

### Barandillas de landing zone de Control Tower

AWS Control Tower construye y gobierna una landing zone desde un diseño de organización. Aprovisiona las cuentas de gestión y miembro para archivo de registros y auditoría, aplica barandillas preventivas como SCP y barandillas detectivas como reglas de AWS Config, y crea una línea base estándar de cuenta cuando las cuentas se inscriben. Las barandillas se clasifican por comportamiento, como controles debe y debería hacer, y barandillas obligatorias como exigir CloudTrail, denegar uso del raíz e imponer cifrado viajan con cada cuenta inscrita. Inscribir una cuenta existente la somete a esos controles e informa deriva desde la línea base.

Control Tower no sustituye el juicio de diseño. Qué estructura de UO, qué restricciones de Region, qué reglas detectivas más allá de los valores por defecto y qué proceso de excepciones permanecen como decisiones de arquitectura. Las personalizaciones mediante customisations de Control Tower y patrones de account factory entregan líneas base específicas de la organización como AMI aprobadas, políticas de etiquetas y líneas base de VPC. El examen espera que las personas candidatas conecten la automatización de landing zone con barandillas SCP y controles detectivos Config, y ubiquen cuentas centrales de registro y seguridad fuera de anulaciones SCP de UO de carga. Una landing zone dibujada solo como cuentas sin categorías de barandillas está incompleta.

### Gobernanza preventiva y detectiva juntas

Los controles preventivos detienen acciones indeseadas antes de que ocurran: las SCP deniegan Regions no aprobadas, uso del raíz y manipulación del registro, y los límites de permisos fijan a personas administradoras delegadas. Los controles detectivos hallan deriva a posteriori: las reglas de AWS Config evalúan la configuración de recursos, Security Hub agrega hallazgos, y los paquetes de conformidad expresan una línea base como un conjunto de reglas Config desplegables por cuenta. La madurez de gobernanza significa que ambas capas existen, porque los controles preventivos no pueden cubrir cada error de configuración y los controles detectivos solos llegan tras la ventana de configuración errónea.

El etiquetado y la gobernanza de políticas completan el cuadro. Las políticas de etiquetas en Organizations restringen claves y valores de etiqueta permitidos, las políticas de control de servicios pueden exigir etiquetas mediante condiciones en la creación de recursos, y la asignación de costes depende de la disciplina de etiquetado. Las restricciones de cierre de cuentas y abandono, la selección de persona administradora delegada por servicio, y las revisiones periódicas de acceso mediante Identity Center mantienen la organización operable al crecer. La respuesta profesional nombra la cuenta dueña de cada función, la UO que acota cada SCP, la línea base detectiva que prueba conformidad, y la automatización que vuelve las cuentas nuevas conformes desde el nacimiento en lugar de remediadas después.

## Cómo funciona en la práctica

Construya el esqueleto de la landing zone con UO de seguridad, red y carga, y luego inscriba cuentas bajo barandillas de Control Tower. El bloque de comandos adjunta una denegación estilo SCP mediante la forma de CLI de Organizations usada para una política de UO sandbox.

```bash
aws organizations describe-organization
aws organizations list-organizational-units --parent-id r-ab12
```

Paso 1: proteja la cuenta de gestión con MFA, sin cargas y principales mínimos. Cree cuentas miembro de archivo de registros y auditoría, y delegue la administración de CloudTrail, Config y Security Hub a la cuenta de seguridad.

Paso 2: diseñe UO para seguridad, red, servicios compartidos, producción por unidad de negocio y sandbox. Adjunte SCP de toda la organización en la raíz para prevención de abandono y protección del registro, luego acote restricciones de Region y servicio hacia abajo.

Paso 3: active Control Tower o replique su línea base, inscriba cuentas existentes, y remedie la deriva de barandillas obligatorias como falta de MFA en el raíz, CloudTrail desactivado o almacenamiento sin cifrar.

Paso 4: implemente la creación con account factory mediante conjuntos de permisos de Identity Center, paquetes de conformidad Config de línea base y políticas de etiquetas, para que una cuenta nueva llegue registrada, escaneada y etiquetada en coste sin pasos manuales.

### Comparación

| Elemento de gobernanza | Es dueño de | Ejemplo de control |
| --- | --- | --- |
| Cuenta de gestión | La existencia de la organización | Sin cargas, MFA del raíz, acceso mínimo |
| Cuentas de seguridad y archivo de registros | Evidencia detectiva central | Trail de organización de CloudTrail y agregación de Config |
| Unidades organizativas | Ámbito para SCP | Separación de producción, sandbox y servicios compartidos |
| Barandillas de Control Tower | Controles preventivos y detectivos de línea base | Controles obligatorios en cada cuenta inscrita |
| Account factory | Creación repetible de cuentas conformes | Conjuntos de permisos, registro y etiquetas aplicados al crear |

:::predict Un equipo de aplicaciones informa de tiempos de espera intermitentes tras una versión. CloudWatch muestra un aumento pronunciado del tiempo de respuesta de los destinos, mientras la CPU se mantiene estable y las comprobaciones de estado de los destinos se aprueban. ¿Qué debería investigar a continuación la persona responsable del incidente?
Examina las trazas de solicitudes y las métricas de dependencias durante el periodo afectado. Después, compara el tiempo de respuesta de los destinos del balanceador de carga con la latencia de la aplicación y de los servicios posteriores. Las comprobaciones aprobadas y una CPU estable no descartan una llamada lenta a la base de datos, el agotamiento del grupo de conexiones ni una cola de dependencias. Usa registros y trazas correlacionados para localizar la espera, y revisa el registro del cambio de versión antes de modificar la capacidad. Si la evidencia señala un cuello de botella en un servicio posterior, amplía o repara esa dependencia y valida la latencia de extremo a extremo. Conserva la alerta, una muestra de la traza y el tiempo de recuperación en el registro del incidente, para que la próxima decisión de capacidad se base en el comportamiento observado y no solo en una suposición sobre la CPU.
:::

:::warning Errores comunes
- Ejecutar cargas de producción en la cuenta de gestión porque su raíz elude la mayoría de barandillas.
- Diseñar UO espejando nombres de equipos mientras las necesidades SCP siguen riesgo y entorno en cambio.
- Tratar la inscripción en Control Tower como conformidad automática sin personalizaciones ni remediación de deriva.
- Crear cuentas manualmente con registro y etiquetado distintos cada vez.
- Desplegar reglas detectivas de Config sin ninguna SCP preventiva de barandilla.
:::

:::exam-lens Enfoque del examen
- Estructure cuentas en UO por ámbito de gobernanza y mantenga vacía la cuenta de gestión.
- Delegue la administración por servicio a cuentas miembro como la cuenta de seguridad.
- Use barandillas de Control Tower y creación con account factory para cuentas conformes desde el nacimiento.
- Superponga SCP preventivas con líneas base detectivas de Config y Security Hub.
- Comparta recursos centralmente con RAM en lugar de duplicarlos por cuenta.
:::

## Resumen

- AWS Organizations agrupa cuentas bajo UO gobernadas por SCP.
- Control Tower automatiza barandillas y líneas base de landing zone.
- Los controles preventivos deniegan; los detectivos informan deriva.
- La creación de cuentas debe aplicar registro, identidad y etiquetas automáticamente.
- La cuenta de gestión es la cuenta más sensible de la organización.
