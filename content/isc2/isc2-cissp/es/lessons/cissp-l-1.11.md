---
id: cissp-l-1.11
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.11
lang: es
title: 'Gestión del riesgo de la cadena de suministro: proveedores, hardware, software y prestadores de servicios'
summary: Los riesgos de terceros y de componentes, cómo evaluar a los proveedores y qué aportan los requisitos mínimos de seguridad y las SBOM.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
  title: SP 800-161 Rev. 1, Cybersecurity Supply Chain Risk Management (NIST)
  checked: 2026-11-23
  expect:
  - supply chain
- url: https://csrc.nist.gov/glossary/term/supply_chain_risk_management
  title: Supply chain risk management, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - supply chain risk management
- url: https://www.cisa.gov/sbom
  title: Software Bill of Materials (CISA)
  checked: 2026-11-23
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
Un hospital compra bombas de infusión a un fabricante que utiliza un componente de firmware de terceros. Tres meses después de la instalación se publica una vulnerabilidad en ese componente. El hospital no puede saber cuáles de sus dispositivos lo contienen, el fabricante tarda en responder y el contrato no concede ningún derecho a pedir información. Al mismo tiempo, el proveedor de facturación en la nube del hospital anuncia un cambio de subcontratista en otro país. El comité de riesgos pide al responsable de seguridad que construya un programa para que el riesgo de los proveedores se entienda antes de la compra, se gestione durante el contrato y se resuelva de forma limpia al terminar la relación.
:::

## Lo que necesita saber
### Qué es el riesgo de la cadena de suministro

Una cadena de suministro es el conjunto de organizaciones, personas, procesos y tecnología que le entregan un producto o un servicio. La gestión del riesgo de la cadena de suministro (SCRM, por sus siglas en inglés) es la práctica de identificar, evaluar y reducir los riesgos que proceden de los proveedores, de sus propios proveedores y del flujo de componentes, software, datos y servicios. Entre los riesgos están el hardware falsificado, el firmware manipulado, las actualizaciones de software comprometidas, la mala seguridad de los proveedores, la insolvencia, las restricciones geopolíticas y la falta de transparencia sobre los subcomponentes.

El riesgo llega hasta usted por varias vías:

- **Hardware**: piezas manipuladas o falsificadas, funciones ocultas, mala calidad de fabricación.
- **Software**: bibliotecas vulnerables o maliciosas, sistemas de compilación o de actualización comprometidos, proyectos de código abierto abandonados.
- **Servicios**: proveedores de nube, servicios de seguridad gestionados, procesadores de pagos, desarrolladores subcontratados.
- **Datos**: proveedores que almacenan o procesan su información.
- **Personas**: personal del proveedor con acceso a sus sistemas.
- **Cuartas partes**: proveedores de sus proveedores.

### Elementos del programa

El NIST SP 800-161 trata la SCRM como un programa integrado en la gestión de riesgos empresariales en tres niveles: la empresa, la misión o el proceso de negocio, y el sistema. Los elementos clave son:

1. **Gobierno y política**: apoyo de la dirección, roles, apetito de riesgo frente a los proveedores.
2. **Inventario de proveedores y criticidad**: lista de proveedores, valorada según el acceso a datos, el acceso a sistemas, la dependencia del negocio y la facilidad de sustitución.
3. **Diligencia debida antes de seleccionar**: cuestionarios de seguridad, pruebas como informes de auditoría independientes y certificaciones, solidez financiera, ubicación, propiedad, historial de incidentes.
4. **Contrato y requisitos**: cláusulas de seguridad, derecho a auditar, plazo de notificación de brechas, controles sobre subcontratistas, ubicación de los datos, devolución y borrado de los datos, niveles de servicio, responsabilidad.
5. **Seguimiento continuo**: evaluaciones periódicas, revisión del rendimiento, seguimiento de amenazas y vulnerabilidades, control de noticias y de sanciones.
6. **Gestión de incidentes y de salida**: cómo responder a los incidentes de un proveedor y cómo salir sin perder datos ni capacidad.

