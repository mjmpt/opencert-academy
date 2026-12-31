---
id: cism-l-3.b2
exam: cism
lang: es
title: Pruebe si los controles están diseñados y operan como se espera
summary: Delimite pruebas, interprete evidencia y confirme corrección.
---
## Pruebe objetivo, no papeleo

Prueba aporta evidencia de diseño y operación de salvaguarda. Aprobación importa, pero no demuestra que configuración coincida ni que alcance objetivo. Defina alcance, método, periodo y criterio.

Ticket de firewall aprobado y cerrado demuestra actividad. Fallo de socio sugiere que implementación no atiende servicio. Compare regla aprobada, configuración, tráfico y conducta. Puede ser error, diseño incorrecto, brecha de prueba o restricción aprobada que dueño no esperaba.

Defina qué debe lograr. Quizá permitir servicio específico de socio y bloquear otras rutas. Identifique origen, destino, protocolo, dueño y propósito. Luego elija evidencia para acceso esperado y bloqueo no aprobado.

## Separe diseño de eficacia operativa

Eficacia de diseño pregunta si control puede atender riesgo según diseño. Operativa pregunta si se implementó y funcionó en periodo. Puede pasar una prueba y fallar otra.

Regla puede estar bien diseñada y desplegarse a interfaz incorrecta; configurarse bien y cambiarse sin permiso; funcionar pero no cubrir ruta secundaria. Diga qué pregunta responde. Una muestra de configuración no basta para declarar control eficaz.

Delimite servicio, ambiente, usuario, periodo e instancias. Si muestrea población grande, documente método y límites. Incluya cambios, excepciones y transacciones fallidas. Una prueba exitosa puede demostrar una ruta, no consistencia.

| Paso | Evidencia | Límite común |
| --- | --- | --- |
| Confirmar requisito | Intención aprobada y necesidad | Aprobación puede omitir requisitos |
| Revisar implementación | Configuración actual desplegada | Captura no muestra historia |
| Probar conducta | Transacción y tráfico bloqueado | Prueba puede diferir de producción |
| Revisar cambios | Logs y tickets | Puede faltar cambio fuera de banda |
| Verificar corrección | Repetición posterior | Cerrar ticket no es repetir prueba |

## Elija método fiable

Use inspección, observación, consulta, repetición, análisis de configuración y traza. Método corresponde a objetivo. Preguntar al operador es consulta útil, pero evidencia independiente la fortalece. Si acceso impide inspección, informe límite en vez de suponer éxito o fallo.

Para socio, reúna requisito, regla, historial y logs. Confirme ambiente y tráfico esperado. Repita transacción con dueño. Compruebe bloqueo de tráfico no aprobado. Evite cambios amplios al recoger evidencia.

Preserve integridad: quién, cuándo, sistema y relación con prueba. Proteja configuración y logs. Captura necesita contexto, origen y hora. Imagen sin procedencia no sustenta hallazgo.

## Interprete proporcionalmente

Resultado indica evidencia, conclusión, alcance, límites y seguimiento. Conexión bloqueada puede ser control demasiado restrictivo o mal configurado. Ruta no aprobada permitida indica objetivo incumplido. Sistema caído puede ser inconcluso. Use categoría que refleje lo probado.

No convierta cada excepción en riesgo alto. Revise servicio, datos, duración, salvaguardas e impacto. Tampoco minimice desviación repetida. Problema pequeño puede mostrar falla sistémica de cambios.

Discuta con dueño de control y riesgo. Operador explica contexto; dueño decide tratamiento. Evaluador mantiene independencia. Resuelva desacuerdo con evidencia y revisión documentada, no ajustando resultado para calendario.

## Siga corrección hasta evidencia

Hallazgo tiene dueño, fecha, plan y salvaguarda temporal. Defina prueba de cierre. Ticket terminado no basta si control falla. Repita ruta afectada y valide función.

Si no se corrige a tiempo, dueño evalúa residual y solicita decisión. Excepción temporal requiere motivo, salvaguarda, aprobación y revisión. Vincule prueba a decisión.

Busque repetición. Hallazgos de firewall pueden indicar diseño débil, inventario malo o propiedad confusa. Atienda causa común. Informe hallazgos graves abiertos, edad, retesteos fallidos y dependencias.

La prueba también debe ser reproducible. Guarde versión de configuración, datos de prueba, pasos, resultados y condiciones. Si se vuelve a probar después de un cambio, mantenga referencia al hallazgo inicial. Esto permite determinar si se corrigió causa o solo cambió el resultado observado. Proteja copias de evidencia y elimine material temporal cuando termine el periodo aprobado.

Diferencie seguimiento de prueba formal. Monitoreo continuo muestra eventos durante operación; evaluación periódica examina diseño y alcance con método. Los dos tipos se complementan. Una alerta no reemplaza una prueba de control, y una muestra anual no detecta fallo diario a tiempo. El programa define qué pregunta responde cada práctica y cómo sus resultados se combinan.

## Planifique pruebas equilibradas

Priorice según riesgo, cambio, historia y aseguramiento. Cubra clases de control y límites de servicio. Pruebas programadas y disparadas por cambio, incidente, proveedor o fallo.

Coordine ventanas y reversión. Mantenga independencia y acceso suficiente. Si dueño hace autoevaluación, control sensible puede necesitar revisión aparte.

Use resultados para diseño, operación y capacitación. Si se repite problema, diseño puede ser inviable. Si operador esquiva control por necesidad, revise con dueño empresarial en vez de tratar cada atajo como mala conducta individual.

Las conclusiones deben ser consistentes con prueba realizada. Si se inspeccionó una configuración en un instante, diga que refleja ese instante y no todo el periodo. Si se muestrearon cuentas, describa población y método. Cuando resultado se usa para aceptar riesgo, el dueño debe conocer límites de confianza y la necesidad de evidencia adicional.

Una prueba debe coordinarse para no afectar continuidad. Antes de ejecutar cambios o tráfico de prueba, confirme ventana, avisos, reversión y contacto de emergencia. Si el servicio es crítico, use prueba en ambiente separado solo cuando corresponda y confirme diferencias respecto a producción. Una limitación de entorno debe aparecer en conclusión, no ocultarse.

El dueño de control puede revisar una corrección con el evaluador y aportar contexto. Sin embargo, la decisión sobre suficiencia de evidencia debe ser independiente. Si dirección disputa severidad, mantenga registros y explique criterio de clasificación. El proceso de gobierno permite escalar desacuerdo sin alterar evidencia observada.

## Aplique el enfoque del examen

Defina objetivo y alcance, obtenga evidencia, separe diseño de operación e interprete límites. Verifique corrección mediante repetición. Distinga evaluador, operador y dueño de riesgo.

Respuesta sólida se basa en evidencia. No confunde aprobación con operación, prueba exitosa con cobertura total ni cierre con corrección. Vincula hallazgo con dueño y riesgo empresarial.

:::brief Verificación de regla
El equipo compara regla aprobada, configuración y logs. Encuentra aplicación a interfaz incorrecta. Operaciones corrige y un revisor prueba tráfico permitido y bloqueado antes de cerrar.
:::

## Proteja independencia de prueba

Dueño explica diseño y aporta evidencia; evaluador concluye desde datos. Para control sensible use revisor no responsable de implementación si es viable. Delimite acceso y proteja producción. Permiso extra se limita, registra y retira. Así recolección no altera control ni expone información ajena.
