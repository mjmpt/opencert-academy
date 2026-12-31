---
id: cism-l-3.b1
exam: cism
lang: es
title: Integre controles en flujos de negocio y tecnología
summary: Conecte personas, sistemas y traspasos en vez de agregar tareas desconectadas.
---
## Trate integración como control operativo

Control puede ser correcto y fallar si no conecta con proceso. Integrar significa que requisitos, datos y decisiones pasan por flujos de negocio y tecnología a tiempo. Incluye interfaces de sistemas, equipos, proveedores y aprobaciones.

La salida de contratista empieza en RR. HH., pasa por identidad y llega a cada aplicación. Si falta campo o falla conector, un producto puede no recibir evento. Seguridad necesita vista integral. Otra hoja puede detectar casos, pero no arregla fuente ni asigna investigación.

Mapee desde disparador hasta resultado: fuente autorizada, receptores, transformación, plazo, dueños, excepciones y evidencia. Pregunte qué pasa si fuente no está, datos contradicen o servicio rechaza evento. Incluya ruta normal y fallo.

## Defina contrato de traspaso

Cada integración define evento, campos, validación, plazo, confirmación, reintento, error y dueño. Negocio confirma significado; tecnología construye; seguridad define controles y evidencia; proveedor puede operar parte bajo contrato.

Para baja, evento lleva identidad estable, fecha efectiva, estado y alcance. Identidad confirma proceso y genera excepción si aplicación no desactiva acceso. Producto recibe ruta para resolver. No use solo nombre si hay alias o duplicados.

Defina «completo». No basta que RR. HH. envíe solicitud. Acceso se retira o se aprueba excepción, se registra resultado y dueño lo verifica. Plazo depende de exposición y operación.

## Integre control con proceso real

Control debe encajar en flujo y momento. Paso tras aprobación se puede ignorar. Paso mal colocado bloquea trabajo legítimo. Revise con quienes lo hacen y ubique decisión.

RR. HH. aporta estado oficial, identidad procesa, aplicación confirma roles, gerente valida necesidad y seguridad monitorea política. Solo funciona con roles e interfaces adecuados. Si no hay fecha fiable de contratista, proceso maneja incertidumbre en vez de inventar fecha.

Automatice para consistencia y evidencia: propague evento verificado, aplique cambio y alerte fallo. Automatización no decide toda excepción. Dueño puede aprobar permanencia temporal y dejar quién, qué acceso y vencimiento.

## Diseñe errores y eventos incompletos

Eventos llegan tarde, duplicados o desordenados; sistema puede caer. Diseño define detección y tratamiento. Fallo silencioso es peligroso: tablero puede mostrar integración sana mientras cuenta sigue activa.

Conciliación compara fuente con destino. Una revisión diaria puede hallar cuenta posterior a fin de contrato. Frecuencia depende de riesgo. Envíe diferencias a dueño y conserve fuente, resultado y resolución. Informe que nadie revisa no es control eficaz.

Considere reintentos e idempotencia. Repetir baja no debe crear cuenta o acción indebida. Si evento no se procesa, consérvelo. No borre error por limpiar cola. Defina fallos de escalamiento inmediato.

## Proteja datos y acceso de integración

Integraciones usan identidades de servicio. Limite acciones y datos. Revise secreto, rotación, monitoreo y propiedad. No use administrador compartido porque conecta todo. Conector no accede a registros ajenos.

Proteja tránsito y reposo según requisitos. Valide formato; impida que campo no confiable se vuelva comando o decisión de autorización. Registre acciones relevantes sin guardar datos innecesarios. Logs ayudan a investigar sin crear almacén descontrolado.

Si proveedor opera interfaz, defina responsabilidad y evidencia. Sepa quién cambia mapeo, informa incidente y verifica destino. «Trabajo exitoso» no demuestra que cambió la cuenta correcta.

## Pruebe entre límites

Pruebe salida normal, inmediata, identidad duplicada, fecha ausente, caída, fallo de proveedor y extensión aprobada. Observe rol y evidencia. Prueba negativa confirma que evento inválido no concede acceso.

Antes de lanzar, compare registros fuente y destino. Después, monitoree excepciones. Repita tras cambio de interfaz, fusión, aplicación o proceso. Probar conector no prueba resultado completo.

Mida conducta del servicio. Tiempo desde aviso autoritativo hasta retirada verificada puede servir si población y comienzo están definidos. Añada excepciones vencidas y destinos fallidos. Promedio rápido puede esconder aplicación crítica sin evento.

Una integración debe respetar autoridad de negocio y seguridad de datos. El evento de salida puede contener datos personales que solo necesitan equipos concretos. Limite quién ve el mensaje y el resultado. Si se usa un intermediario, registre cómo valida identidad y conserva evidencia. Una cola de excepciones no debe convertirse en repositorio abierto de datos de empleados. Defina acceso por rol y retención alineada con política.

También documente operación durante cortes. Si la interfaz queda fuera de servicio, un operador puede usar proceso manual aprobado, pero necesita confirmar que el origen es oficial y registrar actividad para conciliación. Al reanudar, compare solicitudes manuales con estado de aplicación, quite acceso que no corresponda y cierre excepciones. El plan debe decir quién coordina y cuándo la demora supera el límite aceptable.

Al medir tiempo de baja, defina si cuenta desde aviso de RR. HH., aceptación por identidad o confirmación de aplicación. Cada reloj responde otra pregunta. Informe fallos por destino, no solo el promedio. Una cola de excepciones antigua necesita dueño y fecha, aun si el indicador general cumple meta.

Los acuerdos de integración deben tener dueño en ambos extremos. Un equipo de origen no puede asumir que destino recibirá todo evento; el equipo de destino no debe descartar dato inválido sin informar. Confirme expectativas entre responsables de fuente y aplicación.

## Aplique el enfoque del examen

Ante control que cruza sistemas, analice traspasos y dueños. Identifique fuente, evento, error y evidencia final. Puede ser integración, responsabilidad o decisión empresarial. Resuelva brecha real.

Respuesta sólida integra control en flujo y verifica resultado. No añade proceso manual paralelo sin reparar interfaz ni supone que bandera de un sistema prueba resultado de negocio.

:::brief Conciliación de baja
Identidad compara eventos de RR. HH. con cuentas. Destinos fallidos crean excepciones con dueño y hora. Producto confirma retirada o aprueba extensión temporal. Muestras mensuales prueban flujo entre sistemas.
:::

## Recupere integración averiada

Si destino no procesa baja, genere excepción visible en vez de descartar. Use respuesta provisional segura, por ejemplo restringir cuenta con procedimiento local mientras se arregla conector. Registre identidad, servicio, aprobador, hora y verificación. Al recuperar, concilie origen y destino para evitar acciones duplicadas u omitidas. Cola pendiente tiene dueño y umbral de antigüedad para escalar.
