---
id: ghc-l-3.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-3.1
lang: pt-br
title: Processamento de entrada, criação de prompts, filtragem por proxy e pós-processamento
summary: Acompanhe o pipeline de processamento de entrada e saída do GitHub Copilot, desde a coleta de contexto e a criação de prompts FIM até
  o proxy do Azure e os filtros de toxicidade, segurança e código público.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/3-github-copilot-user-prompt-process-flow
  title: GitHub Copilot user prompt process flow (Microsoft Learn)
  checked: 2026-12-23
  expect:
  - fill-in-the-middle
  - proxy filter
  - post-processing
- url: https://docs.github.com/en/copilot/how-tos/manage-your-account/manage-policies
  title: Managing GitHub Copilot policies as an individual subscriber (GitHub Docs)
  checked: 2026-12-18
  expect:
  - 150 characters
  - suggestions matching public code
  - near match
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
Uma arquiteta de segurança de aplicações está analisando como o GitHub Copilot transforma algumas linhas de TypeScript em um editor aberto em uma sugestão de conclusão. Ela quer saber o que acontece antes de o prompt chegar ao LLM (como o código de prefixo e sufixo é montado, o que impede ataques de extração de prompts e se dados pessoais ou texto ofensivo são removidos) e o que acontece depois que o LLM responde (como código inseguro ou duplicatas de repositórios públicos são detectados antes de aparecerem na tela do desenvolvedor). Você precisa descrever com precisão os pipelines de entrada e saída.
:::

## O que você precisa saber

### Fluxo de entrada: coleta de contexto e criação de prompts

Antes que qualquer solicitação chegue a um modelo de IA, o cliente e o backend do Copilot criam um prompt estruturado em três etapas de entrada:

1. **Coleta de contexto e transmissão segura por HTTPS**: Seja ao digitar em um editor ou enviar uma pergunta no chat, o cliente envia a solicitação por HTTPS criptografado. Ao mesmo tempo, o Copilot coleta sinais de contexto local:
   - Código **antes e depois** da posição do cursor.
   - O **nome e o tipo/extensão do arquivo** ativo.
   - Trechos de **abas abertas adjacentes** no IDE, exceto arquivos bloqueados por exclusões de conteúdo.
   - **Estrutura do projeto, caminhos de arquivos e linguagens/frameworks detectados**.
2. **Pré-processamento Fill-in-the-Middle (FIM)**: Em vez de prever somente com base no texto *acima* do cursor, o Copilot usa **Fill-in-the-Middle (FIM)** para incorporar o prefixo anterior e o código de sufixo seguinte ao redor do cursor. Isso evita que as sugestões dupliquem chaves de fechamento, instruções return ou lógica de limpeza que já existem abaixo do cursor.
3. **Construção do prompt**: Instruções do sistema, instruções personalizadas do repositório (quando ativas), histórico da conversa ou menções no chat e o contexto de arquivos coletado são reunidos dentro do limite de tokens do modelo de destino.

### Filtragem pelo proxy de entrada e análise de toxicidade/privacidade

Depois de montado, o prompt passa por um **servidor proxy** antes de chegar ao LLM:

- **Filtro do proxy (segurança contra abuso e de prompts)**: O proxy inspeciona o tráfego para bloquear tentativas de manipulação de prompts destinadas a fazer o sistema revelar instruções internas ou detalhes internos da geração do modelo.
- **Filtragem de toxicidade**: Algoritmos de filtragem de conteúdo analisam o texto de entrada para bloquear discurso de ódio, linguagem ofensiva ou material nocivo antes de prosseguirem a extração de intenção e a geração.
- **Filtragem de dados pessoais**: Filtros de entrada procuram ativamente dados pessoais, como nomes, endereços físicos ou números de identificação, para proteger a privacidade do usuário antes da inferência do LLM.

### Geração de código e pós-processamento de saída

