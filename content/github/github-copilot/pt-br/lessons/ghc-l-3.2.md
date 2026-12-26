---
id: ghc-l-3.2
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-3.2
lang: pt-br
title: Ciclo de vida da sugestão de código do gatilho à entrega no editor
summary: Visualize o ciclo de vida completo de uma sugestão do GitHub Copilot desde o gatilho de digitação e a montagem de contexto até o roteamento
  de modelo, filtragem, renderização e telemetria.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/3-github-copilot-user-prompt-process-flow
  title: GitHub Copilot user prompt process flow (Microsoft Learn)
  checked: 2026-12-18
  expect:
  - suggestion delivery
  - feedback loop
  - outbound flow
- url: https://docs.github.com/en/copilot/concepts/models/overview
  title: Models in GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot fusion
  - auto model selection
  - low latency
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/copilot-for-common-tasks/get-ide-code-suggestions
  title: Getting code suggestions in your IDE with GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - grayed text
  - tab
  - inline suggestions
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
Uma desenvolvedora sênior percebe que as conclusões em linha às vezes fazem uma pausa de meio segundo, ocasionalmente desaparecem no meio da digitação e se comportam de maneira diferente ao fazer uma pergunta complexa de arquitetura no Chat em comparação com completar um loop repetitivo. Ela pergunta como um único toque de tecla se transforma em texto fantasma na tela, como o Copilot decide qual modelo processa uma solicitação e qual telemetria retorna quando ela aceita ou edita uma sugestão. Você precisa explicar o ciclo de vida completo da sugestão de código.
:::

## O que você precisa saber

### Ciclo de vida completo de uma sugestão de código em linha

Visualizar o ciclo de vida da sugestão de código mostra como a responsividade do cliente, os filtros de segurança e o roteamento de modelos interagem em milissegundos:

1. **Gatilho e debounce no cliente**: Enquanto você digita código, faz uma pausa em uma nova linha ou escreve um comentário descritivo, a extensão do IDE aguarda um breve intervalo de debounce para não disparar uma solicitação de rede a cada toque de tecla. Se o arquivo ativo corresponder a uma regra de **content exclusion** (exclusão de conteúdo) ou tiver as conclusões desativadas para essa linguagem, o ciclo de vida é interrompido imediatamente no cliente sem transmitir código.
2. **Extração de contexto local**: A extensão coleta o prefixo e o sufixo do arquivo ativo ao redor do cursor (para FIM), o nome/linguagem do arquivo, símbolos ou trechos relevantes de guias abertas vizinhas (ignorando arquivos excluídos) e quaisquer custom instructions ou estado de Next Edit Suggestions aplicáveis.
3. **Transporte HTTPS criptografado**: A solicitação trafega via TLS/HTTPS até o endpoint de proxy do Copilot no GitHub (`copilot-proxy.githubusercontent.com` para conclusões ou `api.githubcopilot.com` para endpoints de chat/agente).
4. **Verificação do proxy e filtragem de segurança de entrada**: O proxy verifica sua licença, as políticas da organização (como modelos permitidos e política de código público), bloqueia tentativas de manipulação de prompt e aplica verificações de toxicidade e dados pessoais na entrada.
5. **Roteamento de modelo e inferência**: O Copilot seleciona o modelo de execução com base na superfície, no seu plano, nas políticas do administrador e na seleção do usuário:
   - As conclusões em linha priorizam modelos de conclusão de **baixa latência** para que o texto fantasma pareça instantâneo.
   - O Chat e os agentes oferecem suporte à seleção explícita de modelo (como modelos de raciocínio ou especializados em código), **Auto model selection** (seleção automática que escolhe um modelo permitido adequado) ou **Copilot Fusion** (um roteador e orquestrador de modelos em tempo de execução que escolhe modelos e padrões de execução para uma tarefa).
   - **Utility models** (modelos utilitários) também são executados automaticamente em segundo plano para tarefas auxiliares como resumo ou roteamento, enquanto **base and LTS models** (modelos base e LTS) oferecem às equipes Business e Enterprise estabilidade estendida de modelo.
