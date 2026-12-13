---
id: gail-l-3.2b
exam: gcp-gail
lang: pt-br
title: "Prompting avançado: raciocínio passo a passo, entradas multimodais e iteração de prompts"
summary: "Como melhorar a precisão em tarefas complexas, criar e diagnosticar prompts multimodais, combinar raciocínio com chamadas de função e iterar de modo sistemático."
---

## Cenário

Uma empresa de logística varejista testa um fluxo multimodal do Gemini para inspecionar prateleiras e sinalizar SKUs com pouco estoque. O modelo erra contagens, interpreta rótulos de paletes incorretamente e inventa quantidades ao conferir imagens e acionar ferramentas de estoque em uma etapa. A diretora de operações quer corrigir o prompt sem retreinar o modelo, identificar se as falhas vêm da leitura das imagens ou dos cálculos e conectar o raciocínio visual a APIs externas com segurança.

## O que você precisa saber

### Cadeia de pensamento e raciocínio passo a passo

Em tarefas de lógica, problemas matemáticos ou textos ambíguos, pedir apenas a resposta final pode gerar previsões superficiais ou incorretas. O prompting de cadeia de pensamento (CoT) pede ao modelo que explique o raciocínio em etapas antes da resposta. Isso melhora a precisão e permite que revisores examinem como o modelo chegou à conclusão.

O Google Cloud destaca duas regras para prompts de raciocínio:

- **Separe o raciocínio da resposta final.** Peça ao modelo uma saída estruturada em JSON ou em seções delimitadas por XML, por exemplo, um array `think` para as etapas intermediárias e um campo `answer` para a conclusão. Assim, os aplicativos posteriores conseguem interpretar o resultado com clareza.
- **Mantenha o raciocínio antes da conclusão final.** Evite a ordem incorreta de cadeia de pensamento (CoT), em que exemplos few-shot mostram primeiro a resposta estruturada final e depois o raciocínio passo a passo. O modelo precisa gerar os tokens de raciocínio primeiro, para que essas etapas orientem a resposta final.

Observe também que, ao usar modelos com recursos nativos de **Thinking**, instruções explícitas para pensar passo a passo podem ser desnecessárias ou menos eficazes do que permitir que o recurso nativo gere as etapas de raciocínio. As equipes devem testar as duas abordagens usando métricas de avaliação.

### Criação e diagnóstico de prompts multimodais

Os modelos Gemini aceitam texto, imagens, áudio, vídeo e PDFs. Como mídias visuais e de áudio contêm muitos detalhes, prompts vagos podem gerar resumos genéricos ou omitir fatos. Aplique cinco práticas:

- **Dê instruções específicas.** Em vez de pedir “descreva esta imagem”, indique exatamente quais campos devem ser extraídos, como horários e cidades em um painel de aeroporto.
- **Inclua exemplos multimodais few-shot.** Mostre pares de imagem e saída esperada para ensinar regras precisas de formatação, como retornar apenas o nome da cidade, sem incluir o país.
- **Divida tarefas visuais e de raciocínio complexas.** Para cálculos visuais ou contagens, separe o prompt em etapas sequenciais. Primeiro interprete a fórmula ou conte os itens, depois calcule. Outra opção é pedir explicitamente que o modelo raciocine passo a passo.
- **Especifique o formato da saída.** Peça tabelas Markdown ou objetos JSON para extração estruturada.
- **Destaque a parte relevante da imagem.** Diga qual tabela impressa, rótulo de caixa ou região é mais importante e peça ao modelo que descreva a imagem antes de responder.

Quando um prompt multimodal falha, descubra se o modelo não entendeu a mídia ou errou no raciocínio. Primeiro peça “Descreva o que aparece nesta imagem” para verificar a percepção; depois acrescente “Explique por quê” para revelar erros de raciocínio. Em modelos que aceitam parâmetros de amostragem personalizados, o Google Cloud sugere começar temperature em 0,4 e reduzi-la se ocorrerem alucinações. Ajuste `top-P`, cujo padrão é 1,0, somente quando o modelo permitir, para controlar a aleatoriedade dos tokens. Ao usar arquivos de mídia no Cloud Storage (`gs://`), confirme que o Agent Platform Service Agent e o chamador da Interactions API têm o papel `roles/storage.objectViewer`. O Grounding with Google Search deve estar desativado ao processar entradas de mídia do Cloud Storage.

### Raciocínio com ferramentas externas por chamadas de função

Prompts empresariais avançados costumam combinar raciocínio em várias etapas com a execução de ferramentas externas. Por meio de chamadas de função, o Gemini pode inspecionar texto, imagens, vídeos, áudio ou PDFs, isto é, fazer chamadas de função multimodais, e decidir quando precisa de uma ferramenta externa para buscar dados atuais ou executar uma ação. A partir do Gemini 3, os aplicativos também podem incluir imagens e PDFs em payloads `functionResponse` enviados de volta ao modelo.

Para manter a precisão em várias interações, o Google Cloud recomenda:

- **Preserve as assinaturas de pensamento.** Quando o modelo retorna uma chamada de função junto com o raciocínio, mantenha e envie de volta as assinaturas de pensamento, ou use `previous_interaction_id` com estado na Interactions API, para preservar o estado de raciocínio entre as etapas da ferramenta.
- **Use parâmetros compatíveis e um conjunto focado de ferramentas.** Em modelos que aceitam amostragem personalizada, use temperature baixa quando argumentos confiáveis forem importantes. Verifique o modelo antes de configurar parâmetros. Mantenha ativas apenas ferramentas relevantes; a orientação do Google sugere um máximo de cerca de 10 a 20, sem estabelecer um limite rígido. Escreva descrições e esquemas claros.
- **Valide ações de impacto.** Sempre peça a confirmação de uma pessoa antes de executar funções que atualizem um banco de dados ou façam pedidos.

