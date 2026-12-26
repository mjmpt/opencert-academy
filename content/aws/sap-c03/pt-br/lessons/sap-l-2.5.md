---
id: sap-l-2.5
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.5
lang: pt-br
title: 'Controles de segurança e de IA responsável: barreiras, proteção de dados e acesso a modelos'
summary: Barreiras impõem política fora do prompt. Filtros de dados sensíveis mascaram identificadores nas duas direções. O isolamento entre tenants
  deve se manter na recuperação, no cache e nos logs. O logging de invocação é um armazenamento sensível que precisa de projeto de retenção. O
  acesso a modelos exige a mesma disciplina de IAM de qualquer API privilegiada.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails.html
  title: Amazon Bedrock Guardrails (AWS)
  checked: 2026-12-10
  expect:
  - guardrails
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: Amazon Bedrock overview (AWS)
  checked: 2026-12-10
  expect:
  - bedrock
- url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
  title: AWS Key Management Service (AWS)
  checked: 2026-12-10
  expect:
  - aws key management service
  - aws kms
- url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
  title: What is IAM Identity Center (AWS)
  checked: 2026-12-10
  expect:
  - iam identity center
- url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
  title: AWS WAF (AWS)
  checked: 2026-12-10
  expect:
  - aws waf
  - firewall manager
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
Um banco pilota um assistente de chat ao cliente construído sobre um modelo de base. A área de conformidade se preocupa que o modelo revele os dados de um cliente a outro, produza orientação prejudicial ou de investimento que não deveria dar, ou vaze prompts para logs. O piloto também envia texto do usuário a um provedor de modelo de terceiros. Você precisa de controles em torno da chamada ao modelo que protejam os dados, restrinjam a saída e deixem uma trilha de auditoria.
:::

## O que você precisa saber

### Barreiras como política de saída e de entrada

O Amazon Bedrock Guardrails aplica políticas configuráveis às interações com o modelo, incluindo tópicos negados, filtros de conteúdo para categorias prejudiciais, filtros de palavras, filtros de informações sensíveis que detectam e redigem dados pessoais, e verificações de fundamentação contextual que conferem as respostas em relação a uma fonte. Uma barreira é anexada a uma configuração de invocação do modelo, então a política viaja com o aplicativo em vez de depender apenas da redação do prompt. Instruções de prompt continuam necessárias para o comportamento da tarefa, mas a lógica de imposição pertence às barreiras e ao código do aplicativo, porque um prompt de usuário pode sempre tentar convencer um modelo a sair das instruções dele.

Filtros de informações sensíveis merecem ênfase no cenário do banco. Identificadores pessoais na entrada do usuário podem ser detectados e mascarados antes que o modelo os processe, e identificadores na saída podem ser redigidos antes que o usuário veja a resposta. Tópicos negados param categorias de orientação regulada que o piloto não está aprovado para dar, roteando essas conversas para um caminho com um assessor humano. Filtros de conteúdo relacionados a toxicidade e viés reduzem a probabilidade de saída prejudicial. Nenhum desses controles torna um modelo incapaz de errar, então o projeto também precisa de requisitos de citação, comportamento de recusa para tópicos fora do escopo e escalonamento humano, com métricas sobre intervenções das barreiras revisadas pela conformidade.

O ajuste das barreiras é uma prática operacional, e não uma configuração de lançamento. Tópicos negados amplos demais empurram clientes legítimos para filas humanas e treinam usuários a reformular em torno dos controles, enquanto filtros frouxos demais deixam passar os casos prejudiciais que os conjuntos de avaliação foram construídos para capturar. Métricas de intervenção por política, revisadas com os donos de conformidade, orientam mudanças de limite que são elas próprias versionadas e avaliadas como mudanças de prompt. Filtros de informações sensíveis precisam do mesmo cuidado, porque o mascaramento que quebra referências legítimas de pedido destrói a utilidade, enquanto o mascaramento que perde identificadores falha na revisão de privacidade, e a revisão por amostragem das decisões do filtro resolve qual erro domina. Verificações de fundamentação contextual se comportam de modo semelhante, já que um verificador calibrado de forma tão estrita que respostas corretas são recusadas cria um canal paralelo de suporte fora do sistema registrado. O padrão maduro registra, portanto, a versão da barreira ao lado da versão do modelo em cada invocação, revisa semanalmente as taxas de intervenção e de recusa, e trata mudanças de ajuste como liberações governadas, com o conjunto adversarial de avaliação reexecutado antes da promoção.

