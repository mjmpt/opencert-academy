---
id: ghc-l-4.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-4.1
lang: pt-br
title: Estrutura de prompt, determinação de contexto e boas práticas
summary: Estruture prompts do Copilot de forma eficaz, entenda como editores e workspaces determinam contexto automaticamente e aplique boas práticas
  de criação de prompts.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/prompt-engineering
  title: Prompt engineering for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - start general, then get specific
  - break complex tasks into simpler tasks
  - context
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/repository-indexing
  title: Repository indexing for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - index
  - copilot
  - context
- url: https://docs.github.com/en/copilot/get-started/best-practices
  title: Best practices for using GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - be specific about your requirements
  - provide examples
  - coding practices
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
Um desenvolvedor júnior pede ao Copilot Chat para "fix my data importer" enquanto mantém apenas `README.md` aberto no editor. O Copilot responde com um script genérico em Python usando `pandas`, embora o projeto seja um microsserviço em Go que usa `encoding/csv` e helpers personalizados de nova tentativa definidos em dois arquivos fechados. Você precisa ensinar à equipe como o Copilot determina contexto automaticamente, como estruturar prompts da intenção ampla até restrições concretas e quais hábitos diários de criação de prompts geram código preciso já na primeira tentativa.
:::

## O que você precisa saber

### Como o GitHub Copilot determina o contexto

Um prompt nunca é avaliado isoladamente; o Copilot combina suas palavras ou comentários explícitos com o **contexto** implícito coletado do seu ambiente:

- **Sugestões em linha no IDE**: O Copilot inspeciona o código **antes e depois** do cursor (Fill-in-the-Middle), o **nome e a extensão do arquivo atual**, as **guias abertas vizinhas** (correspondendo símbolos e tipos relevantes) e a **estrutura do projeto / importações** (sujeito a exclusões de conteúdo). Manter arquivos de interface ou modelo relacionados abertos em guias adjacentes melhora drasticamente a qualidade das conclusões.
- **Copilot Chat no IDE**: Além de arquivos abertos e seleções de texto ativas, o Chat incorpora o histórico da conversa, a **indexação** do workspace/repositório (pesquisa semântica de código em todo o projeto), variáveis de contexto `#` explícitas (`#file`, `#selection`) e custom instructions ativas.
- **GitHub.com e Copilot CLI**: O contexto vem do repositório ativo, do diff da pull request, do corpo da issue, das fontes do Copilot Space, das referências de arquivo `@path` e dos arquivos `copilot-instructions.md` ou `AGENTS.md` descobertos.

### Anatomia e estrutura de um prompt eficaz

O GitHub documenta um padrão claro para estruturar prompts em comentários em linha, Chat, CLI e agentes:

1. **Comece geral, depois seja específico**: Abra com uma frase concisa de objetivo descrevendo *o que* você deseja construir ou resolver e, em seguida, liste requisitos específicos (entradas, tipos de retorno, comportamento de erro, bibliotecas, limites de desempenho).
2. **Coloque requisitos críticos no início e no fim**: Os LLMs dão peso extra às instruções no início e no fim de um prompt, portanto posicione ali as restrições inegociáveis em vez de enterrá-las no meio de um parágrafo longo.
3. **Divida tarefas complexas em etapas menores**: Em vez de solicitar um recurso inteiro com vários módulos em um único prompt gigante, decomponha-o em funções de responsabilidade única ou subtarefas sequenciais.
4. **Descreva a intenção por meio de boas práticas de programação**: Nomes significativos de função (`parseInvoiceCsvRow` em vez de `process`), tipos claros de parâmetros e docstrings de nível superior atuam como contexto de alto sinal para conclusões em linha.

### Boas práticas de criação de prompts

- **Forneça exemplos explícitos de entrada/saída ou testes de unidade**: Mostrar entradas esperadas, casos extremos e formatos de retorno elimina ambiguidade mais rápido do que texto abstrato.
- **Referencie arquivos e símbolos exatos**: Use `#file:path/to/file` no Chat do IDE ou `@path` na Copilot CLI em vez de deixar o modelo adivinhar nomes de arquivos ou esquemas.
- **Declare bibliotecas e padrões desejados de forma positiva**: Especifique "Use a biblioteca padrão Go `encoding/csv` e retorne erros encapsulados com `fmt.Errorf`" em vez de deixar as escolhas tecnológicas em aberto.
- **Itere de forma incremental**: Gere um pequeno helper, verifique-o com testes e refine por meio de acompanhamentos focados em vez de gerar 300 linhas de uma vez.

| Sinal de contexto ou prática | Aplica-se a | O que informa ao Copilot | Ação do desenvolvedor |
| --- | --- | --- | --- |
| Prefixo + sufixo ao redor do cursor (FIM) | Sugestões em linha | Sintaxe imediata, tipos e fluxo de retorno esperado | Escreva assinaturas limpas, tipos e comentários antes do cursor |
| Guias abertas vizinhas | Sugestões em linha e Chat | Structs de domínio, interfaces e padrões de helper | Abra guias relevantes de `types`/`models`; feche arquivos sem relação |
| Indexação de workspace / repositório | Chat do IDE, Agentes, GitHub.com | Arquitetura entre arquivos e utilitários existentes | Mantenha o workspace indexado; mencione símbolos ou `#file` |
| Objetivo geral -> restrições específicas | Prompts de Chat, CLI e Agent | Escopo primeiro, proteções exatas no início e no fim | Comece com o objetivo, liste restrições e nomeie bibliotecas permitidas |
| Decomposição de tarefas | Em linha e Chat | Alvo claro de responsabilidade única por etapa | Divida fluxos de várias etapas em funções sequenciais |

## Como funciona na prática

