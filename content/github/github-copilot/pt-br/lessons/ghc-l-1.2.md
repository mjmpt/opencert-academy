---
id: ghc-l-1.2
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-1.2
lang: pt-br
title: Validando código e saídas geradas por IA
summary: Valide código, testes e explicações do GitHub Copilot usando verificações funcionais, análise estática, auditorias de dependências e
  verificação de intenção.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/review-ai-generated-code
  title: Review AI-generated code (GitHub Docs)
  checked: 2026-12-18
  expect:
  - start with functional checks
  - codeql
  - verify context and intent
- url: https://docs.github.com/en/copilot/get-started/best-practices
  title: Best practices for using GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - check copilot's work
  - replace your expertise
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
Uma startup de logística acelera a entrega de recursos adotando o GitHub Copilot em seus serviços em Python e TypeScript. Duas sprints depois, uma indisponibilidade atinge a produção: um auxiliar de paginação gerado pelo Copilot compila e passa em testes básicos de caminho feliz, mas descarta silenciosamente o último item quando o limite da página coincide com um múltiplo exato de 25 e introduz uma dependência transitiva com uma vulnerabilidade conhecida. O líder de engenharia pede a você para estabelecer um fluxo repetível de validação que todo desenvolvedor deve executar antes de abrir um pull request.
:::

## O que você precisa saber

### Por que a saída da IA sempre exige validação

O GitHub Copilot gera código plausível prevendo sequências de tokens condicionadas ao seu prompt e ao contexto ao redor. Ele não prova formalmente equivalência funcional, não verifica distribuições de dados reais em produção nem garante conformidade com a sua arquitetura interna, a menos que ferramentas externas verifiquem o resultado. Mesmo quando o Copilot usa o agent mode para rodar um comando de teste, os próprios testes podem ter sido gerados pela IA e espelhar a mesma suposição errada da implementação.

A validação, portanto, protege quatro dimensões distintas da qualidade de software:

1. **Correção funcional**: O código compila, trata condições de contorno e atende aos requisitos de negócio em vez de cobrir apenas o caminho feliz?
2. **Adequação arquitetural e contextual**: A mudança reutiliza abstrações existentes do repositório, tipos de erro e convenções de log em vez de inventar auxiliares paralelos?
3. **Higiene de segurança e dependências**: O trecho evita falhas de injeção, segredos hardcoded, controle de acesso quebrado ou bibliotecas de terceiros arriscadas?
4. **Desempenho e manutenibilidade**: A solução escala sob volume realista de dados sem consultas N+1, vazamentos de memória ou aninhamento ilegível?

### O pipeline de validação em várias camadas

O GitHub recomenda combinar ferramentas automatizadas determinísticas com revisão humana estruturada, começando por verificações funcionais rápidas antes de inspeções arquiteturais mais profundas.

- **Compilador, verificador de tipos e linter**: Execute primeiro a verificação estrita de tipos (`tsc --noEmit`, `mypy`, `go vet`) e os linters do projeto. Essas ferramentas capturam assinaturas de métodos alucinadas, variáveis não usadas e incompatibilidades de tipo em segundos.
- **Testes automatizados unitários e de integração**: Nunca dependa apenas de testes escritos junto com o código sem inspecionar suas asserções. Verifique valores de fronteira (zero, negativo, coleções vazias, tamanhos de página off-by-one, entradas nulas) e confirme que estados de falha levantam os erros esperados.
- **Testes estáticos de segurança de aplicação (SAST) e qualidade de código**: Ferramentas como CodeQL e GitHub Code Quality detectam fluxos de contaminação (injeção de SQL, XSS, path traversal), problemas de manutenibilidade e lacunas de cobertura que uma leitura rápida costuma deixar passar.
- **Varredura de dependências e segredos**: Ferramentas como Dependabot e secret scanning sinalizam pacotes recém-introduzidos com CVEs conhecidas ou chaves de API hardcoded antes que o código chegue à branch padrão.
- **Revisão de intenção e suposições**: Pergunte se o código resolve o requisito real do chamado, se suposições de negócio ocultas foram inventadas e se utilitários existentes no repositório já realizam o mesmo trabalho.