### Herramientas de evaluación de terceros

| Herramienta | Uso |
|---|---|
| Cuestionario de seguridad | Recoge las respuestas del proveedor sobre sus controles |
| Informe independiente, como un informe SOC 2 o un certificado ISO/IEC 27001 | Garantía de terceros; comprueba el alcance y las fechas |
| Auditoría presencial o remota | Verificación directa para proveedores críticos |
| Servicios de monitorización continua o de calificación | Señales externas sobre la exposición |
| Resultados de pruebas de penetración | Evidencia de defensas probadas |
| Lista de materiales de software (SBOM) | Lista legible por máquina de los componentes de software; ayuda a encontrar los productos afectados |

Una SBOM es como la lista de ingredientes de un software. CISA promueve su adopción para que, cuando aparezca un fallo en un componente, los clientes puedan saber rápidamente si están afectados.

### Garantía de hardware y de componentes

Compre a través de canales autorizados, revise los embalajes y los números de serie, compruebe la integridad del firmware con los hashes del fabricante, use las funciones de arranque seguro y mantenga una lista de fuentes de confianza. Considere el coste y el riesgo de las piezas del mercado gris. En sistemas muy sensibles, la adquisición puede incluir inspección o programas de fundiciones de confianza.

### Cadena de suministro del software

Los controles incluyen verificar las firmas de los paquetes y de las actualizaciones, fijar las versiones de las dependencias, analizar las dependencias en busca de vulnerabilidades conocidas, usar repositorios privados espejo, proteger los sistemas de compilación y exigir SBOM a los proveedores. Importan las prácticas de desarrollo seguro de los proveedores, y también las certificaciones que las acrediten.

### Palancas contractuales

Los contratos son la principal forma de convertir las expectativas en obligaciones. Cláusulas típicas: requisitos de seguridad, derechos de auditoría y de acceso a evidencias, notificación de incidentes en un plazo establecido, límites a la subcontratación, tratamiento y borrado de datos, compromisos de continuidad del negocio, depósito del código fuente de software crítico, asistencia en la salida y consecuencias por incumplimiento.

### Resiliencia y riesgo de concentración

Depender de un único proveedor para una función crítica crea un riesgo de concentración. Las opciones incluyen tener dos proveedores, planes de salida probados, acuerdos de depósito y mantener una copia de trabajo de los datos bajo su control.

### Términos relacionados

- **Gestión del riesgo de terceros (TPRM)** es la parte de la SCRM centrada en el proveedor.
- **Acuerdo de nivel de servicio (SLA)** fija objetivos de servicio medibles.
- **Memorando de entendimiento y acuerdo de seguridad de interconexión** recogen las condiciones entre organizaciones que conectan sus sistemas.
- **Derecho de auditoría** permite inspeccionar a un proveedor.

## Cómo funciona en la práctica

### Clasificar a los proveedores por niveles

No todos los proveedores necesitan el mismo escrutinio. Un modelo simple de niveles ahorra esfuerzo.

| Nivel | Ejemplo | Criterios | Diligencia debida |
|---|---|---|---|
| 1 Crítico | Fabricante de bombas de infusión, proveedor de facturación en la nube | Afecta a datos o a la seguridad de los pacientes, difícil de sustituir | Evaluación completa, presencial o con evidencias detalladas, anexo de seguridad en el contrato, revisión anual, SBOM |
| 2 Importante | Proveedor de nóminas | Maneja datos sensibles del personal | Cuestionario e informe independiente, revisión anual |
| 3 Estándar | Material de oficina | Sin acceso a datos ni a sistemas | Comprobaciones básicas |

### Una comprobación previa a la contratación para el fabricante de bombas

