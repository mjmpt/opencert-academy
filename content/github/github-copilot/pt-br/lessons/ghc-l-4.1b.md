---
id: ghc-l-4.1b
exam: github-copilot
lang: pt-br
title: "Técnicas de prompt zero-shot e few-shot"
summary: Escolha entre prompts zero-shot, one-shot e few-shot no GitHub Copilot para impor formatos personalizados, regras de domínio e padrões consistentes de testes.
---

## Cenário

Um engenheiro de integração precisa que o Copilot faça o parsing de strings legadas de cobrança de telecomunicações para um esquema JSON interno rigoroso e, mais tarde, pede ao Copilot para gerar um helper padrão de verificação de integridade SQL. Para a verificação padrão, um prompt simples de uma linha produz código limpo imediatamente. Para o parser personalizado de cobrança, instruções simples classificam repetidamente de forma errada códigos de desconto opcionais e formatos de data. Você precisa explicar quando o **prompt zero-shot** é suficiente e como o **prompt one-shot** e o **prompt few-shot** resolvem ambiguidades de formato e casos extremos.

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

## Armadilhas comuns

- **Usar prompts few-shot com exemplos inconsistentes**: Se o Exemplo 1 retorna `undefined` para campos ausentes e o Exemplo 2 retorna `null`, o Copilot produz saída imprevisível.
- **Colocar 20 exemplos quase idênticos em um prompt**: Exemplos redundantes consomem tokens e diluem a atenção sem ensinar novos casos extremos; prefira de 3 a 4 casos de limite distintos.
- **Insistir em zero-shot após duas tentativas com falha**: Se o Copilot entender mal um formato personalizado de data ou CSV duas vezes, pare de reformular adjetivos e adicione exemplos concretos de entrada/saída.
- **Esquecer de incluir exemplos negativos ou de erro**: Mostrar apenas entradas válidas faz o Copilot omitir validação ou inventar fallbacks silenciosos em dados malformados.
- **Colocar registros reais de clientes como exemplos few-shot**: Sempre sintetize entradas de amostra anonimizadas ao demonstrar formatos em prompts.

## Foco do exame

- Definir e diferenciar prompts **zero-shot** (sem exemplos, depende de padrões pré-treinados + contexto de código), **one-shot** (um único exemplo de referência) e **few-shot** (vários exemplos de entrada/saída).
- Escolher a técnica adequada para um cenário: zero-shot para expressões idiomáticas padrão versus few-shot para esquemas rigorosos, parsing multiformato ou convenções personalizadas da equipe.
- Reconhecer que fornecer **testes de unidade** ou anexar um `#file` exemplar serve como contexto few-shot/one-shot eficaz.
- Entender o equilíbrio entre cobertura de exemplos (cobrindo limites válidos e de erro) e orçamento de contexto em tokens.

## Resumo

- O prompt zero-shot instrui o Copilot diretamente sem exemplos e funciona melhor para padrões de código bem conhecidos e explicações diretas.
- Os prompts one-shot e few-shot fornecem exemplos representativos (entradas, saídas, modelos de código ou testes de unidade) para fixar formatos personalizados e casos extremos.
- Exemplos diversos e consistentes cobrindo casos normais e de falha oferecem maior precisão do que longas descrições em texto.
- Mantenha conjuntos de exemplos concisos para que caibam confortavelmente junto ao contexto do repositório na janela de tokens do modelo.