### Usando o próprio Copilot como revisor secundário

Embora o Copilot nunca deva ser o único validador de sua própria saída, você pode usar o Copilot Chat e o Copilot code review para expor pontos cegos durante a validação. Pedir ao Copilot em uma nova thread de chat para inspecionar um diff em busca de casos extremos ausentes, riscos de concorrência ou falhas de segurança força o modelo a avaliar o código criticamente em vez de justificar sua conclusão anterior. Combinar esse feedback de IA com ferramentas determinísticas (testes, CodeQL, linters) oferece triagem rápida e comprovação verificável.

| Camada de validação | O que captura | Determinística? | Principais ferramentas / prática |
| --- | --- | --- | --- |
| Build e tipos estáticos | APIs alucinadas, tipos de parâmetros errados | Sim | Compilador, `tsc`, `mypy`, `eslint` |
| Testes unitários e de integração | Lógica off-by-one, casos extremos quebrados | Sim | `pytest`, `jest`, `go test`, Playwright |
| Varreduras de segurança e dependências | Falhas de injeção, chaves expostas, pacotes vulneráveis | Sim | CodeQL, Dependabot, secret scanning |
| Crítica assistida por IA | Cenários de teste ausentes, desvio arquitetural | Não (consultiva) | Nova revisão no Copilot Chat, Copilot code review |
| Revisão humana por pares | Lógica de negócio errada, suposições silenciosas, manutenibilidade | Julgamento humano | Revisão de pull request contra requisitos e README |

## Como funciona na prática

Use um fluxo de validação estruturado em duas etapas sempre que aceitar sugestões não triviais do Copilot ou revisar um pull request gerado por agente.

A Etapa 1 executa verificações locais determinísticas imediatamente após aceitar ou gerar código:

```sh
# Run type checks, linter, and test suite with coverage
npx tsc --noEmit
npm run lint
npm test -- --coverage

# Check for newly added or vulnerable dependencies
npm audit --audit-level=moderate
```

A Etapa 2 verifica contexto, intenção e suposições ocultas usando prompts focados em uma thread limpa do Copilot Chat antes de solicitar revisão humana por pares. Observe como cada prompt pede evidências e casos ausentes em vez de perguntar "este código está bom?":

```text
Review the diff in #file:src/pagination.ts against our API conventions in #file:docs/api-standards.md:
1. List every assumption this code makes about sort order, total count, and empty pages.
2. Identify boundary conditions (page=0, pageSize=1, exact multiple of pageSize, empty result) that are not covered by #file:tests/pagination.test.ts.
3. Check for any security or performance issues such as unbounded queries.
```

Depois que o Copilot listar os casos de fronteira ausentes, escreva ou inspecione você mesmo as asserções de teste correspondentes e confirme que o teste falha se você quebrar deliberadamente o limite off-by-one. Isso prova que o teste realmente verifica a invariante em vez de apenas chancelar um bug.

### Fazer cada camada de validação responder a uma pergunta diferente

Uma revisão confiável começa pelo requisito, não pelo diff gerado. No incidente de paginação, registre a invariante pretendida: com tamanho de página 25, cada item do resultado aparece exatamente uma vez em todas as páginas, inclusive quando a contagem total é múltipla exata de 25. Em seguida, inspecione a aritmética de limites da função auxiliar e a interpretação dos números de página pelo chamador. Isso evita que um teste apenas repita as premissas da implementação. Um teste concreto deve incluir resultado vazio, um item, 24 itens, 25 itens, 26 itens e uma página posterior quando o total for divisível por 25.

O compilador e o linter respondem se o código é sintaticamente válido e consistente com os tipos declarados e o estilo local. Eles não provam que um item não será descartado. Um teste unitário pode verificar a invariante de paginação, enquanto um teste de integração verifica se a resposta da API e o comportamento de continuação correspondem ao contrato do serviço. Revise as asserções com o mesmo cuidado que a implementação: um teste que verifica apenas a contagem retornada pode deixar passar um item duplicado ou o registro final omitido.

