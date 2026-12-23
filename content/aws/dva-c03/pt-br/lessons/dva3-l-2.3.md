---
id: dva3-l-2.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.3
lang: pt-br
title: Proteja fluxos de aplicações que usam serviços de IA da AWS
summary: Controle o acesso a modelos, proteja entradas e saídas, limite ações de agentes e mantenha conteúdo sensível fora dos logs.
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain2.html
  title: 'Content Domain 2: Security in the AWS DVA-C03 exam guide'
  checked: 2026-12-13
  expect:
  - Identify and mitigate security risks associated with using and integrating AI services into application development
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-prereq.html
  title: Prerequisites for running model inference (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - allow it to perform the model invocation API actions
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/vpc-interface-endpoints.html
  title: Use interface VPC endpoints with AWS PrivateLink (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - without the use of an internet gateway, NAT device, VPN connection, or Direct Connect connection
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-sensitive-filters.html
  title: Remove PII from conversations by using sensitive information filters (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - block or mask PII data
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-userconfirmation.html
  title: Get user confirmation before invoking action group functions (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - requesting confirmation from your application users before invoking the action group function
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
  title: Monitor model invocation using CloudWatch Logs and Amazon S3 (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - Model invocation logging is disabled by default
  - model input data, and model output data
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-retention.html
  title: Data retention (Amazon Bedrock)
  checked: 2026-12-17
  expect:
  - retains your inputs and outputs within the AWS boundary for up to 30 days
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/resource-based-policies.html
  title: Resource-based policies for Amazon Bedrock AgentCore
  checked: 2026-12-13
  expect:
  - Runtime, Gateway and Memory
  - identity-based and resource-based policies
---

:::brief Assistente de AI generativa corre risco de vazar PII ou acionar ferramentas indevidas
Uma equipe regional de sinistros adiciona um assistente que resume documentos e pode abrir chamados. O papel da aplicação pode invocar qualquer modelo, o tráfego sai por uma rota pública e os logs de depuração contêm dados de sinistros. Um documento malicioso também tenta instruir o assistente a abrir um chamado não autorizado. A revisão precisa estabelecer controles independentes para identidade, rede, dados, ações e observabilidade.
:::

## Identificar riscos de segurança em fluxos integrados com serviços de AI da AWS

### Acesso aos serviços de IA
A aplicação deve chamar o serviço usando sua identidade de carga de trabalho, como um papel de execução do IAM. Limite o papel às operações de inferência e aos recursos de modelo aprovados. Para chamadas da API Converse ao recurso de modelo selecionado, o Bedrock exige a permissão `bedrock:InvokeModel`. Separe esse papel do papel de implantação, que pode configurar permissões e guardrails. A aplicação não deve ampliar as próprias permissões nem administrar a configuração da conta.

### Privacidade e caminho dos dados
Um endpoint de interface de VPC com AWS PrivateLink oferece um caminho privado às APIs compatíveis do Bedrock sem gateway de Internet nem NAT. O endpoint não autentica o usuário nem substitui o IAM. Antes de criar o prompt, a aplicação deve autorizar o usuário para o registro específico e enviar apenas os dados necessários à tarefa. Confira a política de dados do modelo e do serviço usados. Não aplique uma condição de um modelo a todos os modelos.

No Amazon Bedrock, confira o modo atual de retenção de dados e os requisitos do modelo selecionado antes de enviar dados. A retenção pode ser configurada no escopo da conta ou do projeto em uma região. Um modelo pode exigir um modo que permita retenção ou revisão pela AWS. A AWS informa que o Bedrock não compartilha conteúdo com provedores de modelos atualmente, mas o tratamento e a retenção dependem do modelo e do modo configurado. Verifique os termos e as configurações atuais antes de afirmar que entradas e saídas não são usadas para treinamento ou não são retidas. Para provedores externos de IA, confira o contrato e os controles separadamente.

O Bedrock Guardrails pode aplicar filtros de informações sensíveis, tópicos negados e proteções contra instruções indesejadas. Os filtros podem bloquear ou mascarar padrões de PII configurados. Eles não autorizam acesso a um sinistro e não garantem detectar todos os valores. A aplicação também valida entradas, limita o contexto recuperado e verifica a saída antes de exibi-la ou executar uma ação. Trate documentos, prompts e respostas como dados não confiáveis.

### Restringir ferramentas e ações de agentes

Um assistente de texto tem pouca capacidade de alterar o estado de um sistema. Um agente conectado a uma API de negócio pode abrir um chamado, alterar um registro ou emitir um crédito. A aplicação deve autenticar quem chama, verificar a permissão para o registro e a operação específicos, validar cada parâmetro e aplicar limites na API. Não dependa do modelo para fazer essas verificações.

Para ações de impacto financeiro, jurídico ou operacional, use uma etapa de confirmação explícita quando houver suporte. O Amazon Bedrock Agents pode retornar uma etapa de confirmação para funções selecionadas de um grupo de ação. Mostre a operação e os parâmetros propostos e continue somente após a confirmação. A função ainda precisa verificar autorização e validar a entrada. A confirmação reduz chamadas indevidas, mas não concede permissão.

Associe cada identificador de sessão ao usuário autenticado e impeça que o cliente selecione a sessão de outra pessoa. Trate o estado da conversa como dado sensível. Em projetos com Amazon Bedrock AgentCore, políticas baseadas em recursos podem limitar quais principais invocam recursos Runtime e Gateway. A API da ferramenta ainda deve verificar a autoridade do usuário para os dados e a ação.

### Decidir o que registrar

O registro de invocações de modelos do Bedrock fica desativado por padrão. Quando ativado, pode registrar solicitações, respostas e metadados no CloudWatch Logs ou no Amazon S3. Cargas grandes podem ser gravadas como objetos no S3. Antes de habilitar, identifique os tipos de dados, a conta e região de destino, os papéis com acesso, a criptografia, a retenção e o processo de exclusão.

Os logs rotineiros da aplicação devem usar identificadores de solicitação, modelo, estado, latência e categoria de erro. Evite registrar prompts brutos, credenciais, dados pessoais ou respostas do modelo por padrão. Se uma investigação limitada exigir captura de cargas, defina os leitores aprovados e o prazo de retenção antes de ativar. Confira os termos e as configurações do serviço e modelo específicos antes de afirmar que entradas e saídas não são usadas para treinamento ou são mantidas por determinado período.

```oca-lab
{
  "id": "dva3-l-2-3-ai-bedrock-policy",
  "type": "policy",
  "title": "Política de menor privilégio para assistente de AI no Amazon Bedrock",
  "prompt": "Habilite apenas InvokeModel para assistant_role e garanta que a leitura do bucket confidencial PII seja negada.",
  "trademark": "Simulação no navegador baseada na documentação oficial da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. A OpenCert Academy não tem vínculo com a AWS.",
  "rules": [
    {
      "id": "allow-bedrock-invoke",
      "effect": "ALLOW",
      "subject": "assistant_role",
      "action": "bedrock:InvokeModel",
      "resource": "arn:aws:bedrock:us-east-1::foundation-model/approved-model",
      "enabled": true
    },
    {
      "id": "allow-confidential-export-legacy",
      "effect": "ALLOW",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "enabled": true
    },
    {
      "id": "deny-confidential-pii",
      "effect": "DENY",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "assistant_role invoca modelo Bedrock aprovado",
      "subject": "assistant_role",
      "action": "bedrock:InvokeModel",
      "resource": "arn:aws:bedrock:us-east-1::foundation-model/approved-model",
      "expect": "ALLOW",
      "explain": "O assistente precisa de InvokeModel apenas no modelo aprovado."
    },
    {
      "label": "assistant_role tenta ler bucket confidencial PII",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "expect": "DENY",
      "explain": "Ative deny-confidential-pii ou desative a regra Allow legada."
    },
    {
      "label": "assistant_role tenta iam:AttachRolePolicy",
      "subject": "assistant_role",
      "action": "iam:AttachRolePolicy",
      "resource": "*",
      "expect": "DENY",
      "explain": "Nenhuma regra Allow concede alterações de privilégio IAM."
    }
  ]
}
```

## Aplicar menor privilégio, guardrails e validação de saídas

Na revisão da mudança, a equipe restringe o papel ao modelo e às operações aprovados, cria um endpoint privado para o serviço compatível e verifica se o usuário pode acessar o sinistro antes de incluir dados no prompt. O guardrail bloqueia tópicos proibidos e mascara identificadores selecionados.

O assistente pode redigir um chamado, mas a API de chamados verifica novamente as permissões do usuário, valida campos e limites e exige confirmação para uma ação de impacto. O identificador da sessão é gerado pela aplicação e associado ao usuário autenticado. Não aceite um ID escolhido pelo cliente para recuperar o estado de outra pessoa.

Para diagnóstico rotineiro, a aplicação registra ID da solicitação, modelo, estado, latência e categoria de erro. Os logs de invocação com prompts e respostas ficam desativados, exceto quando houver necessidade aprovada. Se forem ativados para uma investigação limitada, documente acesso, destino, criptografia, retenção e exclusão. A configuração de privacidade depende do modelo e do serviço usados; verifique antes de afirmar que entradas não são usadas para treinamento.


| Controle | O que aplica | O que não substitui |
|---|---|---|
| Permissões do papel do IAM | Limita APIs e recursos de modelo que a carga pode invocar | Autorização do usuário para cada registro |
| Endpoint de VPC | Fornece conectividade privada às APIs compatíveis | IAM, filtragem de prompts ou segurança do conteúdo |
| Guardrail | Filtra padrões e tópicos configurados | Autorização, validação completa ou proteção absoluta contra injeção |
| Confirmação do usuário | Pausa uma ação configurada até a aprovação | Verificação de permissão e validação no servidor |
| Controles de logs | Limitam onde prompts e respostas são armazenados | Minimização e acesso seguro aos logs da aplicação |

:::predict Por que um assistente de AI nunca deve gravar no banco usando uma role IAM curinga?
Injeção de prompt pode desviar o modelo para ações não intencionais; menor privilégio e validação determinística limitam o impacto.
:::

:::warning Evitar confiar em saídas não validadas de um LLM para ações privilegiadas
- Dar ao papel de execução acesso completo a todos os modelos. Limite ações e recursos.
- Achar que um endpoint privado filtra prompts ou concede permissões. Mantenha controles separados.
- Confiar no Guardrails como autorização ou detector perfeito de injeção. Valide também na aplicação.
- Deixar o modelo decidir se o usuário pode ler o registro. Verifique o acesso antes de recuperar dados.
- Aceitar parâmetros de ferramentas gerados pelo modelo sem validá-los na API.
- Ativar logs com conteúdo completo sem revisar acesso, retenção e destino.
:::

:::exam-lens Mitigar injeção de prompt, vazamento de dados e agência excessiva
- Limitar o acesso de aplicações a serviços e modelos de IA.
- Escolher controles de privacidade e rotas privadas sem confundi-los com IAM.
- Filtrar entradas e saídas, incluindo PII, PHI, tópicos negados e instruções manipuladoras.
- Autorizar cada ferramenta, isolar sessões e pedir aprovação humana para ações sensíveis.
- Proteger conteúdo sensível em logs e conhecer o efeito de ativar logs de invocação.

Pontos principais:

- Associe cada sessão à identidade autenticada e proteja o estado como dado sensível.
- Confira o modo de retenção e os termos do modelo antes de enviar dados.
- O papel de execução precisa apenas das ações e dos modelos aprovados.
- PrivateLink limita a rota de rede; IAM e autorização da aplicação continuam necessárias.
- Minimize dados e aplique filtros, mas não dependa deles como única defesa.
- Ferramentas exigem autorização no servidor, validação e, quando apropriado, confirmação.
- Logs de invocação podem criar outra cópia de dados confidenciais; controle destino e ciclo de vida.
:::
