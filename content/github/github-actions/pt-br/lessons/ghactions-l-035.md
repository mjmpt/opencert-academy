---
id: ghactions-l-035
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-3
lang: pt-br
title: Mantenha o texto da pull request fora do código de shell gerado
summary: Trate campos de eventos controlados por atacantes como dados, valide-os para a operação pretendida e restrinja o que o workflow pode
  alterar.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Use an intermediate environment variable
  - doesn't interact with the script generation process
- url: https://docs.github.com/en/actions/writing-workflows/workflow-syntax-for-github-actions
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can specify permissions at the top level of a workflow
  - permissions key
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
Uma empresa de software executa uma verificação do título da pull request sempre que um colaborador abre ou edita uma pull request. Uma revisão de segurança identifica que o título é inserido diretamente em um comando Bash, portanto, pontuação elaborada pode alterar o comando executado pelo runner. A equipe precisa que a verificação analise o título mantendo-o como dado, e o workflow não deve ter acesso de gravação sem relação com essa tarefa.
:::

## O que você precisa saber

### Onde a injeção ocorre

Uma expressão de workflow como `${{ github.event.pull_request.title }}` é avaliada antes de o runner iniciar o shell. Se o resultado for inserido no texto de um script `run`, o shell analisa o texto resultante como sintaxe de programa. Assim, um título que contenha aspas, separadores de comando, substituições ou quebras de linha pode alterar a estrutura do script. O problema não é que os títulos de pull requests sejam inerentemente executáveis. O perigo está em colocar texto não confiável em uma posição na qual um analisador o trate como código-fonte.

A mesma preocupação se aplica a nomes de branches, títulos de issues, mensagens de commits, rótulos e outros campos de eventos que um colaborador pode influenciar. Um valor que parece inofensivo em execuções comuns pode ser elaborado deliberadamente. A redação de logs não impede a injeção de comandos, e colocar uma expressão entre aspas dentro de um comando shell é uma defesa frágil, pois a expansão da expressão ocorre antes da análise do shell. Evite construir um comando a partir de texto de eventos não confiável.

### Passe os dados separadamente

O padrão recomendado pelo GitHub para scripts inline consiste em colocar a expressão em uma variável de ambiente e referenciar essa variável no script. Assim, o programa shell permanece fixo no arquivo do workflow. O valor do evento é fornecido pelo ambiente do processo, em vez de ser usado para gerar código-fonte do shell. Coloque a variável entre aspas ao usá-la no Bash, para que espaços em branco e caracteres curinga permaneçam em um único argumento quando o comando espera um argumento.

As variáveis de ambiente impedem esse caminho específico de geração de código-fonte; elas não tornam seguro todo uso. Uma ferramenta chamada pode interpretar seus argumentos como expressão regular, consulta, caminho de arquivo ou outra linguagem. Valide o valor para a operação exata. Por exemplo, se a política aceita títulos de até 100 caracteres e exige um prefixo de ticket, aplique essas regras antes de usar o título. Não remova pontuação indiscriminadamente se ela for conteúdo válido. A validação deve definir o formato aceito, não uma ideia vaga de sanitização da entrada.

Uma action que recebe o valor como entrada também pode mantê-lo separado da geração do shell. O GitHub documenta um padrão baseado em action para processar um valor de contexto como argumento. Seja usando uma action ou um script inline, revise como o programa que recebe o argumento o trata e se grava o valor nos logs.

### Mantenha a autoridade restrita

O risco de injeção e a autoridade do token interagem. Se uma verificação apenas lê arquivos de origem, ela não deve receber permissão para gravar conteúdo no repositório, publicar pacotes ou administrar issues. Defina um mapa `permissions` restritivo para o workflow ou job. Quando qualquer permissão for especificada, as permissões omitidas do mapa serão definidas como `none`; liste os acessos específicos de que o job precisa. Uma verificação de título somente de leitura pode usar `contents: read` ou uma combinação mais restrita, adequada ao trabalho. Um job separado que publica um status ou comentário pode receber apenas a permissão de gravação correspondente.

