---
id: cissp-l-3.3
exam: isc2-cissp
lang: es
title: "Seleccionar controles según los requisitos de seguridad de los sistemas"
summary: "De los requisitos a los controles: líneas base, criterios de evaluación, certificación y autorización."
---

## Escenario

Un grupo hospitalario va a comprar una nueva plataforma de historiales de pacientes y un conjunto de pasarelas para dispositivos médicos. El equipo de compras tiene dos propuestas. Un proveedor ofrece un producto con un certificado de una evaluación independiente. El otro dice que su producto es de "calidad bancaria" y cita pruebas internas. El hospital debe cumplir la ley de privacidad sanitaria, y su evaluación de riesgos fija un impacto alto para la confidencialidad y la disponibilidad. La arquitecta de seguridad debe seleccionar los controles según los requisitos del sistema, decidir cuánta garantía se necesita y saber cómo se relaciona la aprobación interna para operar (autorización) con la evaluación externa del producto.

## Lo que necesita saber
### De los requisitos a los controles

La selección de controles sigue una secuencia repetible.

1. **Categorizar** el sistema según su impacto en la confidencialidad, la integridad y la disponibilidad.
2. **Seleccionar una línea base** de controles adecuada a la categoría, a partir de un catálogo.
3. **Adaptar** la línea base al entorno, con razones documentadas.
4. **Implementar** los controles, en el propio sistema o heredados de una plataforma.
5. **Evaluar** si funcionan como se pretende.
6. **Autorizar** la operación según el riesgo residual.
7. **Monitorizar** de forma continua.

Este es el flujo del Marco de Gestión de Riesgos del NIST (SP 800-37), con el catálogo de controles SP 800-53 y los procedimientos de evaluación SP 800-53A. La ISO/IEC 27001 tiene su propio ciclo, con los controles del Anexo A y una declaración de aplicabilidad.

### Familias de controles

La SP 800-53 agrupa los controles en familias como control de acceso, auditoría y rendición de cuentas, gestión de configuración, planificación de contingencias, identificación y autenticación, respuesta a incidentes, mantenimiento, protección de soportes, protección física, evaluación de riesgos, protección de sistemas y comunicaciones, integridad del sistema y gestión de riesgos de la cadena de suministro. Las líneas base (baja, moderada, alta) agrupan los controles según el impacto.

### Tipos de controles y su combinación

Seleccione una combinación. Los controles preventivos evitan los eventos, los detectivos los encuentran, los correctivos los corrigen y los de recuperación restauran el servicio. Los controles administrativos, técnicos y físicos se complementan. Los controles compensatorios cubren huecos. Los controles comunes que proporciona la organización (como un directorio central) los heredan muchos sistemas, lo que reduce el coste y las incoherencias.

### Coste y beneficio

Seleccione controles cuyo coste esté justificado por la reducción del riesgo. Considere los costes de adquisición y de operación, la plantilla, el efecto sobre el rendimiento y la carga para los usuarios. Use la evaluación de riesgos para defender la elección.

### Garantía y evaluación

La garantía es la confianza en que los controles funcionan. Puede proceder del diseño, de las pruebas, de una revisión independiente y de evidencias operativas. Los esquemas de evaluación de productos ofrecen garantía de terceros.

| Esquema | Notas |
|---|---|
| TCSEC (Orange Book) | Criterios de evaluación estadounidenses antiguos, con divisiones D, C, B, A, centrados en la confidencialidad |
| ITSEC | Criterios europeos que separaban la funcionalidad y la garantía |
| Common Criteria (ISO/IEC 15408) | Estándar internacional. Los productos se evalúan frente a un perfil de protección (PP) o a un objetivo de seguridad (ST). Los resultados usan niveles de garantía de evaluación EAL1 a EAL7 |

Un EAL expresa la profundidad del rigor de la evaluación, no lo fuerte que es el producto. Un EAL más alto significa pruebas y documentación más rigurosas. Un producto con un EAL más bajo puede seguir siendo adecuado para un uso de menor riesgo. El objetivo de evaluación (TOE) es el producto o componente que se revisa. Un perfil de protección enuncia los requisitos de una clase de productos, y un objetivo de seguridad es la afirmación concreta del proveedor.

### Certificación y acreditación, ahora autorización

Términos antiguos: la **certificación** es la evaluación técnica de un sistema frente a los requisitos, y la **acreditación** es la decisión formal de la dirección de aceptar el riesgo y permitir que opere. El NIST habla ahora de evaluación y de **autorización para operar (ATO)**, concedida por un responsable autorizador. Ambos conceptos aparecen en las preguntas del examen. Tenga en cuenta que la evaluación de productos (Common Criteria) es distinta de la autorización del sistema: un producto certificado aún debe configurarse y aprobarse dentro de su entorno.

### Otras fuentes de garantía

Informes SOC, certificación ISO/IEC 27001 del proveedor, validación FIPS 140 de los módulos criptográficos, pruebas de penetración y revisiones de código. Cada una tiene un alcance definido, y debe comprobar que cubre el producto que usa.

