---
id: dbx-l-1.5
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-1.5
lang: pt-br
title: Definir e ordenar ferramentas para raciocínio em várias etapas
summary: Raciocínio em várias etapas é um conjunto de ferramentas com contrato em ordem de dependência. Uma etapa que precisa de um valor deve
  executar depois da etapa que produz esse valor. Entregas estruturadas preservam identificadores e evitam desvio por paráfrase. Redação e ação
  vêm por último, depois de evidência e verificações completas. Uma única chamada de modelo em um salto é o modo de falha que este padrão de desenho
  evita.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/agents/
  title: Develop agents on Databricks (Databricks docs)
  checked: 2026-12-10
  expect:
  - Agent Bricks
  - MLflow Tracing
- url: https://docs.databricks.com/aws/en/agents/agent-bricks/multi-agent-supervisor
  title: Supervisor Agent for multi-agent systems (Databricks docs)
  checked: 2026-12-10
  expect:
  - Supervisor Agent
  - MCP servers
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
Um assistente de serviço de campo deve responder a uma pergunta do cliente verificando primeiro o status da garantia em um banco de dados, depois encontrando a seção relevante do manual, depois calculando se uma peça de reposição serve ao modelo instalado, e só então redigindo uma resposta. Um protótipo que envia toda a tarefa ao modelo em um passo alucina números de peça. O engenheiro deve definir as ferramentas, ordená-las e declarar que informação passa entre etapas para o modelo raciocinar em etapas, e não em um salto.
:::

## O que você precisa saber

### Raciocínio em várias etapas precisa de ferramentas nomeadas com contratos

Cada etapa que coleta conhecimento ou executa uma ação deve ser uma ferramenta com entrada declarada, saída declarada e efeito colateral declarado, se houver. Uma ferramenta de consulta de garantia aceita um número de série e retorna status e datas. Uma ferramenta de busca em manual aceita uma pergunta ou nome de modelo e retorna trechos. Uma calculadora de compatibilidade aceita um modelo instalado e uma peça candidata e retorna sim ou não com um motivo. Nomear o contrato diz ao modelo o que ele pode pedir e diz ao engenheiro o que validar. Ferramentas sem contratos convidam o modelo a inventar argumentos, que é o defeito do protótipo descrito no cenário.

### A ordem segue a dependência de informação

As ferramentas devem executar em ordem de dependência. O cálculo de compatibilidade precisa do modelo instalado, que pode vir da consulta de garantia ou do usuário. A busca em manual pode executar cedo, mas redigir a resposta deve esperar status da garantia, evidência e resultado de compatibilidade. Desenhar primeiro as setas de dependência e depois sequenciar as ferramentas evita o erro clássico de redigir uma resposta e depois verificar fatos. Enunciados de exame codificam dependência com palavras como antes, depois, com base no resultado de e somente se. Trate essas palavras como restrições de ordenação. Uma opção que executa uma etapa dependente antes de sua entrada existir não pode estar correta, por mais capaz que o modelo pareça.

### Passe resultados estruturados entre etapas, e não resumos em prosa

Quando uma ferramenta alimenta outra, passe os campos exatos de que a próxima etapa precisa. A ferramenta de garantia deve entregar ao modelo o modelo e o número de série, e não um parágrafo sobre o cliente. A busca em manual deve entregar identificadores de trecho e texto, e não uma paráfrase. Entregas estruturadas permitem que etapas posteriores sejam verificadas, registradas e repetidas independentemente. Elas também limitam a composição de erros, porque uma paráfrase em cada etapa se afasta mais da fonte. Em código, representar resultados de ferramentas como dicionários com chaves nomeadas materializa essa regra. Em uma opção de exame, a escolha que preserva identificadores e campos entre etapas costuma ser mais correta do que a escolha que resume resultados intermediários em texto fluente.

### Proteja mais fortemente as ferramentas de ação

Ferramentas somente de leitura que coletam conhecimento carregam risco de informação errada. Ferramentas de ação que fazem pedidos, enviam mensagens ou alteram registros carregam risco de consequências erradas, então precisam de pré-condições explícitas, regras de confirmação e registro de auditoria. Um desenho bem ordenado verifica evidência e compatibilidade antes de qualquer ferramenta de ação poder executar, e declara quais confirmações ou permissões do usuário uma ação exige. Enunciados que misturam uma consulta benigna com uma escrita consequente testam se você sequencia e bloqueia a escrita corretamente. A resposta de desenho coloca coleta antes de ação e declara o bloqueio sobre a ação em palavras simples.

## Como funciona na prática

O exemplo ordena quatro ferramentas por dependência e mostra o resultado estruturado que cada etapa entrega à próxima. A etapa de redação fica deliberadamente por último, porque depende de todos os resultados anteriores.

```python
def warranty_lookup(serial):
    return {"serial": serial, "in_warranty": True, "model": "X200"}

def manual_search(model, question):
    return {"passages": ["section 4.2 check the filter"]}

def check_part(model, part):
    return {"part": part, "compatible": model == "X200"}

def stage_order(serial, question, part):
    warranty = warranty_lookup(serial)
    manual = manual_search(warranty["model"], question)
    fit = check_part(warranty["model"], part)
    return {"warranty": warranty, "manual": manual, "fit": fit}
```

Trace o fluxo de dados. O valor de modelo produzido pela consulta de garantia é a entrada tanto da busca em manual quanto da verificação de compatibilidade, então essas etapas não podem executar antes dele. A redação espera os três resultados. Se a verificação de compatibilidade retornar falso, o desenho deve mudar a resposta ou pedir outra peça, em vez de redigir contornando o resultado. Note também que nenhuma etapa parafraseia a saída de outra etapa. Identificadores e campos sobrevivem intactos, que é o que torna a resposta final auditável. Opções de exame que reordenam essas etapas ou as colapsam em uma única etapa de modelo quebram as setas de dependência que você acabou de desenhar.

