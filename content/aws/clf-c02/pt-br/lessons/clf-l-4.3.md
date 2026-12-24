---
id: clf-l-4.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.3]
lang: pt-br
title: "Recursos técnicos e planos de suporte da AWS"
summary: "Os planos de suporte atuais da AWS, o Trusted Advisor e o AWS Health, parceiros e o AWS Marketplace, onde encontrar documentação e respostas da comunidade, e como denunciar abuso."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/awssupport/latest/user/aws-support-plans.html
    title: "AWS Support plans (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["AWS Business Support+", "AWS Enterprise Support", "AWS Unified Operations", "24x7 phone, web, and chat"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/support-plans-eos.html
    title: "Developer, Business, and Enterprise On-Ramp end of support (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["January 1, 2027", "throughout 2026", "AWS GovCloud (US) Region"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["save money", "Service Limits category", "all Trusted Advisor checks"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Health Dashboard", "Amazon EventBridge", "AWS Health API"]
  - url: https://docs.aws.amazon.com/health/latest/ug/cloud-watch-events-integration.html
    title: "Configuring Amazon EventBridge for AWS Health (AWS documentation)"
    checked: 2026-12-24
    expect: ["specific AWS Health events", "when events change"]
  - url: https://docs.aws.amazon.com/marketplace/latest/buyerguide/what-is-marketplace.html
    title: "What is AWS Marketplace? (AWS documentation)"
    checked: 2026-12-24
    expect: ["third-party software"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["AWS Support plans", "AWS knowledge center", "AWS Trust and Safety team"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/support/describe-services.html
    title: "AWS CLI reference: describe-services"
    checked: 2026-12-24
    expect: ["--service-code-list", "SubscriptionRequiredException"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Cenário

Uma rede de varejo roda o sistema de checkout na AWS. No mês passado, um problema de banco de dados às 3 da manhã teve de esperar até a manhã, porque a empresa só tinha o Basic Support e ninguém na AWS podia ser acionado para um caso técnico. As lojas perderam quatro horas de pagamentos com cartão. O CTO agora quer ajuda técnica 24 horas por dia para produção, um contato nomeado na AWS para revisões de arquitetura antes da temporada de fim de ano, uma forma de ver incidentes do lado da AWS que afetam os recursos da empresa, e uma lista de onde os engenheiros devem procurar antes de abrir um caso. O gerente de nuvem recebe o chamado.

## O que você precisa saber

### Planos de suporte da AWS (linha atual)

| Plano | Principais recursos |
|---|---|
| **Basic** | Incluído em todas as contas. Ajuda com conta e faturamento, aumentos de cotas de serviço, documentação, whitepapers, AWS re:Post, verificações básicas do Trusted Advisor, AWS Health Dashboard |
| **AWS Business Support+** | Suporte técnico 24x7 com ajuda baseada em IA que conhece o seu ambiente e acesso a engenheiros da AWS. Verificações completas do Trusted Advisor |
| **AWS Enterprise Support** | Tudo o que está acima, mais um **gerente técnico de conta (TAM)** designado, resposta mais rápida para casos críticos para o negócio e o AWS Security Incident Response incluído |
| **AWS Unified Operations** | O nível mais alto, para operações de missão crítica com o maior nível de engajamento |

A documentação atual diferencia opções gerais de transição de planos legados e lista uma exceção para AWS GovCloud (US). Confira a elegibilidade da conta e da Região antes de tratar um nome legado como opção contratável.

### Escolhendo um plano

| Necessidade | Plano mais baixo que atende |
|---|---|
| Apenas perguntas de faturamento e aumentos de cota | Basic |
| Casos técnicos 24x7 para produção | Business Support+ |
| Um TAM designado e revisões proativas | Enterprise Support |
| Operações de missão crítica com o maior engajamento | Unified Operations |

### AWS Trusted Advisor

O **AWS Trusted Advisor** inspeciona o seu ambiente da AWS e faz recomendações quando há oportunidades de economizar dinheiro, melhorar a disponibilidade e o desempenho do sistema, ou ajudar a fechar brechas de segurança. As categorias incluem otimização de custos, desempenho, segurança, tolerância a falhas, limites de serviço (cotas) e excelência operacional. O Basic inclui um conjunto básico de verificações; o Business Support+ e os níveis superiores têm todas as verificações e podem usá-las pela API de Suporte da AWS.

### AWS Health

O **AWS Health** oferece visibilidade contínua do estado dos seus recursos e dos serviços da AWS que você usa. O **AWS Health Dashboard** mostra eventos que afetam a sua conta, como uma queda em uma AZ, manutenção programada ou uma ação obrigatória, além do status geral dos serviços. A **API do AWS Health** permite automatizar respostas, por exemplo enviando eventos ao Amazon EventBridge e daí a um canal de chat.

### Encontrando respostas antes de abrir um caso

| Recurso | O que oferece |
|---|---|
| **Documentação da AWS** e **whitepapers** | Referência oficial de cada serviço, e orientação de arquitetura |
| **AWS Prescriptive Guidance** | Estratégias, guias e padrões testados para migrações e arquiteturas |
| **AWS Knowledge Center** | Respostas para as perguntas de suporte mais frequentes |
| **AWS re:Post** | Perguntas e respostas da comunidade, com especialistas da AWS participando |
| **Blogs da AWS** e **AWS Skill Builder** | Notícias, exemplos e treinamento |

### Parceiros e Marketplace

- A **AWS Partner Network (APN)** inclui **integradores de sistemas**, parceiros de consultoria que projetam, migram e operam cargas de trabalho, e **fornecedores independentes de software (ISVs)** que vendem software que roda ou se integra à AWS. Os parceiros recebem treinamento, certificação e outros benefícios.
- O **AWS Marketplace** é um catálogo digital selecionado de software, dados e serviços de terceiros que você pode encontrar, comprar, implantar e gerenciar na AWS. As cobranças aparecem na sua fatura da AWS, e ele oferece ferramentas de gestão de custos, governança e direitos de uso.
- O **AWS Professional Services** e os **arquitetos de soluções da AWS** são os especialistas próprios da AWS para projetos maiores e orientação de design.

### Denunciando abuso

Se recursos da AWS forem usados para abuso, como spam, varredura de portas, negação de serviço ou conteúdo ilegal, você denuncia à **equipe de Confiança e Segurança da AWS (AWS Trust and Safety)**, sejam os recursos seus ou de outro cliente.

## Como funciona na prática


```bash
aws support describe-services \
  --region us-east-1 \
  --query 'services[].{Name:name,Code:code,Categories:categories[].code}' \
  --output json
```


O gerente de nuvem escreve a decisão sobre suporte.

### Abrindo um caso às 3 da manhã

Com o novo plano, o engenheiro de plantão abre o **Support Center**, escolhe suporte técnico, o serviço (Amazon RDS) e a severidade que corresponde ao impacto na produção. O caso também pode ser aberto pela CLI:

A API de Suporte da AWS usada por este comando exige um plano de suporte pago.

### Roteando eventos do AWS Health

A equipe cria uma regra do EventBridge que captura eventos do AWS Health para RDS e EC2 e os envia a um tópico do SNS para o canal de plantão. Quando a AWS agenda manutenção em um host de banco de dados, a equipe fica sabendo com dias de antecedência, em vez de durante o incidente.

### A lista de primeiras paradas dos engenheiros

Antes de abrir um caso, os engenheiros verificam o AWS Health Dashboard em busca de um evento do lado da AWS, depois o Knowledge Center e a documentação da AWS para a mensagem de erro, e depois o re:Post. A revisão de arquitetura de fim de ano é agendada com o TAM, que também organiza uma revisão dos achados do Trusted Advisor.

### Confirmar a linha atual de suporte e ler o catálogo

A linha geral atual listada pela AWS inclui **Basic**, **AWS Business Support+**, **AWS Enterprise Support** e **AWS Unified Operations**. Conforme a documentação consultada em 24 de dezembro de 2026, clientes existentes no Developer Support e no Business Support clássico podem manter esses planos ou optar por upgrade antes de 1º de janeiro de 2027. Clientes do Enterprise On-Ramp estão sendo transferidos ao Enterprise Support durante renovações ou em lotes ao longo de 2026, com aviso prévio por e-mail. Não apresente esses nomes legados como opções novas em uma Região comercial comum. A AWS lista uma exceção para **AWS GovCloud (US)**, onde os planos legados Developer, Business e Enterprise On-Ramp continuam disponíveis.

A leitura `aws support describe-services` retorna nomes de serviço, códigos e categorias que podem ser usados para preparar um caso. Ela consulta o catálogo e não abre um chamado. No cenário, a equipe escolhe Amazon RDS e uma categoria adequada ao impacto; o direito a caso técnico depende do plano contratado. O AWS Health informa eventos que afetam serviços ou recursos e pode encaminhá-los por EventBridge. O Trusted Advisor analisa recomendações de configuração em categorias como custo, desempenho, segurança, tolerância a falhas, limites e excelência operacional. Um evento Health não é uma recomendação do Trusted Advisor, e nenhum dos dois substitui a resposta de um engenheiro de suporte.


:::brief Indisponibilidade de checkout às 03:00
Uma rede de varejo perdeu quatro horas de pagamentos durante uma falha de banco de dados. A empresa usa Basic Support, mas o plantonista precisa de assistência técnica para produção. A liderança também quer acompanhar eventos da AWS que afetam recursos e encontrar primeiro a documentação apropriada. Separe plano de suporte, eventos Health e recomendações do Trusted Advisor.
:::

:::predict Uma gerente pede dois controles: um alerta quando a AWS agenda uma mudança que afeta um recurso RDS e uma varredura recorrente em busca de armazenamento sem criptografia ou outras recomendações de configuração. Quais serviços atendem e qual fato sobre o plano importa para abrir um caso técnico?
Use **AWS Health** para eventos que afetam recursos e **AWS Trusted Advisor** para recomendações de configuração. Um caso técnico exige um plano de suporte pago que conceda esse direito.
:::

:::warning Não confunda evento, recomendação e resposta de engenheiro
AWS Health informa eventos da AWS que afetam a conta; Trusted Advisor aponta oportunidades na configuração; Support conecta o cliente a assistência conforme o plano. Um não substitui os outros.
:::

:::exam-lens Objetivo CLF-C02 clf-4.3: identificar recursos técnicos e opções de suporte
Compare os planos comerciais atuais, reconheça a exceção AWS GovCloud (US), diferencie Health de Trusted Advisor e escolha documentação, Knowledge Center, re:Post, parceiros ou Support conforme o trabalho.
:::

## Armadilhas comuns

- **Esperar casos técnicos no plano Basic.** O Basic cobre ajuda com conta e faturamento; o suporte técnico exige um plano pago.
- **Esperar um TAM no Business Support+.** Um TAM designado vem com o Enterprise Support e níveis superiores.
- **Usar nomes antigos de planos.** Developer, Business e Enterprise On-Ramp estão terminando; aprenda a linha atual.
- **Confundir o Trusted Advisor com o AWS Health.** O Trusted Advisor verifica a sua configuração; o AWS Health informa os eventos da AWS que afetam você.
- **Denunciar abuso apenas por meio de um caso de suporte.** As denúncias de abuso vão para a equipe de Confiança e Segurança da AWS.

## Foco do exame

- Compare os planos de suporte atuais da AWS e escolha o mais baixo que atenda a uma necessidade.
- Saiba o que o Trusted Advisor verifica e quais planos recebem o conjunto completo.
- Reconheça o AWS Health Dashboard e a API do AWS Health para eventos que afetam os seus recursos.
- Identifique a documentação, o Prescriptive Guidance, o Knowledge Center e o re:Post como recursos de autoajuda.
- Explique os papéis da APN, dos integradores de sistemas, dos ISVs, do AWS Marketplace e da equipe de Confiança e Segurança.

## Resumo

- Planos atuais: Basic, Business Support+, Enterprise Support e Unified Operations.
- O Business Support+ acrescenta ajuda técnica 24x7; o Enterprise Support acrescenta um TAM designado.
- O Trusted Advisor recomenda mudanças em custo, desempenho, segurança, tolerância a falhas e limites.
- O AWS Health mostra eventos da AWS que afetam a sua conta e pode alimentar automações.
- Parceiros, Marketplace, documentação, re:Post e a equipe de Confiança e Segurança completam os recursos disponíveis.
