---
id: gail-l-4.1
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-4.1
lang: pt-br
title: 'Implementação de uma solução de IA generativa: da necessidade de negócio aos KPIs'
summary: Como associar requisitos de negócio e restrições técnicas a aplicativos prontos, soluções no Agent Platform ou ajuste de modelos, e então
  integrar e medir o impacto.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini/enterprise/docs/choose-product
  title: Gemini Notebook for business, Gemini Enterprise, or both?
  checked: 2026-12-06
  expect:
  - Gemini Notebook for business
  - Enterprise-wide data search
- url: https://docs.cloud.google.com/gemini/enterprise/docs/use-cases/example-use-cases
  title: Example use cases
  checked: 2026-12-06
  expect:
  - building AI agents and automating
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tuning
  title: Introduction to tuning
  checked: 2026-12-06
  expect:
  - Parameter-efficient tuning
  - Supervised fine-tuning
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/optimize/evaluation/agent-evaluation
  title: Agent evaluation
  checked: 2026-12-06
  expect:
  - Define eval cases
  - Run inferences
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/beginners-guide
  title: Generative AI beginner's guide
  checked: 2026-12-06
  expect:
  - prompt design
  - model tuning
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
Na revisão anual do orçamento, uma transportadora global propõe três projetos de IA generativa para os próximos 90 dias. Analistas de compliance precisam consultar manuais aduaneiros selecionados. Um assistente corporativo deve pesquisar no Google Workspace e em aplicativos SaaS externos e automatizar etapas rotineiras dos chamados. Um classificador de alto volume deve extrair códigos de remessa em formato fixo das mensagens de transportadoras. O vice-presidente de operações pergunta se os três projetos exigem modelos personalizados com ajuste fino. A equipe de arquitetura deve recomendar soluções, planejar a integração e definir KPIs que comprovem o retorno de cada projeto.
:::

## O que você precisa saber

### Requisitos de negócio, restrições técnicas e tipos de solução

Comece pelo problema de negócio. A IA generativa pode criar textos, imagens, código e fluxos personalizados para finanças, RH, jurídico, marketing, P&D, vendas, desenvolvimento de software e suporte.

Para escolher uma solução do Google Cloud, avalie dois grupos de fatores.

- **Requisitos de negócio.** Identifique o público (pesquisadores individuais, todos os funcionários ou sistemas de backend automatizados). Avalie a tolerância a respostas fora do roteiro, as regras de compliance e o prazo para obter resultados.
- **Restrições técnicas.** Verifique onde estão os dados (arquivos selecionados ou vários aplicativos SaaS) e seus formatos (planilhas Excel, CSVs complexos ou imagens em PDFs). Considere a disponibilidade de centenas de exemplos rotulados, as metas de latência e o custo recorrente de inferência.

### Como escolher: comprar pronto, criar no Agent Platform ou ajustar

As opções do Google Cloud vão de aplicativos prontos ao desenvolvimento personalizado e ao ajuste de modelos.

- **Assistente de pesquisa pronto (Gemini Notebook for business).** Indivíduos e pequenas equipes podem restringir respostas aos documentos, sites e outras fontes selecionadas no notebook. Com um clique, geram perguntas frequentes, cronogramas, guias de estudo e podcasts interativos. Os controles de acesso protegem os dados do cliente, que não são usados para treinar modelos externos.
- **Assistente corporativo e plataforma de agentes (Gemini Enterprise).** Funcionários pesquisam dados corporativos em sistemas do Google e em aplicativos SaaS de terceiros. Gestores e equipes de TI podem criar, implantar e acionar agentes autônomos para executar fluxos de várias etapas com APIs internas e externas. A plataforma também analisa planilhas Excel, CSVs e imagens em PDFs. A integração com o Gemini Notebook for business, incluído nas edições Standard e Plus, permite adicionar as fontes encontradas aos notebooks selecionados.
- **Desenvolvimento personalizado no Gemini Enterprise Agent Platform.** Para aplicativos ou APIs sob medida, comece no Agent Platform com design de prompts, gerenciado no Agent Studio, e conecte dados externos por grounding, RAG e chamadas de função. O prompting exige configuração mínima e funciona para prototipagem rápida ou casos com poucos dados rotulados.
- **Ajuste de modelos no Agent Platform.** Passe ao ajuste somente quando o prompting não alcançar as metas de qualidade, sintaxe ou latência e houver dados de treinamento adequados. O ajuste reduz o tamanho dos prompts, diminuindo a latência de inferência e o custo, e produz saídas mais consistentes. O ajuste eficiente em parâmetros, ou adapter tuning, atualiza rapidamente e a baixo custo um pequeno subconjunto de parâmetros. O ajuste fino completo atualiza todos os parâmetros para tarefas altamente complexas, com maior custo computacional. O Agent Platform oferece três métodos: **supervised fine-tuning (SFT)** usa centenas ou milhares de exemplos rotulados para classificação, extração e formatação rígida; **preference tuning** usa pares de exemplos escolhidos e rejeitados para ajustar tom subjetivo e utilidade; e **reinforcement learning fine-tuning (RLFT)** usa dezenas a algumas centenas de prompts com até 16 funções de recompensa ponderadas, como correspondência de texto, avaliador automático Gemini, execução de código Python ou verificações no Cloud Run, para melhorar raciocínio em várias etapas e tarefas verificáveis de código ou SQL. Checkpoints e ajuste contínuo (`SFT -> RLFT`) permitem combinar formatação rígida com ganhos de raciocínio.

