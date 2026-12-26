---
id: ghc-l-3.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-3.2
lang: pt-br
title: Limitações dos LLMs e do GitHub Copilot
summary: Entenda as limitações arquiteturais e práticas dos grandes modelos de linguagem e do GitHub Copilot, incluindo limites de contexto, datas
  de corte de treinamento, stacks raras e não determinismo.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/context-management
  title: Managing context for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - context window
  - measured in tokens
  - accumulates
- url: https://docs.github.com/en/copilot/responsible-use/chat
  title: 'Application card: GitHub Copilot Chat (GitHub Docs)'
  checked: 2026-12-18
  expect:
  - not designed to answer non-coding questions
  - primary supported language
  - english
- url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/5-github-copilot-large-language-models
  title: GitHub Copilot Large Language Models (LLMs) (Microsoft Learn)
  checked: 2026-12-18
  expect:
  - large language models
  - fine-tuning
  - training data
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
Uma equipe de plataforma implanta o GitHub Copilot para dois grupos: um squad de frontend web usando TypeScript e React e um squad de firmware embarcado usando um dialeto C proprietário interno além de um novo SDK de RTOS lançado no mês passado. O squad de frontend obtém boas sugestões, enquanto o squad de firmware relata funções de API inventadas, respostas inconsistentes entre execuções e o Copilot esquecendo requisitos mencionados 20 mensagens antes em uma longa conversa de depuração. Você precisa explicar as limitações técnicas concretas dos LLMs e do Copilot e como as equipes contornam essas limitações.
:::

## O que você precisa saber

### Restrições da janela de contexto de tokens

Um LLM não possui memória de trabalho infinita. Toda interação cabe dentro de uma **janela de contexto** fixa medida em **tokens** (palavras curtas ou fragmentos de subpalavras). Esse orçamento único abriga quatro componentes concorrentes:

1. **Instruções do sistema e esquemas de ferramentas**: Estão sempre presentes, consumindo uma linha de base fixa de tokens antes mesmo de você digitar algo.
2. **Prompts do usuário e custom instructions**: Sua solicitação atual mais as instruções do repositório ou pessoais.
3. **Respostas do modelo**: Cada explicação e bloco de código que o Copilot gerou antes na conversa.
4. **Chamadas e saídas de ferramentas**: Leituras de arquivos, logs de terminal, resultados de pesquisa e respostas MCP, que podem consumir milhares de tokens em uma única etapa.

Quando uma sessão longa de chat ou agente se aproxima do limite da janela de contexto do modelo, mensagens antigas saem da janela ou são compactadas, fazendo o Copilot "esquecer" restrições do início da conversa. Os usuários podem inspecionar a capacidade com `/context` na Copilot CLI / no aplicativo Copilot ou pelo círculo indicador de contexto no Chat do VS Code.

### Cortes de conhecimento, viés de treinamento e linguagens raras

Como os LLMs fundamentais são treinados em capturas de texto e código público até uma data de corte de treinamento:

