---
id: cissp-l-1.8
exam: isc2-cissp
lang: es
title: "Seguridad del personal: verificación, acuerdos, incorporación, traslados, baja y terceros"
summary: "Controles a lo largo del ciclo de vida del empleado, desde las verificaciones de antecedentes hasta la salida, además de los acuerdos con proveedores y contratistas."
---

## Escenario

Un banco contrata a un administrador de bases de datos a través de una agencia de empleo. En la segunda semana lo cambian a un proyecto que le da acceso a producción, y nadie comprueba si la verificación de la agencia coincide con el estándar del banco. Seis meses después lo pasan a otro equipo, pero conserva los privilegios del proyecto anterior. Un año más tarde, dimite en malos términos un viernes por la tarde y se le permite trabajar hasta el final del día mientras aún tiene derechos de administrador. El lunes por la mañana faltan unos registros de clientes. RR. HH., TI y seguridad creían que la entrega la gestionaba otro equipo. Se le pide al responsable de seguridad que diseñe controles que cubran toda la vida de la relación de una persona con la organización.

## Lo que necesita saber
### Las personas forman parte del entorno de control

Muchos incidentes graves implican a personal interno, ya sea por malicia, error o cuentas comprometidas. La seguridad del personal gestiona el riesgo que surge de contratar, asignar y dar de baja a las personas. Trabaja en colaboración con RR. HH. y con legal. Seguridad no realiza las verificaciones de antecedentes por sí misma, sino que define los requisitos y comprueba que se cumplen.

### Selección de candidatos y contratación

- **Verificaciones de antecedentes** adaptadas a la sensibilidad del puesto: identidad, historial laboral, formación, antecedentes penales cuando la ley lo permite, comprobaciones de crédito para puestos financieros y habilitaciones de seguridad para trabajos gubernamentales.
- Las leyes limitan qué se puede comprobar y cómo, así que trabaja con RR. HH. y legal. Las comprobaciones deben ser coherentes y estar documentadas.
- **Acuerdos** firmados al contratar: contrato de trabajo con obligaciones de seguridad, política de uso aceptable, acuerdo de confidencialidad (NDA), cesión de propiedad intelectual y, cuando proceda, cláusulas de no competencia.
- **Descripciones de puesto** que indiquen las responsabilidades de seguridad y la sensibilidad del puesto.

### Incorporación

El personal nuevo recibe un conjunto definido de accesos según su función, una sesión informativa de seguridad, la aceptación de las políticas y formación antes de tocar sistemas sensibles. Las cuentas se crean mediante un proceso controlado que sigue el principio de mínimo privilegio. Los periodos de prueba permiten revisar la conducta.

### Durante el empleo

- **Mínimo privilegio y necesidad de conocer** mantienen el acceso vinculado al puesto.
- **Separación de funciones** garantiza que ninguna persona pueda completar sola un proceso sensible, como crear y aprobar un pago.
- **Rotación de puestos y vacaciones obligatorias** sacan a la luz el fraude, porque otra persona ve el trabajo. También reducen la dependencia de una sola persona.
- **Doble control** exige que dos personas actúen juntas, por ejemplo, dos titulares de llave para una caja fuerte o una ceremonia de claves criptográficas.
- **Revisiones periódicas de acceso** comprueban que los permisos siguen correspondiendo a los puestos.
- **Monitorización** dentro de los límites legales y de la política, con avisos que el personal acepta.
- **Concienciación y responsabilidad** mediante formación y aplicación coherente de las consecuencias.

### Traslados

Cuando las personas cambian de puesto, sus antiguos privilegios deben eliminarse, no acumularse. La acumulación de privilegios (privilege creep) es el crecimiento lento de accesos a lo largo de distintos puestos. Un traslado activa una revisión. El nuevo acceso se solicita mediante la aprobación normal para el nuevo puesto.

### Baja

La baja puede ser voluntaria o no voluntaria. Los objetivos son proteger los activos, conservar las pruebas y tratar a las personas con respeto.

- Coordine con antelación a RR. HH., TI, seguridad y el responsable directo.
- Desactive las cuentas y revoque tokens, tarjetas y accesos remotos en el momento del aviso para las bajas de alto riesgo, o al final del último día para las normales.
- Recupere dispositivos, llaves y tarjetas, y bórrelos o vuelva a emitirlos.
- Recuerde a la persona sus obligaciones continuadas, como el NDA.
- Realice una entrevista de salida y revise la actividad reciente en busca de conductas de riesgo cuando la política lo permita.
- Actualice la propiedad de los datos, de los buzones compartidos y de las cuentas de servicio que la persona gestionaba.

### Terceros y contratistas

