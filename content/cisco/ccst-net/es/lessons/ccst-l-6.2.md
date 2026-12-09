---
id: ccst-l-6.2
exam: ccst-net
lang: es
title: "Conceptos fundamentales de seguridad"
summary: "Describir CIA confidencialidad integridad disponibilidad, AAA, MFA, cifrado, certificados, complejidad de contraseñas, almacenes de identidad y amenazas comunes."
---

## Escenario

El personal hace clic en un enlace pulido de factura, un servidor rechaza un certificado válido y una cuenta bloqueada restablece la contraseña tres veces en una mañana. Los conceptos de seguridad se entrelazan en cada historia de usuario. Confidencialidad, integridad y disponibilidad nombran lo que significa protección. Autenticación, autorización y contabilidad nombran la maquinaria de acceso. El cifrado y los certificados transportan identidad y secreto por los cables. Phishing, malware, spam y denegación de servicio nombran las fuerzas opuestas. La fluidez de nivel inicial significa traducir con calma el pánico del usuario a esos términos y luego enrutar el incidente sin alterar la evidencia por descuido.

## Lo que necesita saber

### Objetivos CIA para cada decisión de control

La confidencialidad significa que solo las partes autorizadas pueden leer los datos. El cifrado, el control de acceso y la seguridad física sirven a la confidencialidad. La integridad significa que los datos y sistemas permanecen exactos y sin alteraciones salvo por cambios autorizados. Los resúmenes hash, las firmas, el control de cambios y las copias de seguridad sirven a la integridad. La disponibilidad significa que los usuarios autorizados pueden alcanzar los sistemas cuando los necesitan. La redundancia, la planificación de capacidad, las copias de seguridad y la resistencia ante denegación de servicio sirven a la disponibilidad. Los controles a menudo equilibran objetivos unos contra otros. Un bloqueo agresivo de cuentas protege la confidencialidad y la integridad mientras arriesga la disponibilidad durante ataques de contraseñas. Los reactivos del examen nombran el objetivo al que sirve principalmente un control descrito.

La autenticación responde quién es usted. La autorización responde qué puede hacer tras demostrar su identidad. La contabilidad registra qué se hizo para auditoría y facturación. La tríada AAA estructura los sistemas de identidad desde servidores de inicio de sesión hasta control de acceso a la red. Un inicio de sesión exitoso con acceso denegado a un archivo es un límite de autorización, no un fallo de autenticación. Los registros completan la tríada conservando evidencia para investigaciones. La falta de contabilidad convierte los incidentes en recuerdos sin respaldo.

En listas extendidas aparecen a veces objetivos adicionales, incluidos el no repudio mediante firmas y la auditabilidad mediante registros. El alcance de nivel inicial se centra en los tres de CIA y los tres de AAA. La redacción de los escenarios asigna controles a objetivos: la transferencia cifrada de archivos sirve a la confidencialidad en tránsito. Las firmas digitales sirven a la integridad y al no repudio. El balanceo de carga y las copias de seguridad sirven a la disponibilidad. Nombrar el objetivo evita respuestas vagas llenas de palabras de seguridad sin precisión.

### Maquinaria de identidad: contraseñas, MFA, almacenes y certificados

Las reglas de complejidad de contraseñas combinan longitud, unicidad y resistencia a las adivinaciones. La guía moderna favorece frases de contraseña largas, verificación frente a listas filtradas, limitación de tasa y controles de bloqueo o retardo por encima de la rotación ritual de símbolos que impulsa la reutilización. La autenticación multifactor añade una segunda clase de prueba más allá del conocimiento, como una aplicación autenticadora o token de hardware de posesión, un factor biométrico de inherencia o una señal de ubicación en diseños basados en riesgo. MFA frena el robo de contraseñas y la reutilización en phishing, aunque los proxies de phishing en tiempo real aún capturan sesiones y los flujos de inscripción necesitan protección.

Los almacenes de identidad guardan cuentas y atributos. Los almacenes locales viven en un dispositivo. Los servicios de directorio centralizan muchos sistemas con replicación y políticas de grupo. Los proveedores de identidad en la nube federan el inicio de sesión entre aplicaciones con protocolos de inicio de sesión único. Cada almacén rige el aprovisionamiento, la velocidad de desaprovisionamiento, la política de contraseñas y las rutas de recuperación. Las cuentas huérfanas de personal saliente son hallazgos de auditoría en todos los modelos. Los restablecimientos de mesa de ayuda siguen reglas de verificación de identidad porque la recuperación de cuentas es la puerta de autenticación más débil en la mayoría de las organizaciones.

Los certificados vinculan claves públicas a identidades mediante autoridades de certificación. Los certificados TLS autentican servidores web y cifran sesiones. Los certificados de dispositivo autentican el acceso a la red. Los certificados de firma de código autentican a editores de software. El vencimiento, los nombres incorrectos, los emisores no confiables y los relojes desfasados producen las conocidas advertencias del navegador. La salud de certificados es higiene operativa con calendarios de renovación e inventario. Los algoritmos de cifrado se dividen en diseños simétricos para secreto masivo con claves compartidas y diseños asimétricos para intercambio de claves y firmas. TLS combina ambas familias en la práctica.

