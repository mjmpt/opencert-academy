---
id: cissp-l-8.4
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-8.4
lang: es
title: Evaluar el impacto de seguridad del software adquirido
summary: 'Evaluar el software que compras o adopta: producto comercial listo para usar (COTS), código abierto, desarrollo de terceros, servicios
  gestionados y servicios en la nube en IaaS, PaaS y SaaS, usando la gestión de riesgos de la cadena de suministro, las SBOM y los contratos.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
  title: SP 800-161 Rev. 1, Cybersecurity Supply Chain Risk Management Practices (NIST)
  checked: 2026-11-25
  expect:
  - supply chain
- url: https://www.cisa.gov/sbom
  title: Software Bill of Materials (CISA)
  checked: 2026-11-25
  expect:
  - software bill of materials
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
Un grupo hospitalario planea tres compras de software en un mismo trimestre: un sistema comercial de imagen radiológica instalado en el propio centro, una biblioteca de análisis de código abierto que quiere usar su equipo de datos y una plataforma SaaS de programación de citas para 20.000 pacientes. El año pasado, una vulnerabilidad en una biblioteca de registro muy extendida afectó a decenas de productos que el hospital tenía, y tardaron semanas en averiguar cuáles estaban afectados. El CISO quiere una forma repetible de evaluar el impacto de seguridad del software adquirido, tanto antes de la compra como durante su uso, y saber qué contiene cada producto.
:::

## Lo que necesita saber
### Por qué el software adquirido necesita evaluación

La mayor parte del software que usa una organización lo escribió otra persona. La organización no puede revisarlo todo, pero sigue siendo responsable del riesgo. El software adquirido trae consigo las prácticas de seguridad del proveedor, los proveedores de este y su capacidad para responder a las vulnerabilidades. NIST SP 800-161 Rev. 1 describe las prácticas de **gestión de riesgos de la cadena de suministro de ciberseguridad (C-SCRM)** para gestionar estos riesgos.

### Tipos de software adquirido

| Tipo | Control sobre el código | Riesgos principales | Acciones clave de evaluación |
|---|---|---|---|
| Producto comercial listo para usar (COTS) | Ninguno; lo controla el proveedor | Vulnerabilidades del proveedor, parches lentos, valores por defecto inseguros, fin de soporte | Prácticas de seguridad del proveedor, historial de parches, guías de endurecimiento, ciclo de soporte |
| Código abierto | El código es visible; lo mantiene una comunidad o una fundación | Proyectos sin mantenimiento, paquetes vulnerables o maliciosos, problemas de licencia | Salud del proyecto, mantenedores, actividad de publicación, escaneo SCA, revisión de licencias |
| Desarrollo por terceros (a medida) | El contrato define los derechos | Calidad de las prácticas del desarrollador, propiedad del código y de las correcciones | Requisitos de seguridad en el contrato, derechos de revisión del código, pruebas, custodia del código (escrow) |
| Servicios gestionados | El proveedor opera los sistemas por usted | Acceso del proveedor a sus datos y sistemas | Controles del proveedor, informes de auditoría, gestión de accesos, obligaciones ante incidentes |
| Servicios en la nube (IaaS, PaaS, SaaS) | Varía según el modelo | Huecos de responsabilidad compartida, errores de configuración, ubicación de los datos | Informes de auditoría, opciones de configuración, protección de datos, plan de salida |

### Modelos de servicio en la nube y responsabilidad compartida

- **IaaS**: el proveedor gestiona la infraestructura física y la virtualización; el cliente gestiona los sistemas operativos, las aplicaciones, los datos y gran parte de la configuración.
- **PaaS**: el proveedor gestiona también el sistema operativo y el entorno de ejecución; el cliente gestiona las aplicaciones, los datos y los accesos.
- **SaaS**: el proveedor gestiona casi todo; el cliente gestiona los usuarios, los ajustes de acceso, los datos y la forma en que se configura y se usa el servicio.

En todos los modelos, el cliente sigue siendo responsable de sus datos, sus identidades y sus decisiones de acceso. Las evaluaciones comprueban lo que el cliente puede configurar y qué evidencias da el proveedor sobre el resto.

### Lista de materiales de software

Una **lista de materiales de software (SBOM)** es una lista formal de los componentes que forman una pieza de software, incluidas las partes de código abierto y comerciales, con sus versiones y sus relaciones. CISA promueve las SBOM para mejorar la transparencia. Con las SBOM de los proveedores, una organización puede responder rápidamente si se ve afectada por una vulnerabilidad recién anunciada en un componente. Los proveedores también pueden informar de si una vulnerabilidad conocida es realmente explotable en su producto.