Los contratistas, consultores, personal de agencias y personal de proveedores requieren el mismo cuidado. Los contratos deben exigir verificaciones según su estándar, cláusulas de seguridad, límites a la subcontratación, devolución de activos y una fecha de fin. El acceso de terceros tiene tiempo limitado, se registra y se revisa, y cuentan con un patrocinador interno designado que responde por ellos.

### Cumplimiento y consecuencias

Las infracciones de la política llevan a un proceso definido de advertencias, suspensión o despido. Las sanciones deben ser coherentes en todos los niveles. Los canales de denuncia anónima y de alertadores ofrecen al personal una forma segura de informar de sus preocupaciones.

### Privacidad

Los datos del personal son en sí mismos sensibles. Limite quién ve los resultados de las verificaciones de antecedentes, guárdelos de forma segura y consérvelos solo el tiempo que permitan la ley y la política.

## Cómo funciona en la práctica

### Cerrar los huecos del proceso del banco

Dibuje el ciclo de vida y asigne un responsable a cada traspaso.

| Etapa | Control | Responsable | Evidencia |
|---|---|---|---|
| Antes de la contratación | Verificación según el estándar del banco, incluido el personal de agencias | RR. HH., responsable de proveedores | Certificado de verificación archivado |
| Incorporación | Solicitud de acceso según el puesto, NDA, formación | Responsable directo, TI | Ticket, documentos firmados |
| Traslado | Revisión de privilegios y eliminación del acceso anterior | Responsable directo, equipo de IAM | Registro de revisión de acceso |
| Durante el empleo | Revisión trimestral de accesos y dos semanas de vacaciones obligatorias para los puestos sensibles | Propietarios de los datos, RR. HH. | Visto bueno de la revisión, registros de vacaciones |
| Baja | Revocación en la misma hora para puestos de alto riesgo | RR. HH., equipo de IAM | Marca de tiempo del registro de revocación |
| Después de la salida | Devolución de activos, reenvío del buzón, revisión de pruebas | TI, seguridad | Lista de comprobación de activos |

### Lista de comprobación de baja para una persona de alto riesgo

```
T-1 día   RR. HH. y seguridad acuerdan el momento; el responsable informado en confidencia
T-0 09:00 Reunión celebrada; cuentas desactivadas durante la reunión
T-0 09:10 Revocar VPN, sesiones SSO y tokens de API; tarjeta desactivada
T-0 09:30 Acompañamiento para recoger objetos personales; se recogen portátil y teléfono
T-0 10:00 Se rotan las credenciales compartidas que la persona conocía
T+1 día   Buzón delegado al responsable; se revisan los registros de los últimos 30 días
T+7 días  Confirmación de que no queda acceso residual en ningún sistema
```

### Detectar la acumulación de privilegios

Una revisión de accesos exporta los permisos de cada usuario, los compara con la plantilla del puesto y marca los excesos. El DBA del escenario mostraría el antiguo rol del proyecto más el nuevo rol del equipo, y la revisión eliminaría el antiguo.

## Errores comunes

- **Tratar a los contratistas de forma diferente.** A menudo tienen acceso privilegiado con verificaciones más débiles.
- **Retrasar la retirada de cuentas en las bajas.** Unas horas de retraso pueden importar en una salida hostil.
- **Privilegios acumulados.** Los traslados sin limpieza crean cuentas potentes que nadie ha notado.
- **Verificar una sola vez y nunca más.** Los puestos sensibles pueden necesitar nuevas comprobaciones periódicas dentro de los límites legales.
- **Ignorar las cuentas compartidas y de servicio que conocía quien se va.** Rótelas.
- **Que seguridad actúe sola.** RR. HH. y legal deben participar en las verificaciones, las sanciones y la monitorización.

## Enfoque del examen

- Relacione los controles con las etapas del ciclo de vida: verificación, incorporación, traslado, baja.
- Explique la separación de funciones, el doble control, la rotación de puestos y las vacaciones obligatorias, y qué evita cada una.
- Elija la respuesta que retira el acceso con prontitud y coordine con RR. HH. en las bajas.
- Aplique las reglas de personal de terceros con patrocinadores, verificaciones y límites de tiempo.
- Reconoce los NDA, los acuerdos de uso aceptable y las sanciones como parte del conjunto de controles.

## Resumen

- La seguridad del personal cubre toda la relación: contratación, incorporación, traslado, salida y terceros.
- Las verificaciones y los acuerdos se adaptan al puesto y están limitados por la ley.
- La separación de funciones, la rotación y el doble control reducen el fraude y el error.
- Los traslados necesitan limpieza de privilegios para evitar la acumulación.
- Las bajas necesitan la retirada de acceso coordinada y puntual y la recuperación de activos.
- Los contratistas y el personal de proveedores están en el alcance y necesitan un patrocinador responsable.
