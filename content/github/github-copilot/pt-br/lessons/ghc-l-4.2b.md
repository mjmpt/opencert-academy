---
id: ghc-l-4.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-4.2
lang: pt-br
title: Fluxo de processamento de prompts e gerenciamento do histórico de chat
summary: Gerencie threads de conversa, uso da context window, histórico de chat e variáveis de contexto no GitHub Copilot para melhorar a relevância
  e controlar o consumo de AI credits.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/optimize-chat-usage
  title: Optimize GitHub Copilot Chat context to reduce AI credit usage (GitHub Docs)
  checked: 2026-12-18
  expect:
  - continue a conversation
  - start a new conversation
  - ai credits usage
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/context-management
  title: Managing context for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - /context
  - context window
  - conversation history
- url: https://docs.github.com/en/copilot/reference/chat-cheat-sheet
  title: GitHub Copilot Chat cheat sheet (GitHub Docs)
  checked: 2026-12-18
  expect:
  - /clear
  - /new
  - '@ mentions'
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
Na segunda-feira de manhã, um desenvolvedor abre uma única janela do Copilot Chat para depurar um timeout do Redis. À tarde, continua usando exatamente a mesma thread para escrever políticas IAM do Terraform. Na terça-feira de manhã, pede ao Copilot para refatorar um componente de tabela do React. Até terça-feira, as respostas do Copilot começam misteriosamente a incluir terminologia de retry do Redis nos nomes dos componentes React, ficam lentas e consomem os AI credits mensais duas vezes mais rápido que as sessões dos colegas. Você precisa explicar como o fluxo de processamento de prompts usa o histórico de chat e como gerenciar threads de forma organizada.
:::

## O que você precisa saber

### Como o fluxo de processamento de prompts usa o histórico de chat

Toda vez que você envia uma mensagem no Copilot Chat (em uma IDE, no Copilot CLI, no app Copilot ou no GitHub.com), o Copilot não lê apenas sua frase mais recente. O construtor de prompts reúne:

1. **Instruções do sistema e definições de ferramentas** (sobrecarga fixa).
2. **Instruções personalizadas ativas** (pessoais, do repositório, específicas do caminho).
3. **Histórico de conversa acumulado** (prompts anteriores do usuário, respostas do Copilot e resultados de chamadas de ferramentas de turnos anteriores na mesma thread).
4. **Anexos explícitos e variáveis de contexto** (menções com `@`, `#file`, `#selection` ou a seleção ativa no editor).
5. **Seu novo prompt**.

Esse conjunto combinado passa pelo proxy do Azure e pelos filtros de segurança em **todos os turnos subsequentes**. À medida que uma thread fica mais longa, mais tokens são reprocessados em cada prompt, o que afeta diretamente três métricas operacionais:

- **Relevância e relação sinal-ruído**: código desatualizado, rastros de erros anteriores ou soluções abandonadas de turnos anteriores permanecem na context window e influenciam as novas respostas (fenômeno conhecido como poluição de contexto).
- **Esgotamento da context window**: quando a thread se aproxima do limite de tokens do modelo, os turnos anteriores são compactados ou descartados, ou o Copilot perde o foco nas restrições iniciais.
- **AI credits e latência**: threads de conversa mais longas exigem que mais tokens sejam processados por prompt, o que pode aumentar tanto a latência das respostas quanto o consumo de GitHub AI credits.

### Quando continuar uma thread ou começar uma nova

O GitHub fornece orientações operacionais claras sobre o ciclo de vida das threads de chat:

