---
id: ghc-l-4.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-4.1
lang: pt-br
title: Técnicas de prompt zero-shot e few-shot
summary: Escolha entre prompts zero-shot, one-shot e few-shot no GitHub Copilot para impor formatos personalizados, regras de domínio e padrões
  consistentes de testes.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/prompt-engineering
  title: Prompt engineering for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - give examples
  - example input data
  - unit tests
- url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/
  title: Introduction to prompt engineering with GitHub Copilot (Microsoft Learn)
  checked: 2026-12-18
  expect:
  - craft effective prompts
  - prompt engineering
  - copilot's responses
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
Um engenheiro de integração precisa que o Copilot faça o parsing de strings legadas de cobrança de telecomunicações para um esquema JSON interno rigoroso e, mais tarde, pede ao Copilot para gerar um helper padrão de verificação de integridade SQL. Para a verificação padrão, um prompt simples de uma linha produz código limpo imediatamente. Para o parser personalizado de cobrança, instruções simples classificam repetidamente de forma errada códigos de desconto opcionais e formatos de data. Você precisa explicar quando o **prompt zero-shot** é suficiente e como o **prompt one-shot** e o **prompt few-shot** resolvem ambiguidades de formato e casos extremos.
:::

## O que você precisa saber

### Prompt zero-shot

No **prompt zero-shot**, você descreve a tarefa diretamente sem fornecer exemplos de entrada e saída. O modelo depende apenas do seu conhecimento pré-treinado mais o contexto do arquivo ao redor.

- **Quando o zero-shot funciona bem**: Expressões idiomáticas padrão de programação, algoritmos comuns, chamadas de bibliotecas bem conhecidas (por exemplo, ordenar objetos, escrever uma verificação de integridade HTTP padrão ou explicar um stack trace de erro) ou tarefas de refatoração em que o código existente já demonstra o estilo do projeto.
- **Vantagens**: Rápido de escrever, consome o mínimo de tokens na janela de contexto e evita enviesar o modelo para um caso extremo estreito não intencional.
- **Limitações**: Falha quando sua organização usa regras proprietárias de formatação, convenções não óbvias de casos extremos, DSLs personalizadas ou estilos de asserção específicos que diferem dos padrões públicos genéricos.

### Prompts one-shot e few-shot

No **prompt one-shot** (um único exemplo) e no **prompt few-shot** (normalmente de dois a cinco exemplos diversos), você incorpora pares representativos de entrada/saída, transformações de dados de exemplo ou implementações de código existentes diretamente no prompt ou no arquivo ativo antes de pedir ao Copilot para gerar o próximo item.

- **Por que exemplos superam descrições em texto**: Demonstrar casos extremos exatos (como parsing de data `05/02/24` versus `12-1-23`, ou capitalização específica de campos JSON) remove ambiguidades que levariam parágrafos para descrever e reduz novas tentativas de prompt.
- **Escolha de exemplos representativos**: Inclua casos normais *e* casos extremos complicados (valores vazios, sufixos opcionais, formatos de limite) para que o modelo não se ajuste apenas a uma única estrutura de caminho feliz.
- **Testes como especificações few-shot**: O GitHub recomenda explicitamente usar **testes de unidade como exemplos**. Escrever ou gerar casos de teste de unidade primeiro fornece ao Copilot expectativas few-shot executáveis antes que ele escreva a implementação.
- **Equilíbrio no orçamento de tokens**: Adicionar dezenas de exemplos redundantes desperdiça tokens da janela de contexto e pode expulsar o contexto do arquivo. Mantenha conjuntos few-shot concisos (frequentemente 2 a 5 exemplos distintos) e mova convenções permanentes para `.github/copilot-instructions.md` ou modelos `.prompt.md`.

### Aplicação de zero-shot versus few-shot na edição em linha e no Chat

Em **conclusões em linha**, o prompt few-shot costuma acontecer naturalmente no código: escrever dois casos `switch`, dois testes de unidade ou dois pares de comentário e exemplo acima do cursor faz o Copilot corresponder exatamente ao padrão para o terceiro e o quarto itens. No **Copilot Chat**, você fornece exemplos explicitamente dentro do prompt ou referencia um arquivo exemplar existente com `#file:tests/example.test.ts` para que o módulo recém-gerado siga as convenções da equipe.

| Técnica | Exemplos incluídos | Custo de tokens | Mais indicada para | Risco se mal utilizada |
| --- | --- | --- | --- | --- |
| Zero-shot | `0` | Menor | Tarefas bem conhecidas, boilerplate, explicação de código, APIs padrão | Formato de saída ambíguo ou tratamento incorreto de casos extremos |
| One-shot | `1` | Baixo | Seguir um modelo existente claro ou esquema único de destino | O modelo pode se ajustar demais ao caso extremo desse único exemplo |
| Few-shot | `2` a `5+` | Moderado | Parsers personalizados, mapeamento rigoroso de JSON/log, regras de domínio, testes de unidade | Prompt inchado ou padrões conflitantes se os exemplos se contradisserem |