### Etapas de integração na organização

Seguir o guia inicial do Google Cloud e o fluxo de avaliação de agentes oferece um caminho estruturado do protótipo à produção:

1. **Crie prompts e conecte os dados.** Elabore instruções no Agent Studio e conecte grounding, RAG ou chamadas de função para que o modelo acesse dados atuais do negócio em vez de adivinhar.
2. **Aplique verificações de segurança e citação.** Ative filtros de segurança e verificação de citações antes de retornar conteúdo gerado aos usuários.
3. **Avalie localmente e em ambientes simulados.** Defina casos de avaliação e execute inferências para registrar rastros imutáveis, incluindo entradas, respostas e chamadas de ferramentas. Teste a resiliência com simulação de usuários e de ambiente, injetando dados fictícios ou erros HTTP 503 e picos de latência.
4. **Otimize e implante.** Avalie os rastros com avaliadores automáticos prontos ou personalizados, analise grupos de falhas, refine prompts com otimização de prompts, implante em um endpoint gerenciado e monitore o desempenho como em cargas de trabalho MLOps convencionais.

### Medição de impacto com métricas de avaliação e KPIs

Avaliar em conjunto qualidade técnica e impacto no negócio evita que projetos-piloto parem após o lançamento. No lado técnico, a estrutura de avaliação de agentes do Agent Platform classifica rastros com **métricas baseadas em referência**, como Exact Match, quando há uma resposta correta conhecida, e **métricas sem referência**, como Helpfulness, Task Success e Safety. A liderança combina essas pontuações com KPIs operacionais ligados ao objetivo original: horas de analistas economizadas por revisão de compliance, percentual de dúvidas de funcionários resolvidas sem escalonamento, precisão da extração estruturada nos fluxos de transportadoras e redução do custo de inferência ao substituir prompts longos few-shot por um modelo ajustado.

| Opção de solução | Principal vantagem | Dados e configuração necessários | Melhor uso no cenário de frete |
|---|---|---|---|
| Gemini Notebook for business | Perguntas e respostas restritas a documentos, FAQs e resumos em áudio | Documentos e URLs selecionados e enviados | Analistas de compliance consultando manuais alfandegários |
| Gemini Enterprise | Pesquisa ampla em apps Google e SaaS, além de agentes | Conectores para Workspace e SaaS de terceiros | Respostas a funcionários e tickets com várias etapas |
| Agent Platform (prompting + RAG) | APIs de aplicativos personalizados com grounding e chamadas de função | Prompts e endpoints de repositório de dados ou API | Portais personalizados que precisam de dados da empresa sem ajuste |
| Modelo ajustado no Agent Platform (SFT) | Formatação consistente, menor latência e prompts mais curtos | Centenas ou milhares de exemplos rotulados | Extração de códigos de remessa em grande volume |

## Como funciona na prática

A liderança de arquitetura apresenta na revisão do orçamento um quadro de implementação de noventa dias, associando cada iniciativa de frete a um nível do Google Cloud, um plano de integração e um KPI-alvo.

```text
Planilha de decisões do portfólio de IA para frete

Iniciativa 1: espaço de trabalho para manuais alfandegários
- Escolha: Gemini Notebook for business (comprar pronto)
- Motivo: as respostas devem se limitar estritamente aos manuais aprovados; não é necessário ajuste fino
- Integração: faça upload de 40 manuais regionais; restrinja o acesso ao notebook ao grupo de conformidade
- KPIs: tempo para preparar um resumo alfandegário; rastreabilidade de citações de 100% até as fontes do notebook

Iniciativa 2: pesquisa empresarial e automação de chamados
- Escolha: Gemini Enterprise (comprar + configurar agentes)
- Motivo: os pontos de partida da pesquisa entre Google e SaaS são desconhecidos; há fluxos de trabalho de chamados com várias etapas
- Integração: conecte repositórios SaaS; avalie os rastros dos agentes com Task Success e Safety
- KPIs: taxa de resolução por autoatendimento dos funcionários; tempo médio de atendimento de chamados

Iniciativa 3: classificador de códigos de remessa de transportadoras
- Escolha: ajuste fino supervisionado no Agent Platform (personalizar)
- Motivo: alto volume de solicitações, saída JSON rigorosa, 1,200 mensagens históricas rotuladas disponíveis
- Integração: primeiro crie um protótipo do prompt -> execute SFT -> avalie com Exact Match -> implante o endpoint
- KPIs: precisão de Exact Match em relação ao prompt de referência; custo de inferência e latência por 1,000 mensagens
```