- **Continue a mesma conversa** quando seu próximo prompt depender de fato das mensagens anteriores naquela thread: refinando código que o Copilot acabou de gerar, iterando sobre um único rastreamento de bug ou atualizando um plano de design/teste compartilhado.
- **Comece uma nova conversa (`/new` ou `/clear`)** assim que mudar de tarefa ou problema: ao concluir uma funcionalidade e começar outra, passar do código de backend para a documentação de release ou perceber que a thread contém tentativas malsucedidas desatualizadas.
- **Verifique a capacidade de contexto proativamente**: execute `/context` no Copilot CLI ou no app GitHub Copilot, ou acompanhe o círculo de uso de contexto perto da caixa de entrada do chat no VS Code. Em sessões longas, resuma as decisões confirmadas em um artefato organizado ou em um arquivo de plano e, em seguida, inicie uma thread nova referenciando apenas esse artefato.

### Injeção precisa de contexto (menções com `@`, variáveis `#` e subagents)

Em vez de colar arquivos inteiros no histórico de chat ou esperar que o Copilot se lembre deles desde 15 turnos atrás, anexe apenas o contexto específico quando necessário:

- **Slash commands para organizar threads**: use `/new` para iniciar uma conversa limpa, `/clear` para apagar o histórico de chat, `/rename` para dar um nome a uma thread útil que você pretende revisitar e `/delete` para remover threads obsoletas.
- **Menções com `@` e variáveis `#`**: anexe arquivos, issues, pull requests ou participantes do workspace específicos (`@workspace`, `#file:path`, `#selection`) para que o Copilot obtenha o estado atual do arquivo quando necessário, em vez de depender de cópias desatualizadas no chat.
- **Delegue pesquisas ruidosas a subagents (`#runSubagent`)**: quando uma tarefa exigir a leitura de logs extensos ou de vários arquivos, delegue essa consulta a um subagent isolado para que despejos brutos de arquivos não aumentem o histórico do chat principal.

| Situação | Ação recomendada | Comando / controle | Por que ajuda |
| --- | --- | --- | --- |
| Iterar no mesmo bug ou função | Continuar a thread atual | Responder na thread | Mantém o contexto do erro sem precisar explicar o histórico novamente |
| Mudar para outra funcionalidade ou área do repositório | Iniciar uma thread nova | `/new` ou `/clear` | Elimina influências desatualizadas e reduz os tokens processados por turno |
| A thread está lenta ou se aproxima do limite de tokens | Inspecionar o uso de contexto; resumir e reiniciar | `/context` (CLI/app) ou indicador circular na IDE | Evita o truncamento silencioso de instruções |
| Precisa do código atual exato sem cópias desatualizadas | Anexar o arquivo ou a seleção atual | `#file:...`, `#selection` ou menção com `@` | Fornece o estado oficial sem turnos extras |
| Análise pesada de logs ou auditoria de vários arquivos | Delegar a um contexto isolado | `#runSubagent` ou `/fleet` | Mantém as saídas brutas de ferramentas fora do histórico de chat principal |

## Como funciona na prática

Use um fluxo de trabalho organizado para threads durante um dia de sprint com várias tarefas, para manter o histórico de chat claro e reduzir os custos de tokens.

Suponha que você acabou de diagnosticar um timeout do Redis na Thread A. Antes de começar o trabalho nas políticas IAM do Terraform:

1. Se quiser guardar o diagnóstico do Redis para consultar depois, renomeie a thread em vez de reutilizá-la:

```text
/rename Redis timeout root cause
```

2. Abra uma conversa nova para que a lógica de retry do Redis não influencie a geração da política IAM:

```text
/new
```

3. Injete apenas os arquivos exatos necessários para a nova tarefa usando variáveis `#file` (no VS Code) ou caminhos de arquivo com `@` (no Copilot CLI), junto com um prompt objetivo:

```text
Review #file:infra/iam/copilot-runner.tf and #file:docs/least-privilege-policy.md.
Propose the minimal IAM permissions needed for read-only S3 artifact downloads, and list any overly broad wildcards to remove.
```

4. Durante uma longa sessão de depuração no Copilot CLI ou no app Copilot, monitore o uso de tokens antes que a qualidade caia:

```text
/context
```

