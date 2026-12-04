---
id: cdl-l-3.1
exam: gcp-cdl
lang: pt-br
title: "Fundamentos de IA e ML: definições, IA agêntica, valor de negócio, qualidade de dados e IA responsável"
summary: "Como IA, ML, IA generativa, análise de dados e business intelligence diferem, onde a IA agêntica muda o trabalho, quais problemas o ML resolve, por que a qualidade dos dados decide o sucesso e por que IA explicável e responsável importa."
---

## Cenário

Um banco de porte médio aprova empréstimos para pequenas empresas com um manual de 400 regras escritas à mão. As regras não pegam novos padrões de fraude, recusam bons clientes que não se encaixam em categorias antigas, e ninguém entende totalmente como elas interagem. O chefe de crédito quer "usar IA", a responsável por conformidade se preocupa com decisões injustas, e a equipe de dados diz que metade das propostas tem campos faltando. Um comitê se reúne com um único item na pauta: "O que a IA pode realmente fazer pelo crédito, e o que precisa ser verdade antes de confiarmos nela?"

Este objetivo cobre o vocabulário, os casos de negócio, a qualidade dos dados e a IA responsável. É sobre julgamento, não matemática.

## O que você precisa saber

### Cinco termos que o exame separa

- **Inteligência artificial (IA)**: o campo amplo de construir sistemas que realizam tarefas que normalmente exigem inteligência humana, como entender linguagem, reconhecer imagens ou tomar decisões.
- **Machine learning (ML)**: um subconjunto da IA em que sistemas aprendem padrões a partir de dados, em vez de seguir regras escritas por uma pessoa. Mostre ao sistema milhares de empréstimos passados e seus resultados, e ele aprende quais padrões preveem o pagamento.
- **IA generativa (gen AI)**: IA que cria conteúdo novo, como texto, imagens, código ou áudio, com base em padrões aprendidos de grandes volumes de dados. Grandes modelos de linguagem como o Gemini são generativos.
- **Análise de dados (data analytics)**: examinar dados para encontrar padrões e responder perguntas, como "quais regiões têm mais pagamentos atrasados?". Descreve e explica; não necessariamente aprende ou prevê.
- **Business intelligence (BI)**: as ferramentas e práticas que transformam dados em relatórios e dashboards para quem decide, como um dashboard semanal de crédito no Looker.

Um teste rápido: se um sistema escreve um resumo, é IA generativa. Se prevê um número ou uma classe a partir de padrões aprendidos, é ML. Se uma pessoa monta um gráfico para responder a uma pergunta, é analytics e BI.

### Como a IA agêntica remodela o trabalho

Sistemas de **IA agêntica** perseguem objetivos com certa autonomia: planejam etapas, usam ferramentas e dados e executam ações, com pessoas supervisionando. O guia do exame cita áreas em que os agentes mudam o trabalho:

- **Produtividade da força de trabalho**: agentes redigem documentos, resumem reuniões e preenchem formulários.
- **Atendimento ao cliente**: agentes respondem perguntas, verificam a situação da conta e passam casos complexos para pessoas.
- **Experiências de vendas**: agentes pesquisam potenciais clientes e personalizam ofertas.
- **Inovação de produtos**: agentes ajudam equipes a prototipar e testar ideias mais rápido.
- **Operações**: agentes monitoram sistemas, abrem chamados e executam correções rotineiras.
- **Pesquisa**: agentes buscam, leem e comparam grandes volumes de informação.

No banco, um agente de entrada de propostas poderia coletar documentos do solicitante, verificar se estão completos e preparar um dossiê para o analista de crédito.

### Benefícios das ofertas de IA do Google Cloud

O guia lista os pontos fortes que o Google declara: a melhor infraestrutura para IA (AI Hypercomputer com GPUs e TPUs), uma nuvem de dados pronta para IA (BigQuery e serviços relacionados), modelos próprios (1P) sofisticados como o Gemini, uma plataforma completa de desenvolvimento de IA (Gemini Enterprise Agent Platform) e agentes e aplicações de IA pré-construídos.

### Problemas que o ML pode resolver

O ML agrega valor onde regras são difíceis de escrever ou os dados são grandes demais para pessoas:

- **Substituir ou simplificar sistemas baseados em regras**: as 400 regras de crédito viram um modelo que aprende com resultados e é retreinado quando os padrões mudam.
- **Extrair insights de grandes conjuntos de dados**, estruturados (transações) e não estruturados (e-mails, documentos digitalizados, imagens).
- **Escalar decisões de negócio**: um modelo pode avaliar milhares de propostas por hora com lógica consistente.

Bons candidatos a ML têm um objetivo claro, dados históricos relevantes suficientes e uma decisão que se repete com frequência.

### A qualidade dos dados decide o sucesso

