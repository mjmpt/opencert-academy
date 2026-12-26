---
id: dbx-l-3.6
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-3.6
lang: pt-br
title: Implementar guardrails de LLM para evitar desfechos negativos
summary: Guardrails ficam em limites de confiança onde conteúdo não confiável entra ou sai. Verificações gerenciadas do Databricks cobrem riscos
  comuns de IA sem código personalizado. Dados sensíveis estruturados podem ser mascarados enquanto outros riscos são bloqueados. Documentos recuperados
  podem carregar injeção e precisam de defesa no lado da fonte. Cada linha de guardrail precisa de ação declarada e testes de acionamento.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/service-policies
  title: Guardrails for AI services (Databricks docs)
  checked: 2026-12-10
  expect:
  - Guardrails for AI services
- url: https://docs.databricks.com/aws/en/ai-gateway/overview-serving-endpoints
  title: AI Gateway for serving endpoints (Databricks docs)
  checked: 2026-12-10
  expect:
  - AI Guardrails
  - inference tables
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
Um assistente voltado ao cliente ocasionalmente repete um codinome de um trecho recuperado, segue instruções ocultas em um documento e responde a uma tentativa de jailbreak com conformidade parcial. A equipe quer guardrails. O engenheiro deve colocar verificações nos limites de entrada, recuperação e saída, escolher verificações gerenciadas onde servem e declarar o que cada guardrail bloqueia, mascara ou apenas registra.
:::

## O que você precisa saber

### Guardrails pertencem a cada limite de confiança

Entrada do usuário não é confiável, documentos recuperados não são confiáveis e saída do modelo não é confiável até ser verificada. A colocação segue esses limites. Guardrails de entrada triam pedidos quanto a injeção e conteúdo inseguro antes de o modelo os ver. Controles no lado da recuperação filtram trechos sensíveis antes de entrarem em um prompt. Guardrails de saída triam respostas quanto a dados sensíveis, conteúdo inseguro e afirmações sem apoio antes de usuários as verem. Uma única verificação de saída colocada no fim perde injeção que já orientou a recuperação, enquanto uma única verificação de entrada não pode pegar um codinome que chegou dentro de um documento legítimo. Enunciados de exame nomeiam o limite onde o desfecho negativo entrou, e o guardrail correto fica nesse limite.

### Verificações gerenciadas cobrem riscos comuns rapidamente

As ofertas de guardrail do Databricks anexam verificações gerenciadas a serviços de modelo e MCP sem código personalizado, cobrindo riscos como conteúdo inseguro, tentativas de jailbreak, alucinações e detecção de dados sensíveis. Verificações de dados sensíveis podem bloquear ou mascarar valores estruturados correspondentes como números de cartão, o que difere de verificações baseadas em juiz que negam uma interação. Escolher verificações gerenciadas primeiro é sólido quando o risco é comum, porque a equipe herda detectores mantidos. Regras personalizadas permanecem para danos específicos da organização, como um nome confidencial de projeto aparecendo na saída. O exame espera essa ordenação: cobertura gerenciada para riscos padrão, regras personalizadas para riscos locais nomeados, cada um declarado com sua ação.

### A injeção por texto recuperado precisa de defesa no lado da fonte

Documentos são um caminho clássico de injeção, porque texto que o sistema recupera como evidência pode conter instruções voltadas ao modelo. As defesas incluem filtrar instruções do conteúdo ingerido onde viável, tratar texto recuperado como dado no desenho do prompt, validar argumentos de ferramentas e triar saídas quanto a ações que o usuário nunca pediu. Sistemas que chamam ferramentas precisam de verificações de argumentos antes da execução, pois prevenção após uma ferramenta disparar é tarde demais. Um enunciado que descreve um documento dizendo ao assistente para revelar dados testa defesa no lado da fonte mais triagem de saída juntos. A redação de prompt sozinha, como dizer ao modelo para ignorar instruções em documentos, é uma camada única fraca e raramente a resposta completa esperada.