Considere também qual código o evento executa. Pull requests de forks e workflows com gatilhos privilegiados exigem separação cuidadosa, pois as cargas de eventos e o código obtido podem não ser confiáveis. Um padrão de script mais seguro, por si só, não torna seguro executar um workflow privilegiado com código controlado por atacantes. Não exponha segredos de implantação a um linter de títulos.

## Como funciona na prática

Um revisor encontra expansão direta de expressão em um validador de títulos. A etapa revisada fornece o título pelo ambiente e limita o token do workflow à leitura de conteúdo. O script verifica o prefixo exigido usando uma variável entre aspas. Uma equipe real pode usar um programa validador dedicado para regras mais detalhadas de comprimento e caracteres.

```yaml
name: Validate pull request title
on:
  pull_request:
    types: [opened, edited, synchronize]
permissions:
  contents: read
jobs:
  title:
    runs-on: ubuntu-latest
    steps:
      - name: Check title prefix
        env:
          PR_TITLE: ${{ github.event.pull_request.title }}
        run: |
          if [[ "$PR_TITLE" =~ ^OPS-[0-9]+: ]]; then
            printf '%s\n' 'Title prefix accepted'
          else
            printf '%s\n' 'Title must start with an OPS ticket'
            exit 1
          fi
```

A expressão do workflow está em um mapeamento `env`, não dentro do programa Bash gerado. O texto do script permanece igual, independentemente do conteúdo do título. O Bash lê o valor do ambiente ao avaliar `"$PR_TITLE"`; o título não é analisado novamente como sintaxe do shell. A expressão regular é definida pelo repositório, e a validação verifica a política que a equipe realmente exige. Se a verificação passar o título posteriormente para outro comando, o autor ainda deve usar a interface segura de argumentos dessa ferramenta e não concatenar o valor em outro script ou consulta.

Para um título com aspas e ponto e vírgula, a verificação compara o valor inteiro com a expressão fixa. Ela não executa o texto após o ponto e vírgula. Para um título que não atende à regra do prefixo, o processo termina com um código diferente de zero e o job informa uma falha de validação. A mensagem omite deliberadamente o título completo, evitando exibir desnecessariamente marcação hostil ou texto sensível nos logs.

A equipe então verifica o contexto do evento e do job. Workflows `pull_request` devem ser tratados como processamento de conteúdo controlado por colaboradores. A verificação de título não precisa de um segredo do repositório. Se outro job precisar publicar uma versão, mantenha-o vinculado a um evento confiável e a um limite explícito de permissões, em vez de adicionar credenciais de publicação a esta verificação. Revise o código da action e os logs após uma execução de teste com valores válidos e inválidos, pois ferramentas downstream podem imprimir argumentos ou interpretá-los de maneiras inesperadas.

### Escolha um padrão de tratamento

| Padrão | Uso adequado | Principal questão da revisão |
|---|---|---|
| Passe por `env` e depois coloque a variável entre aspas | Um script inline curto e fixo precisa de um valor do evento | Cada uso trata o valor como dado e valida o formato esperado? |
| Passe como entrada de uma action | Uma action mantida foi projetada para processar o valor | A action trata a entrada com segurança e evita permissões desnecessárias? |
| Expressão direta no código-fonte `run` | Quase nunca é adequado para dados de eventos não confiáveis | Um valor elaborado pode alterar a sintaxe do shell antes da execução? |

### Revise todo o caminho dos dados

O limite de ambiente protege o código-fonte do shell contra substituição direta por expressão, mas o valor ainda passa pelo workflow, pelo ambiente de um processo e possivelmente por um programa posterior. Revise esse caminho de ponta a ponta. Identifique onde o valor do evento entra no job, qual etapa o recebe, se ele se torna um argumento ou conteúdo de arquivo e se a ferramenta que o recebe tem seu próprio parser. Uma transferência segura em um limite não garante tratamento seguro em todos os limites seguintes.