### Proteção de dados em torno das chamadas ao modelo

Dados de prompt são dados de negócio. O aplicativo deve minimizar o que envia: recuperar apenas as passagens e os campos de que a tarefa precisa, tokenizar ou mascarar identificadores de que o modelo não precisa, e evitar colocar os dados de um tenant no contexto de outro tenant por caches compartilhados ou filtros de recuperação. Invocações ao Bedrock rodam sob políticas do IAM delimitadas aos recursos do modelo e da barreira, com endpoints de VPC onde conectividade privada é exigida, e criptografia com KMS para artefatos de conversa armazenados. A configuração de logging para invocações ao modelo deve ser uma decisão deliberada, porque prompts e respostas em logs se tornam um armazenamento sensível, com o próprio projeto de retenção e de acesso.

O tratamento de dados pelo provedor faz parte do registro de arquitetura. O projeto declara qual provedor hospeda o modelo escolhido, onde os dados são processados, o comportamento de retenção do provedor, e se os dados do cliente treinam modelos do provedor. Para cargas com regras estritas de residência ou confidencialidade, a escolha do modelo pode ser limitada a provedores e Regions que atendam à política, e os perfis de inferência devem respeitar essas fronteiras. Perfis de inferência entre Regions movem requisições entre Regions dentro de uma geografia, o que interage com declarações de residência e deve ser escolhido deliberadamente. São decisões de arquitetura que um auditor pode testar, ao contrário de uma declaração genérica de que os dados são criptografados.

### Controle de acesso, prevenção de abuso e auditoria

O acesso ao modelo é uma capacidade privilegiada. Políticas do IAM delimitam quais funções podem invocar quais modelos, barreiras e bases de conhecimento, e o CloudTrail registra as APIs de invocação para auditoria. O API Gateway ou uma camada de aplicativo diante do modelo autentica usuários, aplica throttling e cotas por tenant, e bloqueia padrões de abuso, com regras do WAF para o tráfego comum de ataques web. O abuso de custo é uma preocupação de segurança para endpoints generativos, porque um cliente comprometido pode queimar o orçamento de tokens rapidamente, então alarmes de uso por tenant e throttling automático pertencem ao projeto.

A auditabilidade fecha o ciclo. Registros de log carregam a identidade do usuário, o identificador do modelo, o identificador e a versão da barreira, os identificadores dos documentos recuperados, a latência e o uso de tokens, com a retenção de prompt e de resposta definida por política. Conjuntos de avaliação incluem prompts adversariais para cada tópico negado e testes de vazamento de dados sensíveis entre tenants. A resposta a incidentes diante de uma saída ruim do modelo precisa de um caminho de reversão de prompt e de configuração, mais um interruptor de emergência que desative o assistente ou force o modo somente humano, sem implantação de código. O exame espera que respostas de segurança em IA generativa apliquem em camadas IAM, barreiras, privacidade de rede, logging e controles de abuso em torno do modelo, e não confiem no segredo do prompt.

## Como funciona na prática

Coloque o assistente atrás do API Gateway, com limites por tenant, invoque o Bedrock com uma barreira, e guarde logs redigidos. O bloco de comandos aplica o formato de listagem de barreiras do Bedrock e invoca um modelo com o identificador dele registrado.

```bash
aws bedrock list-guardrails --region us-east-1
aws bedrock-runtime invoke-model --cli-binary-format raw-in-base64-out --model-id amazon.nova-lite-v1:0 --body file://request.json --region us-east-1
```

Passo 1: monte a barreira com tópicos negados para orientação regulada, filtros de informações sensíveis para identificadores pessoais, filtros de conteúdo ajustados para o canal do cliente, e uma política de fundamentação contextual ligada à base de conhecimento de orientação.