Reescreva a solicitação vaga do desenvolvedor júnior ("fix my data importer") usando boa preparação de contexto e prompt estruturado tanto na codificação em linha quanto no Chat.

Primeiro, para **conclusões em linha**, abra `internal/importer/types.go` em uma guia adjacente para que o Copilot veja a struct exata `InvoiceRow` e então escreva uma assinatura descritiva e comentário dentro de `internal/importer/csv.go`:

```go
package importer

import (
	"encoding/csv"
	"fmt"
	"io"
)

// ParseInvoices reads CSV rows from r using the header row (id,amount_cents,currency).
// It skips empty lines, rejects negative amounts, and returns all valid InvoiceRow records.
func ParseInvoices(r io.Reader) ([]InvoiceRow, error) {
```

Como `ParseInvoices` informa o pacote exato (`encoding/csv`), o parâmetro (`io.Reader`), a struct (`InvoiceRow` da guia aberta) e as regras de falha (ignorar linhas vazias, rejeitar valores negativos), o texto fantasma em linha se alinha imediatamente à sua base de código em Go.

Segundo, para o **Copilot Chat**, anexe explicitamente os arquivos relevantes e estruture o prompt do objetivo geral aos requisitos específicos:

```text
Update #file:internal/importer/csv.go to support streaming large CSV files without loading the full file into memory.

Requirements:
- Use Go standard library `encoding/csv` and match error wrapping style in #file:internal/importer/errors.go.
- Process rows one at a time via a callback `func(InvoiceRow) error` and stop immediately on callback error.
- Reject negative `amount_cents` or non-3-letter `currency` codes with a descriptive row-numbered error.
- Do not add external third-party dependencies.
```

Observe como o prompt abre com o objetivo de alto nível, fixa os arquivos exatos com `#file`, especifica restrições com clareza e repete limites críticos de dependência no final.

### Torne a solicitação de contexto verificável

Um prompt pode ser específico e ainda assim deixar o modelo sem os arquivos que definem o contrato do projeto. No cenário do importador, `README.md` pode explicar o serviço, mas não fornece a assinatura exata de um helper em um arquivo fechado nem os campos de `InvoiceRow`. Abra esses arquivos no IDE ou anexe-os explicitamente no Chat e depois indique qual comportamento existente deve ser reutilizado. Não peça ao Copilot que infira uma interface privada a partir do nome de um pacote ou de uma descrição ampla do recurso.

Antes de aceitar uma alteração gerada, compare os imports e tipos com os arquivos de referência. Verifique se o comportamento de erro solicitado corresponde às convenções do repositório e se nenhuma dependência externa foi adicionada quando o prompt a proibia. Uma solicitação bem estruturada reduz a ambiguidade, mas o resultado ainda precisa de revisão e testes. Quando a tarefa envolve várias preocupações, solicite uma etapa por vez: identifique o contrato de dados, implemente o processamento das linhas, adicione casos de erro e, então, escreva ou execute os testes. Assim fica mais fácil localizar qual requisito deixou de ser preservado em uma alteração posterior.

:::predict O Copilot propõe um importador com `pandas` depois de ver apenas `README.md`; o repositório usa Go `encoding/csv` e um helper de repetição em um arquivo fechado. Que alteração de contexto e estrutura de prompt resolveria as duas incompatibilidades?

**Resposta:** Abra ou anexe explicitamente os arquivos relevantes da interface Go e do helper de repetição; em seguida, declare o objetivo e depois as restrições concretas de entrada, erro, dependência e retorno. Coloque os requisitos inegociáveis no início e no fim do prompt e divida o importador em etapas revisáveis.
:::

:::warning Armadilhas comuns
- **Fechar guias relevantes de interface/esquema antes de enviar o prompt**: Depender de conclusões em linha enquanto `types.go` ou `schema.prisma` está fechado obriga o Copilot a adivinhar nomes de campos de memória.
- **Escrever prompts vagos de uma linha como "make this better"**: Sem métricas alvo (latência, legibilidade, tratamento de erros) ou restrições de linguagem, o Copilot escolhe padrões arbitrários.
- **Pedir um subsistema inteiro em um único prompt**: Prompts monolíticos produzem código frágil e mal integrado; decompor em etapas sequenciais produz unidades mais limpas e testáveis.
- **Enterrar restrições críticas de segurança ou API no meio de um bloco de texto**: Posicione restrições obrigatórias no início e no fim do prompt.
- **Usar nomes genéricos de função como `handleData(x)`**: Nomes fracos privam o modelo de pistas de intenção; nomes fortes e anotações de tipo orientam conclusões automaticamente.
:::

:::exam-lens Foco do exame
- Identificar como o Copilot determina contexto entre superfícies (código antes/depois do cursor via FIM, nome/extensão do arquivo, guias abertas vizinhas, estrutura do projeto, indexação de workspace/repositório, referências `#file`/`@`, custom instructions).
- Conhecer a estrutura de prompt recomendada: **começar geral e depois ser específico**, colocar requisitos principais no **início e no fim**, dividir tarefas complexas em subtarefas mais simples e fornecer exemplos.
- Reconhecer por que abrir arquivos vizinhos relevantes e usar identificadores descritivos melhora conclusões em linha sem alterar configurações do Chat.
:::

## Resumo

- O Copilot coleta contexto automaticamente do código ao redor (FIM), nomes de arquivos ativos, guias abertas no editor, índices de workspace e referências explícitas a arquivos.
- Prompts bem estruturados começam com um objetivo geral, seguem com restrições concretas e posicionam regras críticas no início e no fim.
- Decompor tarefas complexas em pequenas etapas e nomear funções e tipos com clareza produz código de maior precisão.
- Fechar guias sem relação e manter arquivos chave de esquema ou interface abertos evita ruído de contexto durante a codificação em linha.
