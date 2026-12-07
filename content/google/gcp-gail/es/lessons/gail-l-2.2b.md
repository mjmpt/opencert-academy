---
id: gail-l-2.2b
exam: gcp-gail
lang: es
title: "Valor de las ofertas de IA prediseñadas: casos de uso departamentales, medición de la adopción y gobernanza del despliegue"
summary: "Cómo las organizaciones aplican Gemini Enterprise en los departamentos de negocio, siguen la adopción con Analytics y Observability, y gobiernan los despliegues empresariales."
---

## Escenario

Seis meses después de adquirir licencias de Gemini Enterprise, una empresa de servicios financieros celebra una revisión de renovación presupuestaria. Los líderes de Marketing y Ventas alaban al asistente por acelerar la planificación de campañas y la investigación de cuentas, pero los equipos de Finanzas y Legal apenas lo usan porque les preocupan el cumplimiento y la calidad de la búsqueda. Mientras tanto, el director de TI no puede mostrar a la dirección métricas claras sobre el uso activo o la latencia, y una auditoría reciente señaló que dos departamentos conectaron herramientas de socios sin límites de gasto claros. Antes de ampliar las licencias a toda la empresa, el comité directivo quiere una visión clara de los casos de uso por departamento, de las señales de adopción medibles y de un modelo de gobernanza repetible.

## Lo que necesita saber

### Casos de uso departamentales en toda la empresa

Las plataformas de IA prediseñadas generan valor más rápido cuando se asignan a tareas cotidianas de los empleados, y no a demostraciones abstractas. Gemini Enterprise organiza los casos de uso de ejemplo en nueve áreas funcionales: **General**, **Finance**, **HR**, **Legal**, **Marketing**, **R&D**, **Sales**, **Software** y **Support**. En estos departamentos, los empleados usan el asistente de la aplicación, los almacenes de datos SaaS conectados, **Actions**, **Skills** y los agentes de **Agent Gallery** para responder preguntas, realizar tareas e iterar sobre los entregables:

- **Marketing.** Los equipos generan contenido de campaña directamente a partir de prompts, como crear tres imágenes para una campaña en redes sociales que promueva granos de café artesanal, o convertir una entrada del blog de la empresa en un vídeo corto de estilo documental con fotos de archivo y voz en off. También resumen las campañas de mayor rendimiento del año anterior para generar nuevas ideas promocionales.
- **Sales.** Los equipos de cuentas se preparan para las reuniones con compradores investigando fuentes externas e internas en un solo lugar, por ejemplo, consultando el último informe de resultados de un cliente y generando argumentos de conversación a medida antes de reunirse con un director de compras.
- **Finance.** Los analistas adjuntan documentos extensos, como un informe 10-K, para extraer los principales datos financieros y los factores de riesgo, mientras que los empleados resuelven dudas habituales, como cómo gestionar un recargo por pago tardío en un informe de gastos.
- **Operaciones generales, HR, Legal y R&D.** Los equipos localizan la titularidad de los proyectos internos y el contexto de las personas (encontrar la documentación de Go-To-Market o comprobar qué proyectos dirige un compañero), realizan tareas administrativas como reservar salas de reuniones e investigan decisiones estratégicas, como comparar estrategias logísticas o identificar socios candidatos. Las **Skills** curadas estandarizan las indicaciones de revisión recurrentes en todos los equipos sin necesidad de código.
- **Software y Support.** Los almacenes de datos conectados de **Jira Cloud** y **ServiceNow** permiten a los equipos de ingeniería y de soporte buscar en incidencias, comentarios, adjuntos y registros de trabajo, mientras que las **Actions** habilitadas actualizan registros, como incidencias de Jira Cloud o eventos de Google Calendar, directamente desde la conversación.

### Medición de la adopción y del estado operativo

Los patrocinadores ejecutivos necesitan pruebas de que los empleados usan realmente la plataforma y reciben respuestas fiables. Gemini Enterprise incluye dos capacidades de medición integradas en la plataforma:

- **Analytics.** Ofrece a los administradores información sobre las tendencias de uso, la calidad de la búsqueda y la participación de los usuarios finales a través de un panel de consola interactivo basado en **Looker**. Los equipos también pueden exportar los datos de analítica para comprobar si la calidad de la búsqueda mejora a medida que se conectan nuevos almacenes de datos y si departamentos como Finanzas o Legal adoptan la herramienta.
- **Observability.** Proporciona telemetría y monitorización en tiempo real de la búsqueda empresarial y de los flujos de trabajo de los agentes. Los administradores y los ingenieros pueden inspeccionar las trazas de solicitudes de ejecución de extremo a extremo, los spans de traza y los **registros de auditoría de uso** para diagnosticar cuellos de botella de latencia, verificar la ejecución de agentes de varios pasos y analizar la actividad del sistema.

Combinar **Analytics** (adopción y calidad de la búsqueda) con **Observability** (latencia, ejecución de pasos y registros de auditoría) evita que los equipos adivinen por qué se estanca la adopción en un departamento: una caída en el uso suele deberse a conectores de datos que faltan, a pasos de herramientas lentos o a permisos sin configurar.

### Gobernanza de un despliegue por roles, datos y gasto

Un despliegue bien organizado separa con claridad las responsabilidades entre tres roles documentados: **administradores** (despliegan la plataforma, configuran las políticas de seguridad, asignan licencias y conectan las fuentes de datos), **usuarios de la aplicación** (buscan datos, colaboran y ejecutan agentes en las aplicaciones web y móviles) y **desarrolladores** (se autentican de forma programática e integran las API REST y RPC).

La gobernanza eficaz del despliegue abarca cuatro pilares:

| Pilar de gobernanza | Control de Gemini Enterprise | Finalidad empresarial |
|---|---|---|
| Identidad y permisos | **IAM**, **Workforce Identity Federation (SSO)** y **ACL** de los sistemas de origen | Hacer cumplir resultados de búsqueda que respeten los permisos y respuestas fundamentadas, de modo que los empleados solo vean los datos autorizados |
| Protección de datos y residencia | Garantía de no entrenamiento sobre los prompts y los datos del cliente, **VPC Service Controls**, **CMEK**, **residencia de datos** (`us`, `eu`, `global`), **Access Transparency** y **Cloud Audit Logs** | Cumplir las obligaciones legales, de privacidad y de cumplimiento en distintas regiones y equipos regulados |
| Alcance de funciones y roles | Selección de edición (**Business**, **Standard**, **Plus**, **Pay-as-you-go**, **Frontline**) | Restringir a los usuarios de Frontline a agentes aprovisionados por el administrador, sin subida de Skills personalizadas, o evitar la sobrecarga de IAM de la nube con Business SaaS |
| Gobernanza de modelos y gasto | Cuotas de almacenamiento compartido, **límite de gasto mensual**, interruptor de **uso de pago por encima de la cuota**, aprobación del administrador para modelos de socios y agentes de **Marketplace** | Evitar sobrecostes inesperados cuando los equipos activan herramientas de desarrollo de IA o modelos de socios de terceros |

Observe cómo funcionan los modelos de socios bajo gobernanza: los créditos mensuales de licencia incluidos en las ediciones con licencia se aplican estrictamente a los modelos Gemini propios. Cuando un administrador habilita modelos de socios (como los modelos Claude de Anthropic) en la configuración de herramientas de desarrollo de IA, el uso de socios se factura como pago por uso (lo que requiere el interruptor de uso por encima de la cuota en las ediciones con licencia) y queda limitado por el **límite de gasto mensual** del proyecto. Del mismo modo, los usuarios que consultan agentes de socios de terceros en **Agent Gallery** deben hacer clic en **Request access** para que el administrador los revise antes de que esos agentes aparezcan en **From your organization**.

## Cómo funciona en la práctica

El comité directivo adopta un plan de gobernanza y adopción de 90 días para incorporar a Finanzas y Legal y para ofrecer a la dirección métricas claras:

```text
90-DAY GEMINI ENTERPRISE ROLLOUT & GOVERNANCE PLAN

Phase 1: Security & Spend Baseline (Weeks 1 to 2)
  * Verify SSO via Workforce Identity Federation and confirm SharePoint/Jira ACL sync.
  * Enforce data residency (us or eu), CMEK, and Cloud Audit Logs for Finance and Legal.
  * Set a project monthly spend limit and require admin review for Marketplace agents.

Phase 2: Targeted Departmental Onboarding (Weeks 3 to 6)
  * Finance: enable PDF upload analysis for 10-K reviews and publish standardized Skills.
  * Legal: connect approved policy data stores and verify citations on every answer.
  * Frontline staff: assign Frontline seats with pre-approved agents provisioned by IT.

Phase 3: Measure & Tune (Weeks 7 to 12)
  * Review Looker-powered Analytics weekly for usage trends and search quality by team.
  * Inspect Observability traces, spans, and usage audit logs for slow connector steps.
  * Report adoption and search quality gains at the next quarterly budget review.
```

