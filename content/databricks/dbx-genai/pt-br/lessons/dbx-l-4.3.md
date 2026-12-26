---
id: dbx-l-4.3
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-4.3
lang: pt-br
title: Codificar uma cadeia simples conforme requisitos
summary: Uma cadeia simples são frases de requisito transformadas em etapas. Funções simples expressam fluxos fixos sem cerimônia de framework.
  Citações precisam de etapas que carregam identificadores da recuperação ao retorno. Recuperação vazia toma um ramo codificado de recusa antes
  de qualquer chamada de modelo. Teste cada etapa separadamente, incluindo os ramos tediosos.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/agents/retrieval-augmented-generation
  title: RAG on Databricks (Databricks docs)
  checked: 2026-12-10
  expect:
  - retrieval-augmented generation
  - Delta Lake
- url: https://docs.databricks.com/aws/en/agents/custom-agents/non-conversational-agents
  title: Non-conversational AI agents using MLflow (Databricks docs)
  checked: 2026-12-10
  expect:
  - Non-conversational AI agents using MLflow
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
Requisitos para um primeiro assistente lançável são deliberadamente estreitos. Aceite uma pergunta, recupere trechos do índice de manuais, construa um prompt fundamentado, chame o modelo e retorne a resposta com citações. Sem agentes, sem ferramentas, sem raciocínio em várias etapas. O engenheiro deve codificar esta cadeia simples com clareza, com cada requisito visível como etapa, em vez de recorrer a maquinário de framework que os requisitos nunca pediram.
:::

## O que você precisa saber

### Requisitos mapeiam um a um para etapas

Codificar uma cadeia simples começa transformando cada frase de requisito em uma etapa com entrada e saída. Aceitar pergunta vira a função de entrada. Recuperar trechos vira a chamada ao índice. Construir prompt vira a etapa de modelo de prompt. Chamar modelo vira a chamada ao endpoint. Retornar com citações vira a etapa de pós-processamento. Quando um requisito não tem etapa, o código não o fará, e quando uma etapa não tem requisito, é douramento que o exame punirá. Essa disciplina de mapeamento é o contraponto em código simples da lição de seleção de framework. Leia a lista de requisitos em voz alta e aponte para a etapa de cada linha antes de escrever corpos de função.

### Funções simples vencem cerimônia de framework neste tamanho

Um fluxo linear com quatro etapas não precisa de runtime de agente, sistema de callbacks nem grafo de dependências escondido dentro de um framework. Funções pequenas com argumentos explícitos são mais fáceis de testar, explicar em revisão e servir depois dentro de um wrapper pyfunc da lição anterior. Frameworks continuam bem-vindos quando o inventário de componentes cresce, como o domínio três cobriu. O erro é adotar maquinário para um fluxo fixo porque um tutorial o fez. Enunciados de exame que descrevem um conjunto simples de requisitos e uma implementação proposta barroca testam contenção. Escolha o código mais simples que exprima cada etapa de requisito com clareza.

### Citações são produzidas por uma etapa, e não por esperança

Retornar citações exige que a etapa de recuperação preserve identificadores de trecho junto com o texto, que a etapa de prompt exponha esses identificadores e que a etapa de resposta carregue os identificadores que a geração realmente usou. Código que retorna apenas texto concatenado de trechos não pode fabricar citações depois sem uma segunda dança de busca. Desenhe o registro de retorno cedo: texto da resposta, identificadores de citação e sinalizador de recusa. Esse formato de registro dita então o que o pós-processamento valida. Enunciados que exigem respostas com fontes e oferecem código retornando texto nu perdem a etapa de citação. Nomear o registro antes de codificar evita a confusão de adaptação posterior.

### Recusa em recuperação vazia é um ramo codificado

Quando a recuperação não retorna nenhum trecho que cubra, a cadeia simples deve retornar a recusa estruturada do desenho, em vez de chamar o modelo com um bloco vazio de evidência e convidar invenção. O ramo tem três linhas e carrega o contrato de fundamentação de todo o curso. Testes o cobrem com uma pergunta fora do corpus. Da mesma forma, perguntas malformadas falham na validação na etapa de entrada. Simples não significa permissivo. O exame recompensa cadeias cujos ramos tediosos são explícitos, porque incidentes de produção vivem nesses ramos enquanto demonstrações vivem no caminho feliz.

## Como funciona na prática

O exemplo codifica a cadeia de quatro etapas com funções simples e um ramo explícito de recusa. Chamadas de recuperador e modelo são funções auxiliares que uma implantação liga a clientes da plataforma.

