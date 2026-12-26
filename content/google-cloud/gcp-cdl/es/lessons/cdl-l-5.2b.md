---
id: cdl-l-5.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.2]
lang: es
title: "Productos de protección de red y datos, y cómo Google Cloud se gana la confianza"
summary: "Qué hacen Cloud VPC, firewalls, Cloud VPN, Cloud Interconnect, Cloud Armor, Identity-Aware Proxy, Certificate Manager, Cloud Logging, IAM, Sensitive Data Protection y Confidential Computing, y cómo los informes de transparencia, auditorías, soberanía y residencia de datos construyen confianza."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/vpc
    title: "VPC networks (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["VPC network", "firewall"]
  - url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
    title: "Cloud VPN overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud VPN", "IPsec"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Dedicated Interconnect", "Partner Interconnect"]
  - url: https://cloud.google.com/armor/docs/cloud-armor-overview
    title: "Cloud Armor overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["DDoS", "WAF"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Identity-Aware Proxy"]
  - url: https://cloud.google.com/certificate-manager/docs/overview
    title: "Certificate Manager overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Certificate Manager"]
  - url: https://cloud.google.com/security/compliance
    title: "Compliance resource center (Google Cloud)"
    checked: 2026-11-24
    expect: ["compliance", "Compliance Reports Manager"]
  - url: https://cloud.google.com/assured-workloads/docs/overview
    title: "Assured Workloads overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Assured Workloads", "data residency"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Preguntas regulatorias y del DPO antes de migrar una aseguradora alemana
Una aseguradora alemana prepara la migración de su plataforma de pólizas a Google Cloud. El comité de empresa, el delegado de protección de datos (DPO) y los reguladores financieros exigen respuestas concretas: enlaces privados de alto caudal hacia la sede, defensa DDoS y web para el portal público, acceso remoto sin VPN para peritos, límites estrictos en la UE y evidencia verificable de cumplimiento.
:::

## Productos de seguridad de red y conectividad híbrida

| Requisito de negocio | Producto Google Cloud | Característica operativa clave |
|---|---|---|
| Red privada aislada en nube | **Cloud VPC** | Red global definida por software con subredes regionales |
| Permitir/bloquear por IP, puerto, tag | **VPC Firewall rules / policies** | Denegación por defecto entrante y filtrado con estado |
| Enlace cifrado por internet | **Cloud VPN** | Túnel **IPsec**; despliegue rápido y caudal moderado |
| Enlace privado de alto caudal | **Cloud Interconnect** | **Dedicated** (físico) o **Partner** (operador); evita internet público |
| Detener DDoS y SQLi/XSS en el borde | **Cloud Armor** | Defensa DDoS global + **WAF** tras balanceadores |
| Acceso zero trust sin VPN | **Identity-Aware Proxy (IAP)** | Evalúa identidad y contexto de dispositivo por sesión |
| Ciclo de vida TLS automatizado | **Certificate Manager** | Emisión y renovación automática de certificados HTTPS |

Junto a ellos operan **IAM**, **Cloud Logging**, **Sensitive Data Protection** (descubre, clasifica y enmascara/tokeniza PII) y **Confidential Computing** (cifra datos en uso dentro de memoria CPU).

## Cómo Google Cloud demuestra y gana confianza

| Pregunta del DPO / regulador | Mecanismo de verificación en Google Cloud |
|---|---|
| Sigue Google controles rigurosos? | **Auditorías de terceros** (ISO/IEC 27001, SOC 1/2/3, PCI DSS) |
| Dónde descargan reportes firmados? | **Compliance Reports Manager** en el centro de cumplimiento |
| Cómo se tratan pedidos gubernamentales? | **Transparency Reports** y políticas legales publicadas |
| Pueden los datos quedarse en la UE? | **Residencia de datos** aplicada con **Assured Workloads** |
| Conservamos control de claves y acceso? | **Soberanía digital** (CMEK, acceso regional, personal) |

La **residencia de datos** indica *dónde* se almacenan físicamente los registros; la **soberanía digital** abarca un control más amplio sobre acceso, operaciones, claves criptográficas y software.

## Elegir entre Cloud VPN y Cloud Interconnect

Conectar oficinas o centros locales a una **Cloud VPC** depende del caudal, la latencia y las reglas de cumplimiento:

- **Cloud VPN**: levanta túneles **IPsec** cifrados sobre el internet público. Ideal para sucursales, pilotos rápidos, rutas de respaldo y tráfico moderado variable, con bajo tiempo de despliegue.
- **Dedicated Interconnect**: entrega enlaces físicos privados de fibra (10 Gbps o 100 Gbps) en colocación entre su enrutador y la red de Google sin tocar internet público, con menor latencia y costo de egreso reducido.
- **Partner Interconnect**: brinda conectividad privada de alto caudal mediante un operador asociado cuando su centro de datos no está en colocación Google o necesita capacidades menores a 10 Gbps.