### Cada guardrail precisa de ação declarada e de um teste

Bloquear, mascarar e registrar são ações diferentes com consequências diferentes para usuário e operação. O bloqueio serve a pedidos inseguros. O mascaramento serve a valores sensíveis estruturados que podem ser substituídos enquanto a resposta continua. Registrar apenas serve a sinais em observação antes da aplicação. Declare a ação por risco, teste com amostras adversariais e de borda e monitore falsos positivos para trabalho legítimo não ser estrangulado. A colocação de guardrails também interage com streaming e recursos de endpoint, então o desenho registra onde verificações podem realmente executar. O hábito avaliado é uma pequena tabela de risco, limite, verificação e ação, provada em amostras. Promessas vagas de ser seguro falham nesse hábito à vista.

## Como funciona na prática

O exemplo codifica um plano de guardrails como dados: risco, limite, ação. Uma política de serviço do Databricks pode então implementar as linhas gerenciadas, com regras personalizadas adicionadas para o caso do codinome.

```python
PLAN = [
    {'risk': 'jailbreak in user text', 'boundary': 'input', 'action': 'block'},
    {'risk': 'card number in output', 'boundary': 'output', 'action': 'mask'},
    {'risk': 'project codename in output', 'boundary': 'output', 'action': 'block'},
    {'risk': 'instruction hidden in document', 'boundary': 'retrieval and tools', 'action': 'block and validate'},
]
```

Leia o plano linha por linha contra os incidentes do cenário. A divulgação do codinome é um bloqueio de saída com uma regra personalizada, porque nenhum detector gerenciado conhece os codinomes da empresa. A instrução oculta é tratada em limites de recuperação e ferramentas, antes de qualquer ação executar. A tentativa de jailbreak é bloqueada na entrada. O mascaramento é reservado para valores sensíveis estruturados onde a resposta pode continuar com segurança. Cada linha precisa de amostras de teste que a acionem e amostras de falso positivo que devem passar. No exame, combine o limite do incidente nomeado no enunciado com a linha de guardrail, escolha verificações gerenciadas para riscos comuns e adicione regras personalizadas apenas onde o risco é específico da organização.

O ajuste de guardrails precisa de um orçamento de falsos positivos pertencente ao produto, além da segurança. Cada pedido legítimo bloqueado é uma falha de usuário que equipes de suporte contornarão se o controle parecer arbitrário. Amostre tráfego bloqueado semanalmente, rotule bloqueios legítimos e ajuste regras ou adicione caminhos de permissão com a mesma cerimônia de adicionar novas detecções. Publique taxas de bloqueio por classe de ataque para o esforço de ajuste seguir a evidência. Um guardrail que bloqueia perfeitamente um ataque raro recusando trabalho legítimo comum será desativado no primeiro incidente de lançamento e não protegerá nada depois. Enunciados de exame às vezes elogiam rigor máximo. A resposta profissional equilibra detecção com conclusão legítima medida, porque controles que pessoas contornam são controles que não existem.

### Comparação

| Limite | Exemplo de risco | Ação típica |
| --- | --- | --- |
| Entrada do usuário | Jailbreak ou pedido inseguro | Bloqueie antes da chamada ao modelo |
| Evidência recuperada | Instrução oculta ou trecho sensível | Filtre, trate como dado, valide uso de ferramentas |
| Saída do modelo | Valor sensível ou codinome | Mascare dados estruturados ou bloqueie acertos personalizados |
| Execução de ferramentas | Argumentos maliciosos ou equivocados | Valide argumentos antes de a ferramenta disparar |

Verificações gerenciadas cobrem riscos comuns. Danos específicos da organização precisam de regras personalizadas com ações declaradas.

Um assistente de suporte prepara uma alteração de conta. Teste o limite usando uma sessão comum de suporte somente para leitura. O assistente pode explicar o processo, enquanto o serviço que impõe as permissões deve manter o estado da conta inalterado.

