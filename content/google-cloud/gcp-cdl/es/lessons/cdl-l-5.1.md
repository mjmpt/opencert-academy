---
id: cdl-l-5.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.1]
lang: es
title: "Fundamentos de seguridad en la nube: amenazas, seguridad en la nube frente a instalaciones propias, la tríada CIA y el cifrado"
summary: "Las amenazas comunes y su impacto de negocio, cómo cambian las responsabilidades de seguridad en la nube, control, cumplimiento, confidencialidad, integridad y disponibilidad, términos clave de seguridad y cifrado en reposo, en tránsito y en uso."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/security/encryption/default-encryption
    title: "Default encryption at rest (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["at rest"]
  - url: https://cloud.google.com/docs/security/encryption-in-transit
    title: "Encryption in transit (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["in transit"]
  - url: https://cloud.google.com/confidential-computing/docs/confidential-computing-overview
    title: "Confidential Computing overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["in use"]
  - url: https://cloud.google.com/sensitive-data-protection/docs/sensitive-data-protection-overview
    title: "Sensitive Data Protection overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Sensitive Data Protection"]
  - url: https://cloud.google.com/learn/what-is-zero-trust
    title: "What is zero trust security? (Google Cloud)"
    checked: 2026-11-24
    expect: ["zero trust"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión de seguridad de la junta antes de migrar recetas médicas
Una cadena regional de farmacias sufrió dos días de cierre el año pasado tras un correo de phishing que propagó ransomware en una sucursal. Antes de aprobar la migración del sistema de recetas a Google Cloud, la junta plantea tres preguntas directas al nuevo CISO: "Qué amenazas implican daño real al negocio? Es la nube más segura que nuestro cuarto de servidores? Y cómo se protegen los datos del paciente al almacenarse, enviarse y procesarse?"
:::

## Amenazas frecuentes en la nube y su impacto de negocio

| Amenaza | Cómo ataca | Impacto principal de negocio |
|---|---|---|
| **DDoS** | Inunda servicios públicos con tráfico falso | Caídas, pérdida de ventas, daño reputacional |
| **Ransomware** | Cifra archivos críticos para extorsionar | Tiempo de inactividad, recuperación, fugas |
| **Cryptomining** | Secuestra claves para minar criptomonedas | Facturas sorpresa y lentitud |
| **Malware y virus** | Software dañino que roba o altera datos | Fraude, limpieza e interrupciones |
| **Phishing** | Engaños para capturar credenciales | Robo de cuenta, entrada habitual de ransomware |
| **Mala configuración** | Buckets públicos o ACLs excesivas | Brecha accidental y multas regulatorias |
| **Terceros inseguros** | Proveedores débiles usados como entrada | Compromiso en cadena de suministro |
| **Daño físico** | Fuego, inundación, corte eléctrico o robo | Caída de hardware y pérdida de datos |
| **Ataques a LLM / IA** | Inyección de prompts, fuga de datos, abuso | PII expuesta o respuestas dañinas |

## Responsabilidad compartida, tríada CIA y cifrado en tres estados

En instalaciones propias, su organización protege absolutamente todo: cercas, generadores, switches, hipervisores, parches, aplicaciones y accesos. En Google Cloud, la seguridad es **compartida**: Google defiende centros físicos, hardware propio, red global de fibra y servicios administrados; el cliente gestiona **identidades, permisos IAM, configuraciones, código de aplicación y gobernanza de datos**. Los controles definidos por software mejoran la consistencia porque se aplican automáticamente en cientos de proyectos y registran auditorías inmutables por defecto.

Cinco pilares orientan toda conversación de seguridad en la nube:

- **Control**: conservar autoridad sobre quién accede a recursos, dónde residen los datos y cómo se gestionan claves criptográficas.
- **Cumplimiento**: satisfacer leyes, normativas de privacidad y estándares sectoriales con evidencia verificable.
- **Confidencialidad**: asegurar que solo entidades autorizadas lean registros sensibles.
- **Integridad**: garantizar datos precisos sin alteraciones indebidas (una dosis de receta alterada daña directamente al paciente).
- **Disponibilidad**: mantener sistemas operativos cuando personal y clientes los necesitan.

Los términos operativos clave incluyen **DLP** (descubrir y proteger datos sensibles con **Sensitive Data Protection**), **acceso privilegiado**, **privilegio mínimo**, **arquitectura zero trust** (verificar identidad, dispositivo y contexto en cada petición sin importar la red), **seguridad por defecto**, **postura de seguridad**, **resiliencia cibernética**, **firewalls** y **cifrado**.

| Estado del dato | Dónde reside | Protección predeterminada / adicional en Google Cloud |
|---|---|---|
| **En reposo (at rest)** | Discos, Cloud Storage, BigQuery, Cloud SQL | **Cifrado por defecto**; claves administradas por cliente opcionales (**Cloud KMS**) |
| **En tránsito (in transit)** | En tránsito entre usuarios, apps o regiones | **TLS** para HTTPS a servicios de Google Cloud, con controles propios para cada enlace a la aplicación |
| **En uso (in use)** | Cargado en CPU/RAM durante el procesamiento | **Confidential Computing** ayuda a proteger por hardware la memoria de las VM compatibles durante el procesamiento |

Para el portal de la cadena, verifique cada conexión. El HTTPS público puede terminar en un balanceador de carga. El enlace del balanceador a la aplicación requiere su propia protección. Registre el origen, el destino, el protocolo y el equipo que administra cada certificado.

## Hábitos operativos diarios y resiliencia cibernética

Las juntas entienden mejor los marcos cuando se traducen a hábitos concretos:

- **Prevenir malas configuraciones antes de desplegar**: aplique **Organization Policies** en la raíz o carpeta (bloquear buckets públicos, prohibir IPs externas en bases internas, fijar regiones aprobadas) para que errores humanos fallen de forma segura.
- **Proteger claves con intención**: Google cifra en reposo por defecto; sectores regulados que exigen revocación independiente adoptan **claves administradas por el cliente (CMEK)** en **Cloud KMS** o gestión externa de claves (EKM).
- **Frenar cryptomining y robo de claves**: imponga privilegio mínimo en cuentas de servicio, elimine claves JSON estáticas descargadas en portátiles, exija **verificación en 2 pasos (2SV)** y configure alertas de presupuesto en **Cloud Billing**.
- **Proteger IA generativa**: trate prompts y documentos recuperados como entrada no confiable, despliegue **Model Armor** frente a inyección de prompts y acote los permisos de agentes conectados.

La **resiliencia cibernética** mide qué tan rápido detecta anomalías, contiene cuentas comprometidas y restaura servicios críticos con **respaldos multirregión inmutables probados**. Defina propiedad clara en una matriz RACI y combine revisiones semanales de **Security Command Center** con simulacros regulares de recuperación ante desastres.

## Convertir principios de seguridad en evidencia auditable

Las juntas directivas y los reguladores no aceptan declaraciones vagas como "todo está cifrado". Documente estándares claros de rotación de claves, retención de **Cloud Audit Logs**, revisiones trimestrales de permisos **IAM** y pruebas periódicas de restauración de respaldos. Confirmar cada trimestre que los equipos cierran hallazgos críticos a tiempo transforma la migración a la nube en una mejora medible de seguridad frente al cuarto de servidores original.

## Mapa de riesgos de una página para la junta de farmacias

```text
Riesgo                       Protección principal de Google Cloud             Responsable
---------------------------  ------------------------------------------  -------------
Phishing -> ransomware       Verificación en 2 pasos, filtrado de correo, DR Equipo de TI / SecOps
Bucket de almacenamiento público La política de organización bloquea el acceso público + SCC Equipo de Cloud
Minería de criptomonedas con claves filtradas Mínimo privilegio, sin claves estáticas, presupuestos Equipo de Cloud
DDoS al portal de pacientes  Cloud Armor en el perímetro global de Google    Equipo de Cloud
Filtración de datos de recetas Sensitive Data Protection + cifrado predeterminado Propietario de datos
Desastre físico en centro de datos Alta disponibilidad multizona + copias entre regiones Equipo de Cloud
Inyección de instrucciones al chatbot Filtrado de instrucciones y respuestas de Model Armor Equipo de IA
```

Convierta estos conceptos en hábitos: aplique **Organization Policies** preventivas (bloquear buckets públicos y fijar regiones), adopte **CMEK** con Cloud KMS si la regulación lo exige, elimine claves estáticas JSON, revise hallazgos de **Security Command Center** semanalmente y practique simulacros de recuperación periódicos con una matriz clara de responsabilidad compartida.

:::predict Un equipo cifra registros en reposo en Cloud SQL y usa TLS en tránsito, pero el regulador exige también protección mientras los cálculos se ejecutan en memoria RAM. Qué capacidad cierra ese tercer estado?
**Confidential Computing.** El cifrado de memoria respaldado por hardware protege los **datos en uso** durante su ejecución activa en la CPU.
:::

:::warning El cifrado en reposo nunca detiene un bucket público mal configurado
El cifrado por defecto protege contra robo físico de discos, **no** contra una política IAM que permita descargas anónimas con `allUsers`. Combine cifrado con **privilegio mínimo**, **Organization Policies** y **Security Command Center**.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-5.1
Reconozca **amenazas** (incluidos **cryptomining**, **mala configuración** y **ataques a LLM**), contraste seguridad **local vs. compartida**, distinga **confidencialidad, integridad y disponibilidad** y mapee **cifrado en reposo**, **TLS en tránsito** y **Confidential Computing en uso**.
:::