Um modelo aprende o que os dados mostram, inclusive os erros. O guia lista seis dimensões de qualidade de dados:

| Dimensão | Pergunta que faz | Exemplo de problema no crédito |
|---|---|---|
| Completude | Todos os dados necessários estão presentes? | Metade das propostas não tem faturamento anual |
| Unicidade | Cada registro aparece uma só vez? | O mesmo solicitante aparece três vezes |
| Atualidade | Os dados são recentes o bastante? | As notas de crédito têm um ano |
| Validade | Os dados seguem o formato e as regras esperados? | Datas em três formatos, valores de empréstimo negativos |
| Precisão | Os dados refletem a realidade? | Códigos de setor errados digitados à mão |
| Consistência | Os dados concordam entre sistemas? | CRM e sistema de crédito mostram endereços diferentes |

Qualidade ruim leva a previsões ruins, resultados injustos e perda de confiança. Corrigir dados muitas vezes leva mais tempo do que construir o modelo, e vale a pena.

### IA explicável e responsável

- **IA explicável** significa que as pessoas conseguem entender por que um modelo chegou a um resultado, como quais fatores aumentaram ou reduziram a nota de um empréstimo. Reguladores, clientes e funcionários muitas vezes precisam dessa explicação.
- **IA responsável** significa projetar e usar IA que seja justa, segura, responsabilizável, privada e transparente. O Google publica princípios de IA e práticas de IA responsável para isso.

As implicações de negócio são concretas. Um modelo injusto ou inexplicável pode trazer multas regulatórias, processos, danos à reputação e perda da confiança dos clientes. Uma abordagem responsável inclui testar vieses, manter pessoas no circuito em decisões de alto impacto, documentar dados e modelos e monitorar resultados após o lançamento.

## Como funciona na prática

O comitê escreve uma checklist de prontidão antes de construir qualquer modelo.

```text
AI readiness: small business lending
Goal        Predict repayment risk to assist (not replace) underwriters
Type        ML classification (repay / default); gen AI for file summaries
Data        5 years of applications + outcomes
Quality fixes before training
  completeness  backfill revenue from tax docs, or exclude field
  uniqueness    merge duplicate applicants by tax ID
  timeliness    refresh credit data at application time
  validity      enforce one date format, reject negative amounts
  consistency   CRM is master for addresses
Responsible AI
  bias test by region, business age, owner demographics (where lawful)
  explanation of top factors shown to underwriter for every score
  human decision for all declines; appeal path for applicants
  monthly monitoring for drift
Success     fewer defaults, faster decisions, no rise in complaints
```

### O que muda para o banco

Os analistas de crédito recebem uma nota de risco com os principais motivos, mais um resumo gerado de cada dossiê. Eles continuam tomando a decisão. Aprovações de casos claros ficam mais rápidas; casos limítrofes recebem mais atenção humana. A área de conformidade consegue mostrar aos reguladores como as decisões são tomadas.

### Por que a checklist vem primeiro

O comitê resiste à pressão de "só testar um modelo". Se os dados têm lacunas, o modelo vai aprendê-las. Se ninguém consegue explicar uma recusa, o banco não consegue defendê-la. Fazer esse trabalho antes é o que separa um projeto de IA útil de um experimento caro.

## Armadilhas comuns

- **Usar IA e ML como sinônimos.** ML é uma parte da IA; IA generativa é um tipo de IA.
- **Chamar um dashboard de IA.** Relatórios e gráficos são analytics e BI, a menos que um modelo aprenda ou gere.
- **Treinar com dados sujos.** Registros faltando, duplicados ou desatualizados produzem resultados errados e injustos.
- **Dispensar explicação em decisões de alto impacto.** Crédito, contratação e saúde exigem decisões que as pessoas consigam explicar.
- **Deixar agentes agirem sem supervisão.** Mantenha pessoas no circuito onde os erros custam caro.

## Foco do exame

- Diferenciar IA, ML, IA generativa, análise de dados e business intelligence.
- Reconhecer como a IA agêntica muda produtividade, atendimento, vendas, inovação, operações e pesquisa.
- Identificar bons casos de uso de ML: substituir regras, extrair insight de dados grandes, escalar decisões.
- Citar as seis dimensões de qualidade de dados e por que importam.
- Explicar o risco de negócio de uma IA que não é explicável nem responsável.

## Resumo

- IA é o campo amplo; ML aprende com dados; IA generativa cria conteúdo.
- Analytics e BI descrevem e relatam; não precisam aprender.
- A IA agêntica planeja e age rumo a objetivos, com supervisão humana.
- O ML substitui regras complexas, encontra insight em dados grandes e escala decisões.
- Qualidade de dados: completude, unicidade, atualidade, validade, precisão, consistência.
- IA responsável e explicável protege clientes, confiança e conformidade.