### Restricciones operativas

Los controles deben funcionar con el propósito del sistema. Los dispositivos médicos a menudo no admiten agentes ni parches frecuentes, así que la segmentación de red y la monitorización sustituyen a los controles en el equipo. Los sistemas heredados pueden necesitar controles compensatorios.

## Cómo funciona en la práctica

### Seleccionar controles para la plataforma de historiales

1. **Categorizar**: confidencialidad alta, integridad alta, disponibilidad alta, por tanto, global alto.
2. **Línea base**: seleccionar la línea base alta del catálogo elegido.
3. **Adaptar**: eliminar los controles que no se aplican (por ejemplo, los de sistemas clasificados), añadir requisitos específicos de privacidad sanitaria, como una auditoría detallada de cada consulta a un historial de paciente, y establecer la herencia del servicio de identidad del hospital y del centro de datos.
4. **Documentar** en un plan de seguridad del sistema.

Un extracto de la correspondencia de controles:

| Requisito | Familia de controles | Implementación | Proporcionado por |
|---|---|---|---|
| Solo el personal asistencial puede leer un historial | Control de acceso | Rol más comprobación de relación, acceso de emergencia (break-glass) con revisión | Aplicación y servicio de identidad del hospital |
| Cada acceso queda registrado | Auditoría y rendición de cuentas | Registro de auditoría inmutable, retención de 7 años | Aplicación, servicio central de registro |
| El servicio sobrevive a la pérdida de un centro | Planificación de contingencias | Activo-activo entre dos centros, RTO 1 h, RPO 5 min | Proveedor y centro de datos del hospital |
| Criptografía sólida | Protección de sistemas y comunicaciones | Módulos criptográficos validados, TLS | Proveedor |
| Parches aplicados en una ventana definida | Integridad del sistema | Ciclo mensual, vía de emergencia | Operaciones del hospital |

### Comparar los dos proveedores

El producto evaluado viene con un objetivo de seguridad que indica qué se probó. El equipo lee ese objetivo para comprobar que la configuración evaluada coincide con la que van a desplegar. La afirmación de "calidad bancaria" del otro proveedor no tiene evidencia independiente, así que el equipo solicita una evaluación de terceros y acceso para pruebas, y puntúa ambas propuestas con los mismos requisitos.

```
Proveedor A: Common Criteria EAL4 para la plataforma central, objetivo de seguridad
             que cubre los módulos de autenticación y de auditoría; el módulo de cifrado
             tiene validación FIPS; se aporta certificación de la cadena de suministro.
Proveedor B: Resumen de pruebas internas, sin documento de alcance, sin revisión de terceros.
Decisión:    Se prefiere A; confirmar que la configuración evaluada se puede desplegar;
             exigir a B evidencia independiente antes de reconsiderar.
```

### Autorización

Tras la implementación, un evaluador independiente prueba los controles, y un informe enumera los hallazgos. El responsable autorizador (un directivo sénior del negocio) revisa el riesgo residual y firma una ATO, con un plan de acción e hitos (POA&M) para corregir los puntos abiertos. La monitorización continua mantiene el panorama actualizado.

## Errores comunes

- **Elegir controles desde un catálogo de productos.** Empiece por los requisitos y el riesgo.
- **Leer un certificado de Common Criteria como una garantía de seguridad en su entorno.** Se aplica a una configuración y a un objetivo concretos.
- **Confundir EAL con fortaleza.** Mide el rigor de la evaluación.
- **Copiar una línea base sin adaptarla.** Paga por controles irrelevantes y pierde los específicos.
- **Saltarse la autorización.** Operar sin una decisión formal de riesgo deja sin un responsable que responda.
- **Ignorar los controles heredados.** La herencia ahorra esfuerzo, pero debe documentarse y verificarse.

## Enfoque del examen

- Siga la secuencia categorizar, seleccionar, adaptar, implementar, evaluar, autorizar, monitorizar.
- Explique los términos de Common Criteria: TOE, perfil de protección, objetivo de seguridad, EAL.
- Diferencie la certificación (evaluación técnica) de la acreditación o autorización (aceptación por la dirección).
- Seleccione controles según los niveles de impacto, el coste y beneficio y las restricciones operativas.
- Reconoce la validación FIPS 140 como garantía de un módulo criptográfico, no de un sistema.

## Resumen

- Seleccione controles a partir de los requisitos y del impacto, y luego adáptelos al contexto.
- Use catálogos como la SP 800-53 y la ISO/IEC 27002 para no partir de cero.
- Common Criteria ofrece garantía independiente de productos mediante niveles EAL, perfiles de protección y objetivos de seguridad.
- La certificación es una evaluación técnica. La acreditación o autorización es la aceptación del riesgo por la dirección.
- Los controles heredados y compensatorios reducen el coste y cubren restricciones.
- Conserve las evidencias y monitorice de forma continua tras la autorización.
