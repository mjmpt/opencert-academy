---
id: itil-l-1.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.3]
lang: es
title: "Ofertas de servicio e interacciones de servicio"
summary: "Explique las ofertas de servicio y las interacciones que conectan al proveedor, al consumidor y a los socios."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["Who is ITIL (Version 5) aimed at overall", "continual improvement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escalado de operaciones del lugar de trabajo
Los gerentes de oficinas regionales escalan un problema recurrente durante la semana de nóminas: el personal no logra iniciar sesión en las impresoras compartidas, los tickets rebotan entre Instalaciones, Identidad TI y un proveedor externo de impresión, y el proveedor insiste en que su contrato cubre únicamente reparación de hardware. Cada grupo afirma haber completado su propia cola, pero el personal regional sigue sin poder imprimir los paquetes de nómina a tiempo. Su tarea es definir una **oferta de servicio** clara con límites explícitos y corregir las **interacciones de servicio** rotas entre equipos.
:::

## Empaquetar una oferta de servicio en torno a resultados del consumidor

Una **oferta de servicio** es una descripción formal de uno o más servicios empaquetados para atender las necesidades de un grupo específico de consumidores. Una oferta bien redactada elimina discusiones de alcance antes de que surja una caída estableciendo explícitamente cinco elementos:

1. **Grupo consumidor objetivo**: quién tiene derecho a utilizar la oferta (personal de oficinas regionales).
2. **Resultado previsto**: qué logra el consumidor (inicio de sesión e impresión fiables durante la semana pico de nóminas).
3. **Capacidades incluidas**: bienes, acceso a recursos y acciones de servicio agrupados (resolución de identidad, acceso a colas de impresión y reparación gestionada de impresoras).
4. **Exclusiones explícitas**: qué NO está incluido (por ejemplo, soporte de impresoras personales domésticas).
5. **Condiciones de uso**: requisitos previos y rutas de escalado acordadas.

Diseñe el empaquetado según la **integridad del resultado para el consumidor**, no según cómo resulten organizados los departamentos internos de TI. Cuando una oferta carece de exclusiones, toda petición imprevista genera reproches; cuando una oferta divide pasos estrechamente acoplados entre silos descoordinados, los consumidores terminan ensamblando el servicio por su cuenta.

Observe cómo cada uno de los cinco elementos evita un fallo operativo concreto en semana de nóminas:
- Nombrar el **grupo consumidor objetivo** impide que solicitudes sin derecho consuman capacidad durante la semana pico sin ocultar oficinas legítimas.
- Definir el **resultado previsto** obliga a Identidad, Instalaciones y el proveedor de impresión a optimizar la impresión puntual de nóminas en lugar de cerrar tareas aisladas de cola.
- Agrupar las **capacidades incluidas** en una oferta asegura que el personal envíe una sola solicitud en lugar de adivinar si un fallo del lector de tarjeta pertenece a Identidad TI o a Instalaciones.
- Publicar **exclusiones explícitas** (como impresoras domésticas o periféricos USB no estándar) da al centro de servicio autoridad clara para rechazar con cortesía tickets fuera de alcance en minutos.
- Especificar **condiciones de uso** (credenciales de directorio válidas, hardware aprobado en oficina regional y tiempos de escalado durante la semana de nóminas) aclara qué debe aportar el consumidor para que el proveedor entregue con fluidez.

## Trazar interacciones de servicio y traspasos con responsable

El valor no nace de una entrada estática del catálogo; se materializa mediante **interacciones de servicio** (solicitudes, reportes de incidentes, cambios, orientación y uso diario) que conectan al consumidor, al proveedor y a los suministradores de apoyo. Los tickets rebotan cuando cada equipo optimiza su propia bandeja mientras nadie responde por la ruta de traspaso.

En el escalado de la oficina regional, tres defectos de interacción provocaron el retraso de 48 horas aunque cada equipo cumplió su meta interna:
1. **Entrada no estructurada**: El personal regional llamó directamente a Instalaciones por el hardware mientras enviaba correos a Identidad TI por errores de sesión, dividiendo un único incidente en dos tickets desconectados.
2. **Pérdida de evidencias en el traspaso**: Cuando Instalaciones reenvió un ticket al proveedor de impresión, faltaban el identificador de activo de la impresora y los códigos de error del lector, por lo que el proveedor rechazó el despacho.
3. **Ausencia de temporizador de extremo a extremo**: El proveedor medía su SLA de reparación de 4 horas desde la aceptación válida del despacho, mientras nadie medía el tiempo total de espera del consumidor desde que se detuvo la impresión de nóminas.

Corregir las interacciones exige asignar **una persona propietaria responsable del traspaso** (aquí, el centro de servicio) para sostener la relación con el consumidor desde la entrada hasta la verificación, definir las evidencias mínimas estándar antes de reenviar un ticket y medir el tiempo total de restauración frente al plazo de nóminas del consumidor.

```oca-walkthrough
{
  "id": "itil-l-1-3-interactions",
  "mode": "flow",
  "platform": "ITIL (Version 5) Service Interactions",
  "title": "Eliminar tickets rebotados con una ruta responsable de interacción de servicio",
  "caption": "El valor fluye cuando roles, evidencias de traspaso y un punto único de responsabilidad conectan al proveedor, equipos internos y suministradores contratados.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "user", "role": "Consumidor", "label": "Personal regional" },
    { "id": "desk", "role": "Propietario del traspaso", "label": "Centro de servicio" },
    { "id": "idteam", "role": "Proveedor interno", "label": "Equipo de Identidad" },
    { "id": "vendor", "role": "Suministrador", "label": "Proveedor de impresión" }
  ],
  "edges": [
    { "from": "user", "to": "desk", "label": "entrada única" },
    { "from": "desk", "to": "idteam", "label": "revisión de autenticación" },
    { "from": "idteam", "to": "vendor", "label": "despacho de equipo" }
  ],
  "steps": [
    {
      "label": "1. El consumidor entra por un límite de oferta único y claro",
      "note": "El personal regional reporta el fallo de acceso e impresión en nóminas a través de una sola oferta publicada en lugar de adivinar entre TI e Instalaciones.",
      "activeNodes": ["user", "desk"],
      "activeEdge": "user->desk",
      "states": { "user": "Nóminas bloqueadas", "desk": "Asume ruta de usuario" },
      "badge": "El centro de servicio conserva la responsabilidad de extremo a extremo"
    },
    {
      "label": "2. Evidencia estructurada viaja en el traspaso interno",
      "note": "El centro de servicio captura una sola vez el ID de usuario, ID de impresora y código de error, y lo enruta a Identidad con temporizador de escalado definido.",
      "activeNodes": ["desk", "idteam"],
      "activeEdge": "desk->idteam",
      "states": { "idteam": "Verifica tarjeta y SSO" },
      "badge": "Evidencias claras evitan repetir preguntas a usuarios frustrados"
    },
    {
      "label": "3. El suministrador contratado ejecuta la reparación acotada",
      "note": "Una vez confirmadas las credenciales por Identidad, la avería física se despacha bajo contrato mientras el centro de servicio mide el tiempo total hasta la restauración.",
      "activeNodes": ["idteam", "vendor"],
      "activeEdge": "idteam->vendor",
      "states": { "vendor": "Repara hardware" },
      "badge": "El contrato de hardware respalda la oferta; el proveedor responde por el resultado"
    }
  ]
}
```

## Proveedor y consumidor son roles de interacción, no casillas del organigrama

Un mismo equipo interno actúa habitualmente como **proveedor** en una interacción y como **consumidor** en otra:

| Contexto de interacción | Rol de TI del lugar de trabajo | Rol del equipo de Identidad | Rol del proveedor externo de impresión |
|---|---|---|---|
| **Entregar impresión en oficina regional** | **Proveedor** (responde por el resultado ensamblado) | Proveedor interno de apoyo | **Suministrador** (entrega reparación contratada de hardware) |
| **Consumir tokens de directorio SSO** | **Consumidor** | **Proveedor** | No interviene |
| **Aprovisionar tarjetas para técnicos externos** | **Proveedor** (concede acceso temporal) | Autorizador de acceso | **Consumidor** (consume acceso por credencial) |

Fijar los roles por interacción aclara la responsabilidad al instante: el suministrador aporta reparaciones de dispositivos según contrato, mientras que el proveedor interno del servicio sigue siendo responsable de ensamblar la experiencia completa del lugar de trabajo para la plantilla.

```text
Registro de la oferta publicada (acceso e impresión en oficinas regionales):
- Consumidores: empleados de oficinas regionales
- Resultado: el personal inicia sesión e imprime los paquetes de nómina sin demoras
- Incluye: diagnóstico de identidad, acceso a la cola de impresión y despacho de hardware del proveedor
- Excluye: impresoras personales domésticas (fuera del alcance)
- Responsable del traspaso: el Service Desk gestiona la comunicación integral con el usuario y los tiempos de escalamiento
```

### Verificar la oferta corregida durante la siguiente semana de nóminas

Antes de dar por resuelto el escalado de impresión regional, el propietario del servicio de TI comprueba cuatro señales operativas concretas durante la siguiente ventana mensual de nóminas:
1. **Cumplimiento de entrada única**: Confirme que el 100 % de los incidentes regionales de acceso e impresión entran por la única oferta publicada y no mediante buzones privados de equipo.
2. **Cero tickets rebotados**: Audite los traspasos entre Centro de servicio, Equipo de Identidad y proveedor externo para verificar que ID de usuario, ID de activo de impresora y códigos de error viajan completos en la primera transferencia.
3. **Tiempo de restauración de extremo a extremo**: Compare el reloj de reparación de 4 horas del proveedor frente al tiempo total transcurrido para el consumidor desde el envío del ticket hasta la impresión correcta de los paquetes de nómina.
4. **Claridad de exclusiones**: Compruebe que cualquier petición fuera de alcance (como impresoras domésticas) se cerró con cortesía citando la exclusión publicada en lugar de debatirse caso por caso.

Si los despachos del proveedor cumplen los términos del contrato mientras la espera total del consumidor sigue incumpliendo plazos de nómina, el propietario ajusta los temporizadores internos de traspaso con Identidad en lugar de culpar al suministrador.

### Diferenciar opciones similares del examen en itil-1.3

Las preguntas sobre ofertas e interacciones de servicio evalúan si usted confunde la **estructura organizativa interna** con los **roles orientados al consumidor**. Aplique tres reglas al comparar respuestas:
- Prefiera **ofertas de servicio empaquetadas orientadas a resultados completos** con exclusiones explícitas frente a catálogos organizados únicamente según nombres internos de equipos de TI.
- Sitúe la **responsabilidad del resultado de extremo a extremo para el consumidor** en el proveedor interno del servicio, incluso cuando un suministrador externo ejecute parte del trabajo técnico bajo contrato.
- Identifique **proveedor**, **consumidor** y **suministrador** de forma dinámica según la interacción descrita en el enunciado en vez de tratar el título de un departamento como fijo.

:::predict Anticipe antes de comprobar: un proveedor externo de impresoras cumple su SLA de reparación de hardware en 4 horas, pero el personal regional esperó 2 días porque el ticket rebotó entre TI e Instalaciones sin identificadores de impresora. ¿Quién responde por corregir la experiencia ensamblada del usuario?
**El proveedor interno del servicio (y su propietario de servicio designado).** El suministrador cumplió su entregable acotado de hardware, pero ensamblar capacidades, traspasos y resultados completos de extremo a extremo corresponde al proveedor del servicio de lugar de trabajo.
:::

:::warning Errores frecuentes en ofertas e interacciones de servicio
- **Publicar ofertas sin exclusiones explícitas**: los límites imprecisos convierten cada caso especial en una disputa territorial entre departamentos.
- **Diseñar departamentos sin traspasos**: equipos individualmente rápidos fallan al consumidor cuando los tickets rebotan y pierden contexto entre colas.
- **Confundir etiquetas del organigrama con roles de interacción**: un equipo puede proveer un servicio hacia arriba mientras consume servicios de red o identidad hacia abajo.
- **Dejar que un contrato estrecho de proveedor defina el resultado del consumidor**: las cláusulas de hardware no sustituyen la responsabilidad integral sobre el puesto de trabajo.
:::

:::exam-lens Puntos de control del objetivo itil-1.3 de ITIL Foundation (Version 5)
- Defina una **oferta de servicio** con consumidor objetivo claro, resultado, capacidades incluidas y **exclusiones explícitas**.
- Reconozca que **el valor se realiza mediante interacciones de servicio**; los tickets rebotados y la pérdida de contexto en traspasos son fallos de interacción que exigen un propietario responsable.
- Asigne **proveedor**, **consumidor** y **suministrador** como **roles dinámicos por interacción**, no como títulos permanentes de departamento.
:::