```
1. Solicitar: SBOM en un formato estándar, certificación de desarrollo seguro,
   política de gestión de vulnerabilidades, compromisos de plazos de parches
2. Verificar: el alcance del informe de evaluación independiente cubre la línea
   de productos de bombas
3. Contrato: notificar al hospital en un plazo de 72 horas cualquier vulnerabilidad
   que afecte a los dispositivos entregados; suministrar parches en un plazo
   establecido; permitir pruebas de seguridad en un laboratorio; transferir el
   soporte si el proveedor abandona el mercado
4. Operaciones: registrar cada dispositivo, su versión de firmware y su SBOM en el
   sistema de activos, para poder cruzar un nuevo aviso en cuestión de horas
5. Salida: traspaso documentado de los datos del servicio y plan de repuestos
```

### Respuesta al fallo del componente

Con una SBOM en el sistema de activos, el equipo busca el componente vulnerable, lista los modelos de bomba afectados, aplica controles compensatorios como el aislamiento de red, pide al fabricante una fecha para el parche y programa las actualizaciones en una ventana clínicamente segura. Sin una SBOM, seguirían haciendo preguntas.

### Seguimiento del cambio de subcontratista

El aviso del proveedor de nube activa una revisión: nueva ubicación y nueva legislación, flujos de datos, certificación del nuevo subcontratista, derechos contractuales para oponerse. La decisión queda documentada. Si el riesgo no es aceptable, se usa la cláusula de salida del contrato.

:::predict Evidencia: un fabricante de bombas de infusión no puede identificar qué dispositivos entregados contienen un componente de firmware de terceros sobre el que acaba de emitirse un aviso, y el contrato del hospital no concede el derecho a solicitar detalles de los componentes. ¿Qué deben exigir Compras y Seguridad para la próxima renovación?
El hospital debe clasificar al fabricante como crítico, exigir un inventario de componentes utilizable, como una SBOM, e incluir en el contrato condiciones de notificación de vulnerabilidades, compromisos de respuesta, pruebas y soporte durante la salida. Operaciones debe registrar cada dispositivo y su versión de firmware para poder relacionar un aviso con el equipo instalado. Hasta conocer las unidades afectadas, el equipo debe pedir al proveedor una evaluación delimitada y aplicar, cuando sea necesario, medidas compensatorias aprobadas clínicamente. Un certificado por sí solo no permite determinar si ese producto y esa versión contienen el componente. La renovación debe dar al hospital un método repetible para obtener esa respuesta y coordinar actualizaciones seguras sin interrumpir la atención a pacientes.
:::

:::warning Errores comunes
- **Evaluar solo en el momento de la compra.** Los proveedores cambian con el tiempo. Hay que vigilarlos y volver a evaluarlos.
- **Aceptar un certificado sin comprobar su alcance.** Un informe de auditoría puede excluir el servicio que usted usa.
- **Ignorar a las cuartas partes.** Los subcontratistas también pueden tener sus datos.
- **No tener plan de salida.** Depender de alguien sin una vía de escape le da al proveedor todo el poder de negociación.
- **Cuestionarios sin seguimiento.** Las respuestas necesitan revisión y evidencias en los proveedores críticos.
- **Olvidar el código abierto.** Los componentes gratuitos también forman parte de la cadena de suministro.
:::

:::exam-lens Enfoque del examen
- Identifique los riesgos de la cadena de suministro en hardware, software y servicios, y seleccione los controles adecuados.
- Conoce la finalidad de las SBOM, del derecho de auditoría, de los SLA y de los informes de garantía independientes.
- Elija una diligencia debida proporcional a la criticidad del proveedor.
- Incluya las condiciones de seguridad en los contratos y planifique el seguimiento y la salida.
- Reconoce que sigue siendo responsable de los datos aunque los trate un proveedor.
:::

## Resumen

- La SCRM abarca a los proveedores de hardware, de software y de servicios, y a sus subcontratistas.
- Clasifique a los proveedores por criticidad y ajuste el escrutinio al riesgo.
- Use la diligencia debida, las cláusulas contractuales, el seguimiento y la planificación de la salida durante toda la relación.
- Las SBOM y las actualizaciones verificadas reducen la exposición de la cadena de suministro del software.
- Los informes independientes solo ayudan si su alcance coincide con su uso.
- Planifique el riesgo de concentración con salidas y alternativas probadas.