6. **Pós-processamento de saída**: Antes de retornar tokens, a camada de segurança remove texto prejudicial, verifica falhas comuns de segurança (como XSS ou SQL injection) e executa o filtro de correspondência com código público de ~150 caracteres quando o bloqueio está ativado.
7. **Renderização no cliente e ação do desenvolvedor**: O IDE renderiza a conclusão restante como **texto fantasma** acinzentado (ou um marcador de salto do Next Edit Suggestion). O desenvolvedor pressiona `Tab` para aceitar tudo, aceita palavra por palavra ou linha por linha, edita o trecho aceito ou continua digitando para descartá-lo.
8. O cliente pode enviar telemetria de uso. A política padrão do GitHub exclui dados de clientes Business e Enterprise do treinamento. Consulte separadamente as regras de retenção de cada interface.

### Como os ciclos de vida do Chat e do Agent estendem o ciclo

Diferente das conclusões em linha de turno único, o **Copilot Chat** e o **Agent mode** executam um ciclo de vida de múltiplos turnos ou iterativo. No Chat, o histórico da conversa, menções `@`, variáveis `#file` e resultados do índice do workspace entram no construtor de prompt junto com a mensagem do usuário. No Agent mode ou na Copilot CLI, o ciclo de vida se torna um loop: o modelo pode retornar uma **chamada de ferramenta** (ler arquivo, pesquisar base de código, executar testes, chamar um servidor MCP) em vez de uma resposta final; após a aprovação da execução pelo usuário ou pela lista de permissões, a saída da ferramenta entra novamente na janela de contexto e dispara outra passagem de inferência até a tarefa terminar.

| Fase do ciclo de vida | Sugestão em linha | Chat (Ask mode) | Agent mode / CLI |
| --- | --- | --- | --- |
| Gatilho | Pausa na digitação ou comentário | Envio explícito de mensagem | Envio de objetivo de alto nível |
| Meta de latência | Modelo de baixa latência abaixo de um segundo | Streaming interativo de tokens | Execução iterativa em várias etapas |
| Fontes de contexto | Prefixo/sufixo (FIM), guias abertas, tipo de arquivo | Histórico do tópico, referências `@`/`#`, instruções | Pesquisa no repositório, saídas de ferramentas, MCP, instruções |
| Loop de iteração | Passagem única (reaciona na próxima edição) | Acompanhamentos em vários turnos guiados pelo usuário | Loop autônomo de chamada de ferramentas e correção com testes |
| Retenção de entradas e saídas | Business e Enterprise não retêm por padrão entradas e saídas do IDE | Consulte a política atual da interface | O armazenamento da sessão é separado do treinamento |

## Como funciona na prática

Acompanhe um evento concreto do ciclo de vida quando um desenvolvedor escreve um helper em Go no VS Code e verifica o que acontece se uma conclusão desaparecer ou não aparecer.

```go
package retry

import "time"

// RetryWithBackoff retries fn up to maxAttempts with exponential backoff starting at baseDelay.
func RetryWithBackoff(maxAttempts int, baseDelay time.Duration, fn func() error) error {
	// cursor pauses here
}
```

Siga os pontos de verificação do ciclo de vida se quiser validar o comportamento ou diagnosticar latência:

1. **Verificação no cliente**: Confirme que o ícone na barra de status inferior está ativo (sem barra diagonal de exclusão de conteúdo e sem desativação por linguagem para `go`).
2. **Gatilho e contexto**: Na pausa dentro de `RetryWithBackoff`, o VS Code envia a assinatura da função, o comentário, `package retry` e `import "time"` por HTTPS para `copilot-proxy.githubusercontent.com`.
3. **Passagem de modelo e filtro**: O modelo de conclusão de baixa latência gera o loop `for attempt := 0; attempt < maxAttempts; attempt++`; as verificações de saída confirmam ausência de XSS/SQLi ou correspondência bloqueada de ~150 caracteres com código público.
4. **Texto fantasma e aceitação parcial**: O texto fantasma é renderizado em linha. Se você quiser apenas o cabeçalho do loop, use a aceitação parcial (`Ctrl + Right` no Windows/Linux ou `Command + Right` no macOS) para aceitar palavra por palavra, ou `Tab` para o bloco completo.
5. **Cancelamento / reacionamento**: Digitar um caractere diferente do texto fantasma cancela ou substitui a sugestão imediatamente e inicia um novo ciclo de debounce.