### Métodos de evaluación

- **Cuestionarios de seguridad** y solicitudes de evidencias, vinculados a un marco de referencia.
- **Informes de auditoría independientes**, como SOC 2 Tipo II o certificados ISO/IEC 27001, prestando atención al alcance.
- **Declaraciones de desarrollo seguro**, por ejemplo, frente al SSDF de NIST.
- **Pruebas técnicas** de los productos antes del despliegue, cuando las licencias lo permitan: escaneos de vulnerabilidades, revisiones de configuración, pruebas de penetración.
- **Historial de vulnerabilidades y parches**: ¿con qué rapidez corrige y comunica el proveedor los problemas?
- **Salud financiera y operativa** del proveedor, y fechas del ciclo de soporte.

### Contratos

Los contratos convierten las expectativas en obligaciones: requisitos de seguridad, derecho a auditar o a recibir informes de auditoría, plazos de notificación y de corrección de vulnerabilidades, plazos de notificación de brechas, ubicación y tratamiento de los datos, reglas para los subcontratistas, entrega de SBOM, aviso de fin de soporte y condiciones de salida y devolución de datos. En el desarrollo a medida, la **custodia del código fuente (escrow)** protege al cliente si el desarrollador deja de dar soporte al producto.

### Seguimiento continuo

La evaluación no termina con la compra. Hay que vigilar los avisos de los proveedores, cruzar los componentes de la SBOM con las vulnerabilidades nuevas, revisar los informes de auditoría cada año y volver a evaluar cuando cambien el producto, el proveedor o el uso.

### Planificación de la salida y devolución de datos

El software y los servicios adquiridos también deben evaluarse por cómo terminan. Antes de firmar, el comprador pregunta cómo se devuelven los datos al final del contrato, en qué formato, en qué plazo y cómo demuestra el proveedor el borrado de los sistemas de producción y de las copias de seguridad. En el caso del software, la custodia del código fuente puede proteger al comprador si el proveedor falla, y una ruta de migración documentada evita quedar atado a un producto que deja de recibir actualizaciones de seguridad. Un plan de salida escrito al principio cuesta mucho menos que uno negociado durante una disputa.

## Cómo funciona en la práctica

### Las tres evaluaciones del hospital

```text
Sistema de radiología (COTS, en el centro)
  Informe SOC 2 Tipo II del proveedor e historial de parches (mediana de 21 días para correcciones críticas)
  SBOM exigida en el contrato; guía de endurecimiento aplicada; sistema en una VLAN de dispositivos médicos
  Fecha de fin de soporte registrada: 2031; contrato: aviso de 72 h de vulnerabilidades críticas

Biblioteca de análisis (código abierto)
  Salud del proyecto: mantenedores activos, publicaciones recientes, política de seguridad publicada
  Escaneo SCA: dos dependencias transitivas vulnerables -> fijar las versiones corregidas
  Licencia: permisiva, aprobada por jurídico; añadida a la lista interna de componentes aprobados

Plataforma de citas (SaaS)
  Responsabilidad compartida: el hospital gestiona el SSO, los roles, las exportaciones de datos y la retención
  Evidencias: SOC 2 Tipo II (seguridad, disponibilidad, confidencialidad), resumen de prueba de penetración
  Datos: datos de pacientes almacenados en el país; cifrado en reposo; aviso de brecha en 24 h
  Salida: exportación completa de datos en formato estándar en un plazo de 30 días tras la terminación
```

### Responder a la próxima vulnerabilidad en una biblioteca

Cuando se anuncia una nueva falla en un componente común, el equipo de seguridad busca en el inventario de SBOM y encuentra los productos afectados en minutos, y después consulta los avisos de los proveedores para saber el estado de la corrección.