```python
def answer_question(question, retrieve, call_model):
    if not question.strip():
        return {'answer': '', 'citations': [], 'refused': True}
    passages = retrieve(question)
    if not passages:
        return {'answer': '', 'citations': [], 'refused': True}
    evidence = '\n'.join(p['text'] for p in passages)
    prompt = f'Answer from the evidence.\n{evidence}\nQuestion: {question}'
    reply = call_model(prompt)
    return {
        'answer': reply,
        'citations': [p['id'] for p in passages],
        'refused': False,
    }
```

Cada requisito está visível. Validação de entrada trata a pergunta vazia, recuperação produz trechos com identificadores, a etapa de prompt une evidência e pergunta e o registro de retorno carrega citações dos mesmos trechos que o modelo viu. Troque as funções auxiliares por clientes da plataforma e a estrutura sobrevive inalterada, que é como este código depois se torna o artefato pyfunc da lição adjacente. Note o que está ausente: nenhum ciclo de agente, nenhum despacho de ferramentas, nenhuma importação de framework. Requisitos pediram uma cadeia fixa, e o código é exatamente essa cadeia fixa. No exame, combine formato de código com formato de requisito e desconfie de implementações que adicionam drama de runtime que os requisitos nunca pediram.

Cadeias simples se beneficiam de uma revisão deliberada de omissões antes do lançamento. Liste capacidades que o código não tem, como agentes, ferramentas, memória e raciocínio em várias etapas, e confirme que cada omissão corresponde aos requisitos, em vez de uma necessidade negligenciada. Essa lista negativa de verificação evita tanto douramento quanto lacunas silenciosas, porque revisores podem contestar uma omissão diretamente, em vez de procurar recursos ausentes no código. Mudanças de requisitos depois reentram pela mesma lista, transformando crescimento de escopo em adições explícitas com testes. Opções de exame às vezes elogiam uma cadeia simples por fazer tudo que se pode imaginar. A cadeia simples correta faz exatamente seus requisitos, visivelmente, e nada mais sem um requisito exigindo.

### Comparação

| Requisito | Etapa de código | Teste que o prova |
| --- | --- | --- |
| Aceitar uma pergunta | Função de validação de entrada | Pergunta vazia retorna um registro de recusa |
| Recuperar trechos que cobrem | Função auxiliar de recuperador com identificadores | Pergunta descoberta atinge o ramo de recusa |
| Fundamentar a resposta | Prompt construído a partir de evidência recuperada | Bloco de evidência corresponde a trechos recuperados |
| Retornar com citações | Registro carregando identificadores de trecho | Citações igualam os trechos fornecidos |

Cada frase de requisito precisa de uma etapa visível. Maquinário extra sem requisito é mau cheiro de desenho.

Um classificador de chamados aceita um assunto e uma descrição opcional. Durante os testes, uma descrição vazia vira a palavra literal None na entrada do modelo. Capture a mensagem formatada em um caso de teste somente com assunto. Decida se o contrato exige um campo vazio ou uma seção omitida e teste diretamente esse comportamento. Em seguida, passe a resposta pelo analisador real e confirme que o identificador da fila pertence ao conjunto permitido. Encaminhe para revisão qualquer valor inesperado antes de atribuir o chamado.

:::predict O primeiro assistente precisa aceitar uma pergunta, recuperar trechos do manual, montar um prompt fundamentado, chamar o modelo e retornar citações. Ele deve introduzir um ciclo de agente?
Não. Implemente etapas fixas e contratos explícitos para recuperação, construção do prompt, chamada ao modelo e validação que preserve as citações. Acrescente um ambiente de agente somente se os requisitos posteriores pedirem seleção dinâmica de ferramentas ou ações em várias etapas.
:::

:::warning Armadilhas comuns
- Adicionar um runtime de agente a um fluxo fixo de quatro etapas que os requisitos descrevem com clareza.
- Retornar texto nu quando citações foram exigidas e identificadores foram descartados.
- Chamar o modelo em recuperação vazia em vez de tomar o ramo de recusa.
- Esconder limites de etapas dentro de uma única função longa que ninguém pode testar separadamente.
- Deixar funções auxiliares desvanecerem em estado de notebook, em vez de parâmetros explícitos.
:::

:::exam-lens Foco do exame
- Mapeie cada frase de requisito para uma etapa visível de cadeia com contrato.
- Codifique fluxos fixos com clareza e reserve frameworks para inventários crescentes de componentes.
- Carregue identificadores de trecho até um registro de retorno com citações.
- Codifique ramos de validação e recusa explicitamente, e não como esperanças de prompt.
:::

## Resumo

- Uma cadeia simples são frases de requisito transformadas em etapas.
- Funções simples expressam fluxos fixos sem cerimônia de framework.
- Citações precisam de etapas que carregam identificadores da recuperação ao retorno.
- Recuperação vazia toma um ramo codificado de recusa antes de qualquer chamada de modelo.
- Teste cada etapa separadamente, incluindo os ramos tediosos.
