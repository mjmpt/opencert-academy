---
id: gail-l-2.2
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-2.2
lang: es
title: 'Trabajo diario con IA generativa: Gemini Enterprise, Gemini Notebook for business y Workspace'
summary: Cómo Consumer Gemini, las ediciones de Gemini Enterprise, Agent Gallery, Gemini Notebook for business, Gemini for Google Workspace y
  Gemini for Google Cloud se adaptan a distintos compradores.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini/enterprise/docs
  title: What is Gemini Enterprise?
  checked: 2026-12-06
  expect:
  - multimodal search interface
  - prebuilt connectors
- url: https://docs.cloud.google.com/gemini/enterprise/docs/editions
  title: Compare editions of Gemini Enterprise
  checked: 2026-12-06
  expect:
  - Consumer Gemini
  - Workforce Identity Federation
- url: https://docs.cloud.google.com/gemini/enterprise/docs/choose-product
  title: Gemini Notebook for business, Gemini Enterprise, or both?
  checked: 2026-12-06
  expect:
  - Gemini Notebook for business
  - Enterprise-wide search
- url: https://docs.cloud.google.com/gemini/enterprise/docs/agent-gallery
  title: Browse agents with Agent Gallery
  checked: 2026-12-06
  expect:
  - Agent Gallery
  - Workflow Builder
- url: https://docs.cloud.google.com/gemini/docs/overview
  title: Google Cloud with Gemini overview
  checked: 2026-12-06
  expect:
  - Gemini Cloud Assist
  - Gemini Code Assist
  - Gemini in BigQuery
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
Un grupo minorista de tamaño mediano acaba de completar una encuesta interna y ha descubierto que los empleados pegan contratos de proveedores en el sitio web público y gratuito de Consumer Gemini, mientras que los ingenieros piden ayuda con IA dentro de BigQuery y de su editor de código. Mientras tanto, el equipo de merchandising quiere un único asistente que busque en SharePoint, Jira Cloud y ServiceNow sin exponer las carpetas ejecutivas a los jefes de tienda, y el grupo de investigación jurídica quiere un espacio de trabajo aislado donde las respuestas provengan estrictamente de treinta PDF de cumplimiento aprobados. Durante una revisión de compras un lunes, la dirección de TI pide un mapa claro que muestre en qué se diferencian Consumer Gemini, Gemini Enterprise, Gemini Notebook for business, Gemini for Google Workspace y Gemini for Google Cloud, y quién debe comprar cada uno.
:::

## Lo que necesita saber

### Consumer Gemini frente a Gemini Enterprise

La aplicación web pública Consumer Gemini (`gemini.google.com`) y **Gemini Enterprise** atienden a compradores fundamentalmente distintos:

- **Consumer Gemini (`gemini.google.com`)** se dirige a cuentas personales de Google para consumidores (`@gmail.com`). Se rige por las condiciones del servicio para consumidores (en las que las interacciones pueden revisarse y utilizarse para mejorar los productos y modelos de Google, según la configuración de la cuenta), se apoya principalmente en la Búsqueda de Google y en extensiones personales de consumo, y no ofrece perímetro de VPC, claves de cifrado gestionadas por el cliente (CMEK), registros de auditoría ni controles de políticas de organización. El soporte procede del centro de ayuda de Gemini Apps para consumidores y no de los SLA de Google Cloud.
- **Gemini Enterprise** es una plataforma de búsqueda en la intranet, de asistente de IA y de agentes, creada para organizaciones. Los prompts, las respuestas y los datos empresariales del cliente no se usan para entrenar modelos fundacionales y se rigen por las condiciones de privacidad empresarial de Google Cloud. Los administradores gestionan la identidad y el acceso mediante **IAM**, **Workforce Identity Federation (SSO)** y las listas de control de acceso (ACL) de los sistemas de origen. Entre las opciones de seguridad y cumplimiento figuran **VPC Service Controls**, **CMEK**, la **residencia de datos** (`us`, `eu` o `global`), **Access Transparency** y **Cloud Audit Logs**, respaldadas por los SLA de Google Cloud y por Cloud Customer Care.

### Bloques de construcción básicos y Agent Gallery en Gemini Enterprise

Gemini Enterprise conecta fuentes de datos de Google y de SaaS de terceros, como **Confluence**, **Jira Cloud**, **Microsoft SharePoint** y **ServiceNow**, en una única experiencia de búsqueda y acción multimodal que respeta los permisos. Su arquitectura gira en torno a conceptos clave:

- **Fuentes de datos, almacenes de datos y aplicaciones.** Cada fuente de datos conectada admite tipos de entidad (por ejemplo, incidencias de Jira, adjuntos, comentarios y registros de trabajo), y Gemini Enterprise crea un almacén de datos independiente por cada entidad. Una **aplicación de Gemini Enterprise** se conecta de forma muchos a muchos con los almacenes de datos; conectar varios almacenes de datos a una misma aplicación habilita la **búsqueda combinada**.
- **Asistente, Actions y Skills.** El **asistente** de la aplicación responde preguntas fundamentadas en los almacenes de datos conectados, con citas, resume PDF o imágenes subidos, genera imágenes y elabora informes de investigación en streaming. Las **Actions** permiten a Gemini Enterprise modificar registros directamente en los sistemas conectados, como crear eventos de Google Calendar o editar incidencias de Jira Cloud. Las **Skills** proporcionan instrucciones reutilizables y prompts estandarizados que los equipos crean, guardan y comparten sin escribir código.
- **Agent Gallery y Workflow Builder.** **Agent Gallery** (que se abre desde **Agents** en la aplicación web) permite a los empleados buscar, filtrar, fijar y ejecutar agentes, o invocarlos en línea con `@agent_name`. Los filtros incluyen **All**, **Pinned**, **Made by Google** (como **Deep Research**, **Gemini Notebook for business** y **Co-Scientist**), **From your organization**, **Your agents** (creados en **Workflow Builder** como agentes de chat o flujos de trabajo automatizados de varios pasos) y **Marketplace** (agentes de socios de terceros en Google Cloud Marketplace que los usuarios pueden solicitar a un administrador).

### Ediciones de Gemini Enterprise y Gemini Notebook for business

Gemini Enterprise se vende en cinco ediciones adaptadas al tamaño de la organización, a su configuración de TI y al rol de cada trabajador:

- **Gemini Enterprise Business.** Aplicación web de software como servicio (SaaS) en `business.gemini.google` para entre 1 y 500 usuarios (25 GiB de almacenamiento y de indexación de datos compartidos por usuario). Los administradores no necesitan acceso a la consola de Google Cloud, números de proyecto ni roles de IAM a nivel de proyecto.
- **Gemini Enterprise Standard y Plus.** Requieren 1 o más usuarios (30 GiB compartidos por usuario en Standard; 75 GiB en Plus). Ambas añaden acceso a la consola de Google Cloud, la creación y publicación de cuadernos de **Gemini Notebook for business**, agentes personalizados de código completo, herramientas de desarrollo de IA y todo el ecosistema de conectores de datos, mientras que **Plus** incluye acceso prioritario a los modelos Gemini más recientes.
- **Gemini Enterprise Pay-as-you-go.** Comienza con un mínimo de 1 licencia y factura el almacenamiento, la indexación y el uso mediante créditos prepagados o factura mensual. Ofrece todas las funciones empresariales sin grupos de licencias por adelantado.
- **Gemini Enterprise Frontline.** Diseñada para organizaciones con 150 o más usuarios de Standard o Plus (2 GiB compartidos por usuario). Los usuarios de Frontline pueden instalar Skills compartidas y ejecutar agentes aprovisionados por el administrador, pero no pueden crear ni subir Skills personalizadas y no tienen acceso a los agentes de Made by Google.

**Gemini Notebook for business** (incluido en Standard y Plus, o disponible por separado) es un asistente de investigación y de conocimiento con IA para documentos, sitios web y fuentes seleccionados a mano. A diferencia de la búsqueda amplia de Gemini Enterprise en todos los sistemas empresariales, Notebook limita estrictamente las preguntas y respuestas a las fuentes del cuaderno seleccionado, genera con un solo clic artefactos como preguntas frecuentes, guías de estudio y cronologías, y transforma las fuentes escritas en podcasts de audio interactivos. Los dos productos se complementan: los usuarios localizan documentos en los sistemas de la empresa con Gemini Enterprise y añaden esas fuentes a un cuaderno seleccionado.

### Gemini for Google Workspace y Gemini for Google Cloud

Junto a Consumer Gemini y Gemini Enterprise, Google integra la IA generativa directamente en las suites de productividad y de ingeniería en la nube:

- **Google Workspace with Gemini** lleva la asistencia de IA de Gemini directamente a los flujos de colaboración de Google Workspace para la productividad diaria.
- **Gemini for Google Cloud** integra la IA generativa directamente en las herramientas de Google Cloud para desarrolladores, operadores y analistas:

- **Gemini Cloud Assist.** Ayuda a diseñar, optimizar, operar y gestionar configuraciones de seguridad para aplicaciones en la nube.
- **Gemini Code Assist.** Genera y depura código, escribe pruebas unitarias, sugiere optimizaciones y crea integraciones con sistemas como Salesforce, MySQL y Pub/Sub.
- **Gemini in BigQuery.** Respalda la preparación y el análisis de datos con lienzo de datos, información de datos y generación de código SQL o Python.
- **Gemini in Colab Enterprise.** Ofrece autocompletado de código Python y la herramienta Help me code en cuadernos gestionados.
- **Gemini in Looker y Gemini in Data Studio.** Permite a los usuarios conversar con los datos, crear visualizaciones y campos calculados, crear agentes de datos personalizados, generar parámetros de LookML (Looker) o exportar visualizaciones de informes a Google Slides (Data Studio).

| Oferta | Comprador y usuarios | Alcance de datos y capacidad clave | Modelo de gobernanza y administración |
|---|---|---|---|
| Consumer Gemini (`gemini.google.com`) | Consumidores individuales | Búsqueda de Google y extensiones personales de consumo | Cuenta individual `@gmail.com`; condiciones de consumo; sin CMEK ni VPC-SC |
| Gemini Enterprise | Organizaciones que necesitan búsqueda en la intranet, asistente y agentes | Búsqueda combinada entre apps SaaS de Google y de terceros, Actions, Agent Gallery, Workflow Builder | SSO, IAM, ACL de origen, VPC-SC, CMEK, Cloud Audit Logs (o administración SaaS en la edición Business) |
| Gemini Notebook for business | Investigadores, equipos de proyecto, creadores de contenido | Preguntas y respuestas, preguntas frecuentes, cronologías y podcasts de audio limitados estrictamente a las fuentes del cuaderno seleccionado | Datos bajo control de acceso; no se usan para entrenar modelos externos |
| Gemini for Google Cloud | Desarrolladores de nube, ingenieros de datos, analistas, equipos de operaciones | Asistencia integrada en la consola de Cloud, Code Assist, BigQuery, Colab Enterprise, Looker y Data Studio | Gobernanza y cumplimiento a nivel de proyecto de Google Cloud |

## Cómo funciona en la práctica

El equipo de compras convierte los resultados de la encuesta en una hoja concreta de enrutamiento de compradores para que cada departamento reciba la herramienta adecuada sin fugas de datos:

```text
HOJA DE DECISIÓN DE ENRUTAMIENTO DE COMPRADORES DEL GRUPO MINORISTA

1. Bloquear el pegado de contratos de empresa en el gemini.google.com de consumo.
   Motivo: Los términos de consumo carecen de ACL empresariales, CMEK, VPC-SC y garantías de no entrenamiento.

2. Comercialización y operaciones de tienda -> Gemini Enterprise (Plus + Frontline)
   * Comercialización (Plus): conecta SharePoint, Jira Cloud y ServiceNow con aplicación de ACL.
   * Gerentes de tienda (Frontline, base de 150+ Standard/Plus): ejecutan solo agentes aprovisionados por el administrador.

3. Investigación de cumplimiento legal -> Gemini Notebook for business (incluido en Plus)
   * Crear un cuaderno seleccionado con los 30 PDF aprobados de cumplimiento.
   * Las respuestas se limitan a esos 30 documentos; generar preguntas frecuentes y cronologías con un clic.

4. Equipos de datos e ingeniería -> Gemini for Google Cloud
   * Analistas de BigQuery usan Gemini in BigQuery para preparar datos SQL y Python.
   * Desarrolladores de aplicaciones usan Gemini Code Assist y Gemini Cloud Assist.
```

Cada comprador obtiene capacidades diseñadas para su necesidad, manteniéndose dentro de los límites empresariales de privacidad, identidad y facturación.

