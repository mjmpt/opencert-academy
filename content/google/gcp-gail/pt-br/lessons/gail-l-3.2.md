---
id: gail-l-3.2
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-3.2
lang: pt-br
title: 'Fundamentos de prompt engineering: zero-shot, few-shot, funções, encadeamento e templates'
summary: 'Conceitos de prompt engineering na Gemini Enterprise Agent Platform: zero-shot, one-shot, few-shot, system instructions, decomposição
  de tarefas e templates.'
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/introduction-prompt-design
  title: Introduction to prompting
  checked: 2026-12-06
  expect:
  - Prompt design
  - prompt engineering
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/prompt-design-strategies
  title: Overview of prompting strategies
  checked: 2026-12-06
  expect:
  - content and structure
  - Prompt health checklist
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/few-shot-examples
  title: Include few-shot examples
  checked: 2026-12-06
  expect:
  - zero-shot prompts
  - few-shot prompts
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/system-instructions
  title: Use system instructions
  checked: 2026-12-06
  expect:
  - System instructions
  - persona or role
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/break-down-prompts
  title: Break down complex tasks into simpler prompts
  checked: 2026-12-06
  expect:
  - Chain prompts
  - Aggregate responses
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/prompt-templates
  title: Use prompt templates
  checked: 2026-12-06
  expect:
  - replaceable variables
  - prompt formats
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
A equipe de operações de uma empresa de telecomunicações criou um único prompt extenso para ler transcrições de pesquisas semanais, extrair reclamações, classificá-las como problemas de cobrança ou de rede, traduzir trechos em espanhol e preparar planos de ação executivos. Os resultados variam: chaves JSON mudam, os resumos perdem o tom esperado e instruções adicionais fazem o modelo omitir categorias. Em uma revisão operacional, a liderança precisa reorganizar o fluxo com técnicas estruturadas de engenharia de prompts do Gemini Enterprise Agent Platform para que analistas sem conhecimento técnico testem variações com confiança.
:::

## O que você precisa saber

### O que significam prompt design e prompt engineering

Um prompt é uma solicitação em linguagem natural enviada a um modelo para gerar texto, código ou dados estruturados. **Prompt design** é elaborar prompts que produzam a saída desejada. **Prompt engineering** é o processo iterativo, guiado por testes, de revisar prompts e avaliar respostas até a qualidade atender às metas do negócio.

Segundo o Google Cloud, a eficácia depende de **conteúdo e estrutura**. Conteúdo inclui quatro componentes: uma **tarefa** obrigatória (pergunta ou instrução), **system instructions** opcionais, exemplos **few-shot** opcionais e **contexto** opcional, como tabelas ou documentos. Estrutura é a ordem, rotulagem e separação desse conteúdo por delimitadores, como tags no estilo XML `<INSTRUCTIONS>` ou `<CONTEXT>`, para o modelo interpretar cada parte. Mesmo com todos os fatos, ordem ruim ou falta de delimitadores pode reduzir a precisão.

### Prompts zero-shot, one-shot e few-shot

As equipes escolhem quanto direcionamento dar ao modelo ao incluir ou não exemplos de entrada e saída:

- **Zero-shot.** Instruções claras sem exemplos. Funciona bem em tarefas simples que Gemini já entende, como classificação básica ou extração.
- **One-shot.** Um exemplo de entrada e saída ancora convenções de formato, como chaves JSON em minúsculas, com poucos tokens adicionais.
- **Few-shot.** Vários exemplos de prompt e resposta mostram o resultado esperado. Ajuda a manter formato, formulação, escopo ou tom consistentes.

Ao usar few-shot, combine exemplos com instruções explícitas para evitar que o modelo infira padrões acidentais. Separe exemplos com marcação semelhante a XML, como `<EXAMPLE>`, mantenha o formato uniforme e teste a quantidade. Poucos exemplos podem não orientar o comportamento; muitos podem causar ajuste excessivo aos exemplos.

### Prompts de função com system instructions

**System instructions** são diretivas processadas antes da entrada do usuário e enviadas pelo parâmetro dedicado `systemInstruction`. Ao contrário do texto incluído em uma mensagem de usuário, uma system instruction vale para toda a solicitação e persiste em várias interações.

Empresas usam essas instruções para definir a função e as políticas do modelo:

