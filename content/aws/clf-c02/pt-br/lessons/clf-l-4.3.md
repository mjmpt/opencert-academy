---
id: clf-l-4.3
exam: clf-c02
lang: pt-br
title: "Recursos técnicos e planos de suporte da AWS"
summary: "Os planos de suporte atuais da AWS, o Trusted Advisor e o AWS Health, parceiros e o AWS Marketplace, onde encontrar documentação e respostas da comunidade, e como denunciar abuso."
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

A AWS anunciou que os planos antigos **Developer**, **Business** e **Enterprise On-Ramp** terminam em 1º de janeiro de 2027. Materiais de estudo antigos que listam esses planos estão desatualizados para novos clientes.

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

O gerente de nuvem escreve a decisão sobre suporte.

```text
Requisito                                Resposta
Ajuda técnica 24x7 para o checkout       AWS Business Support+ (mínimo)
Contato nomeado para revisões            AWS Enterprise Support (TAM)
Incidentes do lado da AWS nos recursos   AWS Health Dashboard, eventos para o EventBridge
Verificações de custo, segurança, limites Trusted Advisor, verificações completas com plano pago
Decisão: Enterprise Support na conta de produção
```

### Abrindo um caso às 3 da manhã

Com o novo plano, o engenheiro de plantão abre o **Support Center**, escolhe suporte técnico, o serviço (Amazon RDS) e a severidade que corresponde ao impacto na produção. O caso também pode ser aberto pela CLI:

```text
aws support create-case --subject "RDS checkout DB unreachable" --service-code amazon-rds --severity-code urgent --category-code connectivity --communication-body "Production checkout database not accepting connections since 03:05 UTC."
```

A API de Suporte da AWS usada por este comando exige um plano de suporte pago.

### Roteando eventos do AWS Health

A equipe cria uma regra do EventBridge que captura eventos do AWS Health para RDS e EC2 e os envia a um tópico do SNS para o canal de plantão. Quando a AWS agenda manutenção em um host de banco de dados, a equipe fica sabendo com dias de antecedência, em vez de durante o incidente.

### A lista de primeiras paradas dos engenheiros

Antes de abrir um caso, os engenheiros verificam o AWS Health Dashboard em busca de um evento do lado da AWS, depois o Knowledge Center e a documentação da AWS para a mensagem de erro, e depois o re:Post. A revisão de arquitetura de fim de ano é agendada com o TAM, que também organiza uma revisão dos achados do Trusted Advisor.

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