Muchas empresas reguladas combinan **enlaces redundantes Partner o Dedicated Interconnect** como transporte principal y **Cloud VPN** como respaldo económico.

## Proteger aplicaciones públicas, consolas internas y datos sensibles

Las defensas modernas escalonan controles específicos: **Cloud Armor** absorbe inundaciones **DDoS** y aplica reglas **WAF** (SQLi, XSS, límites geográficos) frente a balanceadores externos; **Identity-Aware Proxy (IAP)** impone acceso **zero trust** verificando identidad y dispositivo en cada sesión interna sin VPN amplia; **Certificate Manager** automatiza emisión, despliegue y renovación de certificados TLS; **Sensitive Data Protection** descubre identificadores personales (tarjetas, IDs, datos médicos) y los **enmascara, redacta o tokeniza** en entornos analíticos o de prueba; y **Confidential Computing** cifra **datos en uso** en enclaves de memoria CPU.

## Confianza verificable con Assured Workloads y transparencia

Los auditores exigen evidencia descargable, no promesas. **Assured Workloads** envuelve carpetas en límites automáticos de **residencia de datos**, acceso transparente y estándares criptográficos para impedir despliegues accidentales fuera de la UE. Desde **Compliance Reports Manager** se descargan reportes vigentes **ISO/IEC 27001, SOC 1/2/3 y PCI DSS**, mientras los **Transparency Reports** detallan cómo Google tramita requerimientos gubernamentales. Configure alertas en **Cloud Monitoring** y **SCC** ante reglas `0.0.0.0/0`, desactivaciones de **Cloud Armor** o cambios en **Sensitive Data Protection**, y revise cada trimestre capacidad VPN/Interconnect y certificados vigentes.

## Preparar auditorías continuas y proteger la soberanía operativa

En sectores altamente regulados como seguros, banca o salud, la preparación de auditoría debe ser continua en lugar de una carrera anual. Conservar un repositorio central de reportes descargados desde **Compliance Reports Manager**, vincular **Cloud Logging** a depósitos inmutables con retención conforme a la ley y validar mensualmente límites regionales de **Assured Workloads** garantiza que tanto los reguladores externos como el delegado de protección de datos reciban evidencia exacta y verificable en horas.

Recuerde también probar la conmutación por error entre enlaces **Cloud Interconnect** y túneles de respaldo **Cloud VPN** dentro de ventanas programadas para asegurar continuidad operativa si un proveedor de telecomunicaciones sufre una interrupción regional.

## Diseño de la landing zone para la aseguradora alemana

```text
Conectividad:
  Centro de datos de la sede -> Partner Interconnect (dos enlaces redundantes a europe-west3)
  Oficinas sucursales -> Cloud VPN (ruta de conmutación por error IPsec)

Perímetro y redes:
  1 VPC global; subredes regionales estrictamente dentro de europe-west3 y europe-west4
  Firewall de entrada: denegar todo excepto HTTPS 443 desde rangos del balanceador de carga
  Portal público: Application Load Balancer + Cloud Armor (DDoS + WAF)
  Certificados TLS: Certificate Manager con renovación automática

Personal y datos:
  App de peritos: Identity-Aware Proxy (dispositivos administrados + grupo claims-adjusters)
  Datos no productivos: Sensitive Data Protection enmascara la información personal identificable real de los asegurados
  Auditoría y zona UE: Cloud Logging (archivo de 1 año) + límite de Assured Workloads para la UE
                    Informes ISO 27001 / SOC 2 obtenidos de Compliance Reports Manager
```

Configure alertas automáticas en **Cloud Monitoring** y **SCC** ante reglas `0.0.0.0/0`, desactivaciones de **Cloud Armor** o cambios en **Sensitive Data Protection**, y revise cada trimestre métricas de capacidad VPN/Interconnect junto con reportes actualizados de cumplimiento.

:::predict Un banco enlaza dos centros de datos exigiendo 20 Gbps privados garantizados sin tocar el internet público. Debe elegir Cloud VPN o Cloud Interconnect?
**Cloud Interconnect** (**Dedicated** o **Partner Interconnect**). **Cloud VPN** usa IPsec sobre el internet público para caudal moderado, mientras **Cloud Interconnect** ofrece enlaces privados de alto ancho de banda.
:::

:::warning Los firewalls de red no bloquean inyección SQL ni XSS
Las reglas de **VPC firewall** filtran capas 3/4 (IPs, puertos, protocolos). Defender aplicaciones web contra **DDoS y ataques OWASP** requiere **Cloud Armor** (WAF) asociado al balanceador externo.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-5.2b
Asocie **Cloud VPC**, **firewalls**, **Cloud VPN (IPsec)**, **Cloud Interconnect**, **Cloud Armor (DDoS/WAF)**, **IAP (zero trust sin VPN)** y **Certificate Manager**. Distinga **residencia de datos** de **soberanía digital** y recuerde **Transparency Reports**, **Compliance Reports Manager**, **auditorías externas** y **Assured Workloads**.
:::