Passo 2: delimite o IAM para que apenas a função de serviço do assistente possa invocar o modelo escolhido com essa barreira. Adicione acesso por endpoint de VPC e armazenamento de logs sustentado pelo KMS, e defina a retenção de logging de invocação por decisão de conformidade em vez de pelo padrão.

Passo 3: coloque diante do serviço a autenticação do API Gateway, throttles por tenant e regras gerenciadas do WAF. Alarme sobre a velocidade de gastos com tokens e picos de intervenção das barreiras, e registre as versões do modelo e da barreira em cada conversa.

Passo 4: teste casos adversariais antes do lançamento: tentativas de recuperação entre tenants, requisições de orientação negada, dados pessoais em prompts, e injeção de prompt em documentos recuperados. Mantenha um interruptor de emergência de configuração que force respostas somente humanas.

### Comparação

| Risco | Camada de controle | Evidência |
| --- | --- | --- |
| Dados pessoais chegam ao modelo ou ao usuário | Filtros de informações sensíveis e mascaramento | Métricas de intervenção das barreiras e logs redigidos |
| Orientação regulada dada sem aprovação | Tópicos negados mais caminho de recusa | Resultados do conjunto de testes de tópicos negados |
| Dados de um tenant no contexto de outro | Recuperação filtrada por tenant e isolamento de cache | Auditoria de recuperação com identificadores de tenant |
| Injeção de prompt em documentos | Hierarquia de instruções e validação de ferramentas no código | Resultados do conjunto adversarial de avaliação |
| Abuso de custo pelo endpoint | Throttles por tenant e alarmes de gasto | Registros de uso por tenant e versão do modelo |

:::predict A proteção do assistente oculta identificadores de clientes na saída do modelo, mas um log do aplicativo armazena o prompt original em um bucket de amplo acesso de leitura. Qual lacuna de controle deve ser corrigida?
Trate o log de prompts como um repositório separado de dados confidenciais. Sempre que possível, minimize ou oculte identificadores antes da chamada. Em seguida, restrinja o acesso aos logs às funções operacionais que precisam dele, criptografe o repositório e defina a retenção para o período aprovado. Confirme se o registro das chamadas é necessário neste caso de uso e evite reter o conteúdo completo dos prompts quando metadados ou registros com dados ocultos atenderem à necessidade de auditoria. O filtro de saída protege o que o cliente vê, mas não protege retroativamente as cópias gravadas pelo aplicativo. Valide o isolamento entre clientes na recuperação e nos logs, e mantenha as versões do modelo e da proteção no registro de auditoria sem expor texto desnecessário dos clientes.
:::

:::warning Armadilhas comuns
- Confiar em um prompt de sistema como único controle contra saída prejudicial ou regulada.
- Registrar prompts e respostas completos em um bucket geral com acesso amplo de leitura.
- Compartilhar contexto recuperado ou caches entre tenants sem filtragem.
- Conceder direitos de invocação do modelo amplamente a funções de desenvolvedor em produção.
- Lançar sem interruptor de emergência, versão de reversão ou conjunto adversarial de testes.
:::

:::exam-lens Foco do exame
- Imponha política de conteúdo, de tópicos, de dados sensíveis e de fundamentação com as Bedrock Guardrails.
- Delimite o acesso ao modelo pelo IAM a modelos, barreiras e funções de serviço específicos.
- Minimize e mascare os dados enviados aos modelos e governe a retenção de logs deliberadamente.
- Aplique throttling por tenant e alarme sobre gastos e intervenções das barreiras.
- Teste casos adversariais e entre tenants, e mantenha um interruptor de emergência de reversão.
:::

## Resumo

- Barreiras impõem política fora do prompt.
- Filtros de dados sensíveis mascaram identificadores nas duas direções.
- O isolamento entre tenants deve se manter na recuperação, no cache e nos logs.
- O logging de invocação é um armazenamento sensível que precisa de projeto de retenção.
- O acesso a modelos exige a mesma disciplina de IAM de qualquer API privilegiada.