En lugar de adivinar si el despliegue aporta valor, TI vincula ahora el flujo de trabajo de cada departamento directamente con almacenes de datos verificados por permisos, límites de facturación definidos y tendencias de uso respaldadas por Looker.

## Errores comunes

- **Medir el valor solo por las licencias compradas.** Las licencias aprovisionadas no equivalen a adopción. Use el panel de **Analytics** basado en Looker para seguir las tendencias de uso, la participación de los usuarios finales y la calidad de la búsqueda a lo largo del tiempo.
- **Conectar fuentes de datos sin comprobar la sincronización de las ACL.** La búsqueda empresarial amplia no supera las revisiones de seguridad si no se aplican los permisos. Apóyese en SSO y en las ACL de los sistemas de origen para que las respuestas fundamentadas respeten los permisos de los documentos.
- **Activar modelos de socios sin configurar controles de gasto.** Los créditos de licencia incluidos cubren solo los modelos Gemini propios. Al activar modelos de socios, el uso se factura por pago por uso y hay que vigilar el **límite de gasto mensual** del proyecto.
- **Ignorar la latencia de los agentes en los comentarios del piloto.** Cuando los usuarios dejen de usar un agente, revise las trazas de **Observability**, los spans de traza y los registros de auditoría de uso para localizar los pasos que fallan o son lentos antes de culpar al modelo subyacente.
- **Conceder a todos los empleados derechos completos para crear agentes desde el primer día.** Use las ediciones y los flujos de aprobación del administrador (restricciones de **Frontline** y solicitudes de acceso a **Marketplace**) para desplegar agentes validados de forma segura antes de abrir una personalización más amplia.

## Enfoque del examen

- Sepa que Gemini Enterprise ofrece casos de uso de ejemplo en **General**, **Finance**, **HR**, **Legal**, **Marketing**, **R&D**, **Sales**, **Software** y **Support**, que abarcan búsqueda, creación de contenido multimedia, análisis de documentos, **Skills** y **Actions**.
- Conozca los dos pilares de medición integrados en Gemini Enterprise: **Analytics** (panel basado en Looker para tendencias de uso, calidad de la búsqueda y participación) y **Observability** (trazas de ejecución, spans de traza y registros de auditoría de uso).
- Comprenda los controles de gobernanza del despliegue: **administradores**, **usuarios de la aplicación** y **desarrolladores**, **SSO**, **IAM**, **ACL de los sistemas de origen**, **VPC Service Controls**, **CMEK**, **residencia de datos**, **Access Transparency**, **Cloud Audit Logs** y **límites de gasto mensuales**.
- Reconozca que los créditos de licencia incluidos se aplican a los modelos Gemini propios, mientras que el uso de modelos de socios en las herramientas de desarrollo de IA requiere facturación de pago por uso.

## Resumen

- Los flujos de trabajo prediseñados de **Gemini Enterprise** aportan valor inmediato en **General**, **Finance**, **HR**, **Legal**, **Marketing**, **R&D**, **Sales**, **Software** y **Support**, al combinar búsqueda, generación de contenido, **Actions** y **Skills**.
- **Analytics** registra las tendencias de uso, la calidad de la búsqueda y la participación mediante un panel basado en Looker, mientras que **Observability** muestra trazas, spans de traza y registros de auditoría de uso para la salud operativa.
- La gobernanza del despliegue se apoya en **Workforce Identity Federation (SSO)**, **IAM** y las **ACL de los sistemas de origen** para que las respuestas empresariales respeten los permisos.
- Los controles de seguridad empresariales incluyen **VPC Service Controls**, **CMEK**, **residencia de datos**, **Access Transparency**, **Cloud Audit Logs** y la garantía de que los datos del cliente no se usan para entrenar modelos fundacionales.
- Los niveles de licencia claros, las aprobaciones del administrador para los agentes de **Marketplace** y los **límites de gasto mensuales** mantienen los costes previsibles a medida que crece la adopción.