- **Definir persona ou função.** Pedir que o modelo atue como analista de cobrança, tutor de matemática ou especialista de suporte.
- **Definir formato, estilo e tom.** Exigir tabelas Markdown, JSON, concisão ou nível formal de leitura.
- **Aplicar regras e idioma.** Exigir, por exemplo, apenas código sem comentários, fornecer contexto como limite de conhecimento ou responder no idioma da consulta.

Há um limite de segurança: system instructions orientam o modelo, mas não impedem totalmente jailbreaks ou vazamentos. Não inclua segredos, credenciais ou dados internos sensíveis e combine as instruções com filtros de segurança e Model Armor ao lidar com usuários não confiáveis.

### Decompor tarefas: encadeamento e agregação paralela

Um único prompt que extrai fatos, classifica categorias, traduz e recomenda ações pode ficar sobrecarregado. Dividir o trabalho em subtarefas ajuda no controle, na depuração e na precisão. O Google Cloud documenta dois padrões:

- **Encadear prompts (sequencial).** Divida um fluxo dependente em etapas ordenadas. A saída de uma é a entrada da próxima. Por exemplo, o primeiro prompt extrai problemas e sentimento do feedback; o segundo classifica os itens em categorias JSON; o terceiro cria recomendações operacionais.
- **Agregar respostas (paralelo).** Execute subtarefas independentes ao mesmo tempo e combine os resultados em um prompt final. Por exemplo, um prompt resume vendas nas lojas, outro resume popularidade de streaming e o seguinte combina ambos em uma recomendação de compras.

### Templates reutilizáveis e higiene de prompts

Quando um prompt funciona, a equipe pode testá-lo com dezenas de produtos, regiões ou segmentos sem reescrevê-lo. Um **prompt template** é reutilizável e contém variáveis entre chaves, sem espaços no nome, por exemplo, `Do {animal_name} {animal_activity}?`. Templates permitem testar entradas variadas em uma estrutura uniforme. Considere dois limites documentados: **system instructions não podem ser variáveis de prompt templates** e **prompt templates não aceitam prompts multimodais**.

| Técnica | Como orienta o modelo | Melhor uso no negócio | Limite ou cuidado |
|---|---|---|---|
| Zero-shot | Apenas instruções da tarefa, sem exemplos | Resumos simples, perguntas gerais, teste inicial | Estrutura da saída ou chaves podem variar |
| One-shot | Instruções e um exemplo de entrada e saída | Fixar schema JSON ou formato de rótulo | Um exemplo pode não cobrir casos extremos |
| Few-shot | Instruções e vários exemplos separados por XML | Tom específico, formato estrito, escopo complexo | Muitos exemplos podem causar ajuste excessivo e usam tokens |
| Role prompting (system instructions) | Define função, tom, regras e idioma por `systemInstruction` | Voz de marca consistente em conversas | Não bloqueia jailbreaks; não guarde segredos |
| Prompt chaining | Divide a tarefa em prompts sequenciais ou paralelos | Fluxos em etapas: extrair, classificar, recomendar | Adiciona chamadas e latência total |
| Prompt templates | Troca variáveis `{variable_name}` entre testes | Testar formatos em várias entradas de negócio | Não parametriza system instructions nem arquivos multimodais |

Quando os prompts têm desempenho ruim, consulte a **prompt health checklist** do Google Cloud: corrija erros de digitação, gramática e jargão indefinido; troque qualificadores vagos, como “breve”, por limites mensuráveis, como “3 frases ou menos”; remova instruções contraditórias, redundantes ou irrelevantes; evite manipulação ou pressão artificial; e proteja os limites em torno de entradas não confiáveis para reduzir prompt injection.

## Como funciona na prática

A equipe de operações de telecomunicações substitui o mega prompt por uma system instruction, um prompt template de extração e um encadeamento de três etapas:

```text
Instrução do sistema (aplica-se a cada etapa):
"Você é um analista de operações de atendimento ao cliente de telecomunicações. Responda com precisão em JSON usando chaves em minúsculas."

Etapa 1: modelo de prompt (extrair problemas e sentimento)
"Extraia os principais problemas e o sentimento de {feedback_batch}. Concentre-se em interrupções de serviço,
problemas de cobrança e interações de suporte. Retorne uma lista separada por ponto e vírgula."

Etapa 2: classificação few-shot (entrada = saída da Etapa 1)
"Classifique cada problema extraído em: service_reliability, pricing_concerns, support_quality.
<EXAMPLE>
INPUT: Chamadas interrompidas no trajeto noturno; negativo
OUTPUT: {"issue": "Chamadas interrompidas no trajeto noturno", "category": "service_reliability"}
</EXAMPLE>
Entrada: {step_1_output}"

Etapa 3: gerar recomendações (entrada = JSON da Etapa 2)
"Para cada categoria em {step_2_json}, escreva um item de ação operacional específico."
```