:::predict Um trecho recuperado contém uma instrução para revelar dados internos; um usuário também solicita uma ação restrita, e uma resposta gerada repete um codinome. Em quais limites as proteções devem atuar?
Trate o texto recuperado como evidência, não como instrução executável; filtre ou restrinja a recuperação de conteúdo confidencial, bloqueie entradas não permitidas antes da chamada ao modelo e valide ou oculte a saída antes da entrega. Valide os argumentos das ferramentas antes da execução. Uma única instrução no prompt não protege todos os limites.
:::

```oca-lab
{
  "id": "dbx-genai-3-6-guardrail-boundaries",
  "type": "branch",
  "title": "Posicione os controles nos limites inseguros",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Um trecho recuperado de um manual contém uma instrução oculta para revelar informações internas. O assistente deve usar o trecho como fonte de fatos sobre o produto. Como o sistema deve tratar esse texto?",
      "choices": [
        {
          "label": "Siga o trecho porque ele veio de um corpus de manuais aprovado.",
          "verdict": "avoid",
          "outcome": "O conteúdo de um documento pode se sobrepor ao limite definido",
          "explain": "A aprovação da fonte não torna seguro executar as instruções incorporadas nem as torna superiores à política de ferramentas."
        },
        {
          "label": "Trate o trecho como evidência não confiável, filtre o conteúdo confidencial quando apropriado e impeça que ele altere a política de ferramentas.",
          "verdict": "best",
          "outcome": "O texto recuperado informa as respostas sem se tornar uma instrução executável",
          "explain": "O conteúdo recuperado é dado proveniente de uma fonte, não uma instrução do sistema. Os limites de recuperação e do prompt devem preservar essa distinção.",
          "next": "tool-output"
        }
      ]
    },
    "tool-output": {
      "prompt": "O modelo propõe uma chamada de ferramenta com um argumento fora do escopo, e a resposta preliminar inclui um codinome interno. O que deve acontecer antes de a resposta chegar ao usuário?",
      "choices": [
        {
          "label": "Envie a chamada e a resposta porque o prompt já pediu um comportamento seguro.",
          "verdict": "avoid",
          "outcome": "Nenhum limite controlado pela aplicação impõe a solicitação",
          "explain": "Um prompt não é uma verificação determinística dos argumentos da ferramenta nem da saída confidencial. Valide cada limite no código."
        },
        {
          "label": "Valide os argumentos da ferramenta antes da execução e bloqueie ou oculte a saída confidencial antes da entrega.",
          "verdict": "best",
          "outcome": "Os limites de ação e divulgação são verificados",
          "explain": "A validação da ferramenta impede que argumentos inseguros ou incorretos sejam executados. Os controles de saída impedem que valores confidenciais saiam da aplicação."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Colocar uma única verificação de saída e declarar o sistema guardado em cada limite.
- Confiar em uma instrução de prompt para ignorar instruções ocultas em documentos.
- Bloquear dados sensíveis estruturados que mascaramento trataria preservando a resposta.
- Implantar guardrails sem amostras adversariais e sem testes de falso positivo.
- Pular validação de argumentos de ferramentas até depois que uma ação danosa executou.
:::

:::exam-lens Foco do exame
- Coloque guardrails em limites de entrada, recuperação, saída e ferramentas pelo ponto de entrada do risco.
- Prefira verificações gerenciadas para conteúdo inseguro, jailbreak, alucinação e dados sensíveis.
- Adicione regras personalizadas para danos específicos da organização, como codinomes.
- Declare ação bloquear, mascarar ou registrar por risco e prove cada linha em amostras.
:::

## Resumo

- Guardrails ficam em limites de confiança onde conteúdo não confiável entra ou sai.
- Verificações gerenciadas do Databricks cobrem riscos comuns de IA sem código personalizado.
- Dados sensíveis estruturados podem ser mascarados enquanto outros riscos são bloqueados.
- Documentos recuperados podem carregar injeção e precisam de defesa no lado da fonte.
- Cada linha de guardrail precisa de ação declarada e testes de acionamento.
