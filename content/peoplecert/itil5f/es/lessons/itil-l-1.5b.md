---
id: itil-l-1.5b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.5]
lang: es
title: "Clientes, usuarios, patrocinadores y socios"
summary: "Distinga cliente, usuario, patrocinador y socio en las decisiones de relaciones de servicio."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["Who is ITIL (Version 5) aimed at overall", "continual improvement"]
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Disputa sobre computación de investigación universitaria
Una universidad opera un servicio de computación de alto rendimiento utilizado a diario por investigadores de doctorado, financiado con presupuestos de facultad, patrocinado por el Vicerrectorado Adjunto y co-operado con un socio externo de nube. Para recortar el gasto trimestral, la dirección reduce las cuotas de almacenamiento de un día para otro. El patrocinador aplaude el ahorro presupuestario, los doctorandos pierden simulaciones activas y compran almacenamiento personal en la nube sin autorización, y el socio externo señala el incumplimiento de una cláusula de compromiso mínimo. Separar las voces de **cliente**, **usuario**, **patrocinador** y **socio** resulta esencial antes de tomar cualquier decisión de compromiso.
:::

## Dividir el lado del consumidor: Cliente, Usuario y Patrocinador

«Consumidor del servicio» es un término paraguas que abarca tres roles diferenciados cuyas prioridades a menudo chocan en organizaciones grandes:

| Rol consumidor | Ejemplo universitario | Enfoque principal | Autoridad típica de decisión |
|---|---|---|---|
| **Usuario (User)** | Investigadores de doctorado ejecutando simulaciones | Realización de tareas diarias, velocidad, fiabilidad y claridad | Usa el servicio, informa experiencia y adopta o crea soluciones alternativas |
| **Cliente (Customer)** | Responsables de presupuesto de facultad que definen requisitos | Requisitos del servicio y resultados frente al gasto total | Define requisitos, selecciona ofertas y aprueba financiación departamental |
| **Patrocinador (Sponsor)** | Vicerrectorado Adjunto impulsando TI de investigación | Alineación estratégica, riesgo institucional y retorno de inversión | Autoriza el presupuesto global e impulsa el compromiso organizativo |

Observe cómo **la influencia de compra difiere de la experiencia de uso**. Un recorte de cuota que complace al **patrocinador** en una diapositiva financiera puede destruir igualmente los resultados diarios del **usuario**, provocando gasto en TI en la sombra que borra el ahorro aparente. Cuando los doctorandos pierden simulaciones activas de la noche a la mañana, no aceptan pasivamente una investigación más lenta: pasan tarjetas de laboratorio para contratar cubos externos no autorizados, generando exposición de seguridad y gobernanza de datos además de costes duplicados. Una gobernanza eficaz expone ambas visiones abiertamente para que el **propietario del servicio** responsable diseñe mitigaciones para el usuario (niveles de archivo, ventanas de gracia para finalizar trabajos y aviso de migración a 30 días) antes de aplicar cambios presupuestarios.

En la práctica, separar estas tres voces del consumidor evita tres fallos frecuentes de decisión:
- **Recortes de coste sin protección del flujo de trabajo**: Los patrocinadores aprueban una reducción porcentual mientras nadie diseña cómo migrar con seguridad trabajos en curso.
- **Sobredimensionamiento funcional sin precio**: Los usuarios piden rendimiento premium sin alineación presupuestaria del cliente, dejando a los departamentos incapaces de sostener la operación.
- **Falta de comunicación de transición**: Los clientes firman cambios de política con TI, mientras que los usuarios diarios se enteran del cambio cuando se rompe un flujo en vivo.

## Suministradores frente a Socios en el lado externo

No toda organización externa opera bajo el mismo modelo de gobernanza:

- **Suministrador (Supplier)**: entrega bienes o servicios claramente acotados frente a un contrato formal con especificaciones, entregables y penalizaciones de nivel de servicio definidas (por ejemplo, suministro estándar de portátiles o circuitos de red normalizados). Los cambios se gobiernan principalmente mediante notas de cambio contractual y créditos de SLA.
- **Socio (Partner)**: colabora estrechamente con la organización hacia un **resultado de negocio compartido**, implicando normalmente planificación conjunta, transparencia compartida de hoja de ruta y cláusulas de riesgo o gobernanza compartida (por ejemplo, un socio estratégico de nube científica que codiseña la arquitectura del clúster, capacidad de ráfaga y controles de residencia de datos).

Tratar a un **socio** estratégico como a un suministrador puramente transaccional desperdicia la resolución conjunta de problemas y arriesga incumplir cláusulas de preaviso o compromiso mínimo. A la inversa, tratar a un **suministrador** acotado como a un socio sin límites crea expectativas informales que nadie financió en el contrato. Antes de anunciar cualquier cambio de cuota, nivel o arquitectura, el propietario del servicio revisa los plazos de preaviso contractual y deberes conjuntos de gobernanza con Compras y el responsable de cuenta del socio.

## Variación del peso de los roles a lo largo del ciclo de vida del servicio

Las mismas personas ocupan estos roles todo el año, pero su peso operativo cambia según la fase del ciclo de vida:

1. **Fase de estrategia e inversión**: Los roles de **Patrocinador** y **Cliente** dominan las decisiones sobre financiación, prioridades y criterios de aceptación.
2. **Fase de diseño y transición**: **Cliente**, **representantes de Usuarios** y **Socios** dan forma a flujos de trabajo, cláusulas de preaviso y comprobaciones de preparación.
3. **Operación en vivo y mejora**: Los **Usuarios** aportan la evidencia diaria más elocuente mediante adopción, patrones de defectos y soluciones alternativas, mientras **Cliente** y **Patrocinador** evalúan si el valor continuo justifica mantener el gasto.

```text
Registro de compensaciones entre partes interesadas (cambio de cuota de almacenamiento de investigación):
- Usuarios (investigadores doctorales): se interrumpen ejecuciones activas -> se requiere una ruta de migración al archivo de 30 días
- Cliente (facultades): necesita niveles previsibles de refacturación del almacenamiento por laboratorio
- Patrocinador (vicerrector adjunto): exige una reducción trimestral del 12% en los costes de almacenamiento
- Socio (proveedor cloud): la cláusula de compromiso mínimo exige un aviso de 45 días antes de bajar de nivel
- Responsable accountable: el responsable del servicio de investigación coordina el despliegue por fases sin pérdida de trabajos
```

### Resolver la disyuntiva universitaria de almacenamiento sin dañar investigación ni contratos

Utilizando el registro de compensaciones anterior, el Propietario del Servicio de Investigación secuencia el cambio de cuota en cuatro pasos concretos en lugar de ejecutar un recorte nocturno:
1. **Verificar primero las cláusulas contractuales del socio**: Confirme el preaviso de 45 días en la cláusula de compromiso mínimo en la nube para que la universidad no active una penalización evitable que anule el ahorro objetivo del 12 %.
2. **Proteger las cargas activas de usuario**: Introduzca un nivel de archivo frío y dé a los doctorandos una ventana de migración de 30 días con reglas automáticas de protección de trabajos para que las simulaciones en curso terminen sin cortes.
3. **Alinear reglas de cargo a clientes**: Acuerde tramos predecibles de cuota por laboratorio con los responsables presupuestarios de facultad para que los grupos con mayor uso paguen el crecimiento de forma justa sin sorprender a laboratorios pequeños.
4. **Verificar reducción de TI en la sombra**: Supervise gastos externos no autorizados en nube y tickets de soporte durante los dos trimestres siguientes para demostrar que el ahorro se mantuvo sin perjudicar la producción científica.

### Por qué la confusión de roles escala conflictos presupuestarios y con proveedores

