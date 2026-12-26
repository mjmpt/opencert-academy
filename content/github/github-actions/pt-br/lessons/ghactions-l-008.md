---
id: ghactions-l-008
exam: github-actions
objective_ids:
- gha-author-8
lang: pt-br
title: Avaliar expressões sem expor segredos
summary: Separe o processamento de expressões do fluxo de trabalho da execução no executor e mantenha entradas não confiáveis fora dos scripts.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/expressions
  title: Expressions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You need to use specific syntax to tell GitHub to evaluate an expression rather than treat it as a string
  - You can evaluate expressions in workflows and actions
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/contexts
  title: Contexts reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - use contexts with expressions to perform initial processing before the job is routed to a runner for execution
  - When using the whole github context, be mindful that it includes sensitive information such as
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - credentials being used within workflows have the least privileges required
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Cenário
Um fabricante de software aceita solicitações de pull de colaboradores da comunidade e executa testes em cada proposta. Um fluxo de trabalho insere o título da solicitação de pull diretamente em um comando shell para rotular um relatório de teste. Um título criado para esse fim pode alterar o comando, e a equipe também quer uma condição de trabalho baseada em metadados alterados sem iniciar um executor desnecessariamente.
:::

## O que você precisa saber

### As expressões são avaliadas pelo Actions

Uma expressão combina literais, referências de contexto, operadores e funções. A sintaxe de expressão `${{ ... }}` informa ao GitHub Actions que avalie o conteúdo. O resultado pode preencher chaves compatíveis do fluxo de trabalho ou ser passado para um ambiente do executor. Algumas posições, como uma condição `if`, reconhecem expressões sem o delimitador, mas use a sintaxe documentada para a chave específica. Uma string simples que se parece com uma expressão não é avaliada automaticamente em todos os locais.

A avaliação de expressões e a execução do shell ocorrem em etapas diferentes. O GitHub pode avaliar uma condição `if` no nível do trabalho antes de encaminhá-lo para um executor. Mais tarde, o executor executa cada script `run` no shell. Os contextos disponíveis durante o processamento do fluxo de trabalho permitem que uma condição selecione o trabalho antes da alocação da máquina. Em contrapartida, variáveis do shell só ficam disponíveis quando um processo está em execução. Portanto, um valor adequado para uma condição de trabalho não é necessariamente uma variável de ambiente do shell, e uma variável de shell não pode tomar uma decisão sobre um trabalho antes de sua execução.

A disponibilidade de contextos também varia conforme a chave do fluxo de trabalho. Uma condição de etapa pode usar informações sobre o trabalho, as etapas e outros contextos permitidos, enquanto outra chave pode aceitar um conjunto mais restrito. Consulte a tabela de disponibilidade de contextos em vez de fazer suposições. Propriedades de contexto ausentes podem ser avaliadas como uma string vazia, alterando silenciosamente uma condição. Teste as suposições com valores seguros e não secretos e torne as condições explícitas.

### Expressões não higienizam o shell

Uma expressão pode inserir dados em um campo do fluxo de trabalho, mas isso não torna o texto inserido seguro para um interpretador de comandos. Títulos de solicitações de pull, nomes de branches, rótulos, mensagens de commit e outros campos de eventos podem ser controlados por um colaborador não confiável. Se uma expressão inserir diretamente um desses valores em um script `run:`, o executor analisará o script resultante como código shell. As aspas no YAML original podem não proteger contra conteúdo interpolado antes de o shell receber o script.

Um padrão mais seguro move os dados não confiáveis para uma variável de ambiente e faz referência à variável usando aspas no shell. Assim, o shell trata a expansão como um valor, em vez de analisá-la como nova sintaxe de código-fonte. Valide o valor de acordo com o formato necessário para a tarefa. Por exemplo, se uma ferramenta subsequente aceitar apenas um rótulo curto, rejeite novas linhas e caracteres inesperados antes de usá-lo. Evite inserir o valor em um argumento de comando por concatenação insegura.