### Comparação

| Etapa | Ferramenta | Recebe | Produz |
| --- | --- | --- | --- |
| 1 | Consulta de garantia | Número de série | Modelo, status e datas |
| 2 | Busca em manual | Modelo e pergunta | Identificadores de trecho e texto |
| 3 | Verificação de compatibilidade | Modelo e peça candidata | Veredito com motivo |
| 4 | Rascunho de resposta | Todos os resultados estruturados anteriores | Resposta visível ao cliente |

Qualquer etapa que precise de um valor produzido por etapa posterior revela um erro de ordenação no desenho.

Um assistente de compras tem ferramentas para consultar um fornecedor, recuperar faturas e calcular um saldo. Dois fornecedores compartilham o mesmo nome de exibição. Retornar o primeiro resultado e continuar produziria um saldo plausível para a conta errada. Exija que a consulta retorne um identificador estável do fornecedor e a quantidade de correspondências. Se forem duas correspondências, solicite as informações adicionais necessárias para identificar o fornecedor antes de recuperar as faturas. Em uma correspondência única, passe o identificador à ferramenta de faturas e os valores e a moeda retornados à calculadora. Rejeite um total com moedas misturadas, a menos que o fluxo tenha uma etapa de conversão aprovada.

:::predict Um cliente pergunta se uma peça de reposição é compatível. O assistente tem um número de série, mas a consulta de garantia ainda não retornou o modelo instalado; a busca no manual e a ferramenta de compatibilidade estão disponíveis. Qual etapa deve executar primeiro?
Primeiro consulte a garantia para obter o modelo e o estado verificados. Use esse modelo na busca do manual e, depois, passe o modelo e a peça candidata para a verificação de compatibilidade. Só redija a resposta quando houver esses resultados estruturados; não deduza um número de peça a partir da pergunta.
:::

```oca-lab
{
  "id": "dbx-genai-1-5-tool-order",
  "type": "branch",
  "title": "Ordene as ferramentas de atendimento em campo",
  "start": "warranty",
  "nodes": {
    "warranty": {
      "prompt": "Um cliente informa um número de série e pergunta se uma peça de reposição é compatível. A busca no manual precisa do modelo instalado, mas a consulta de garantia ainda não foi executada. Qual ferramenta deve ser usada primeiro?",
      "choices": [
        {
          "label": "Consulte o número de série e passe o modelo e o estado retornados à busca do manual.",
          "verdict": "best",
          "outcome": "A busca do manual recebe o contexto verificado do produto",
          "explain": "A consulta de garantia produz o modelo necessário à próxima etapa. Transferências explícitas mantêm as entradas das ferramentas fundamentadas nos registros retornados.",
          "next": "compatibility"
        },
        {
          "label": "Busque um provável número de peça a partir das palavras do cliente e depois deduza o modelo instalado.",
          "verdict": "avoid",
          "outcome": "O fluxo começa sem a identidade verificada do dispositivo",
          "explain": "O pedido não estabelece qual modelo está instalado. Um palpite na primeira transferência pode fornecer a entrada errada a todas as ferramentas seguintes."
        }
      ]
    },
    "compatibility": {
      "prompt": "A busca no manual retorna um trecho relevante, mas a ferramenta de compatibilidade ainda não verificou a peça candidata para o modelo instalado. O que o assistente pode informar ao cliente?",
      "choices": [
        {
          "label": "Verifique a compatibilidade usando o modelo e a peça, depois redija a resposta com base no resultado e nas informações anteriores.",
          "verdict": "best",
          "outcome": "A resposta segue a sequência de ferramentas planejada",
          "explain": "A ferramenta de compatibilidade produz um resultado e sua justificativa. Redigir depois dessa etapa evita uma resposta confiante baseada em um número de peça não verificado."
        },
        {
          "label": "Afirme que a peça é compatível porque o trecho do manual era relevante.",
          "verdict": "avoid",
          "outcome": "Um resultado de busca é confundido com uma decisão de compatibilidade",
          "explain": "O trecho do manual é uma evidência para a ferramenta de compatibilidade, não o resultado dela. Ainda faltam a verificação e sua justificativa."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Enviar toda a tarefa em várias etapas ao modelo em uma única chamada e esperar que ele sequencie os passos sozinho.
- Redigir a resposta antes de existirem resultados de garantia, evidência e compatibilidade.
- Passar resumos em prosa entre ferramentas para identificadores e campos exatos se perderem.
- Deixar uma ferramenta de ação executar antes de coleta somente de leitura e verificações concluídas.
- Definir ferramentas apenas por nome, sem contrato declarado de entrada, saída ou efeito colateral.
:::

:::exam-lens Foco do exame
- Defina cada ferramenta por entrada, saída e efeito colateral antes de sequenciar as etapas.
- Ordene ferramentas por dependência de informação usando as pistas de antes e depois em um enunciado.
- Passe campos estruturados e identificadores entre etapas em vez de resumos em prosa.
- Trave ferramentas de ação atrás de coleta, verificações e confirmações exigidas concluídas.
:::

## Resumo

- Raciocínio em várias etapas é um conjunto de ferramentas com contrato em ordem de dependência.
- Uma etapa que precisa de um valor deve executar depois da etapa que produz esse valor.
- Entregas estruturadas preservam identificadores e evitam desvio por paráfrase.
- Redação e ação vêm por último, depois de evidência e verificações completas.
- Uma única chamada de modelo em um salto é o modo de falha que este padrão de desenho evita.