## Como funciona na prática

Compare prompts zero-shot e few-shot nas duas tarefas do cenário.

Primeiro, para o endpoint padrão **zero-shot** de verificação de integridade em Go, não são necessários exemplos porque a tarefa corresponde a padrões universais de handler HTTP:

```text
Write an HTTP handler named `HealthHandler` in Go that returns HTTP 200 with JSON `{"status":"ok"}` and `Content-Type: application/json`, and returns HTTP 503 if `db.PingContext(r.Context())` returns an error.
```

Segundo, para o **parser personalizado de cobrança**, um prompt zero-shot deixa regras de delimitador, códigos de desconto opcionais e escala de moeda ambíguos. Mude para **prompt few-shot** fornecendo pares concretos de entrada/saída diretamente no prompt (ou como exemplos em comentários em linha acima da função):

```text
Write a TypeScript function `parseBillingCode(raw: string): BillingLine` that parses legacy billing strings into strict objects.

Examples:
Input: "INV-2026-0041|USD|1995|DISC10"
Output: { invoiceId: "INV-2026-0041", currency: "USD", amountCents: 1995, discountCode: "DISC10" }

Input: "INV-2026-0042|EUR|500|"
Output: { invoiceId: "INV-2026-0042", currency: "EUR", amountCents: 500, discountCode: null }

Input: "CM-2026-0009|USD|-250|REFUND"
Output: { invoiceId: "CM-2026-0009", currency: "USD", amountCents: -250, discountCode: "REFUND" }

Throw an `InvalidBillingCodeError` if pipe count is not 3 or `amountCents` is not an integer.
```

Esses três exemplos esclarecem imediatamente a estrutura delimitada por pipes, a preservação de centavos inteiros, o mapeamento de campos finais vazios para `null` e notas de crédito negativas (`CM-`) sem escrever uma especificação de 200 palavras.

Da mesma forma, dentro de um arquivo de teste de unidade, escrever dois métodos concretos de teste funciona como contexto few-shot para conclusões em linha ao adicionar um terceiro caso extremo, ou referenciar `#file:src/routes/users.test.ts` no Chat fornece um modelo one-shot ao vivo para testar uma nova rota. Você também pode aplicar prompt few-shot dentro de comentários de código em linha logo acima da assinatura de uma função ao trabalhar em um IDE sem abrir o painel do Chat. Ao colocar duas linhas breves de comentário com entrada/saída acima de `parseBillingCode`, o Copilot imediatamente espelha os nomes de campos, o tratamento de delimitadores e a convenção de erro em texto fantasma enquanto você digita o corpo da função.

Quando você padronizar posteriormente um prompt few-shot que toda a equipe repete entre sprints, salve-o dentro de `.github/prompts/` como um modelo `.prompt.md` em vez de digitar novamente os exemplos em cada nova sessão de chat. Isso preserva a consistência entre engenheiros enquanto mantém prompts individuais de chat curtos e rápidos.

### Mantenha os exemplos representativos e dentro do escopo

A utilidade do contexto one-shot ou few-shot depende de os exemplos corresponderem à regra, não de sua quantidade. No formato de cobrança, o campo final vazio e a nota de crédito negativa são casos materialmente diferentes de outra fatura positiva comum. Inclua esses casos junto com um exemplo normal e mantenha os mesmos nomes e tipos de campo em cada objeto esperado. Se dois exemplos discordarem sobre se um desconto ausente vira `null` ou uma string vazia, o prompt ensina comportamentos conflitantes.

Use identificadores e valores sintéticos. Inclua a regra de quantidade inválida de delimitadores como um requisito direto, porque os exemplos talvez não demonstrem todas as formas inválidas. Depois da geração, mantenha os pares de entrada e saída como casos de teste ou transforme-os em um teste que verifique o objeto exato. Assim, o contexto do prompt se torna uma verificação repetível, em vez de depender de uma transcrição de chat. Para o handler de saúde padrão, uma instrução zero-shot concisa continua apropriada porque o status esperado e a resposta JSON já estão explícitos.

:::predict Um prompt zero-shot continua interpretando incorretamente o campo opcional de desconto no fim das strings de cobrança, enquanto uma solicitação padrão de health check em Go já produz o handler esperado. Qual abordagem de prompting se encaixa em cada tarefa e que evidências os exemplos devem incluir?

**Resposta:** Mantenha zero-shot para o padrão de health check. Use exemplos few-shot para o parser personalizado, mostrando casos normal, com campo opcional vazio e de nota de crédito negativa, com os formatos exatos de saída; depois, verifique o comportamento gerado com testes.
:::

