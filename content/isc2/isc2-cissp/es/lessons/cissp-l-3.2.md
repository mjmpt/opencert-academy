---
id: cissp-l-3.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.2
lang: es
title: 'Modelos de seguridad: Bell-LaPadula, Biba, Clark-Wilson, Brewer-Nash y otros'
summary: Los modelos formales que sustentan las reglas de confidencialidad e integridad, explicados con palabras sencillas.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/reference_monitor
  title: Reference monitor (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - reference monitor
- url: https://csrc.nist.gov/glossary/term/trusted_computing_base
  title: Trusted computing base (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - trusted computing base
- url: https://csrc.nist.gov/glossary/term/security_label
  title: Security label (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - label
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
Un contratista de defensa construye un sistema de gestión documental para un programa con varios niveles de clasificación, y un banco construye una plataforma de negociación donde los asesores no deben ver a clientes en conflicto. En cada proyecto, alguien pide una razón formal de por qué las reglas de acceso son correctas, y no solo una lista de permisos. Un ingeniero junior propone "que el personal sénior pueda leerlo todo y escribir en cualquier sitio". La arquitecta explica que los modelos formales de seguridad existen para describir, con reglas precisas, qué flujos de información están permitidos, y que cada uno protege una propiedad distinta. La tarea es elegir el modelo que coincida con el requisito y saber qué regla frenaría la propuesta.
:::

## Lo que necesita saber
### Por qué modelos

Un modelo de seguridad es una descripción abstracta de reglas que, al aplicarse, garantizan una propiedad de seguridad declarada. Los modelos permiten a los diseñadores razonar sobre un sistema sin examinar cada línea de código, y respaldan la evaluación y la certificación. No son productos. Guían el diseño del control de acceso y del flujo de información.

### Componentes fundamentales

- **Sujeto**: una entidad activa, como un usuario o un proceso. **Objeto**: un recurso pasivo, como un archivo.
- **Monitor de referencia**: un concepto que media en cada acceso de los sujetos a los objetos. Debe ser a prueba de manipulaciones, siempre invocado y lo bastante pequeño para verificarlo.
- **Núcleo de seguridad (security kernel)**: el hardware, el firmware y el software que implementan el monitor de referencia.
- **Base de computación de confianza (TCB)**: todos los componentes responsables de aplicar la política de seguridad. Una TCB más pequeña es más fácil de garantizar.
- **Perímetro de seguridad**: el límite entre la TCB y el resto.
- **Modelo de máquina de estados**: el sistema está siempre en un estado seguro, y cada transición lo mantiene seguro. Muchos modelos se basan en esto.
- **Modelo de retícula (lattice)**: los niveles de seguridad forman un orden parcial, y la información solo fluye hacia arriba, como en las etiquetas de clasificación combinadas con compartimentos.

### Modelos de confidencialidad

**Bell-LaPadula (BLP)** protege la confidencialidad en un entorno de control de acceso obligatorio (MAC).

| Regla | Significado | Ayuda para recordar |
|---|---|---|
| Propiedad de seguridad simple | Un sujeto no puede leer un objeto de un nivel superior | No leer hacia arriba |
| Propiedad estrella (*) | Un sujeto no puede escribir en un nivel inferior | No escribir hacia abajo |
| Propiedad estrella fuerte | Un sujeto solo puede leer y escribir en su propio nivel | Mismo nivel para ambas |
| Propiedad de seguridad discrecional | El acceso también respeta una matriz de acceso | Necesidad de conocer |

BLP impide que un usuario con habilitación secreta copie contenido secreto a un archivo de nivel inferior. No dice nada sobre la integridad.

### Modelos de integridad

**Biba** invierte la dirección para proteger la integridad.

| Regla | Significado |
|---|---|
| Axioma de integridad simple | No leer hacia abajo: no lea datos menos fiables |
| Axioma de integridad estrella | No escribir hacia arriba: no contamines datos más fiables |
| Propiedad de invocación | Un sujeto no puede invocar a sujetos de mayor integridad |

**Clark-Wilson** se orienta a la integridad comercial. Use:

- **Elementos de datos restringidos (CDI)**: datos bajo control de integridad.
- **Elementos de datos no restringidos (UDI)**: entradas aún no validadas.
- **Procedimientos de transformación (TP)**: los únicos programas autorizados a cambiar los CDI.
- **Procedimientos de verificación de integridad (IVP)**: comprueban la coherencia de los CDI.
- **Triples de acceso**: usuario, TP y CDI, de modo que los usuarios solo llegan a los datos a través de programas aprobados.

Impone transacciones bien formadas y separación de funciones. En palabras sencillas: nadie edita los libros directamente, usan procedimientos aprobados, y personas distintas realizan partes de un proceso.

### Conflicto de intereses y otros modelos

| Modelo | Propósito | Idea |
|---|---|---|
| Brewer-Nash (muro chino) | Prevenir conflictos de intereses | El acceso depende de lo que el sujeto ya ha accedido: tocar los datos de un cliente bloquea el acceso a los de un competidor |
| Graham-Denning | Creación y eliminación seguras de sujetos y objetos | Ocho derechos primitivos para gestionarlos |
| Harrison-Ruzzo-Ullman (HRU) | Estudiar cómo cambian los derechos | Muestra que decidir la seguridad es difícil en general |
| Take-Grant | Transferencia de derechos mediante un grafo | Modela la toma y la concesión de derechos entre nodos |
| No interferencia | Las acciones de nivel alto no deben afectar a lo que ven los usuarios de nivel bajo | Impide, en principio, los canales encubiertos |
| Modelo de flujo de información | Controla los flujos mediante etiquetas | Base de BLP y de Biba |
| Matriz de acceso | Filas para sujetos, columnas para objetos, celdas con derechos | Se implementa como ACL (columnas) o listas de capacidades (filas) |
| Lipner | Combina BLP y Biba para necesidades comerciales | Niveles de integridad y de confidencialidad juntos |

### Modelos de control de acceso en la práctica

| Modelo | Quién decide | Se usa en |
|---|---|---|
| Discrecional (DAC) | El propietario del objeto | Sistemas operativos comunes y recursos compartidos de archivos |
| Obligatorio (MAC) | Política del sistema con etiquetas | Gobierno y sistemas de alta garantía |
| Basado en roles (RBAC) | Roles vinculados a funciones del puesto | Aplicaciones empresariales |
| Basado en atributos (ABAC) | Política sobre atributos del usuario, del recurso y del entorno | Nube, acceso detallado |
| Basado en reglas | Reglas fijas, por ejemplo, reglas de cortafuegos | Dispositivos de red |

### Conceptos de evaluación

Los sistemas que dicen aplicar un modelo pueden evaluarse. Los niveles de garantía describen cuánta confianza tiene en que el modelo está implementado correctamente. Se trata en la siguiente lección.

### Canales encubiertos

Un canal encubierto mueve información de una forma no prevista por el diseñador. Los canales de almacenamiento usan recursos compartidos, como los atributos de archivos. Los canales de temporización usan diferencias de tiempo medibles. Los modelos con no interferencia pretenden reducirlos.

## Cómo funciona en la práctica

### Elegir el modelo según la necesidad

| Requisito | Modelo | Motivo |
|---|---|---|
| Que los planes secretos no lleguen a usuarios con menor habilitación | Bell-LaPadula | Impide leer hacia arriba y escribir hacia abajo |
| Que datos de baja confianza no corrompan un sistema de control crítico | Biba | Impide escribir hacia arriba y leer hacia abajo |
| Que el personal del banco solo modifique los libros mediante transacciones aprobadas con funciones duales | Clark-Wilson | Transacciones bien formadas y separación de funciones |
| Que los consultores no asesoren a dos clientes competidores | Brewer-Nash | Reglas dinámicas de conflicto de intereses |
| Demostrar que un proceso de alta seguridad no puede filtrarse a uno de baja | No interferencia | Aislamiento del flujo de información |

### Probar la propuesta del ingeniero junior

"El personal sénior lo lee todo y escribe en cualquier sitio" rompe BLP dos veces. Un usuario con habilitación secreta que lee material de alto secreto es una violación de lectura hacia arriba si la persona no tiene la habilitación para ello. Un usuario que puede escribir en cualquier sitio puede copiar datos secretos a una carpeta pública, una violación de escritura hacia abajo. En términos de Biba, los derechos de escritura amplios pueden destruir datos de confianza. La solución es definir etiquetas y aplicar las reglas mediante la política del sistema, no mediante la confianza.

### Un pequeño ejemplo de BLP

```
Sujetos:   Alicia (Secreto), Beto (Confidencial)
Objetos:   plan.doc (Secreto), memo.txt (Confidencial), aviso.txt (Público)

Alicia lee plan.doc       permitido (mismo nivel)
Alicia lee memo.txt       permitido (lectura hacia abajo)
Alicia escribe aviso.txt  denegado (escritura hacia abajo, propiedad estrella)
Beto lee plan.doc         denegado (lectura hacia arriba, seguridad simple)
Beto escribe plan.doc     permitido en BLP básico (escritura hacia arriba), pero
                          puede restringirse por necesidades de integridad
```

La última línea muestra por qué los modelos de confidencialidad por sí solos no bastan para la integridad, y por qué los diseños combinan modelos.

### Recorrido por Brewer-Nash

Un asesor abre primero el Cliente A (un banco). El sistema registra que ha accedido al banco A. Una solicitud posterior para el Cliente B, competidor directo, se rechaza porque crearía un conflicto. Una solicitud para un minorista sin relación se permite.

:::predict Evidencia: Una persona encargada de registros puede ver archivos confidenciales fuera de su unidad asignada, mientras que un supervisor necesita acceso temporal a un caso. ¿Qué comprobaciones de política y aplicación de controles deben revisarse?
Quitar a la persona encargada el acceso que excede su unidad asignada y limitar el permiso temporal del supervisor al caso identificado, al propósito y al período autorizado. Verificar tanto las solicitudes permitidas como las denegadas, confirmar el vencimiento o la revocación e inspeccionar los permisos efectivos después del cambio. Un ticket por sí solo no demuestra que se haga cumplir el límite de autorización.
:::

### Ejemplo resuelto: Aplicar la decisión

Comenzar con la política de acceso de la organización y el modelo pertinente, y luego inspeccionar la decisión de autorización real. El acceso amplio de la persona encargada sugiere que los permisos quizá no reflejen las necesidades del puesto. La solicitud temporal del supervisor debe indicar un caso, un propósito, una duración y una aprobación responsable. Con el control de acceso basado en roles, el rol asignado debe conceder solo las tareas habituales. Una comprobación de atributos o relaciones puede limitar aún más un registro a la unidad del supervisor o al caso identificado. Un monitor de referencia debe mediar cada solicitud, usar atributos vigentes de identidad y recursos, y generar un evento de auditoría. La prueba debe abarcar casos permitidos y denegados: el supervisor puede abrir el caso aprobado durante el período autorizado, no puede abrir casos ajenos y pierde el permiso temporal al vencer el plazo. Un administrador de seguridad debe verificar el permiso efectivo después del cambio, en lugar de confiar solo en que un ticket indique que se completó. Si la aplicación almacena en caché los datos de autorización, probar cuánto tarda en surtir efecto una revocación. Registrar la solicitud, el aprobador, el alcance, la hora de inicio y fin, y el resultado de la revisión. Esto vincula la política, la implementación y la evidencia sin conceder una excepción permanente.

:::warning Errores comunes
- **Confundir las direcciones de BLP y de Biba.** BLP protege el secreto (no leer hacia arriba, no escribir hacia abajo). Biba protege la integridad (no leer hacia abajo, no escribir hacia arriba).
- **Pensar que los modelos son productos.** Son conjuntos de reglas que guían el diseño y la evaluación.
- **Usar DAC donde se exigen reglas obligatorias.** Los propietarios pueden compartir y filtrar datos.
- **Olvidar los canales encubiertos.** Los modelos formales no eliminan todos.
- **Suponer que un modelo lo cubre todo.** Los sistemas reales combinan varios.
- **Confundir el concepto de monitor de referencia con el núcleo de seguridad.** El núcleo implementa el monitor.
:::

:::exam-lens Enfoque del examen
- Enuncie las reglas de Bell-LaPadula, Biba y Clark-Wilson, y relacione cada una con su propiedad.
- Reconoce Brewer-Nash para el conflicto de intereses, y Graham-Denning o Take-Grant para la gestión de derechos.
- Describa el monitor de referencia, el núcleo de seguridad y la TCB.
- Distingue DAC, MAC, RBAC y ABAC.
- Identifique las violaciones de un modelo en un escenario corto.
:::

## Resumen

- Los modelos de seguridad expresan reglas que imponen confidencialidad, integridad o control de conflictos.
- BLP: no leer hacia arriba, no escribir hacia abajo. Biba: no leer hacia abajo, no escribir hacia arriba.
- Clark-Wilson impone transacciones bien formadas y separación de funciones mediante CDI, TP e IVP.
- Brewer-Nash gestiona los conflictos de intereses de forma dinámica.
- El monitor de referencia media en cada acceso, y la TCB aplica la política.
- Los sistemas reales combinan modelos y aún tienen que lidiar con los canales encubiertos.