A revisão de dependências é uma etapa separada. Compare o manifesto de pacotes e o arquivo de bloqueio antes e depois da alteração, identifique adições diretas e transitivas e use o scanner de dependências configurado para avaliar avisos conhecidos. Se a função auxiliar puder usar uma biblioteca que já existe, evite adicionar um pacote novo sem um requisito. Uma suíte de testes aprovada não comprova que uma dependência recém-introduzida seja mantida ou esteja livre de vulnerabilidades conhecidas.

A análise estática e a revisão humana cobrem outras classes de risco. Use CodeQL e as verificações de segurança do repositório quando estiverem configuradas; depois, rastreie como uma entrada não confiável chega à consulta ou à resposta. Uma nova revisão com Copilot pode sugerir casos ausentes, mas é consultiva porque pode repetir a mesma premissa equivocada. Um revisor humano deve comparar o diff com o ticket, as notas de arquitetura e as evidências dos testes. Registre quais verificações foram executadas e o que demonstraram. Isso fornece aos futuros mantenedores uma base reproduzível para a aprovação, em vez de uma afirmação genérica de que a saída da IA parecia correta.

:::predict Evidência: o paginador gerado descarta o último item quando o total é exatamente 25, e o diff adiciona um pacote transitivo com um aviso conhecido. Quais verificações de validação independentes devem bloquear a pull request?
Resposta: adicione testes de limites que confirmem a identidade dos itens entre páginas, inspecione o manifesto e o arquivo de bloqueio, execute a análise de dependências e peça a um revisor humano que compare o comportamento com o contrato da API.
:::

:::warning Armadilhas comuns
- **Confiar em testes gerados por IA sem ler as asserções**: Se o Copilot escreve tanto uma função com bug quanto testes unitários que afirmam o comportamento com bug, a suíte de testes passa enquanto a produção quebra. Sempre verifique as saídas esperadas a partir dos primeiros princípios.
- **Pular CodeQL ou revisão de dependências para diffs pequenos**: Mesmo um auxiliar de cinco linhas pode introduzir um padrão de negação de serviço por regex, um template sem escape ou um pacote npm não avaliado.
- **Validar na mesma thread de chat poluída**: Perguntar ao Copilot "você cometeu algum erro?" dentro da thread que acabou de gerar o código incentiva o viés de confirmação. Abra uma sessão limpa ou use o Copilot code review.
- **Verificar apenas sintaxe e execução no caminho feliz**: Código que roda bem com três registros de exemplo pode falhar em arrays vazios, entrada Unicode, mudanças de fuso horário ou limites exatos de lote.
- **Confundir dicas de segurança do Copilot Chat com SAST completo**: O Copilot Chat identifica padrões comuns como XSS em `innerHTML`, mas o GitHub alerta explicitamente para não depender apenas do chat para análise abrangente de segurança.
:::

:::exam-lens Foco do exame
- Explicar por que a saída da IA generativa precisa ser validada mesmo quando compila e parece idiomática.
- Sequenciar o fluxo de validação: começar por verificações funcionais (build, testes, análise estática com CodeQL e Dependabot) e então verificar contexto, intenção de negócio e alinhamento arquitetural.
- Reconhecer a limitação de validar código de IA apenas com testes gerados por IA ou na mesma thread de conversa.
- Identificar quais ferramentas automatizadas do GitHub complementam a revisão humana (CodeQL, Dependabot, secret scanning, GitHub Code Quality).
:::

## Resumo

- A IA generativa prevê código plausível sem verificar lógica de negócio, dependências ao vivo ou invariantes de execução, tornando a validação obrigatória.
- A validação eficaz começa com checagens funcionais determinísticas: compilação, linting, testes focados em fronteiras, CodeQL e auditorias de dependências.
- Engenheiros devem verificar contexto e intenção para confirmar que o código segue a arquitetura do projeto e não inventa suposições de negócio.
- O Copilot Chat e o Copilot code review ajudam a descobrir testes ausentes e bugs sutis, enquanto portões determinísticos de CI e revisores humanos fornecem a garantia final.