### Amenazas que el personal encuentra realmente

Los mensajes de phishing suplantan a remitentes confiables para capturar credenciales, pagos o ejecución de malware. El spam es correo masivo no solicitado que transporta phishing y malware a escala. Los señuelos modernos usan facturas verosímiles, avisos de entrega, avisos de documentos compartidos y suplantación de ejecutivos. Las credenciales capturadas alimentan toma de control de cuentas, reglas de buzón y oleadas internas de phishing. Las rutas de reporte importan tanto como los filtros. Los botones de reporte en un clic y las cabeceras preservadas aceleran la baja de campañas y las advertencias a otros usuarios.

El malware abarca virus, gusanos, troyanos, ransomware, software espía y cargadores entregados mediante adjuntos, descargas, medios extraíbles y servicios explotados. El ransomware cifra o roba datos para extorsión y convierte fallos de disponibilidad y confidencialidad en presión de pago. La defensa combina detección en puntos finales, aplicación de parches, mínimo privilegio, filtrado de correo, copias de seguridad probadas mediante restauración y segmentación de red. Los ataques de denegación de servicio inundan ancho de banda, servicios o recursos de aplicación para destruir la disponibilidad. Las inundaciones volumétricas apuntan a enlaces. Los ataques de protocolo y aplicación apuntan a servidores y tablas de estado.

Los primeros pasos ante un incidente protegen a las personas y la evidencia. Desconecte un punto final sospechoso de compromiso de las redes alcanzables bajo dirección de la política. Preserve pantallas, horas, direcciones de remitentes y hashes de archivos en lugar de borrar con entusiasmo. Restablezca credenciales mediante rutas aprobadas cuando el compromiso sea plausible. Escale a los responsables de seguridad con hechos en línea de tiempo. Las hazañas de mesa de ayuda que borran registros destruyen investigaciones. Los escenarios del examen premian la contención más la preservación de evidencia por encima de correcciones locales apresuradas.

## Cómo funciona en la práctica

Inspeccione una sospecha de advertencia de certificado en Windows comprobando la salud del reloj y los datos de dirección antes de culpar al servidor web.

```
Windows identity checks
ipconfig /all
w32tm /query /status
ping -n 4 gateway-name

Browser warning evidence to record
Certificate name shown
Issuer shown
Validity dates shown
Device clock date and time
```

Los datos de puerta de enlace y DNS provistos por DHCP verifican lo básico de direccionamiento. El estado del reloj revela desfases que pueden hacer que un certificado válido parezca aún no válido o vencido. Los campos del texto de advertencia identifican discrepancia de nombre frente a vencimiento frente a fallo de confianza. Cada veredicto enruta el trabajo de manera distinta: reparación del servicio de hora, renovación de certificado, corrección DNS o escalación de seguridad cuando la suplantación es plausible. La maquinaria de identidad se vuelve visible mediante esos cuatro campos.

| Concepto | Pregunta respondida | Control de ejemplo | Objetivo servido |
| --- | --- | --- | --- |
| Autenticación | Quién es usted | Contraseña más MFA | Compuerta de confidencialidad |
| Autorización | Qué puede hacer | Permisos de grupo en recursos | Acceso de mínimo privilegio |
| Contabilidad | Qué ocurrió | Registros centralizados con hora | Evidencia de investigación |
| Cifrado | Quién puede leer el contenido | TLS en puerto 443 | Confidencialidad en tránsito |
| Certificados | De quién es esta clave | Identidad de servidor firmada por CA | Integridad y confianza |

## Errores comunes

- Llamar fallo de autenticación a todo problema de acceso cuando la autorización denegó el recurso.
- Tratar rituales de complejidad de contraseñas como sustituto de MFA y verificación de filtraciones.
- Borrar un mensaje sospechoso antes de preservar cabeceras y evidencia.
- Culpar a servidores por advertencias de certificado causadas por relojes de cliente desfasados.
- Reportar phishing reenviando el señuelo fuera de la ruta de reporte.

## Enfoque del examen

- CIA nombra objetivos de protección. AAA nombra la maquinaria de acceso.
- MFA añade una segunda clase de prueba más allá de las contraseñas.
- Los almacenes de identidad centralizan cuentas, grupos y recuperación.
- Los certificados vinculan claves a nombres mediante autoridades.
- Phishing, malware, spam y denegación de servicio amenazan objetivos distintos.

## Resumen

- Nombre el objetivo antes de elogiar un control.
- Autenticación, autorización y contabilidad fallan por separado.
- Los flujos de recuperación merecen el mismo rigor que los inicios de sesión.
- Los reportes de amenazas preservan evidencia por diseño.
- Escale el compromiso con la línea de tiempo y los artefactos intactos.