Se `/context` mostrar que a window está ficando cheia de logs detalhados do compilador, peça ao Copilot para resumir as descobertas confirmadas em uma lista de verificação curta, inicie `/new` e cole ou referencie essa lista concisa como ponto de partida organizado.

### Diagnóstico guiado: recuperar o contexto após a mudança de tarefa

Uma conversa fornece um contexto de trabalho útil, mas o histórico pode induzir ao erro quando o desenvolvedor muda de projeto. Aqui, a mensagem mais recente trata de um componente React, enquanto as anteriores falam de um tempo limite do Redis e de permissões do Terraform. Se uma nova resposta mencionar uma política de repetição ou funções do IAM que não aparecem na solicitação atual, considere isso um indício de que o contexto anterior pode estar influenciando a resposta. Não copie a sugestão só porque ela parece convincente.

Identifique a tarefa atual e as evidências necessárias. Se for outra tarefa, use /new ou /clear e forneça apenas os arquivos necessários para a nova pergunta. Se ainda for a mesma alteração no React, informe novamente o objetivo atual e anexe o componente ou a seleção relevante com #file. /context pode ajudar a verificar o contexto fornecido. Uma conversa nova não elimina a necessidade de revisar a resposta; ela reduz o histórico irrelevante e facilita a inspeção da solicitação ativa.

Um bom prompt registra qual comportamento do componente deve ser mantido, qual alteração é solicitada e quais são os casos de limite esperados. Ele não deve pedir ao Copilot que deduza os requisitos do produto de uma conversa antiga sobre Redis. Se a resposta continuar mencionando uma infraestrutura sem relação com a tarefa depois de iniciar uma conversa limpa, pare e restrinja mais o contexto anexado. Isso ajuda a verificar se a solicitação está bem delimitada; não garante isolamento.

:::predict Evidência: uma solicitação para alterar um componente React recebe um rascunho sobre mudar os tempos de repetição do Redis e uma função do Terraform mencionada em mensagens anteriores. O desenvolvedor deve continuar editando com base nessa resposta? Qual é a melhor próxima etapa?
Não. As referências sem relação com Redis e Terraform mostram que o contexto ativo não corresponde à tarefa do componente. Para uma tarefa diferente, inicie uma conversa nova; se for o mesmo trabalho, informe novamente o objetivo do componente e anexe apenas o contexto relevante. Depois, revise a nova sugestão conforme o comportamento solicitado.
:::