:::predict El proveedor de programación ofrece un informe de auditoría actual, pero su alcance excluye el servicio de inquilino que almacenará datos de pacientes. ¿Es suficiente el informe para aprobarlo?
No. Solicite evidencia que cubra el servicio de inquilino y sus controles pertinentes, como un informe independiente de alcance adecuado o documentación específica de los controles. Verifique las responsabilidades del cliente y los compromisos contractuales sobre acceso, notificación de incidentes, devolución y eliminación de datos. Mantenga abierta la brecha de alcance hasta que la evidencia o una decisión de riesgo autorizada la resuelva.
:::
```oca-lab
{
  "id": "cissp-8-4-supplier-scope",
  "type": "branch",
  "title": "Evaluar la evidencia del proveedor",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Un hospital considera un servicio SaaS de programación para registros de pacientes. El informe de auditoría del proveedor excluye el servicio de inquilino. ¿Qué debe solicitar el área de compras?",
      "choices": [
        {
          "label": "Evidencia que cubra el servicio de inquilino y sus controles pertinentes",
          "verdict": "best",
          "outcome": "La evaluación abarca el servicio y los datos del uso propuesto.",
          "explain": "El alcance de auditoría debe coincidir con el servicio evaluado.",
          "next": "terms"
        },
        {
          "label": "Aprobar basándose en el nombre del proveedor y el resumen general del informe",
          "verdict": "avoid",
          "outcome": "Sigue habiendo una brecha importante de evidencia sobre el servicio de inquilino.",
          "explain": "Un informe no puede respaldar conclusiones sobre un servicio que excluye."
        }
      ]
    },
    "terms": {
      "prompt": "El proveedor entrega un informe de alcance adecuado, pero el borrador del contrato no menciona la notificación de brechas ni la devolución de datos de pacientes. ¿Qué debe hacer el hospital?",
      "choices": [
        {
          "label": "Continuar y negociar el manejo de datos solo si termina el servicio",
          "verdict": "avoid",
          "outcome": "El hospital podría carecer de obligaciones exigibles sobre incidentes y salida del servicio.",
          "explain": "Es más difícil asegurar las condiciones de salida y de incidentes después de firmar."
        },
        {
          "label": "Resolver antes de la aprobación las condiciones de notificación, devolución y eliminación de datos",
          "verdict": "best",
          "outcome": "El contrato define obligaciones clave para incidentes y la salida del servicio.",
          "explain": "Las condiciones contractuales explicitan las expectativas y responsabilidades del proveedor."
        }
      ]
    }
  }
}
```

El hospital debe evaluar al proveedor según el servicio que realmente utilizará y los datos que manejará. Un informe de auditoría solo es útil después de verificar su período, alcance, excepciones y controles complementarios que correspondan al cliente. Un cuestionario de seguridad puede identificar brechas, pero las respuestas deben estar respaldadas por evidencia, como políticas, resúmenes de pruebas o condiciones contractuales. Para la plataforma de programación, el hospital debe verificar qué ajustes de identidad controla, cómo se exportan los registros de pacientes y qué ocurre con las copias de seguridad al finalizar el contrato. Para el producto de imágenes, los compromisos de aplicar parches son importantes junto con la capacidad del proveedor de ofrecer un proceso seguro de actualización para el entorno instalado. Una SBOM permite conocer los componentes, pero el comprador también necesita recibir actualizaciones y relacionar los hallazgos de componentes con las versiones afectadas del producto. Estas comprobaciones deben ser proporcionales al impacto empresarial y repetirse cuando cambien el proveedor, el producto o el uso. Compras, seguridad, el área jurídica y las personas responsables del servicio aportan evidencia distinta. El registro de la decisión debe indicar las brechas sin resolver y quién responde por aceptarlas.

:::warning Errores comunes
- **Suponer que el proveedor se encarga de toda la seguridad.** La responsabilidad compartida deja trabajo real para el cliente.
- **Usar código abierto sin comprobar la salud del proyecto.** Los componentes sin mantenimiento siguen siendo vulnerables.
- **Comprar sin cláusulas de seguridad en el contrato.** Después de la firma, la capacidad de presión desaparece.
- **Leer informes de auditoría sin revisar el alcance.** El servicio que usa puede estar excluido.
- **No tener inventario de componentes.** Sin SBOM, el análisis de impacto tarda semanas.
- **Olvidar el fin de soporte y la salida.** Planifique el final antes de empezar.
:::

:::exam-lens Enfoque del examen
- Compare los riesgos del software COTS, de código abierto, a medida, gestionado y en la nube.
- Explique la responsabilidad compartida en IaaS, PaaS y SaaS.
- Describa las SBOM y cómo apoyan la respuesta a vulnerabilidades.
- Enumere los métodos de evaluación y las cláusulas contractuales para el software adquirido.
- Explique el seguimiento continuo de los proveedores en la gestión de riesgos de la cadena de suministro.
:::

## Resumen

- El software adquirido trae consigo las prácticas de seguridad y la cadena de suministro del proveedor.
- El software COTS, de código abierto, a medida, gestionado y en la nube necesita una evaluación adaptada a cada caso.
- En todos los modelos de nube, el cliente sigue siendo responsable de los datos, de la identidad y de las decisiones de acceso.
- Las SBOM permiten rastrear las vulnerabilidades de los componentes en todos los productos.
- Los contratos deben incluir condiciones de seguridad, notificación, auditoría, SBOM, soporte y salida.
- Vigile a los proveedores y a los componentes durante todo el tiempo que los use.