```oca-lab
{
  "id": "ghc-l-4.1b-billing-prompt-shots",
  "type": "branch",
  "title": "Escolha exemplos para o parser de cobrança",
  "prompt": "Use a ambiguidade conhecida da entrada para escolher um prompt e um conjunto de verificação.",
  "trademark": "Exercício ilustrativo de administração e fluxo de trabalho do GitHub Copilot com evidências sintéticas.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O handler de health check padrão em Go já corresponde à resposta esperada com uma solicitação direta. O parser de cobrança ainda confunde um campo opcional de desconto vazio com a ausência de um delimitador. Qual abordagem de prompting é adequada para o parser?",
      "choices": [
        {
          "label": "Use um prompt few-shot conciso com pares de entrada e saída para um caso normal, um desconto vazio e uma nota de crédito negativa.",
          "verdict": "best",
          "outcome": "Os exemplos esclarecem a quantidade de delimitadores, o mapeamento para null e o comportamento de valores negativos.",
          "explain": "Poucos casos representativos e diferentes reduzem a ambiguidade melhor do que uma explicação ampla.",
          "next": "second"
        },
        {
          "label": "Mantenha zero-shot para ambas as tarefas e repita “trate o formato com cuidado”.",
          "verdict": "avoid",
          "outcome": "A ambiguidade do parser é estrutural; repetir uma instrução geral não mostra a forma exata da saída.",
          "explain": "Use uma instrução direta para um padrão comum e exemplos para o formato personalizado."
        },
        {
          "label": "Forneça vinte faturas normais quase idênticas e nenhum caso de borda.",
          "verdict": "avoid",
          "outcome": "Um conjunto redundante de casos comuns pode ocupar o contexto e deixar sem especificação a ambiguidade exata.",
          "explain": "Escolha um conjunto pequeno e variado que cubra o caso normal e os comportamentos de borda."
        }
      ]
    },
    "second": {
      "prompt": "A saída do parser agora corresponde aos três exemplos. O que a equipe deve fazer antes de adotar a implementação?",
      "choices": [
        {
          "label": "Considere a saída gerada correta porque os exemplos foram incluídos.",
          "verdict": "avoid",
          "outcome": "Um prompt não comprova que a implementação analisa corretamente todas as entradas relevantes.",
          "explain": "Verifique o código resultante com verificações executáveis."
        },
        {
          "label": "Substitua os exemplos sintéticos por linhas reais de cobrança de clientes para parecer mais realista.",
          "verdict": "avoid",
          "outcome": "Registros reais de clientes são desnecessários e aumentam a exposição de dados.",
          "explain": "Mantenha no prompt exemplos sintéticos e representativos."
        },
        {
          "label": "Adicione ou execute testes determinísticos para esses casos e inspecione o tratamento de erros para delimitadores malformados.",
          "verdict": "best",
          "outcome": "Os exemplos orientam a geração, enquanto os testes verificam o comportamento e expõem o tratamento de entradas malformadas.",
          "explain": "Exemplos few-shot são contexto, não prova em tempo de execução."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Usar prompts few-shot com exemplos inconsistentes**: Se o Exemplo 1 retorna `undefined` para campos ausentes e o Exemplo 2 retorna `null`, o Copilot produz saída imprevisível.
- **Colocar 20 exemplos quase idênticos em um prompt**: Exemplos redundantes consomem tokens e diluem a atenção sem ensinar novos casos extremos; prefira de 3 a 4 casos de limite distintos.
- **Insistir em zero-shot após duas tentativas com falha**: Se o Copilot entender mal um formato personalizado de data ou CSV duas vezes, pare de reformular adjetivos e adicione exemplos concretos de entrada/saída.
- **Esquecer de incluir exemplos negativos ou de erro**: Mostrar apenas entradas válidas faz o Copilot omitir validação ou inventar fallbacks silenciosos em dados malformados.
- **Colocar registros reais de clientes como exemplos few-shot**: Sempre sintetize entradas de amostra anonimizadas ao demonstrar formatos em prompts.
:::

:::exam-lens Foco do exame
- Definir e diferenciar prompts **zero-shot** (sem exemplos, depende de padrões pré-treinados + contexto de código), **one-shot** (um único exemplo de referência) e **few-shot** (vários exemplos de entrada/saída).
- Escolher a técnica adequada para um cenário: zero-shot para expressões idiomáticas padrão versus few-shot para esquemas rigorosos, parsing multiformato ou convenções personalizadas da equipe.
- Reconhecer que fornecer **testes de unidade** ou anexar um `#file` exemplar serve como contexto few-shot/one-shot eficaz.
- Entender o equilíbrio entre cobertura de exemplos (cobrindo limites válidos e de erro) e orçamento de contexto em tokens.
:::

## Resumo

- O prompt zero-shot instrui o Copilot diretamente sem exemplos e funciona melhor para padrões de código bem conhecidos e explicações diretas.
- Os prompts one-shot e few-shot fornecem exemplos representativos (entradas, saídas, modelos de código ou testes de unidade) para fixar formatos personalizados e casos extremos.
- Exemplos diversos e consistentes cobrindo casos normais e de falha oferecem maior precisão do que longas descrições em texto.
- Mantenha conjuntos de exemplos concisos para que caibam confortavelmente junto ao contexto do repositório na janela de tokens do modelo.
