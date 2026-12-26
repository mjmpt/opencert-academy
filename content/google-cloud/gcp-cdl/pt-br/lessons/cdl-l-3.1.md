---
id: cdl-l-3.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.1]
lang: pt-br
title: "Fundamentos de IA e ML: definições, IA agêntica, valor de negócio, qualidade de dados e IA responsável"
summary: "Como IA, ML, IA generativa, análise de dados e business intelligence diferem, onde a IA agêntica muda o trabalho, quais problemas o ML resolve, por que a qualidade dos dados decide o sucesso e por que IA explicável e responsável importa."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-artificial-intelligence
    title: "What is artificial intelligence (AI)? (Google Cloud)"
    checked: 2026-11-24
    expect: ["machine learning", "generative"]
  - url: https://cloud.google.com/learn/what-is-machine-learning
    title: "What is machine learning? (Google Cloud)"
    checked: 2026-11-24
    expect: ["machine learning"]
  - url: https://cloud.google.com/discover/what-is-agentic-ai
    title: "What is agentic AI? (Google Cloud)"
    checked: 2026-11-24
    expect: ["agentic AI"]
  - url: https://cloud.google.com/responsible-ai
    title: "Responsible AI (Google Cloud)"
    checked: 2026-11-24
    expect: ["responsible"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisão do comitê: substituir 400 regras frágeis de crédito
Um banco comercial de médio porte aprova empréstimos para pequenas empresas com um sistema legado de 400 regras manuais `if/then`. As regras não capturam padrões novos de fraude, rejeitam startups qualificadas por limites rígidos e deixam analistas sem explicação para resultados conflitantes. A diretoria pede "adicionar IA", mas compliance se preocupa com decisões injustas e o time de dados informa que metade dos registros históricos não tem o campo de receita. Antes de financiar o projeto, o comitê quer saber o que a IA pode resolver e o que torna a solução confiável.
:::

## Separando cinco termos centrais do exame

Usar palavras precisas evita comprar uma solução errada ou apresentar um dashboard de BI como IA:

- **Inteligência artificial (IA)** é o campo amplo de construir software capaz de realizar tarefas associadas à inteligência humana, como entender linguagem, interpretar imagens e avaliar opções.
- **Machine learning (ML)** é uma parte da IA em que algoritmos aprendem padrões preditivos de dados históricos, em vez de seguir somente regras codificadas. Com anos de empréstimos e resultados de pagamento, um modelo pode identificar relações de risco que não estavam explícitas nas regras manuais.
- **IA generativa** cria conteúdo novo, como texto, resumos, imagens, áudio ou código, com base em padrões aprendidos. A família **Gemini** é um exemplo de modelos do Google.
- **Análise de dados (analytics)** examina dados antigos e recentes para encontrar padrões e responder perguntas, como quais regiões têm aumento de atrasos.
- **Business intelligence (BI)** transforma dados tratados em relatórios recorrentes, KPIs e painéis interativos para quem decide, por exemplo no Looker.

Um teste prático ajuda a separar os termos: **gera um resumo = IA generativa**; **prevê uma probabilidade ou categoria com base em dados aprendidos = ML**; **visualiza tendências em um painel = analytics ou BI**.

## Como IA agêntica muda o trabalho de uma empresa

**IA agêntica** vai além de responder a um prompt isolado. Um agente busca um objetivo de várias etapas com autonomia limitada: planeja passos, chama ferramentas e APIs empresariais aprovadas, avalia resultados e encaminha exceções a pessoas. Pode apoiar seis funções de negócio:

- **Produtividade de equipes**: rascunhar propostas, resumir reuniões e organizar formulários.
- **Atendimento ao cliente**: consultar pedidos, resolver problemas rotineiros e encaminhar disputas complexas a uma pessoa.
- **Vendas**: pesquisar contas e adaptar o contexto de contato.
- **Inovação de produto**: acelerar protótipos, simulações e testes de código.
- **Operações**: classificar alertas, abrir chamados estruturados e executar runbooks pré-aprovados.
- **Pesquisa**: sintetizar bibliotecas internas de documentos e materiais regulatórios.

O Google Cloud apresenta cinco capacidades integradas para esses usos: **AI Hypercomputer** com GPUs e TPUs; uma nuvem de dados pronta para IA, como **BigQuery**; modelos próprios, incluindo **Gemini**; **Gemini Enterprise Agent Platform**; e aplicações e agentes de IA prontos para uso.

## Quando ML gera valor e as seis dimensões de qualidade de dados

ML pode ajudar quando a organização precisa substituir regras frágeis, extrair padrões de grandes volumes de dados estruturados ou não estruturados, ou aplicar decisões repetíveis a milhares de solicitações. O valor não vem apenas do algoritmo. Modelos reproduzem defeitos presentes nos dados de treinamento.

Avalie a base segundo seis dimensões de **qualidade de dados**:

| Dimensão | Pergunta de verificação | Exemplo de crédito para pequenas empresas |
|---|---|---|
| **Completude** | Os campos obrigatórios estão preenchidos? | Metade dos pedidos não informa receita anual |
| **Unicidade** | Cada entidade aparece uma vez? | Uma empresa foi cadastrada três vezes |
| **Atualidade** | Os dados são recentes para a decisão? | Score de crédito tem doze meses |
| **Validade** | Os valores seguem formatos e regras esperados? | Datas em formatos mistos ou valor negativo de empréstimo |
| **Acurácia** | O registro corresponde à realidade? | Código de setor digitado incorretamente |
| **Consistência** | Sistemas diferentes concordam? | CRM e razão mostram endereços distintos |

Corrigir qualidade costuma tomar mais tempo de calendário do que treinar o primeiro modelo, mas pode trazer mais resultado de negócio. Defeitos podem alterar análises e relatórios mesmo antes de existir ML.

## IA explicável e IA responsável em setores regulados

**IA explicável** ajuda a esclarecer quais atributos de entrada influenciaram uma previsão específica. Por exemplo, destaca relação dívida/receita e histórico de pagamentos ligados a um score de risco. Analistas, auditores e solicitantes podem então avaliar o raciocínio. **IA responsável** orienta justiça, segurança, privacidade, transparência e prestação de contas durante projeto, teste e monitoramento.

Sem explicabilidade ou teste de viés, o banco pode enfrentar multas, ações por discriminação, dano à reputação e perda de confiança. Quando permitido, teste o desempenho entre grupos protegidos. Mantenha **pessoas no processo** para decisões adversas e ofereça caminho de contestação. Documente a origem do treinamento e acompanhe **deriva do modelo** quando as condições econômicas mudam.

:::predict Uma analista cria um dashboard Looker que calcula inadimplência mensal por região e o chama de "novo modelo de crédito de IA". O que diferencia isso de ML?
Um dashboard resume dados históricos com fórmulas determinísticas, ou seja, **analytics e BI**. **Machine learning** treina um algoritmo com resultados anteriores para generalizar e prever a probabilidade de pagamento de novos solicitantes.
:::

## Checklist de prontidão do banco antes de treinar

```text
Iniciativa: apoio à decisão de crédito para pequenas empresas
Escopo: pontuação de risco de ML (pagamento/inadimplência) + resumo generativo do pacote do solicitante
Base de dados: 5 anos de solicitações associados a resultados de pagamento verificados

Correção da qualidade dos dados antes do treinamento:
  Completude -> preencher a receita verificada usando declarações fiscais ou excluir o campo
  Unicidade -> remover duplicatas de solicitantes pelo identificador fiscal
  Atualidade -> consultar dados atualizados da agência de crédito no envio
  Validade -> padronizar datas ISO; rejeitar valores solicitados negativos
  Consistência -> definir o CRM como sistema de referência para endereços

Proteções de IA responsável:
  Testar a justiça entre regiões e tempo de atividade das empresas
  Exibir os principais fatores determinantes junto a cada pontuação do analista
  Um responsável aprova ou recusa cada solicitação (com processo de contestação documentado)
  Monitoramento mensal da deriva de acurácia e das taxas de reclamação
```

Com dados de melhor qualidade, o banco pode oferecer scores consistentes e resumos mais curtos para analistas, mantendo a responsabilidade pela decisão final com profissionais de crédito.

## Ligando qualidade dos dados a retorno de negócio e conformidade

Patrocinadores executivos podem subestimar como pequenos defeitos se acumulam em um sistema de IA. Receita ausente, uma falha de **completude**, pode enviesar um score contra empresas jovens. Duplicatas comprometem cálculos de inadimplência. Um score de crédito antigo deixa o analista sem informação sobre estresse financeiro recente. Endereços diferentes entre sistemas podem produzir alertas falsos. Corrigir as seis dimensões traz benefícios antes do treinamento, pois painéis executivos e relatórios regulatórios ficam mais confiáveis.

Um conselho de revisão de **IA responsável**, com produto, jurídico/compliance, segurança e dados, pode manter a governança prática. Antes de lançar um modelo de alto impacto ou fluxo de IA agêntica, avalie quatro pontos: finalidade e limites documentados; qualidade e proveniência dos dados; justiça, viés e explicabilidade; monitoramento de deriva, escalonamentos e contestações após a implantação.

Planeje também a adoção por usuários. Analistas de crédito confiam mais em recomendações quando entendem por que o score foi sinalizado e podem contestar um resultado quando o julgamento profissional diverge. Registre o feedback sobre decisões alteradas. Ele ajuda a revelar vieses, regras antigas ou mudanças de perfil de cliente antes que a confiança diminua. Documente os dados usados, os limites do sistema e os caminhos de escalonamento humano.

:::warning Não treine às pressas com dados ruins nem automatize decisões adversas sem revisão
Registros incompletos, duplicados ou antigos podem fixar erros históricos no software de produção. Mantenha **supervisão humana** em aprovações e recusas de crédito, contratação e recomendações médicas de alto impacto.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-3.1
Diferencie **IA**, **ML**, **IA generativa**, **analytics** e **BI**. Reconheça os usos de **IA agêntica** em produtividade, atendimento, vendas, inovação, operações e pesquisa. Memorize **completude, unicidade, atualidade, validade, acurácia e consistência**, e explique o valor empresarial da **IA explicável e responsável**.
:::
