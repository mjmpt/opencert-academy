---
id: aif-l-2.3
exam: aif-c01
lang: pt-br
title: "Serviços e infraestrutura da AWS para criar aplicações de IA generativa, e seus compromissos de custo"
summary: "Qual serviço da AWS se encaixa em cada necessidade de IA generativa (Bedrock, SageMaker AI, JumpStart, AgentCore, Strands Agents, Amazon Quick, Kiro), por que os serviços gerenciados ajudam, e como sob demanda, lote, throughput provisionado, Regiões e modelos personalizados mudam o custo."
---

## Cenário

Uma seguradora de porte médio aprovou quatro ideias de IA generativa e tem uma equipe de plataforma pequena. Sinistros quer um sumarizador de documentos. A equipe de ciência de dados quer experimentar um modelo de pesos abertos que possa inspecionar. A TI quer um agente interno que abra chamados na central de serviços. Os analistas de negócio querem fazer perguntas sobre os seus dados em linguagem simples. O líder de plataforma precisa recomendar quais serviços da AWS usar, e o parceiro financeiro quer um modelo de custo antes de qualquer coisa entrar em produção: "Quanto pagamos, quando, e o que acontece com a conta se o uso dobrar?"

## O que você precisa saber

### As principais opções da AWS para IA generativa

| Serviço | O que é | Melhor para |
|---|---|---|
| Amazon Bedrock | Serviço totalmente gerenciado para usar modelos de fundação da AWS e de outros provedores por uma única API, com Knowledge Bases, Guardrails, avaliações e personalização de modelos | A maioria das aplicações de IA generativa: chamar um FM sem gerenciar infraestrutura |
| Amazon SageMaker AI | Plataforma para construir, treinar, ajustar e hospedar modelos em instâncias que você escolhe | Controle total de modelos, treinamento e hospedagem |
| SageMaker JumpStart | Hub dentro do SageMaker AI com modelos pré-treinados e abertos que você pode implantar e ajustar na sua conta | Experimentar modelos abertos em endpoints próprios |
| Amazon Bedrock AgentCore | Serviços de plataforma para implantar e operar agentes em escala (Runtime, Memory, Gateway, Identity, Policy, Observability) | Agentes de produção com qualquer framework ou modelo |
| Strands Agents | SDK de código aberto da AWS para criar agentes em código | Escrever a lógica do agente que roda no AgentCore ou em outro lugar |
| Amazon Quick | Espaço de trabalho de IA para usuários de negócio: pesquisa, fluxos automatizados, painéis, assistentes | Usuários de negócio que trabalham com dados da empresa e IA sem programar |
| Kiro | Ferramenta de desenvolvimento com IA da AWS para escrever e alterar código com agentes | Desenvolvedores que criam as aplicações |

### Vantagens dos serviços de IA generativa da AWS

- **Acessibilidade e barreira de entrada menor**: chame um modelo por API; não é preciso montar um cluster de GPUs.
- **Eficiência e rapidez até o mercado**: recursos gerenciados (recuperação, guardrails, avaliação) substituem meses de trabalho personalizado.
- **Custo-benefício**: pague pelo uso sob demanda; sem hardware ocioso para protótipos.
- **Capacidade de atender objetivos de negócio**: a escolha entre muitos modelos permite ajustar qualidade e preço a cada caso de uso.

### Benefícios da infraestrutura da AWS

- **Segurança**: controle de acesso com IAM, criptografia com o AWS KMS, conectividade privada com o AWS PrivateLink, registro de logs com o AWS CloudTrail.
- **Conformidade**: os serviços da AWS são cobertos por muitos programas de conformidade; os relatórios estão disponíveis no AWS Artifact.
- **Responsabilidade compartilhada**: a AWS protege a infraestrutura; você protege os seus dados, acessos, prompts e aplicação.
- **Segurança de conteúdo**: ferramentas como o Amazon Bedrock Guardrails ajudam a filtrar conteúdo nocivo.
- **Tratamento de dados**: o Amazon Bedrock documenta que os provedores de modelos não têm acesso aos prompts e às respostas dos clientes nas contas de implantação de modelos do Bedrock.

### Compromissos de custo

| Opção | Como você paga | Compromisso |
|---|---|---|
| Sob demanda | Por token de entrada e de saída | Sem compromisso, paga só pelo uso; sujeito a cotas e capacidade compartilhada |
| Inferência em lote | Por token, a um preço menor que o sob demanda | Os resultados chegam depois; bom para grandes jobs offline |
| Provisioned Throughput (throughput provisionado) | Por hora por unidade de modelo, com compromisso opcional de 1 ou 6 meses | Capacidade garantida para volume alto e constante; você paga mesmo ocioso; exigido por alguns modelos personalizados |
| Níveis de serviço | Prioritário custa mais que o padrão; flexível custa menos | Troca preço por prioridade de latência |
| Inferência entre Regiões | Roteia solicitações entre Regiões de uma geografia | Melhor disponibilidade e throughput; verifique as regras de residência de dados |
| Modelos personalizados | Custo de treinamento por token processado, mais armazenamento mensal do modelo, mais inferência | Melhor desempenho na tarefa; custo e manutenção extras |
| Auto-hospedagem no SageMaker AI | Por hora de instância | Controle total; você paga pela capacidade, usada ou não |