Depois de passar pelos filtros de entrada, o prompt chega ao LLM selecionado (ou ao modelo para o qual foi encaminhado), que gera sugestões de conclusão ou tokens para o chat. Antes de qualquer byte aparecer no IDE, a resposta passa pelo **pós-processamento de saída**:

1. **Filtro de toxicidade de saída**: Remove qualquer conteúdo gerado que seja nocivo ou ofensivo.
2. **Verificações de qualidade e segurança do código**: O proxy aplica verificações de pós-processamento para detectar falhas e bugs de segurança comuns, como cross-site scripting (XSS) ou padrões de SQL injection.
3. **Filtro de correspondência com código público (política opcional)**: Quando ativado (`Block`), o Copilot compara sugestões de código e aproximadamente **150 caracteres** do código ao redor com repositórios públicos no GitHub. Correspondências exatas ou aproximadas são **truncadas ou descartadas** antes de chegarem ao usuário. Quando configurado como `Allow` (ou em ferramentas que não oferecem suporte a `Block`), o código público correspondente recebe anotações com referências ao repositório e à licença.
4. **Entrega e ciclo de feedback**: Somente sugestões que passam por todas as verificações são formatadas e entregues ao cliente. As ações subsequentes do usuário (aceitar, editar, dispensar) alimentam a telemetria operacional e ajudam a melhorar a relevância das sugestões.

| Etapa do pipeline | Direção | Onde é executada | Responsabilidade principal |
| --- | --- | --- | --- |
| Coleta de contexto e FIM | Entrada | IDE do cliente / criador de prompts | Coletar prefixo, sufixo, nome do arquivo e abas abertas; aplicar Fill-in-the-Middle |
| Filtro do proxy | Entrada | um tenant do Azure do GitHub ou de outro fabricante de modelos | Bloquear tentativas de extração/manipulação de prompts e validar o tráfego |
| Filtro de toxicidade e dados pessoais | Entrada | Pipeline de segurança do Copilot | Analisar discurso de ódio, entradas abusivas e dados pessoais (nomes, endereços, IDs) |
| Inferência do LLM | Núcleo | Endpoints de modelos hospedados do Copilot | Gerar tokens candidatos com base no prompt e no contexto |
| Verificação de qualidade do pós-processamento e de código público | Saída | Proxy / camada de segurança do Copilot | Analisar XSS/SQLi, toxicidade e correspondências com código público em aproximadamente 150 caracteres; descartar ou truncar resultados que não passam |

## Como funciona na prática

Considere uma pessoa desenvolvedora editando `src/orders/lookup.ts` no VS Code, com `src/orders/types.ts` aberto em uma aba adjacente. Veja o conteúdo do editor na posição do cursor (`|`):

```typescript
import { OrderRecord } from "./types";

export async function findOrderByCustomer(db: Database, customerId: string): Promise<OrderRecord | null> {
  // Query orders table safely for this customerId
  |
  if (!row) {
    return null;
  }
  return mapRowToOrder(row);
}
```

Acompanhe como o pipeline de entrada e saída processa essa solicitação de conclusão:

1. **Coleta de contexto e FIM**: O Copilot coleta o prefixo (a assinatura de `findOrderByCustomer` e o comentário), o sufixo (`if (!row) { return null; } return mapRowToOrder(row);`), o nome do arquivo (`lookup.ts`) e as definições de `OrderRecord` da aba adjacente `types.ts`. Com FIM, o Copilot entende que se espera `row` imediatamente antes de `if (!row)`.
2. **Filtragem pelo proxy e por toxicidade/PII**: O prompt montado trafega por HTTPS até o proxy do Azure do GitHub, que verifica se há exploits de injeção de prompt, discurso de ódio ou dados pessoais sem proteção.
3. **Inferência do LLM**: O modelo gera `const row = await db.queryOne("SELECT * FROM orders WHERE customer_id = $1", [customerId]);`.
4. **Pós-processamento de saída**:
   - Os filtros de toxicidade e segurança verificam a sugestão (o parâmetro `$1` é aprovado; uma concatenação SQL ingênua, como `"SELECT ... " + customerId`, seria sinalizada).
   - Se a organização aplicar **Suggestions matching public code = Block**, o detector de duplicação de aproximadamente 150 caracteres verifica se o trecho corresponde a um arquivo público do GitHub; se corresponder, a sugestão será descartada.