```oca-lab
{
  "id": "ghc-4-2b-context-triage",
  "type": "branch",
  "title": "Escolha o contexto relevante após mudar de tarefa",
  "prompt": "Relato sintético: uma conversa aberta inclui uma análise de tempo limite do Redis e uma discussão sobre funções do Terraform. O ticket agora solicita uma alteração em um componente React, e o primeiro rascunho menciona permissões do IAM. Escolha uma ação segura para o contexto e depois o que fornecer para a tarefa do componente.",
  "trademark": "Exercício ilustrativo de fluxo de trabalho do GitHub Copilot com evidências sintéticas da equipe.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O histórico contém detalhes de Redis e Terraform, enquanto o ticket atual trata de React. O que deve ser feito primeiro?",
      "choices": [
        {
          "label": "Iniciar uma conversa nova para a tarefa separada de React.",
          "verdict": "best",
          "outcome": "A tarefa mudou, então uma conversa nova remove o histórico sem relação com a solicitação ativa.",
          "explain": "Use uma conversa nova para uma tarefa independente.",
          "next": "second"
        },
        {
          "label": "Continuar na mesma conversa e aceitar a sugestão de IAM porque ela é detalhada.",
          "verdict": "avoid",
          "outcome": "O texto sem relação com IAM indica que o contexto antigo da tarefa pode estar influenciando a resposta.",
          "explain": "O nível de detalhe não torna uma sugestão relevante."
        },
        {
          "label": "Colar todo o histórico de Redis e Terraform no prompt sobre o componente.",
          "verdict": "avoid",
          "outcome": "Isso acrescenta contexto irrelevante e dificulta a avaliação da solicitação.",
          "explain": "Limite o contexto às evidências necessárias para a tarefa."
        }
      ]
    },
    "second": {
      "prompt": "A conversa nova está aberta. O que o desenvolvedor deve fornecer?",
      "choices": [
        {
          "label": "Anexar o componente com #file e informar o comportamento e as restrições desejados.",
          "verdict": "best",
          "outcome": "A solicitação se limita ao arquivo atual e descreve o que a alteração deve preservar.",
          "explain": "Forneça o contexto relevante e os requisitos explícitos."
        },
        {
          "label": "Pedir ao Copilot que deduza os requisitos da conversa anterior.",
          "verdict": "avoid",
          "outcome": "Uma conversa nova não contém aquele histórico, e os requisitos deduzidos continuam sem especificação.",
          "explain": "Informe diretamente a solicitação atual."
        },
        {
          "label": "Anexar todos os arquivos para o Copilot decidir o que importa.",
          "verdict": "avoid",
          "outcome": "Um contexto amplo pode incluir arquivos irrelevantes e dificultar a revisão.",
          "explain": "Anexe o menor conjunto de arquivos que seja útil."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Usar uma única thread de chat interminável durante uma semana inteira**: misturar tarefas sem relação polui a atenção entre domínios, provoca sugestões de código irrelevantes e aumenta o consumo de AI credits por turno.
- **Colar repetidamente arquivos de log com 500 linhas no histórico de chat**: logs extensos consomem milhares de tokens em cada prompt de acompanhamento; anexe apenas as linhas relevantes que falharam ou delegue a tarefa a um subagent.
- **Esquecer que trechos de código desatualizados continuam no histórico depois que você edita o arquivo**: se você refatorar manualmente um arquivo no editor, os turnos anteriores do chat ainda contêm a versão antiga, a menos que você referencie o `#file` atualizado ou inicie uma thread nova.
- **Iniciar `/new` no meio de uma depuração iterativa**: abandonar uma thread quando você quer que o Copilot corrija um erro da etapa anterior obriga você a explicar todo o contexto novamente.
- **Ignorar os indicadores de `/context` até que o Copilot “esqueça” as restrições**: esperar até que as regras desapareçam leva a regressões sutis; reinicie proativamente ao mudar de fase.
:::

:::exam-lens Foco do exame
- Entenda como o **histórico de chat** entra no fluxo de processamento de prompts em cada turno subsequente, junto com as instruções do sistema, as instruções personalizadas e os resultados das ferramentas.
- Explique por que threads longas e com vários tópicos aumentam o processamento de tokens e o consumo de **AI credits**, além de introduzirem poluição de contexto.
- Decida corretamente entre **continuar uma conversa** (refinamento iterativo/depuração de um problema) e **começar uma conversa nova** (`/new` ou `/clear` ao mudar de tarefa).
- Identifique ferramentas para verificar e isolar o contexto (`/context`, indicador da context window na IDE, menções `#file`/`@`, `#runSubagent`).
:::

## Resumo

- Cada prompt de acompanhamento no Copilot Chat reprocessa o histórico de conversa relevante, as instruções e o contexto anexado por meio do pipeline de prompts.
- Continuar uma thread ajuda na depuração iterativa e no refinamento, enquanto mudar de tarefa pede `/new` ou `/clear` para manter o contexto organizado e reduzir o consumo de AI credits.
- Verifique a capacidade de tokens com `/context` ou com o indicador de contexto da IDE e anexe arquivos ativos com `#file` ou menções com `@` em vez de colar blocos de código desatualizados.
- Delegar pesquisas ruidosas em arquivos a subagents preserva o histórico de chat principal para decisões de alto nível.