Os desenvolvedores também podem inspecionar o canal de saída **GitHub Copilot** no VS Code (`View > Output > GitHub Copilot` ou `GitHub Copilot Chat`) para observar tempos de solicitação, logs de cancelamento ao digitar rapidamente e detalhes de seleção de modelo sem expor código fora da estação de trabalho.

:::predict Uma conclusão Go pausa no cursor e depois aparece como texto fantasma; digitar um caractere diferente cancela a sugestão, enquanto um arquivo excluído do repositório não envia nenhuma solicitação de conclusão. Quais etapas do ciclo de vida explicam essas observações?

**Resposta:** O cliente aplica debounce ao acionamento e interrompe o processo localmente para um arquivo excluído. Nos demais casos, coleta o contexto, envia uma solicitação para processamento pelo modelo e exibe uma resposta permitida como texto fantasma; digitar algo diferente cancela a sugestão anterior e pode iniciar um novo ciclo.
:::

:::warning Armadilhas comuns
- **Digitar continuamente sem pausas e estranhar o texto fantasma piscando**: A digitação rápida cancela solicitações em debounce em andamento antes que a renderização termine; faça uma breve pausa após o cabeçalho de uma função ou comentário.
- **Esperar que sugestões em linha se comportem como o Agent mode**: As conclusões em linha executam uma previsão FIM de passagem única a partir do contexto aberto e não conseguem executar comandos de shell nem pesquisar repositórios fechados.
- **Ignorar a escolha de modelo versus latência**: Selecionar um modelo de raciocínio pesado para codificação interativa aumenta o tempo de resposta e o consumo de créditos de IA em comparação com a seleção automática ou modelos de codificação de baixa latência.
- **Esquecer que arquivos excluídos interrompem o ciclo de vida localmente**: Quando um arquivo corresponde a uma exclusão de conteúdo, nenhuma solicitação de conclusão é enviada para ele e seu conteúdo é omitido das solicitações de outras guias.
- **Confundir telemetria de cancelamento com erros**: A digitação rápida gera cancelamentos normais de solicitação nos logs do IDE à medida que capturas de teclas antigas são substituídas por novas.
:::

:::exam-lens Foco do exame
- Rastrear todas as etapas do **ciclo de vida da sugestão de código**: gatilho e verificação de exclusão no cliente -> extração de contexto local (FIM, guias abertas) -> transporte HTTPS -> proxy do Azure e filtros de segurança de entrada -> seleção/inferência de modelo -> pós-processamento de saída -> renderização no editor -> ciclo de feedback de aceitação/rejeição.
- Explicar como funciona o **roteamento de modelos** (seleção `Auto` de modelo, **Copilot Fusion**, modelos de conclusão de baixa latência, modelos de raciocínio, modelos utilitários e modelos LTS de Business/Enterprise).
- Contrastar ciclos de vida de conclusão em linha de passagem única com ciclos de vida multi-turno do Chat e iterativos de chamada de ferramentas do Agent.
- Saber por que a digitação rápida cancela solicitações em andamento anteriores durante o debounce.
:::

## Resumo

- Toda sugestão em linha segue um ciclo de vida estruturado desde o gatilho no editor e a montagem de contexto local até filtragem no proxy, inferência de modelo, pós-processamento, renderização e telemetria de feedback.
- O Copilot escolhe ou roteia entre modelos de baixa latência, raciocínio, utilitários e LTS conforme a superfície, o plano e a política do administrador.
- A filtragem de saída valida segurança e regras de código público antes que o texto fantasma apareça no editor.
- Os modos Chat e Agent estendem o ciclo de vida com histórico da conversa, ferramentas de workspace/MCP e loops iterativos de execução.