### Iteração sistemática de prompts e lista de verificação de qualidade

A engenharia de prompts depende de iteração estruturada. As estratégias do Google Cloud organizam o diagnóstico em uma lista de verificação da qualidade do prompt:

| Área | O que examinar durante a iteração | Correção recomendada |
|---|---|---|
| Clareza do texto | Erros de digitação, gramática estranha, siglas sem definição e termos vagos como “breve” | Corrija a ortografia, defina o jargão e estabeleça limites mensuráveis, como até 3 frases |
| Instruções e exemplos | Manipulação explícita, regras conflitantes, texto redundante ou irrelevante | Remova pressão emocional, procure contradições e associe exemplos às regras |
| Ordem do raciocínio | Exemplos que apresentam a resposta final antes das etapas de pensamento | Coloque o raciocínio passo a passo antes da resposta estruturada final |
| Design do prompt e do sistema | Tarefas demais em uma única passagem, formatos fora do padrão e ausência de regras para casos extremos | Divida em subtarefas, use JSON, Markdown ou YAML e trate entradas ausentes explicitamente |
| Segurança e acesso multimodal | Texto não confiável inserido sem tratamento nos prompts e erros HTTP 403 em entradas `gs://` | Proteja o texto não confiável e conceda `roles/storage.objectViewer` |

Testar uma mudança de cada vez com casos fixos de avaliação permite saber se a melhoria veio do texto, do foco visual, da estrutura do raciocínio ou dos ajustes de parâmetros.

## Como funciona na prática

A equipe de logística aplica prompts de diagnóstico e iteração passo a passo ao prompt de inspeção das prateleiras do depósito:

```text
Version 1 (Failing Prompt):
"Check this shelf photo and reorder anything low."
-> Failure: Model miscounted cartons and guessed SKU thresholds.

Diagnostic Check (Isolate Perception vs. Reasoning):
"Describe what is in this image, focusing on the printed SKU labels and carton count."
-> Result: Model read SKU-402 correctly but counted stacked boxes twice.

Version 2 (Multimodal Step-by-Step + Tool Use):
System instruction: "You are a warehouse inventory auditor."
Generation configuration for a model that supports custom temperature: `temperature: 0`.
Prompt:
"1. Identify every visible SKU label on the front row of the shelf photo.
 2. Count visible cartons per SKU step by step before stating totals.
 3. Return counts in JSON with 'think' and 'counts' fields.
 4. Call lookup_reorder_threshold(sku) for each SKU before suggesting any order."
-> Application executes lookup_reorder_threshold, returns functionResponse + thought signature.
-> Human supervisor confirms any proposed purchase order before database write.
```

Separar a inspeção visual, a contagem passo a passo, a consulta externa dos limites e a aprovação humana elimina quantidades de reposição inventadas.

## Erros comuns

- **Apresentar a resposta final antes do raciocínio nos exemplos CoT.** Exemplos nessa ordem ensinam o modelo a se comprometer com uma resposta antes de percorrer as etapas.
- **Ignorar o diagnóstico visual quando prompts multimodais falham.** Alterar o texto às cegas desperdiça tempo quando o problema real é um rótulo cortado ou a falta de permissão de leitura no Cloud Storage.
- **Manter a temperatura alta em extração estruturada ou chamadas de ferramenta.** Em modelos que aceitam temperature personalizada, a aleatoriedade alta pode aumentar alucinações e argumentos de ferramenta malformados. Verifique a compatibilidade do modelo antes de ajustar.
- **Descartar assinaturas de pensamento entre chamadas de função.** Em modelos que dependem delas, isso interrompe a continuidade entre etapas da ferramenta.
- **Usar pressão emocional ou regras conflitantes durante a iteração.** Elogios ou ameaças prejudicam a qualidade em modelos modernos, e instruções contraditórias confundem a seleção de ferramentas e a formatação.

## Foco no exame

- Saiba como explicar o raciocínio passo a passo melhora a precisão em tarefas complexas, por que o raciocínio deve vir antes da resposta final e como separar as etapas em JSON ou XML.
- Entenda as práticas recomendadas para prompts multimodais: instruções específicas, exemplos visuais few-shot, divisão das etapas visuais e de cálculo, foco na imagem e prompts de diagnóstico, como “Descreva o que aparece nesta imagem” seguido de “Explique por quê”.
- Reconheça chamadas de função multimodais, o papel das assinaturas de pensamento entre etapas, a temperatura baixa para chamadas confiáveis e a validação humana antes de gravar em bancos de dados.
- Aplique as estratégias de iteração de prompts do Google Cloud: corrija erros de digitação e ambiguidades, remova manipulação explícita, resolva conflitos entre regras e divida prompts sobrecarregados.
- Para acessar mídia `gs://` no Cloud Storage, conceda o papel `roles/storage.objectViewer`. Ajuste temperatura e `top-P` ao diagnosticar entradas multimodais.

## Resumo

- Instruir um modelo a raciocinar passo a passo antes de apresentar uma resposta final estruturada melhora a precisão e revela erros em tarefas lógicas complexas.
- Prompts multimodais funcionam melhor quando as instruções são específicas, as tarefas visuais são divididas em etapas, o formato da saída é explícito e o diagnóstico separa erros de percepção dos erros de raciocínio.
- Chamadas de função multimodais permitem combinar a compreensão de mídia com ferramentas externas. Preserve as assinaturas de pensamento e exija confirmação para gravações de alto impacto.
- A iteração sistemática usa uma lista de verificação para corrigir problemas de texto, ordem invertida do raciocínio, tarefas sobrecarregadas e parâmetros.