5. **Entrega**: Somente a instrução parametrizada sem problemas aparece como texto fantasma logo acima de `if (!row)`.

:::predict Uma conclusão TypeScript inclui o prefixo e o sufixo ao redor do cursor; o SQL gerado usa um marcador de parâmetro e a organização configurou a correspondência com código público como Block. Que evidências descrevem as verificações feitas antes de o código aparecer no editor?

**Resposta:** O fluxo de entrada coleta o contexto e aplica filtros de proxy e segurança antes da inferência. O processamento de saída verifica se o candidato contém conteúdo nocivo, padrões comuns de segurança e correspondências com código público conforme a configuração; somente uma sugestão aprovada é entregue.
:::

:::warning Erros comuns
- **Supor que o Copilot lê apenas as linhas acima do cursor**: Como o Copilot usa Fill-in-the-Middle (FIM), o código *abaixo* do cursor influencia bastante as sugestões; código desatualizado ou contraditório abaixo do cursor prejudica as sugestões.
- **Confiar nos filtros de saída como substitutos completos de SAST**: As verificações de segurança de saída detectam padrões comuns, como SQLi ou XSS, mas não substituem CodeQL, Dependabot ou testes de integração completos.
- **Esperar que os filtros de PII de entrada detectem todos os segredos internos ou chaves de API**: Os filtros de conteúdo têm como alvo formatos comuns de dados pessoais, não todos os tokens proprietários ou strings de configuração; use exclusões de conteúdo e verificação de segredos.
- **Deixar arquivos sem relação abertos em abas adjacentes do editor**: Como as abas próximas alimentam a coleta de contexto, scripts sem relação poluem o prompt, a menos que sejam fechados ou excluídos.
- **Entender incorretamente o que acontece quando uma sugestão falha na filtragem de saída**: Os segmentos que falham são truncados ou descartados silenciosamente, em vez de serem exibidos com um banner de aviso.
:::

:::exam-lens Foco do exame
- Ordene o pipeline de **entrada**: transmissão por HTTPS e coleta de contexto (antes/depois do cursor, nome do arquivo, abas abertas, estrutura do projeto) com **Fill-in-the-Middle (FIM)** -> **filtro do proxy** -> **filtragem de toxicidade e dados pessoais** -> **geração de código pelo LLM**.
- Ordene o pipeline de **saída**: **pós-processamento** (remoção de toxicidade, verificações de qualidade/segurança do código para XSS/SQLi, filtro opcional de aproximadamente 150 caracteres para **correspondência com código público**, que descarta ou trunca correspondências) -> **entrega e ciclo de feedback**.
- Explique o que **Fill-in-the-Middle (FIM)** resolve (a incorporação do prefixo e do código de sufixo ao redor do cursor).
- Reconheça por que as tentativas de manipulação de prompts são bloqueadas na camada do proxy do Azure antes de chegarem ao modelo.
:::

## Resumo

- O pipeline de entrada do Copilot coleta contexto local, aplica o pré-processamento Fill-in-the-Middle (FIM) e envia prompts por HTTPS a um proxy.
- O proxy de entrada e os filtros de segurança bloqueiam a manipulação de prompts, o discurso de ódio e os dados pessoais antes da inferência do LLM.
- O pós-processamento de saída analisa o código gerado em busca de toxicidade, vulnerabilidades comuns, como XSS e SQL injection, e correspondências opcionais de aproximadamente 150 caracteres com código público do GitHub.
- Sugestões que falham nas verificações de saída são truncadas ou descartadas antes de chegarem ao editor do desenvolvedor.