### Trate segredos por caminhos restritos

O contexto `secrets` expõe segredos disponibilizados para um fluxo de trabalho, sujeito às regras de eventos e repositórios do GitHub. Não imprima um segredo nem o contexto `github` completo, que inclui informações relacionadas a tokens. Passe um segredo somente para a etapa ou ação que precisa dele, com permissões mínimas para o token. Não coloque valores secretos em saídas de trabalho, artefatos, chaves de cache, diagnósticos de linha de comando ou resumos gerados.

Em geral, fluxos de trabalho de solicitações de pull provenientes de forks não recebem segredos comuns do repositório, com exceções e controles documentados. Não baseie um limite de segurança na promessa de um colaborador de não modificar uma branch. Um evento privilegiado, como `pull_request_target`, exige cuidado especial porque pode ser executado no contexto e com as permissões do repositório base. Nunca faça checkout e execute código não confiável de uma solicitação de pull em um contexto privilegiado com credenciais de gravação disponíveis. Separe a validação não confiável das operações privilegiadas e, em seguida, condicione a implantação a um evento protegido e a um ambiente protegido.

| Ponto de decisão | Abordagem mais segura | Motivo |
|---|---|---|
| Decidir se um trabalho deve começar | Use um contexto permitido na condição do trabalho | O Actions avalia a condição antes do trabalho do executor |
| Usar um título não confiável em um script | Passe por `env`, coloque entre aspas e valide | Mantém os dados fora do código shell gerado |
| Autenticar uma implantação | Restrinja um segredo ou token à etapa necessária | Reduz a exposição a código não relacionado |
| Processar uma solicitação de pull de colaborador | Execute validação com privilégios mínimos e sem segredos | O colaborador controla as entradas do fluxo de trabalho e o código |

## Como funciona na prática

O fabricante precisa de um rótulo de relatório derivado do título de uma solicitação de pull. O título não deve ser interpolado na sintaxe do shell. Em vez disso, associe o valor a uma variável de ambiente e coloque seu uso entre aspas. Um script pequeno pode validar os caracteres permitidos e emitir o rótulo aceito como dado. O exemplo usa Python apenas como utilitário de etapa e não executa código do colaborador com credenciais.

```yaml
name: Pull request checks
on: pull_request

jobs:
  test:
    if: github.event_name == 'pull_request'
    runs-on: ubuntu-latest
    steps:
      - name: Validate report label
        env:
          PR_TITLE: ${{ github.event.pull_request.title }}
        run: |
          python3 - <<'PY'
          import os
          import re
          title = os.environ.get("PR_TITLE", "")
          if not re.fullmatch(r"[A-Za-z0-9 .:_-]{1,80}", title):
              raise SystemExit("pull request title is not a valid report label")
          with open("report-label.txt", "w", encoding="utf-8") as report:
              report.write(title + "\n")
          PY
```

A expressão é avaliada enquanto o Actions prepara o ambiente da etapa. O executor inicia o Python com `PR_TITLE` como dado. O Python lê o valor do ambiente, valida o conjunto de caracteres e o comprimento e, em seguida, grava um arquivo. Nenhuma parte do título se torna código-fonte Python ou sintaxe do shell. Um fluxo de trabalho de produção também deve decidir se títulos com várias linhas ou caracteres Unicode são aceitáveis para o sistema de relatórios. A validação deve corresponder ao contrato de entrada real desse sistema.

Suponha que um trabalho de implantação posterior precise de uma credencial de nuvem. Não adicione esse segredo a este trabalho de teste apenas porque o mesmo fluxo de trabalho contém ambas as tarefas. Use um ambiente protegido, revisores obrigatórios quando apropriado, permissões `permissions` restritas e uma dependência explícita da aprovação dos testes. Faça o trabalho de implantação ser executado somente para a branch ou o evento de lançamento aprovado. Se o fluxo de trabalho tratar alterações não confiáveis, mantenha o caminho de teste livre de credenciais privilegiadas e não permita que um artefato não confiável se torne uma entrada executável de implantação sem verificação.