Outros fatores que a prova lista: **responsividade** (modelos mais rápidos e capacidade prioritária custam mais), **disponibilidade e redundância** (projetos multi-Região custam mais), **desempenho** (modelos maiores custam mais por token) e **cobertura regional** (nem todo modelo está em todas as Regiões).

## Como funciona na prática

O líder de plataforma escreve a recomendação e um modelo de custo.

```text
Recomendação da plataforma de IA generativa (PLAT-58)

1. Sumarizador de documentos de sinistro
   Serviço: Amazon Bedrock, sob demanda, modelo de texto de porte médio
   Backlog noturno de sinistros antigos: inferência em lote do Bedrock (preço menor)
2. Experimentos com pesos abertos
   Serviço: SageMaker JumpStart, implantar em um endpoint do SageMaker AI na conta de ciência de dados
   Controle de custo: desligar automaticamente os endpoints de desenvolvimento às 19:00
3. Agente da central de serviços
   Serviço: código Strands Agents no AgentCore Runtime, API de chamados pelo AgentCore Gateway
4. Perguntas dos analistas sobre os dados
   Serviço: Amazon Quick para usuários de negócio

Modelo de custo do item 1 (mensal)
  Novos sinistros: 40.000 x (3.000 tokens de entrada + 400 de saída)
  Entrada: 120 M tokens    Saída: 16 M tokens   -> tabela de preços sob demanda x volume
  Backlog: 200.000 sinistros uma vez -> inferência em lote ao preço de lote com desconto
  Se o uso dobrar: o custo sob demanda dobra linearmente
  Ponto de revisão: se o volume constante passar do ponto de equilíbrio com o Provisioned Throughput,
                    compare o preço de compromisso de 1 mês por unidade de modelo com o gasto sob demanda
```

### Lendo o ponto de equilíbrio

O custo sob demanda cresce em linha reta com os tokens. O Provisioned Throughput é uma cobrança fixa por hora por unidade de modelo. Com volume baixo ou irregular, o sob demanda é mais barato, porque você não paga nada quando está ocioso. Com volume alto e constante, a cobrança fixa pode ser menor que a conta de tokens, e ainda garante capacidade. O líder de plataforma define uma revisão mensal: quando o gasto sob demanda do sumarizador passar do custo das unidades de modelo necessárias, a equipe faz um teste e decide.

### Escolha da Região

A seguradora precisa manter os dados de sinistros na União Europeia. A equipe escolhe uma Região da UE onde o modelo escolhido está disponível e, se usar inferência entre Regiões, um perfil geográfico da UE para que as solicitações permaneçam dentro de Regiões europeias.

## Armadilhas comuns

- **Comprar Provisioned Throughput para um piloto.** Compromissos servem para volume estável e comprovado; comece sob demanda.
- **Usar chamadas em tempo real para grandes backlogs.** A inferência em lote é mais barata quando os resultados podem esperar.
- **Deixar endpoints do SageMaker AI ligados.** Endpoints auto-hospedados são cobrados por hora mesmo sem tráfego.
- **Presumir que todo modelo está em todas as Regiões.** Verifique a disponibilidade do modelo e a residência de dados antes de desenhar a solução.
- **Esquecer a parte de segurança que cabe ao cliente.** A AWS protege a nuvem; você protege os seus dados, acessos e aplicação.

## Foco do exame

- Associe uma necessidade ao Bedrock, SageMaker AI, JumpStart, AgentCore, Strands Agents, Amazon Quick ou Kiro.
- Explique as vantagens dos serviços gerenciados de IA generativa: barreira menor, velocidade, eficiência, custo.
- Descreva os benefícios de segurança, conformidade e responsabilidade compartilhada da infraestrutura da AWS.
- Compare os custos de sob demanda, lote, Provisioned Throughput e modelos personalizados, e o efeito de latência, disponibilidade e Região.

## Resumo

- O Bedrock é o caminho gerenciado para muitos FMs; o SageMaker AI e o JumpStart dão controle total sobre modelos abertos.
- O AgentCore opera agentes; o Strands Agents os constrói; o Amazon Quick atende usuários de negócio; o Kiro atende desenvolvedores.
- O sob demanda cobra por token, o lote é mais barato para trabalho offline, e o Provisioned Throughput compra capacidade fixa por hora.
- Modelos personalizados acrescentam custo de treinamento e armazenamento; endpoints auto-hospedados cobram mesmo ociosos.
- As escolhas de Região, disponibilidade e latência alteram a conta.
