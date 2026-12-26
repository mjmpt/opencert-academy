---
id: cdl-l-5.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.2]
lang: pt-br
title: "Produtos de proteção de rede e de dados, e como o Google Cloud conquista confiança"
summary: "O que Cloud VPC, firewalls, Cloud VPN, Cloud Interconnect, Cloud Armor, Identity-Aware Proxy, Certificate Manager, Cloud Logging, IAM, Sensitive Data Protection e Confidential Computing fazem, e como relatórios de transparência, auditorias, soberania e residência de dados construem confiança."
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

:::brief Perguntas regulatórias antes de migrar uma seguradora alemã
Uma seguradora precisa conectar a matriz com alta largura de banda privada, proteger o portal público contra DDoS e ataques web, liberar acesso interno sem VPN e provar conformidade com fronteiras da UE.
:::

## Produtos de segurança de rede e conectividade híbrida

- **Cloud VPC** e **firewalls** isolam e filtram tráfego L3/L4.
- **Cloud VPN (IPsec)** usa a internet pública; **Cloud Interconnect** (**Dedicated** ou **Partner**) entrega link privado de alta capacidade.
- **Cloud Armor** protege contra **DDoS** e **WAF**; **Identity-Aware Proxy (IAP)** entrega acesso zero trust sem VPN; **Certificate Manager** automatiza TLS.
- **Sensitive Data Protection** mascara/tokeniza PII; **Confidential Computing** protege dados em uso.
- Confiança apoiada em **auditorias de terceiros**, **Compliance Reports Manager**, **Transparency Reports**, **residência de dados** (**Assured Workloads**) e **soberania digital**.

```text
Conectividade:
  Datacenter da matriz -> Partner Interconnect (dois links redundantes para europe-west3)
  Filiais               -> Cloud VPN (caminho de contingência IPsec)

Perímetro e rede:
  1 VPC global; sub-redes regionais somente em europe-west3 e europe-west4
  Firewall de entrada: negar tudo, exceto HTTPS 443 das faixas do balanceador de carga
  Portal público:    Application Load Balancer + Cloud Armor (DDoS + WAF)
  Certificados TLS: Certificate Manager com renovação automática

Equipe e dados:
  App de reguladores: Identity-Aware Proxy (dispositivos gerenciados + grupo claims-adjusters)
  Dados não prod.: Sensitive Data Protection mascara PII real dos segurados
  Auditoria e UE:   Cloud Logging (arquivo de 1 ano) + limite da UE do Assured Workloads
                    Relatórios ISO 27001 / SOC 2 obtidos no Compliance Reports Manager
```


## Como o Google Cloud conquista e comprova confiança

Uma rede Virtual Private Cloud, ou VPC, fornece uma rede lógica para recursos do Google Cloud. Sub-redes, rotas e regras de firewall definem onde recursos se comunicam. Regras de firewall filtram tráfego de rede em camadas como endereços, protocolos e portas. Elas não entendem por si só se uma solicitação HTTP contém uma injeção SQL ou um script malicioso.

Cloud VPN cria túneis IPsec pela internet pública entre redes. É uma opção para conectividade híbrida quando a capacidade da internet atende ao requisito. Cloud Interconnect liga a rede local ao Google Cloud por uma conexão privada. Dedicated Interconnect e Partner Interconnect têm arranjos de conectividade diferentes. A escolha depende de capacidade, disponibilidade, locais atendidos e planejamento operacional. Links redundantes reduzem o risco de uma única conexão interromper o acesso.

Para a seguradora, uma conexão privada de alta capacidade entre datacenter e nuvem favorece Interconnect. Escritórios menores podem usar VPN. Uma rota de contingência deve ser testada, pois uma conexão anunciada como backup que nunca foi exercitada pode não funcionar no incidente.

## Escolhendo entre Cloud VPN e Cloud Interconnect

Cloud Armor oferece proteção contra DDoS e regras de Web Application Firewall para tráfego de aplicações web. Normalmente fica associado a um balanceador compatível. Ele ajuda a reduzir tráfego malicioso antes de chegar ao aplicativo, mas não substitui validação de entrada, autorização ou correções no código.

Identity-Aware Proxy (IAP) controla o acesso a aplicações com base na identidade e no contexto, permitindo que usuários internos acessem recursos sem expor uma VPN ampla. A organização ainda precisa manter grupos, dispositivos e permissões atualizados. Certificate Manager administra certificados TLS usados por serviços suportados, ajudando a equipe a padronizar o ciclo de vida e a renovação.

