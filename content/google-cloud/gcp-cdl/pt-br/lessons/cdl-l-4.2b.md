---
id: cdl-l-4.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.2]
lang: pt-br
title: "Desenvolvimento moderno de aplicações e produtos para nuvem híbrida e multicloud"
summary: "Por que microsserviços e serviços gerenciados aceleram as entregas e cortam custos, e quais produtos do Google Cloud funcionam em ambientes híbridos e multicloud (GKE Enterprise, AlloyDB Omni, BigQuery Omni, Cloud SQL, Looker)."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-hybrid-cloud
    title: "What is hybrid cloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["hybrid cloud"]
  - url: https://cloud.google.com/learn/what-is-multicloud
    title: "What is multicloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["multicloud"]
  - url: https://cloud.google.com/alloydb/omni/docs/overview
    title: "AlloyDB Omni overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["AlloyDB Omni"]
  - url: https://cloud.google.com/bigquery/docs/omni-introduction
    title: "Introduction to BigQuery Omni (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["BigQuery Omni", "AWS", "Azure"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/looker/docs/intro
    title: "Looker documentation introduction (Google Cloud)"
    checked: 2026-11-24
    expect: ["Looker"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Entregas trimestrais e dados divididos em três ambientes
Um banco europeu atualiza seu app móvel só quatro vezes ao ano devido a um monólito rígido. Regras nacionais mantêm dados principais no país, e uma operação adquirida guarda logs em outra nuvem pública. Você precisa publicar semanalmente, respeitar residência local e analisar tudo sem copiar terabytes.
:::

| Produto | Ambientes | Valor principal |
|---|---|---|
| **GKE Enterprise** | Google Cloud, local, AWS, Azure | Frota Kubernetes unificada com política central |
| **AlloyDB Omni** | Local, edge, outras nuvens | Desempenho PostgreSQL do AlloyDB onde os dados estão |
| **BigQuery Omni** | **Amazon S3** e **Azure Blob** | Consulta SQL **no local** sem cópias pesadas |
| **Cloud SQL** | Google Cloud + híbrido | Motores padrão portáteis MySQL, PostgreSQL, SQL Server |
| **Looker** | Múltiplos bancos e nuvens | Camada semântica unificada |

```text
Mobile banking services (independent weekly releases):
  accounts-svc       -> GKE (Google Cloud)       weekly CI/CD deployments
  payments-svc       -> GKE (Google Cloud)       auto-scales on payday peaks
  notifications-svc  -> Cloud Run                scales to zero overnight

Regulated core customer database (must remain on premises in country):
  AlloyDB Omni inside domestic datacenter
  On-prem Kubernetes nodes managed under the same GKE Enterprise fleet

Acquired card business (resides in another public cloud):
  Raw logs stay inside existing cloud object storage
  BigQuery Omni runs SQL analytics directly in place (zero data egress copy)

Unified executive reporting:
  Looker semantic model spanning BigQuery, BigQuery Omni, and AlloyDB Omni
  Single canonical definition of "active customer" across every business unit
```


## Como o desenvolvimento moderno de aplicações acelera o negócio

Aplicações modernas costumam decompor uma experiência em serviços menores que podem ser desenvolvidos, implantados e escalados de forma independente. Uma alteração de texto no serviço de notificações não precisa esperar uma publicação trimestral de pagamentos. Esse desacoplamento reduz o tamanho de cada mudança e pode limitar o impacto de uma falha. Microservices não garantem esse resultado automaticamente: contratos claros, automação, monitoramento e responsabilidades de equipe precisam acompanhar a decomposição.

Serviços gerenciados e serverless diminuem o trabalho com servidores e patches para algumas cargas. Pipelines CI/CD repetíveis ajudam a compilar, testar e publicar código com menos etapas manuais. A equipe pode ajustar capacidade por serviço, em vez de escalar toda a aplicação por causa de uma tela concorrida. Isso favorece eficiência e custo previsível, desde que os limites e dependências estejam bem dimensionados.

| Modelo monolítico legado | Abordagem moderna | Benefício para o negócio |
|---|---|---|
| Uma versão grande a cada trimestre | Microservices com publicação independente | Mais velocidade e menor raio de impacto |
| Servidores e bancos autogerenciados | Serviços gerenciados e CI/CD | Menos tempo dedicado a patches repetitivos |
| Escala de toda a aplicação por uma tela concorrida | Escala individual por serviço | Melhor uso da capacidade e controle de custo |
| Uma falha pode interromper todo o portal | Isolamento entre serviços | Mais resiliência e escalabilidade |
| Checklist manual de implantação | Contêineres e pipelines automatizados | Operação mais repetível |

## Produtos do Google Cloud para ambientes híbridos e multicloud

Uma arquitetura híbrida combina recursos locais com serviços em nuvem. Uma arquitetura multicloud usa mais de um provedor público. Empresas podem manter dados localmente por exigência regulatória, conservar sistemas existentes ou integrar uma aquisição que já opera em outra nuvem. A meta não precisa ser mover tudo de uma vez. É possível modernizar a borda do aplicativo e manter um sistema central no local durante a transição.

GKE Enterprise ajuda a administrar frotas Kubernetes em Google Cloud, on premises e em nuvens como AWS e Azure, com políticas e operações mais consistentes. AlloyDB Omni oferece uma opção de banco compatível com PostgreSQL para ambientes em que dados precisam permanecer em datacenter, edge ou outra nuvem. BigQuery Omni executa consultas SQL sobre dados em locais compatíveis, como Amazon S3 e Azure Blob Storage, reduzindo a necessidade de copiar grandes volumes para análise.

Cloud SQL oferece mecanismos padrão como MySQL, PostgreSQL e SQL Server como serviço gerenciado no Google Cloud. Conectividade híbrida permite que aplicações locais alcancem serviços de nuvem, mas não transforma o banco em um produto que roda em qualquer ambiente. Looker pode fornecer uma camada semântica comum sobre fontes suportadas, mantendo definições de métricas consistentes entre áreas.

Contêineres OCI e interfaces abertas ajudam na portabilidade. Uma imagem de aplicação pode rodar em clusters Kubernetes diferentes, mas conectividade, armazenamento, identidade e operação continuam variando. Portabilidade reduz algumas dependências; não elimina o trabalho de segurança e suporte em cada ambiente.

## Arquitetura alvo para o banco europeu

O banco pode publicar contas e pagamentos em serviços separados no GKE da nuvem. Notificações podem usar Cloud Run se o perfil de tráfego justificar. AlloyDB Omni pode permanecer no datacenter nacional para os registros regulados. Os nós Kubernetes locais entram na mesma estratégia de gestão GKE Enterprise. Os logs da operação adquirida ficam no armazenamento de objetos da nuvem de origem e BigQuery Omni consulta esses dados onde estão, dentro das regiões compatíveis.

Looker apresenta métricas executivas com uma definição canônica de cliente ativo. A equipe de plataforma mantém templates, políticas e pipelines compartilhados. As equipes de produto usam esse caminho para fazer deploy semanal sem administrar três toolchains isolados. A arquitetura ainda requer conectividade protegida, monitoração consistente e acordos sobre quem responde por cada serviço.

## Trade-offs de híbrido e multicloud

Adotar duas ou três nuvens pode reduzir dependência de um fornecedor em alguns cenários, mas aumenta a quantidade de controles, auditorias, contratos e habilidades necessárias. Transferir dados entre nuvens pode gerar custo de egress e latência. Uma equipe pequena pode acabar mantendo funções equivalentes em várias plataformas sem benefício claro.

Prefira multicloud direcionado. Use contêineres padronizados quando a portabilidade trouxer valor. Mantenha processamento próximo a grandes conjuntos de dados para evitar movimentar dezenas de terabytes por rotina. Antes de programar uma consulta BigQuery Omni, confira a região compatível, o preço do processamento e o tamanho dos resultados que retornarão. Consultar no local não significa que todas as transferências e custos desaparecem.

Centralize definições de indicadores em Looker quando várias unidades precisam comparar churn, margem e cliente ativo. Padronize labels `owner`, `environment` e `cost-center` para que finanças acompanhe a economia total. Uma equipe de plataforma pode manter templates de contêiner, checagens CI/CD e políticas de frota, enquanto as equipes de produto continuam responsáveis pela aplicação.

## Modernização gradual em setores regulados

Bancos, seguradoras e serviços de saúde raramente migram o núcleo em uma única janela. Comece por um canal que não seja o registro central, como notificações ou envio de documentos. Implante esse serviço em Cloud Run ou GKE, conecte-o por APIs a sistemas locais e prove testes automáticos, observabilidade e rollback. Depois, use evidências de operação para decidir quais domínios podem ser modernizados.

Antes de ampliar, valide residência de dados, permissões, rotas de rede e procedimentos de recuperação. Uma aplicação não deve copiar informações reguladas para uma região sem aprovação. A migração incremental reduz o risco de uma interrupção bancária longa ou uma violação de conformidade, mas exige que as interfaces entre sistemas sejam documentadas e protegidas.

## Segurança, rede e custos em vários ambientes

Federação de identidade pode mapear o diretório corporativo aos principais do IAM e aos ambientes Kubernetes e contas de outras nuvens. O processo de desligamento deve remover o acesso em todos eles. Métricas, logs e alertas de SLO devem chegar a painéis usados pela equipe de plantão, mesmo que o serviço esteja no local ou em outra nuvem.

Acompanhe egress, custo por unidade e uso de recursos em todas as contas. Otimizar somente a fatura do Google Cloud pode esconder um aumento maior na outra nuvem. Revisões periódicas confirmam se as regras de residência e definições de Looker continuam corretas após aquisições ou reorganizações.

## Preparando as equipes

Antes de lançar GKE Enterprise, AlloyDB Omni ou BigQuery Omni em larga escala, escolha um pequeno time de plataforma. Ele mantém templates, atualizações de frota, baselines de políticas e runbooks de conectividade. As equipes de produto recebem ambientes de autosserviço e assumem o ciclo de vida de suas aplicações.

A revisão arquitetural trimestral pode verificar labels de residência, custo de egress, acesso federado e definições de métricas. O banco ganha agilidade quando a plataforma padroniza os controles e deixa cada squad publicar serviços com autonomia dentro dessas regras.

:::predict Um analista sugere copiar 40 TB toda noite do Amazon S3 para o BigQuery. Qual produto evita isso?
**BigQuery Omni**, que consulta dados **diretamente no AWS S3 ou Azure Blob Storage** sem cópia volumosa.
:::

:::warning Não adote microsserviços sem CI/CD e observabilidade
Dividir monólitos sem automação e dono claro aumenta a complexidade operacional.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-4.2b
Associe **GKE Enterprise**, **AlloyDB Omni**, **BigQuery Omni**, **Cloud SQL** e **Looker** a cenários híbridos e multicloud.
:::