:::predict Un comprador debe comparar tres ofertas aprobadas de proveedores. Un borrador pulido incluye un precio de una licitación anterior. ¿Qué debe cambiar primero el comprador?
Limite la comparación a las tres ofertas actuales. Solicite la página de origen de cada precio y luego verifique moneda, cantidad y fechas de vigencia antes de compartir la tabla.
:::

:::warning Errores comunes
- **Usar Consumer Gemini con documentos internos de la empresa.** Las cuentas de consumo carecen de IAM empresarial, ACL de origen, CMEK, VPC Service Controls y de las protecciones de SLA de Google Cloud, y las interacciones pueden revisarse según las condiciones de consumo.
- **Confundir Gemini Enterprise con Gemini Notebook for business.** Elija Gemini Enterprise cuando los empleados no sepan dónde está una respuesta entre los sistemas SaaS o cuando necesiten que los agentes realicen acciones. Elija Notebook cuando las respuestas deban limitarse estrictamente a fuentes seleccionadas.
- **Comprar licencias Frontline sin cumplir el requisito previo.** Gemini Enterprise Frontline exige 150 o más usuarios en las ediciones Standard o Plus, y restringe a los usuarios para que no suban Skills personalizadas ni ejecuten agentes de Made by Google.
- **Dar a cada pequeña empresa una configuración completa de administración en la nube.** Las organizaciones de 1 a 500 usuarios que no quieran gestionar proyectos de la consola de Google Cloud ni IAM a nivel de proyecto pueden desplegar **Gemini Enterprise Business** como aplicación web SaaS en `business.gemini.google`.
- **Tratar Gemini for Google Cloud como una herramienta de búsqueda en la intranet.** Gemini Cloud Assist, Gemini Code Assist y Gemini in BigQuery aceleran los flujos de trabajo técnicos en la nube, pero no sustituyen a la búsqueda empresarial de SaaS ni a las galerías de agentes.
:::

:::exam-lens Enfoque del examen
- Conozca las diferencias exactas entre **Consumer Gemini (`gemini.google.com`)** y **Gemini Enterprise** en cuanto a privacidad, identidad (SSO y ACL frente a `@gmail.com`), seguridad (VPC-SC, CMEK, Audit Logs), fundamentación y SLA.
- Comprenda los conceptos básicos de **Gemini Enterprise** (**almacenes de datos**, **búsqueda combinada**, **asistente**, **actions**, **skills**, **Agent Gallery**, **Workflow Builder**) y las cinco ediciones (**Business**, **Standard**, **Plus**, **Pay-as-you-go** y **Frontline**).
- Contraste **Gemini Notebook for business** (fuentes seleccionadas, preguntas y respuestas limitadas, artefactos con un clic y audio interactivo) con **Gemini Enterprise** (búsqueda empresarial amplia y acciones autónomas de agentes), y sepa cómo funcionan juntos.
- Reconozca **Gemini for Google Workspace** y los productos específicos de **Gemini for Google Cloud** (**Gemini Cloud Assist**, **Gemini Code Assist**, **Gemini in BigQuery**, **Gemini in Colab Enterprise**, **Gemini in Looker**, **Gemini in Data Studio**).
:::

## Resumen

- **Consumer Gemini** atiende a usuarios individuales con condiciones de consumo, mientras que **Gemini Enterprise** ofrece búsqueda que respeta los permisos, un asistente de IA, acciones y agentes respaldados por la seguridad y los SLA de Google Cloud.
- **Gemini Enterprise** conecta datos SaaS de Google y de terceros (como Jira Cloud, Confluence, SharePoint y ServiceNow) mediante almacenes de datos por entidad, y admite la **búsqueda combinada**, **Actions**, **Skills** y **Agent Gallery**.
- Cinco ediciones de **Gemini Enterprise** (**Business**, **Standard**, **Plus**, **Pay-as-you-go** y **Frontline**) se adaptan al tamaño de la empresa, a sus necesidades de gobernanza y a los roles de los trabajadores.
- **Gemini Notebook for business** ofrece investigación, cronologías, preguntas frecuentes y podcasts de audio estrictamente limitados a las fuentes seleccionadas, y complementa la búsqueda amplia de Gemini Enterprise.
- **Gemini for Google Workspace** respalda la productividad diaria en Workspace, mientras que **Gemini for Google Cloud** integra la ayuda de IA en Cloud Assist, Code Assist, BigQuery, Colab Enterprise, Looker y Data Studio.