Sensitive Data Protection ajuda a descobrir, classificar e transformar dados sensíveis, por exemplo mascarando ou tokenizando identificadores pessoais. Confidential Computing protege dados enquanto são processados em ambientes compatíveis. Esses controles atendem riscos diferentes: mascaramento trata exposição de valores, enquanto computação confidencial trata a proteção durante o uso. A política deve indicar quais dados podem ser copiados para ambientes de teste e quem pode consultar dados originais.

## Protegendo aplicativos públicos, consoles internos e dados sensíveis

Clientes precisam de evidências para avaliar como um provedor protege sua infraestrutura. Google Cloud publica materiais de conformidade e relatórios que apoiam avaliações de controles. Compliance Reports Manager ajuda a localizar documentação relevante. Auditorias de terceiros e certificações não substituem a avaliação dos controles que o cliente configura na própria organização.

Residência de dados descreve onde determinados dados são armazenados ou processados conforme a configuração e o serviço. Assured Workloads pode ajudar organizações a aplicar controles para requisitos de residência e conformidade em ambientes compatíveis. Soberania digital pode envolver requisitos legais, acesso administrativo, chaves e supervisão, além da localização. Não trate uma região escolhida como prova suficiente de conformidade. Verifique o serviço, a configuração e a regra aplicável.

Transparency Reports fornecem informações sobre solicitações governamentais de dados e outras práticas de transparência. Para uma análise de risco, o DPO e o jurídico devem comparar os compromissos documentados com as obrigações da seguradora. O time técnico precisa registrar quais workloads usam cada fronteira, quais dados são sensíveis e como os acessos são auditados.

## Construindo confiança de auditoria com Assured Workloads e transparência

Um controle de segurança precisa continuar válido depois da implantação inicial. Antes de uma mudança de rede, revise origem, destino, protocolo, rota e responsável. Confirme se uma regra de firewall realmente precisa de amplo acesso. Antes de migrar um dataset, valide região e classificação dos dados. Registre exceções temporárias com data de expiração e dono.

Durante uma janela de mudança, use logs para confirmar quem alterou a política e se a aplicação continuou disponível. Teste o acesso administrativo por IAP e valide a renovação dos certificados. Confirme que os relatórios de auditoria necessários estão acessíveis a quem prepara evidências. Uma revisão periódica encontra permissões e rotas antigas que sobreviveram à finalidade original.

## Operacionalizando verificações de confiança durante mudanças

No exemplo, a matriz usa Partner Interconnect redundante e escritórios usam Cloud VPN. O portal externo fica atrás de um balanceador com Cloud Armor. O acesso de ajustadores passa por IAP com grupos gerenciados. Sensitive Data Protection mascara dados reais em ambientes não produtivos. Assured Workloads e a configuração de região apoiam a análise dos requisitos europeus. Esses componentes formam um plano de arquitetura, mas a equipe ainda precisa verificar se cada serviço e configuração atende aos controles jurídicos e contratuais aplicáveis.

A equipe documenta os fluxos de dados, as responsabilidades compartilhadas com o fabricante, os logs retidos e o processo de resposta a incidentes. Assim, perguntas de auditoria podem ser respondidas com uma configuração identificável e evidências, em vez de uma promessa genérica de que a nuvem é segura.

## Desenhando a landing zone da seguradora alemã

A seguradora pode começar com uma VPC definida, sub-redes nas regiões aprovadas e fluxos documentados. O portal público recebe HTTPS por um balanceador protegido por Cloud Armor. O acesso administrativo passa por IAP e grupos de ajustadores. Dados não produtivos são mascarados antes do uso. O desenho identifica os sistemas locais, a conexão redundante e os responsáveis por cada rota. Essa landing zone dá uma base revisável para novas aplicações, sem presumir que uma configuração inicial atende a toda obrigação regulatória.
:::predict Um banco precisa de 20 Gbps privados sem passar pela internet pública. Cloud VPN ou Cloud Interconnect?
**Cloud Interconnect** (**Dedicated** ou **Partner**).
:::

:::warning Firewalls de rede não bloqueiam SQLi nem XSS
Use **Cloud Armor (WAF)** junto ao balanceador externo.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-5.2b
Associe **VPC, firewalls, VPN, Interconnect, Cloud Armor, IAP, Certificate Manager, Sensitive Data Protection** e **Assured Workloads / Compliance Reports Manager**.
:::