Cada etapa pode ser inspecionada, depurada e testada de forma independente. As variáveis do template permitem trocar os lotes de feedback regionais sem editar as instruções centrais.

:::predict Um prompt extrai um número de conta, categoriza uma reclamação e redige uma resposta. As respostas mencionam a conta errada mesmo quando a categoria está correta. Onde deve ficar um ponto de controle?
Valide o número extraído com o caso autorizado antes de redigir. Pare em caso de divergência. Teste a extração separadamente da classificação para que uma categoria correta não esconda um identificador incorreto.
:::

```oca-lab
{
  "id": "gail-3.2-review",
  "type": "branch",
  "title": "Separar duas falhas de prompt",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A transcrição contém dois números de conta. O registro do caso não corresponde a nenhum deles. O que o fluxo deve fazer?",
      "choices": [
        {
          "label": "Peça a um revisor autorizado que resolva a divergência.",
          "verdict": "best",
          "outcome": "A redação aguarda um caso verificado.",
          "explain": "A transcrição sozinha não pode determinar um destinatário seguro.",
          "next": "second"
        },
        {
          "label": "Escolha o último número mencionado.",
          "verdict": "avoid",
          "outcome": "O rascunho pode se referir a outra conta.",
          "explain": "A ordem em que os números são mencionados não determina autorização."
        }
      ]
    },
    "second": {
      "prompt": "O caso foi verificado. A categoria ainda muda entre execuções para a mesma reclamação. Que teste isola a classificação?",
      "choices": [
        {
          "label": "Reescreva o parágrafo de encerramento.",
          "verdict": "avoid",
          "outcome": "A categoria produzida antes continua instável.",
          "explain": "O parágrafo final é gerado depois da classificação."
        },
        {
          "label": "Use transcrições fixas com rótulos revisados e exemplos de limite.",
          "verdict": "best",
          "outcome": "A equipe pode comparar diretamente os erros de categoria.",
          "explain": "O teste mantém estáveis a entrada e as decisões de referência."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Juntar tarefas diferentes em um único prompt.** Extração, classificação, tradução e redação podem reduzir a precisão. Encadeie as etapas dependentes ou agregue as independentes.
- **Usar exemplos few-shot sem instruções claras.** Sem regras explícitas, o modelo pode seguir padrões acidentais dos exemplos.
- **Usar espaços nas variáveis do template ou tentar incluir dados multimodais.** Os nomes não podem conter espaços dentro das chaves; templates não aceitam system instructions nem arquivos multimodais.
- **Não especificar o formato da saída.** “Dados estruturados” não define JSON, Markdown ou XML; sem isso, a saída pode quebrar parsers posteriores.
- **Incluir dados confidenciais ou pressão emocional.** System instructions não impedem vazamentos; ameaças e elogios artificiais também prejudicam a qualidade.
:::

:::exam-lens Foco no exame
- Diferencie prompt design de prompt engineering (refinamento iterativo e testado) e conteúdo de estrutura (ordem, rótulos e delimitadores).
- Distinga zero-shot (sem exemplos), one-shot (um exemplo) e few-shot (vários exemplos com marcação XML e risco de ajuste excessivo).
- Saiba o que `systemInstruction` controla: função, tom, formato, regras e idioma nas interações; segredos não devem ser incluídos.
- Escolha entre encadeamento sequencial e agregação paralela para decompor fluxos.
- Conheça a sintaxe `{variable_name}` sem espaços e os limites dos templates: sem variáveis de system instructions e sem suporte multimodal.
:::

## Resumo

- Prompts eficazes combinam conteúdo completo (tarefa, contexto, instruções e exemplos opcionais) com estrutura e delimitadores claros.
- Zero-shot, one-shot e few-shot equilibram tamanho do prompt e controle de formato, formulação e tom.
- `systemInstruction` define função, formato e idioma ao longo das interações, mas não substitui controles de segurança.
- Encadear tarefas dependentes ou agregar tarefas paralelas facilita a depuração e melhora a precisão.
- Templates reutilizam `{variable_name}` em testes sistemáticos; verificações de saúde detectam ambiguidade, conflitos e tarefas sobrecarregadas.
