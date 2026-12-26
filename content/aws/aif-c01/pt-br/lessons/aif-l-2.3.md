---
id: aif-l-2.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.3
lang: pt-br
title: Serviços e infraestrutura da AWS para criar aplicações de IA generativa, e seus compromissos de custo
summary: Qual serviço da AWS se encaixa em cada necessidade de IA generativa (Bedrock, SageMaker AI, JumpStart, AgentCore, Strands Agents, Amazon
  Quick, Kiro), por que os serviços gerenciados ajudam, e como sob demanda, lote, throughput provisionado, Regiões e modelos personalizados mudam
  o custo.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: What is Amazon Bedrock?
  checked: 2026-11-24
  expect:
  - amazon bedrock
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/studio-jumpstart.html
  title: SageMaker JumpStart (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - jumpstart
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
  title: What is Amazon Bedrock AgentCore?
  checked: 2026-11-24
  expect:
  - agentcore
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
  title: Provisioned Throughput (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - provisioned throughput
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
  title: Batch inference (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - batch inference
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cross-region-inference.html
  title: Cross-Region inference (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - cross-region inference
- url: https://aws.amazon.com/bedrock/pricing/
  title: Amazon Bedrock pricing
  checked: 2026-11-24
  expect:
  - input tokens
  - provisioned throughput
- url: https://aws.amazon.com/compliance/shared-responsibility-model/
  title: Shared Responsibility Model (AWS)
  checked: 2026-11-24
  expect:
  - shared responsibility
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
Uma seguradora de porte médio aprovou quatro ideias de IA generativa e tem uma equipe de plataforma pequena. Sinistros quer um sumarizador de documentos. A equipe de ciência de dados quer experimentar um modelo de pesos abertos que possa inspecionar. A TI quer um agente interno que abra chamados na central de serviços. Os analistas de negócio querem fazer perguntas sobre os seus dados em linguagem simples. O líder de plataforma precisa recomendar quais serviços da AWS usar, e o parceiro financeiro quer um modelo de custo antes de qualquer coisa entrar em produção: "Quanto pagamos, quando, e o que acontece com a conta se o uso dobrar?"
:::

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

### Exemplo prático: encaminhar cada carga de trabalho e comparar seus custos

A seguradora deve começar o resumidor de sinistros com o modo sob demanda do Amazon Bedrock se o volume de sinistros for incerto. Assim, evita pagar por capacidade provisionada enquanto a equipe ainda mede o tamanho das solicitações e a qualidade das respostas. Se os sinistros antigos puderem aguardar um processo agendado, a inferência em lote pode ser considerada para esse acúmulo. Compare as duas opções usando o mesmo número de documentos, os mesmos totais de tokens e os mesmos critérios de aceitação. Um preço menor para processamento em lote só é útil se o prazo de entrega atender às necessidades da operação de sinistros.

O grupo de ciência de dados tem outra necessidade: quer inspecionar e testar um modelo aberto. O SageMaker JumpStart oferece um caminho para implantar um modelo selecionado em um endpoint do SageMaker AI. A equipe deve incluir as horas de funcionamento do endpoint na estimativa, pois pode haver cobranças enquanto ele está ocioso. O desligamento automático de endpoints de desenvolvimento reduz o tempo de execução sem uso, enquanto a disponibilidade de produção requer um projeto e uma análise de custos separados.

Para o agente da central de serviços, Strands Agents pode definir a lógica do agente, e AgentCore pode executá-lo e operá-lo. O Gateway pode disponibilizar a API de chamados como ferramenta. A equipe da plataforma continua responsável pelas permissões, verificações de identidade e políticas de ações relacionadas à criação de chamados. Para analistas que precisam de um espaço de trabalho voltado aos negócios, Amazon Quick é mais adequado do que criar um agente personalizado apenas para oferecer acesso em linguagem natural.

A revisão mensal deve acompanhar os tokens reais de entrada e saída, o volume de processamento em lote, as horas de endpoint e o tempo de resposta. Se o uso interativo se tornar constante, compare os gastos medidos no modo sob demanda com o compromisso de Provisioned Throughput necessário. Verifique a disponibilidade do modelo e o requisito de dados da seguradora na UE antes de escolher uma região ou um perfil de inferência entre regiões. A recomendação deve seguir o horário da carga de trabalho, as necessidades de controle e o uso medido, em vez de escolher um único serviço para todas as equipes.

:::predict A equipe de sinistros pode esperar até a noite para processar o acúmulo, mas os novos sinistros precisam de uma resposta interativa e o volume mensal ainda é incerto. Quais opções de inferência atendem a essas duas cargas de trabalho?
Use o modo sob demanda para novos sinistros e avalie a inferência em lote para o acúmulo, pois os resultados podem ser adiados nesse caso. Meça as duas opções com volumes reais de tokens e o prazo limite para o acúmulo. Não assuma um compromisso de Provisioned Throughput até que a demanda interativa seja constante o bastante para justificar o pagamento por hora da capacidade.
:::
```oca-lab
{
  "id": "aif23-service-cost-branch-001",
  "type": "branch",
  "title": "Relacionar o prazo da carga de trabalho ao custo do serviço",
  "start": "claims-timing",
  "nodes": {
    "claims-timing": {
      "prompt": "A seguradora tem novos sinistros interativos e um grande acúmulo que pode ser processado durante a noite. O volume mensal ainda não é previsível. Como o responsável pela plataforma deve iniciar a comparação de custos?",
      "choices": [
        {
          "label": "Inicie as solicitações interativas no modo sob demanda e compare a inferência em lote para o acúmulo processado durante a noite.",
          "verdict": "best",
          "outcome": "Cada carga de trabalho é associada ao seu prazo de resposta enquanto o uso é medido.",
          "explain": "O modo sob demanda evita um compromisso de capacidade, e o processamento em lote atende ao trabalho que pode esperar.",
          "next": "endpoint-hours"
        },
        {
          "label": "Compre Provisioned Throughput para as duas cargas de trabalho antes de medir a demanda.",
          "verdict": "avoid",
          "outcome": "A seguradora pode pagar por uma capacidade que a carga de trabalho imprevisível não utiliza.",
          "explain": "É difícil justificar um compromisso fixo por hora antes que o volume se estabilize."
        }
      ]
    },
    "endpoint-hours": {
      "prompt": "Cientistas de dados implantam um modelo aberto em um endpoint do SageMaker AI para fazer experimentos durante o dia. O endpoint permanece em execução durante a noite sem receber solicitações. O que deve constar na recomendação de custos?",
      "choices": [
        {
          "label": "Inclua as horas de funcionamento do endpoint e defina um cronograma de desligamento aprovado para uso em desenvolvimento.",
          "verdict": "best",
          "outcome": "A estimativa considera o tempo de capacidade e elimina o tempo ocioso evitável.",
          "explain": "As horas de funcionamento do endpoint fazem parte do custo mesmo quando nenhum experimento está em execução."
        },
        {
          "label": "Conte apenas os tokens gerados enquanto um cientista estiver usando o modelo.",
          "verdict": "avoid",
          "outcome": "A estimativa não considera as cobranças pelo tempo ocioso do endpoint.",
          "explain": "A capacidade de um endpoint auto-hospedado pode ser cobrada por hora de instância mesmo sem tráfego."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Comprar Provisioned Throughput para um piloto.** Compromissos servem para volume estável e comprovado; comece sob demanda.
- **Usar chamadas em tempo real para grandes backlogs.** A inferência em lote é mais barata quando os resultados podem esperar.
- **Deixar endpoints do SageMaker AI ligados.** Endpoints auto-hospedados são cobrados por hora mesmo sem tráfego.
- **Presumir que todo modelo está em todas as Regiões.** Verifique a disponibilidade do modelo e a residência de dados antes de desenhar a solução.
- **Esquecer a parte de segurança que cabe ao cliente.** A AWS protege a nuvem; você protege os seus dados, acessos e aplicação.
:::

:::exam-lens Foco do exame
- Associe uma necessidade ao Bedrock, SageMaker AI, JumpStart, AgentCore, Strands Agents, Amazon Quick ou Kiro.
- Explique as vantagens dos serviços gerenciados de IA generativa: barreira menor, velocidade, eficiência, custo.
- Descreva os benefícios de segurança, conformidade e responsabilidade compartilhada da infraestrutura da AWS.
- Compare os custos de sob demanda, lote, Provisioned Throughput e modelos personalizados, e o efeito de latência, disponibilidade e Região.
:::

## Resumo

- O Bedrock é o caminho gerenciado para muitos FMs; o SageMaker AI e o JumpStart dão controle total sobre modelos abertos.
- O AgentCore opera agentes; o Strands Agents os constrói; o Amazon Quick atende usuários de negócio; o Kiro atende desenvolvedores.
- O sob demanda cobra por token, o lote é mais barato para trabalho offline, e o Provisioned Throughput compra capacidade fixa por hora.
- Modelos personalizados acrescentam custo de treinamento e armazenamento; endpoints auto-hospedados cobram mesmo ociosos.
- As escolhas de Região, disponibilidade e latência alteram a conta.