Um validador de título deve declarar o formato aceito e retornar um status claro. Mantenha a expressão regular ou lógica de validação fixa em código controlado pelo repositório e crie uma mensagem de falha útil sem repetir o título bruto. Teste um prefixo de ticket válido, um prefixo ausente, aspas, ponto e vírgula, espaços em branco e uma quebra de linha usando entradas sintéticas. O resultado esperado é aprovação apenas para valores que atendem à regra documentada, mantendo a pontuação como dado inerte. Inclua esses casos em um pequeno teste automatizado para que uma refatoração futura não reintroduza a interpolação direta no código-fonte.

Revise as permissões junto com o tratamento da entrada. O workflow deste exemplo lê o conteúdo do repositório, portanto escopos amplos de gravação são desnecessários. Se o job precisar depois publicar um status, separe essa capacidade no menor job que a exija e conceda somente a permissão de status. Não passe segredos ao verificador de título. Um workflow de validação acionado por conteúdo controlado por colaborador não deve fazer checkout e executar código não confiável com credenciais privilegiadas.

Os logs fazem parte do caminho dos dados. Mesmo quando um valor não consegue alterar a sintaxe do shell, ele pode conter marcação, informações pessoais ou texto que cause uma saída confusa. Prefira mensagens de status concisas e evite despejar o payload do evento por conveniência. Ao depurar, use valores sintéticos e diagnósticos direcionados em vez de imprimir todo o ambiente. Preserve no ticket a revisão do workflow e a classe de entrada testada para que a correção possa ser revisada sem armazenar texto hostil ou sensível.

:::predict Evidência: uma verificação de título passa `PR_TITLE` por `env` e usa aspas, mas uma etapa posterior concatena esse valor em um script de shell gerado e o job tem `contents: write`. Que duas alterações tratam os riscos observados?
Resposta: mantenha o título como dado na operação posterior, usando uma interface segura de argumento ou entrada e validando seu formato; reduza também as permissões do token do job à leitura mínima necessária. A transferência inicial por ambiente não torna segura a geração posterior de código-fonte.
:::

:::warning Armadilhas comuns
- **Colocar a expressão entre aspas no bloco `run`.** A interpolação da expressão ocorre antes da análise do shell. Mova o valor para `env` e coloque a referência à variável entre aspas.
- **Presumir que o ambiente torna todos os usos inofensivos.** Um utilitário downstream pode interpretar um valor como padrão ou consulta. Valide de acordo com a interface desse utilitário.
- **Usar uma regra ampla de limpeza como validação.** Apagar pontuação pode alterar o significado e ainda deixar formas inseguras. Defina o formato aceito e rejeite valores fora dele.
- **Dar acesso de gravação a um linter porque outro job precisa dele.** Separe os jobs e atribua a cada um apenas as permissões necessárias.
- **Imprimir o valor não confiável inteiro em caso de falha.** Prefira uma mensagem curta sobre a política. Inspecione os logs para identificar divulgações inesperadas por ferramentas.
- **Tratar uma verificação segura de títulos como prova de que um gatilho privilegiado é seguro.** Revise separadamente o comportamento ao obter o código, o contexto do gatilho, os segredos e o escopo do token.
:::

:::exam-lens Foco no exame
- Reconheça valores de contexto de eventos como não confiáveis quando colaboradores puderem controlá-los.
- Explique por que interpolar esse tipo de valor em `run` pode alterar o programa shell antes da execução.
- Escolha uma variável de ambiente ou uma entrada de action para passar dados separadamente do código-fonte do script.
- Aplique validação ao formato de entrada pretendido e coloque entre aspas as expansões de variáveis do shell.
- Limite as permissões do token e evite expor segredos a jobs que processam contribuições não confiáveis.
:::

## Resumo

- A substituição de expressões no código-fonte do shell ocorre antes de o shell analisar o script.
- Passe o texto do evento por uma variável de ambiente ou entrada de action para manter o programa fixo.
- Coloque variáveis do shell entre aspas e valide os valores de acordo com os requisitos reais da operação.
- Restrinja as permissões do token e mantenha o trabalho privilegiado separado do processamento de pull requests não confiáveis.
- Verifique a ferramenta que recebe os dados e os logs resultantes, além do YAML do workflow.