Cuando un único directivo actúa desde el rol de Patrocinador sin revisar impactos sobre Cliente y Usuario, los objetivos de coste se vuelven directrices frágiles. En el caso universitario, el Vicerrectorado Adjunto ve un ahorro del 12 % en una diapositiva trimestral, mientras los Clientes de facultad ven retrasarse plazos de becas y los Usuarios de doctorado eluden por completo la gobernanza del campus. Entretanto, el Socio en la nube invoca el preaviso de 45 días sobre compromisos mínimos, convirtiendo un recorte nocturno descoordinado en una disputa contractual. Registrar las cuatro perspectivas en un documento compartido de compromisos antes de ejecutar cambios de cuota o nivel mantiene sincronizados la disciplina financiera, la continuidad investigadora y los deberes con el socio bajo el Propietario del servicio.

### Diferenciar opciones similares del examen en itil-1.5b

Cuando los escenarios evalúan roles de partes interesadas en cadenas complejas de financiación y entrega, aplique tres comprobaciones rápidas:
- Separe **Usuario** (realiza tareas diarias), **Cliente** (define requisitos y paga desde presupuesto departamental) y **Patrocinador** (autoriza la inversión global y dirección estratégica).
- Separe **Suministrador** (entregables acotados por contrato) de **Socio** (planificación compartida, riesgo compartido y responsabilidad conjunta de resultado).
- Rechace respuestas donde la firma presupuestaria de un Cliente o Patrocinador baste por sí sola sin comprobar el impacto en tareas del Usuario ni las cláusulas de preaviso del Socio bajo el Propietario responsable.

:::predict Anticipe antes de comprobar: un responsable presupuestario de facultad (**cliente**) aprueba eliminar el soporte nocturno por chat en vivo para ahorrar dinero, sin consultar a los investigadores de doctorado (**usuarios**) que ejecutan trabajos nocturnos en el clúster. Dos meses después, los investigadores comienzan a comprar créditos externos de cálculo con tarjetas del laboratorio. ¿Qué error de gobernanza ocurrió?
**La autoridad de compra prevaleció sobre la experiencia del usuario sin un plan explícito de compromiso o mitigación.** El cliente ostenta autoridad presupuestaria, pero ignorar la realidad de las tareas del usuario impulsa soluciones alternativas en la sombra que debilitan tanto el control de costes como la gobernanza.
:::

:::warning Trampas al mezclar roles en decisiones de gobernanza
- **Dejar que quien paga hable por los usuarios diarios**: la aprobación ejecutiva o presupuestaria nunca demuestra que las tareas reales de usuario sigan funcionando.
- **Permitir que los usuarios comprometan presupuestos por su cuenta**: la frustración del usuario es evidencia vital, pero las decisiones de financiación pertenecen a los roles de cliente y patrocinador.
- **Ignorar cláusulas vinculantes del socio**: las alianzas colaborativas siguen incluyendo reglas contractuales de preaviso, capacidad y consentimiento que deben verificarse antes de anunciar fechas.
- **Fundir Patrocinador y Propietario del servicio**: el patrocinador impulsa la financiación; el propietario del servicio gestiona el riesgo operativo y las compensaciones equilibradas.
:::

:::exam-lens Puntos de control de partes interesadas del objetivo itil-1.5 de ITIL Foundation (Version 5)
- Distinga **Usuario** (consume a diario), **Cliente** (define requisitos y paga) y **Patrocinador** (autoriza presupuesto e impulsa inversión estratégica).
- Separe **Suministrador** (entregables definidos por contrato) de **Socio** (planificación conjunta colaborativa y responsabilidad compartida de resultado).
- Cuando metas de ahorro del patrocinador choquen con la experiencia de usuario, elija la respuesta que expone ambos conjuntos de evidencias, verifica cláusulas de socios y sitúa el compromiso y mitigación bajo el propietario responsable.
:::