### Revisão das etapas de análise

Ao revisar um fluxo de trabalho, classifique cada valor de acordo com o local em que é consumido. Um valor em uma condição no nível do trabalho é avaliado pelo Actions antes da atribuição do executor. Um valor em `env` é resolvido para o trabalho ou a etapa e se torna parte do ambiente do executor. Um valor dentro de `run` acaba chegando ao shell configurado. Um valor passado como entrada de uma ação é interpretado por essa ação de acordo com seus metadados e sua implementação. Portanto, a mesma expressão de contexto pode ter consequências de segurança diferentes dependendo do destino.

Rastreie cada valor não confiável da origem ao uso. Verifique os campos da carga útil do evento, as entradas de dispatch do fluxo de trabalho e as saídas de trabalhos anteriores. Pergunte se o valor é apenas comparado, exibido, usado como caminho ou interpretado como código. Se um valor controlar um caminho, restrinja-o a um diretório conhecido e rejeite formas de travessia de diretórios. Se aparecer em um comando, use uma variável de ambiente e aspas no shell, depois valide-o. Se selecionar um destino de implantação, compare-o com uma lista de permissões fixa em vez de aceitar texto arbitrário do usuário.

:::predict Evidência: o título de um pull request é copiado para um script `run:` usando `${{ github.event.pull_request.title }}`, enquanto um `if` no nível do job verifica `${{ github.event.pull_request.draft }}`. Qual valor é avaliado antes da alocação do runner e o que deve mudar antes de o título chegar a um comando de shell?
Resposta: o `if` no nível do job é avaliado pelo Actions antes de o job ser encaminhado a um runner. Passe o título por uma variável de ambiente, use aspas na expansão do shell e valide o formato do rótulo antes de usá-lo.
:::

:::warning Erros comuns
- **Supor que todo campo `${{ }}` é executado no executor.** Identifique a chave do fluxo de trabalho e a etapa de avaliação antes de confiar em um valor.
- **Inserir diretamente um título ou uma branch em `run:`.** Passe-o como dado por uma variável de ambiente e coloque-o entre aspas no shell.
- **Tratar apenas as aspas como validação de entrada.** Aplique verificações de formato e comprimento compatíveis com o consumidor.
- **Imprimir um objeto de contexto para depurar um campo.** Registre um campo específico e seguro e exclua tokens e segredos.
- **Passar credenciais de implantação para verificações de solicitações de pull.** Mantenha a validação não confiável com privilégios mínimos e separe a implantação privilegiada.
- **Acreditar que a ocultação de segredos torna inofensivo divulgá-los.** A ocultação é uma proteção dos registros, não uma permissão para transmitir ou persistir o segredo.
:::

:::exam-lens Foco no exame
- Diferencie a avaliação de expressões pelo GitHub da execução de comandos em um executor.
- Identifique os contextos disponíveis antes de um trabalho ser despachado e consulte a disponibilidade por chave.
- Reconheça a interpolação direta de dados de eventos não confiáveis no código-fonte do shell como risco de injeção.
- Escolha variáveis de ambiente, aspas e validação de entrada para tratar dados com segurança.
- Restrinja segredos e permissões de tokens à menor etapa necessária do fluxo de trabalho.
:::

## Resumo

- `${{ ... }}` marca a avaliação de expressões em posições compatíveis do fluxo de trabalho.
- Condições de trabalho podem ser executadas antes da atribuição de um executor, enquanto comandos shell são executados no executor.
- A disponibilidade de contextos depende da chave, então verifique a tabela documentada.
- Mantenha valores controlados por possíveis atacantes fora de scripts gerados; passe-os como dados, coloque-os entre aspas e valide-os.
- Limite segredos e permissões, especialmente quando os fluxos de trabalho processarem solicitações de pull não confiáveis.