:::predict Um piloto de frete economiza dez minutos por reserva, mas gera mais faturas contestadas. Qual medida deve determinar a expansão?
Acompanhe o custo por remessa liquidada corretamente, incluindo resolução de contestação e retrabalho. Compare rotas e volumes semelhantes com o processo anterior e defina uma taxa máxima aceitável de contestação antes de expandir.
:::

```oca-lab
{
  "id": "gail-4.1-review",
  "type": "branch",
  "title": "Decidir se deve expandir",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O piloto cobre frete doméstico. A maioria das reservas planejadas é internacional. Que evidência está faltando?",
      "choices": [
        {
          "label": "Execute um teste limitado com documentação internacional.",
          "verdict": "best",
          "outcome": "A equipe pode medir o trabalho adicional de revisão.",
          "explain": "As reservas domésticas não incluem alguns documentos necessários.",
          "next": "second"
        },
        {
          "label": "Multiplique a economia doméstica pelo volume total.",
          "verdict": "avoid",
          "outcome": "A estimativa ignora as diferenças na documentação.",
          "explain": "O cálculo presume esforço igual para todas as rotas."
        }
      ]
    },
    "second": {
      "prompt": "A economia atinge a meta, mas as contestações excedem o limite acordado. O que o responsável deve recomendar?",
      "choices": [
        {
          "label": "Expandir porque o tempo médio de reserva caiu.",
          "verdict": "avoid",
          "outcome": "O limite de contestações continua excedido.",
          "explain": "Uma reserva mais rápida ainda pode exigir uma correção cara."
        },
        {
          "label": "Suspenda a expansão e analise os casos contestados.",
          "verdict": "best",
          "outcome": "A equipe pode identificar quais campos da fatura causam retrabalho.",
          "explain": "A decisão considera critérios de custo e qualidade."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Fazer ajuste fino antes de testar prompts e RAG.** Ajuste não injeta fatos atuais da empresa tão bem quanto grounding e exige conjuntos de dados rotulados, que levam tempo para preparar.
- **Confundir Gemini Notebook for business com Gemini Enterprise.** Notebooks limitam respostas às fontes selecionadas; Gemini Enterprise pesquisa repositórios amplos do Workspace e de SaaS de terceiros.
- **Usar dados de treinamento diferentes do tráfego de produção.** Modelos ajustados têm desempenho inferior quando os exemplos rotulados não correspondem ao formato e ao contexto dos prompts em produção.
- **Pular a simulação de falhas antes do lançamento.** Agentes que passam por demonstrações sem problemas podem falhar silenciosamente quando uma API externa retorna HTTP 503 ou um pico de latência.
- **Medir apenas a precisão do modelo, sem KPIs de negócio.** Uma pontuação alta de avaliação pouco significa para a liderança se não estiver ligada a tempo economizado, custo operacional menor ou resolução mais rápida para o cliente.
:::

:::exam-lens Foco no exame
- Associe casos de uso a comprar, com Gemini Notebook for business ou Gemini Enterprise; criar, com Agent Platform, prompting, grounding, RAG e chamadas de função; ou personalizar, com SFT, preference tuning ou RLFT.
- Saiba por que as equipes começam com prompting e só adotam ajuste eficiente em parâmetros quando a tarefa exige sintaxe especializada, mais consistência ou prompts menores para reduzir custo e latência.
- Reconheça as quatro etapas da avaliação de agentes: definir casos, executar inferências, calcular métricas nos rastros e otimizar. Diferencie métricas baseadas em referência das métricas sem referência.
- Relacione métricas técnicas, como Exact Match, Task Success, Safety e Helpfulness, a KPIs de negócio mensuráveis.
:::

## Resumo

- Escolha soluções de IA generativa avaliando requisitos de negócio e restrições técnicas antes de decidir pelo treinamento de modelos personalizados.
- Compre Gemini Notebook for business para pesquisa selecionada e restrita a fontes, e Gemini Enterprise para pesquisa ampla em SaaS e agentes de fluxos empresariais autônomos.
- Comece no Agent Platform com prompts, grounding, RAG e chamadas de função. Adote SFT, preference tuning ou RLFT quando dados rotulados ou de preferência justificarem a personalização.
- Integre com segurança por meio de design de prompts, grounding, filtros de segurança, avaliação de rastros simulados e implantação em endpoint gerenciado.
- Acompanhe métricas técnicas e KPIs de negócio para confirmar o retorno sobre o investimento após o lançamento.