- **Novos SDKs e APIs em rápida evolução**: Frameworks ou atualizações de versão principal lançados após a data de corte de treinamento de um modelo ficam ausentes da memória paramétrica, a menos que sejam fornecidos por documentação atual, ferramentas MCP, Copilot Spaces ou arquivos de referência abertos.
- **Inclinação por linguagens e frameworks**: Linguagens fortemente representadas em repositórios de código aberto (Python, JavaScript, TypeScript, Go, C#, C++, Ruby, Java) alcançam maior precisão do que DSLs proprietárias, linguagens de mainframe ou bibliotecas internas recém-criadas.
- **Padrões desatualizados ou inseguros no treinamento**: Os modelos podem recorrer a padrões legados (por exemplo, sintaxe v1 de uma biblioteca antiga ou exemplos sem parametrização) que apareciam com frequência no código público histórico.

### Pontos cegos entre repositórios e raciocínio estático

- **Visibilidade limitada fora do contexto ativo**: As sugestões em linha veem apenas o arquivo ativo e as guias abertas vizinhas; elas não varrem automaticamente repositórios separados nem wikis internos privados, a menos que você os conecte explicitamente via indexação de workspace, Copilot Spaces, referências `@` ou servidores MCP.
- **Previsão probabilística versus verificação em tempo de execução**: Um LLM prevê os próximos tokens plausíveis; ele não pode provar matematicamente a segurança de concorrência, medir a latência real de uma consulta de banco de dados nem saber o estado ao vivo da produção, a menos que um agente execute testes ou consultas reais por meio de ferramentas aprovadas.
- **Não determinismo**: Mesmo com contexto idêntico, a amostragem probabilística pode produzir nomes de variáveis, tratamento de erros ou comportamento em casos extremos diferentes entre execuções.
- **Limites de escopo do Copilot Chat**: O Copilot Chat foi projetado para desenvolvimento de software, codificação, depuração e fluxos de trabalho de repositório em vez de conhecimento geral não relacionado a código, e seu principal idioma com suporte é o **inglês**.

| Categoria de limitação | Causa raiz no LLM / Copilot | Sintoma observável | Mitigação prática |
| --- | --- | --- | --- |
| Janela de contexto fixa | Sistema, histórico e logs de ferramentas disputam orçamento finito de tokens | O Copilot descarta restrições iniciais em conversas longas | Execute `/new` ao trocar de assunto; confira `/context`; use subagentes |
| Data de corte de treinamento | Pesos do modelo refletem corpora públicos anteriores ao corte | O Copilot inventa ou usa métodos antigos de SDK | Cole documentação atual, use `#file`, MCP ou Copilot Spaces |
| Stack rara / proprietária | Representação escassa nos dados públicos de treinamento | Erros de sintaxe ou chamadas auxiliares alucinadas | Forneça exemplos few-shot e `.github/copilot-instructions.md` |
| Pontos cegos entre repositórios | Conclusões em linha inspecionam apenas o contexto local do editor | Helpers duplicados em vez da biblioteca compartilhada da organização | Indexe o workspace, vincule Spaces ou adicione servidor de docs MCP |
| Não determinismo | Amostragem probabilística de tokens | Qualidade de código variável em execuções repetidas | Aplique testes determinísticos, linters e arquivos de prompt |

## Como funciona na prática

Supere as limitações do squad de firmware associando cada causa raiz a um controle explícito de contexto ou fluxo de trabalho, em vez de culpar o modelo.

Primeiro, elimine alucinações causadas pela data de corte de treinamento e por APIs proprietárias fornecendo assinaturas locais autoritativas dentro de `.github/instructions/firmware.instructions.md`:

```markdown
---
applyTo: "firmware/**/*.c"
---
- Target RTOS SDK v4.2 only.
- Use `rtos_mutex_acquire(handle, timeout_ms)` instead of deprecated `osMutexWait`.
- Never dynamically allocate heap memory (`malloc`/`free`) inside interrupt handlers.
- Follow the error-return convention in `include/rtos_status.h`.
```

Segundo, mantenha sessões longas de depuração dentro de limites saudáveis de tokens:

```text
# In Copilot CLI or Copilot app, inspect how full the context window is
/context

# When switching from SPI driver debugging to bootloader layout, start fresh
/new
```

No VS Code, observe o pequeno círculo de janela de contexto próximo à caixa de entrada do Chat. Sempre que um grande stack trace ou log de build preencher a maior parte da janela, delegue a análise do log para um subagente (`#runSubagent`) ou abra uma nova conversa com apenas a função mínima que falha e `#file:include/rtos_status.h` anexado.

Terceiro, lembre-se de que o Copilot Chat não é um oráculo de propósito geral fora do desenvolvimento de software e funciona com maior confiabilidade com prompts técnicos claros em inglês (preservando identificadores de produto e código com precisão).

### Transforme uma limitação do modelo em um fluxo de trabalho revisável

As equipes de frontend e firmware têm evidências diferentes disponíveis. Uma pilha TypeScript e React amplamente representada ainda pode receber sugestões incorretas, enquanto um dialeto C proprietário e um SDK RTOS recente dão ao modelo menos material conhecido para prever. Em ambos os casos, quem revisa deve comparar a sugestão com as interfaces e os testes do repositório, em vez de tratar fluência como evidência. Na tarefa de firmware, a fonte de verdade é a referência versionada do SDK e as regras documentadas do projeto para alocação e valores de retorno.

Mantenha o prompt pequeno o suficiente para preservar essas regras. Anexe a função com falha, o cabeçalho relevante e o erro conciso do compilador ou teste. Se o indicador de contexto estiver quase cheio, resuma o estado relevante e inicie uma conversa focada, em vez de levar registros não relacionados adiante. Após a implementação, execute os testes determinísticos e as verificações estáticas do projeto. Esse fluxo aborda a perda de contexto e as lacunas de treinamento sem afirmar que o modelo possa certificar por conta própria a segurança de concorrência, a segurança de memória ou o comportamento de dispositivos em produção.

:::predict Em uma longa conversa sobre firmware, o indicador de contexto está quase cheio após vários logs de compilação, e o Copilot esqueceu uma restrição RTOS inicial. O SDK foi lançado no mês passado e não aparece nos arquivos abertos. Quais duas limitações estão visíveis e o que a equipe deve fornecer?

**Resposta:** A janela de contexto finita pode deixar de incluir restrições iniciais, e lacunas relacionadas ao corte de treinamento ou a APIs raras podem levar à invenção de chamadas do SDK. Inicie uma conversa focada com evidências mínimas e forneça as assinaturas atuais e autorizadas do SDK em um arquivo de instruções aplicável ou em uma referência aberta; depois, verifique o comportamento com testes.
:::

```oca-lab
{
  "id": "ghc-l-3.2b-firmware-context-recovery",
  "type": "branch",
  "title": "Recupere o contexto ausente do firmware",
  "prompt": "Use as evidências da janela de contexto e do SDK para escolher a próxima etapa, com escopo limitado.",
  "trademark": "Exercício ilustrativo de administração e fluxo de trabalho do GitHub Copilot com evidências sintéticas.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O indicador de contexto está quase cheio depois de vários logs de compilação extensos. O Copilot deixou de fora o requisito inicial de não alocar heap em manipuladores de interrupção. Qual ação recupera melhor essa restrição antes da próxima solicitação?",
      "choices": [
        {
          "label": "Continue acrescentando mais logs à mesma conversa para repetir o requisito antigo no histórico.",
          "verdict": "avoid",
          "outcome": "Mais histórico disputa o mesmo orçamento finito de contexto e não restaura de forma confiável a restrição ausente.",
          "explain": "Reduza o contexto acumulado e reafirme o requisito importante na solicitação ativa."
        },
        {
          "label": "Peça ao Copilot para inferir a restrição pelo nome do SDK proprietário.",
          "verdict": "avoid",
          "outcome": "As limitações de linguagens raras e bibliotecas privadas descritas nesta lição significam que o modelo pode não conhecer a regra apenas pelo nome.",
          "explain": "Forneça explicitamente a restrição e a interface autorizadas."
        },
        {
          "label": "Inicie uma conversa focada na função com falha e no cabeçalho de status relevante, e reafirme a restrição de não alocação.",
          "verdict": "best",
          "outcome": "A nova solicitação contém pouco contexto relevante e deixa explícita a regra crítica.",
          "explain": "Um contexto novo e mínimo ajuda quando o histórico extenso deslocou uma restrição inicial.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A assinatura atual do novo SDK não está presente no snapshot de treinamento do modelo nem no contexto aberto. O que a equipe deve acrescentar antes de solicitar a implementação?",
      "choices": [
        {
          "label": "Escreva uma solicitação mais longa afirmando que a API é óbvia.",
          "verdict": "avoid",
          "outcome": "Chamar de óbvia uma API indisponível ou proprietária não fornece sua assinatura nem seu contrato.",
          "explain": "Anexe a referência real ou exemplos, em vez de confiar nessa afirmação."
        },
        {
          "label": "Peça uma resposta confiante sem mencionar a versão do SDK.",
          "verdict": "avoid",
          "outcome": "Confiança não resolve a incerteza da versão nem comprova que a chamada presumida existe.",
          "explain": "Indique o SDK de destino e forneça sua interface compatível atual."
        },
        {
          "label": "A assinatura atual e autorizada da API e as instruções locais aplicáveis; depois, testes para o comportamento esperado.",
          "verdict": "best",
          "outcome": "O prompt fornece evidências atuais, e a implementação ainda precisa passar por verificações determinísticas.",
          "explain": "Forneça referências atuais para compensar lacunas de corte de treinamento e verifique o comportamento em execução de forma independente."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Permanecer em uma única conversa de 50 turnos para vários recursos**: Logs de build acumulados e trechos de código antigos empurram regras iniciais para fora da janela de contexto e inflam o uso de créditos de IA.
- **Presumir que o Copilot conhece automaticamente bibliotecas privadas da empresa em outros repositórios**: A menos que estejam conectados via Spaces, MCP ou guias abertas, o Copilot tem visibilidade zero sobre repositórios separados.
- **Esperar respostas idênticas para prompts idênticos**: O não determinismo significa que arquivos de prompt e custom instructions orientam o estilo, enquanto testes automatizados devem verificar o comportamento todas as vezes.
- **Usar o Copilot Chat para consultoria comercial ou jurídica fora de código**: O Copilot Chat é explicitamente limitado para fora de tópicos não relacionados a programação e não substitui especialistas jurídicos, de conformidade ou de domínio.
- **Ignorar a seleção de modelo ao alternar entre raciocínio profundo e conclusão rápida**: Escolher um modelo pequeno e rápido de conclusão para raciocínio complexo de arquitetura entre vários arquivos aumenta erros, enquanto modelos pesados de raciocínio adicionam latência a edições simples.
:::

:::exam-lens Foco do exame
- Identificar os componentes que competem dentro de uma **janela de contexto de tokens** (instruções do sistema, esquemas de ferramentas, prompts do usuário, respostas do modelo, saídas de ferramentas) e por que sessões longas degradam a precisão.
- Explicar **cortes de dados de treinamento**, **inclinação por linguagem/framework**, **pontos cegos entre repositórios** e **não determinismo**.
- Reconhecer o escopo pretendido do Copilot Chat (tarefas de programação, inglês como idioma principal suportado) e por que os LLMs não conseguem verificar o comportamento em tempo de execução sem executar testes ou ferramentas.
- Selecionar a solução certa para cada limitação (`/new` ou `/context` para esgotamento da janela, exemplos few-shot ou custom instructions para SDKs raros, Spaces ou MCP para contexto externo).
:::

## Resumo

- Todo modelo do Copilot opera dentro de uma janela fixa de contexto em tokens compartilhada entre instruções, histórico da conversa e resultados de ferramentas.
- LLMs têm datas de corte de treinamento, produzem resultados melhores em linguagens amplamente representadas e se comportam de forma não determinística.
- Sem contexto explícito (arquivos abertos, Spaces, indexação, MCP ou custom instructions), o Copilot não consegue enxergar repositórios externos nem SDKs recém-lançados.
- Os desenvolvedores compensam os limites dos LLMs por meio de gerenciamento conciso de contexto, exemplos, subagentes com escopo definido e testes automatizados determinísticos.
