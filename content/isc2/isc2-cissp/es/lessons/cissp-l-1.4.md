---
id: cissp-l-1.4
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.4
lang: es
title: 'Aspectos legales, regulatorios y de cumplimiento: privacidad, brechas, propiedad intelectual y datos transfronterizos'
summary: 'Los temas legales que un CISSP debe reconocer: leyes de privacidad como el RGPD, la notificación de brechas, la propiedad intelectual,
  las licencias, las normas de importación y exportación, y los datos que cruzan fronteras.'
origin: ai-draft
sources:
- url: https://commission.europa.eu/law/law-topic/data-protection_en
  title: Data protection (European Commission)
  checked: 2026-11-23
  expect:
  - data protection
- url: https://www.nist.gov/privacy-framework
  title: Privacy Framework (NIST)
  checked: 2026-11-23
  expect:
  - privacy framework
- url: https://csrc.nist.gov/glossary/term/personally_identifiable_information
  title: Personally identifiable information (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - personally identifiable information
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
Una empresa de software con sede en Canadá ejecuta su plataforma de atención al cliente en Irlanda, guarda copias de seguridad en Estados Unidos y vende a clientes minoristas en Alemania y Brasil. Un ingeniero que se ha ido a la competencia se lleva el código fuente. Al mismo tiempo, un bucket de almacenamiento mal configurado expone los datos de contacto de clientes. El director jurídico le hace tres preguntas al responsable de seguridad en una misma reunión: qué leyes se aplican, a quién hay que notificar y en qué plazo, y cómo proteger la propiedad intelectual de la empresa. El trabajo del responsable no es dar asesoramiento legal, sino identificar las obligaciones, involucrar a los abogados y asegurarse de que los controles y procedimientos las cumplan.
:::

## Lo que necesita saber
### Por qué una visión integral

Las obligaciones de seguridad de la información llegan desde varias direcciones a la vez: el derecho penal y civil, la legislación de privacidad y protección de datos, las normas sectoriales, los contratos y los estándares del sector. Las leyes se aplican según la ubicación de la organización, del titular de los datos, de los datos o del servicio. Una visión integral significa identificar todas estas obligaciones juntas y resolver los conflictos con el asesor legal, en lugar de tratar cada país o norma por separado. Se espera que un CISSP conozca los conceptos y reconozca cuándo llamar a un abogado, pero no que interprete las leyes.

### Sistemas jurídicos

| Sistema | Idea central | Ejemplos |
|---|---|---|
| Derecho civil (codificado) | Las leyes escritas son la fuente principal; los jueces aplican códigos | La mayor parte de Europa continental, América Latina |
| Common law | La jurisprudencia de los tribunales da forma al derecho | Estados Unidos, Reino Unido, Canadá (fuera de Quebec) |
| Derecho religioso | Las reglas derivan de textos religiosos | Varios países de Oriente Medio |
| Derecho consuetudinario | La tradición local se reconoce como ley | Partes de África y Asia |
| Sistemas mixtos | Combinación de los anteriores | Muchos países |

Dentro de los países de common law, el derecho se divide además en penal (el Estado acusa, prueba más allá de toda duda razonable), civil (partes privadas, probabilidad preponderante) y administrativo o regulatorio (las agencias hacen cumplir las normas).

### Delitos informáticos y cooperación transfronteriza

Casi todos los países tienen leyes contra el uso indebido de sistemas informáticos. El Convenio de Budapest del Consejo de Europa sobre la ciberdelincuencia es el principal tratado internacional para armonizar los delitos y acelerar la cooperación. Las investigaciones entre países dependen todavía de la asistencia judicial mutua, así que reunir pruebas puede ser lento. La atribución y la jurisdicción son difíciles cuando el atacante, la víctima y el servidor están en tres países distintos.

### Propiedad intelectual

| Tipo | Protege | Notas |
|---|---|---|
| Derecho de autor (copyright) | La expresión original, incluido el código fuente | Se genera automáticamente al crear la obra en la mayoría de los países |
| Patente | Invenciones, por tiempo limitado | Requiere solicitud y divulgación |
| Marca | Nombres, logotipos y signos usados en el comercio | Se registra y se renueva |
| Secreto comercial | Información empresarial confidencial | Solo está protegido mientras se mantenga en secreto, así que importan el control de acceso y los acuerdos |
| Licencias | Derechos para usar la propiedad intelectual de otro | Incluye las licencias de código abierto y los términos de licencia de software |

Para los responsables de seguridad, los secretos comerciales y el derecho de autor impulsan la mayoría de los controles: acuerdos de confidencialidad, prevención de pérdida de datos (DLP), monitorización del personal que se va y auditorías de cumplimiento de licencias para evitar reclamaciones por piratería.

### Privacidad y protección de datos

La ley de privacidad regula los datos personales, también llamados información de identificación personal (PII) o datos personales. Ideas clave que comparten muchos regímenes:

- Tratamiento lícito, leal y transparente, con una finalidad declarada.
- Minimización de datos y conservación limitada.
- Derechos de las personas, como el acceso y la rectificación.
- Seguridad del tratamiento y deber de notificar brechas.
- Restricciones para trasladar datos a otros países salvo que existan garantías.

El Reglamento General de Protección de Datos (RGPD) de la Unión Europea se aplica a las organizaciones que ofrecen bienes o servicios a personas de la UE, aunque la organización esté en otro lugar. La LGPD de Brasil, la CCPA y la CPRA de California, y muchas otras leyes nacionales siguen patrones similares. HIPAA cubre los datos de salud en poder de entidades cubiertas de Estados Unidos y sus socios comerciales. PCI DSS no es una ley, sino un estándar contractual del sector para los datos de tarjetas. SOX influye en los controles de los informes financieros de las empresas que cotizan en bolsa en Estados Unidos.

### Flujos de datos transfronterizos

Trasladar datos personales entre jurisdicciones requiere un mecanismo de transferencia lícito, como una decisión de adecuación, cláusulas contractuales tipo o normas corporativas vinculantes en el modelo de la UE. Las leyes de localización de datos pueden exigir copias o tratamiento dentro del país. El responsable de seguridad registra dónde se almacenan, tratan y respaldan los datos, y quién puede acceder a ellos desde el extranjero.

### Notificación de brechas

Muchas leyes exigen avisar a un regulador, a las personas afectadas o a ambos, dentro de un plazo establecido. El RGPD fija un plazo de 72 horas para notificar a la autoridad de control después de tener conocimiento de una violación de datos personales que probablemente entrañe un riesgo. Otras leyes fijan plazos y umbrales distintos. La lección práctica es prepararse: conocer los plazos, tener un procedimiento de decisión dirigido por el área legal y mantener listos los datos de contacto de los reguladores.

### Contratos y estándares del sector

Las cláusulas contractuales obligan a la organización tanto como algunas leyes. Los contratos con clientes pueden exigir controles específicos, derechos de auditoría, aviso de brecha en 24 horas o un cifrado concreto. Los estándares del sector, como PCI DSS, crean obligaciones a través de los acuerdos con comercios y conllevan multas de las marcas de tarjetas.

## Cómo funciona en la práctica

### Construir un registro de obligaciones

Un registro sencillo mantiene visible el panorama completo. En el caso de la empresa canadiense, podría empezar así.

| Fuente de obligación | Aplica porque | Deberes clave | Responsable | Control o evidencia |
|---|---|---|---|---|
| RGPD | Clientes e interesados en Alemania e Irlanda | Base jurídica, notificación al regulador en 72 horas, garantías de transferencia | DPO | Registros de tratamiento, procedimiento de brechas, cláusulas tipo archivadas |
| LGPD | Clientes brasileños | Atención de derechos, aviso de incidentes | DPO | Seguimiento de solicitudes, plantilla de aviso |
| PIPEDA y ley provincial | Sede en Canadá | Garantías, registros de brechas | Responsable de privacidad | Registro de brechas |
| Contratos con clientes | Clientes minoristas | Cifrado, aviso en 24 horas | Responsable de seguridad de cuentas | Paquetes de evidencias |
| Derecho de secretos comerciales | Código fuente | Medidas razonables de secreto | Director de ingeniería | Acuerdos de confidencialidad, revisiones de acceso al repositorio, DLP |

### Aplicar el registro a los dos sucesos

Para el ingeniero que se fue, hay que conservar las pruebas (registros de acceso, historial del repositorio, imágenes de dispositivos) con cadena de custodia, revisar el contrato de trabajo y el acuerdo de confidencialidad, y dejar que el abogado decida si se presenta una demanda civil o una denuncia policial. Para el bucket expuesto, hay que acotar los datos, decidir con el abogado a quién se debe avisar, en qué país y en qué plazo, corregir la configuración y documentar la decisión. El resultado del responsable es una cronología y un conjunto de hechos, no una opinión legal.

```
T+0h   Exposición detectada por una alerta del escáner
T+1h   Bucket bloqueado, copia de los registros conservada
T+4h   Se involucra al abogado y al DPO, se identifican los campos de datos
T+24h  Alcance: 18.000 registros de contacto, hay residentes de la UE
T+48h  Decisión: notificar a la autoridad irlandesa; se redacta el aviso individual
T+70h  Notificación presentada (dentro del plazo de 72 horas)
```

:::predict Evidencia: el equipo de atención al cliente trabaja en Irlanda, las copias de respaldo están en Estados Unidos, los clientes viven en Alemania y Brasil, y una exposición de almacenamiento incluye datos de contacto. ¿Quién debe determinar las obligaciones de notificación y qué debe hacer primero Seguridad?
La dirección de Seguridad debe conservar los hechos, identificar los datos y lugares afectados, contener la exposición e involucrar rápidamente al asesor jurídico de privacidad y al proceso de respuesta a incidentes de la organización. El asesor jurídico debe determinar la ley aplicable, los umbrales de notificación, los destinatarios y los plazos a partir de hechos verificados. La dirección no debe suponer que la sede de la empresa determina por sí sola qué normas se aplican ni prometer un plazo de notificación antes de comprobar las obligaciones pertinentes. El mismo proceso disciplinado ayuda a distinguir una exposición sospechada de un acceso confirmado y permite comunicar información precisa. Mantenga una cronología, registre las decisiones y coordine los avisos mediante responsables autorizados para que las personas afectadas reciban información coherente y fundamentada.
:::

```oca-lab
{
  "id": "cissp-104-privacy-branch",
  "type": "branch",
  "title": "Coordinar la respuesta a una exposición transfronteriza",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Un contenedor de almacenamiento de soporte expuso datos de contacto de clientes. Aún se están confirmando la región de almacenamiento y los registros afectados. ¿Qué debe hacer primero la dirección de Seguridad?",
      "choices": [
        {
          "label": "Anunciar un plazo fijo de notificación basándose solo en la ubicación de la sede.",
          "verdict": "avoid",
          "outcome": "La afirmación puede ser incompleta o inexacta.",
          "explain": "Los datos, las personas y las ubicaciones de los servicios pueden influir en las normas aplicables."
        },
        {
          "label": "Conserve la cronología, restrinja el acceso e involucre al asesor jurídico de privacidad con los hechos confirmados.",
          "verdict": "best",
          "outcome": "La contención y la evaluación jurídica parten de un registro fiable.",
          "explain": "Los hechos y las ubicaciones afectadas permiten determinar las obligaciones aplicables.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "El asesor jurídico confirma que puede aplicarse más de una jurisdicción. ¿Cómo debe preparar los avisos el equipo de respuesta?",
      "choices": [
        {
          "label": "Enviar de inmediato el mismo mensaje sin revisar a cada cliente y regulador.",
          "verdict": "avoid",
          "outcome": "Los destinatarios podrían recibir afirmaciones sin fundamento o contradictorias.",
          "explain": "La notificación debe ajustarse a los hechos verificados y a los requisitos legales."
        },
        {
          "label": "Coordine los avisos mediante responsables autorizados, de acuerdo con las obligaciones aprobadas por el asesor jurídico y los hechos verificados del incidente.",
          "verdict": "best",
          "outcome": "Las comunicaciones pueden ser precisas y coherentes.",
          "explain": "Los destinatarios y los plazos deben ajustarse a los requisitos aplicables."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Dar asesoramiento legal.** Describe los hechos y las obligaciones, y deja la interpretación en manos del abogado.
- **Suponer que solo se aplica la ley de un país.** La ubicación del titular de los datos, la del servicio y los contratos pueden activar varias leyes a la vez.
- **Pasar por alto los contratos.** Una cláusula con un cliente puede ser más estricta que la ley.
- **Olvidar los controles de propiedad intelectual.** El personal que se va y los contratistas se llevan secretos comerciales si el acceso no se corta de inmediato y no existen acuerdos.
- **Perder de vista el plazo de la brecha.** El cómputo empieza cuando tiene conocimiento de la brecha, así que prepara la plantilla de aviso con antelación.
- **Ignorar las copias de seguridad y los proveedores en los mapas de datos.** Las copias de datos en otros países crean obligaciones de transferencia.
:::

:::exam-lens Enfoque del examen
- Identifique qué tipo de ley o sistema jurídico está en juego en un escenario y quién la hace cumplir.
- Relacione cada tipo de propiedad intelectual con lo que protege y con los controles que necesita.
- Reconoce los principios de privacidad, las restricciones a las transferencias transfronterizas y los deberes de notificación de brechas.
- Distingue las leyes de los estándares del sector y de las obligaciones contractuales, como PCI DSS.
- Elija la respuesta que incluye al asesor legal, conserve las pruebas y documente las decisiones.
:::

## Resumen

- Las obligaciones provienen del derecho penal, civil y administrativo, de las normas de privacidad, de los contratos y de los estándares del sector.
- Conozca los principales sistemas jurídicos y tenga en cuenta que las investigaciones transfronterizas dependen de la cooperación.
- Cada tipo de propiedad intelectual necesita una protección distinta, y los secretos comerciales dependen de mantenerse en secreto de forma activa.
- Las leyes de privacidad comparten principios: finalidad, minimización, derechos, seguridad y notificación.
- Las transferencias transfronterizas necesitan un mecanismo aprobado y un mapa de ubicación de los datos.
- Mantenga un registro de obligaciones, involucre al abogado y controle los plazos de notificación.
