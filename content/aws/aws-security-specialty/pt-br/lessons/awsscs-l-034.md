---
id: awsscs-l-034
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.3
lang: pt-br
title: Protegendo chaves criptográficas e valores secretos com o KMS
summary: Aplique criptografia de envelope, controles de política de chaves e acesso auditável a segredos e material criptográfico.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/security-encryption.html
  title: Secret encryption and decryption in AWS Secrets Manager
  checked: '2026-12-13'
  expect:
  - Secrets Manager re-encrypts
  - Secrets Manager re-encrypts
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/manage_update-encryption-key.html
  title: Change the encryption key for a Secrets Manager secret
  checked: '2026-12-13'
  expect:
  - access the secret from another account
  - access the secret from another account
- url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
  title: Key policies in AWS KMS
  checked: '2026-12-13'
  expect:
  - Key policies are the primary way to control access to KMS keys.
  - Key policies are the primary way to control access to KMS keys.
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
Uma equipe de análise de dados de saúde armazena tokens de API e credenciais de banco de dados no Secrets Manager. O arquiteto de segurança recebe o requisito de usar uma chave KMS gerenciada pelo cliente para um subconjunto de segredos, auditar o uso da chave e preservar o acesso durante uma migração controlada de chave. A equipe precisa entender o que o KMS criptografa, quais metadados permanecem visíveis e como a autorização da chave pode bloquear uma leitura de segredo que, de outra forma, seria válida.
:::

## O que você precisa saber

### A criptografia de envelope protege um valor

O Secrets Manager criptografa valores secretos em repouso com criptografia de envelope. O KMS não criptografa diretamente todo o valor secreto. O Secrets Manager solicita ao KMS a geração de uma chave de dados, usa a chave de dados em texto simples para criptografar o valor secreto e, em seguida, remove da memória a chave em texto simples o mais rápido possível. A chave de dados criptografada é armazenada com os metadados do segredo. Para retornar texto simples a um chamador autorizado, o Secrets Manager solicita ao KMS que descriptografe essa chave de dados e, então, usa-a para descriptografar o valor secreto.

Esse projeto separa a criptografia de grandes volumes de dados da proteção das chaves. O KMS controla o acesso à chave de dados, enquanto o Secrets Manager gerencia o ciclo de vida da versão e do valor do segredo. Um chamador que não consegue satisfazer a autorização KMS aplicável não pode obter, por meio do serviço, uma chave de dados que possa ser descriptografada. Isso não torna inofensivo o valor secreto após sua recuperação. A aplicação ainda precisa proteger o texto simples na memória, nos logs, nos rastreamentos e nas respostas.

O Secrets Manager oferece suporte a chaves KMS simétricas para criptografia de segredos. Um segredo pode usar a chave gerenciada pela AWS `aws/secretsmanager` ou uma chave gerenciada pelo cliente. A chave gerenciada pela AWS é adequada para muitos casos. Uma chave gerenciada pelo cliente é útil quando a equipe precisa de uma política de chave sob seu controle, capacidade de auditoria específica da chave ou padrões de acesso como compartilhamento entre contas. Escolher uma chave gerenciada pelo cliente acrescenta responsabilidades de política e ciclo de vida. Uma chave desativada, com exclusão pendente ou inacessível pode interromper a recuperação.

### Os metadados não são o valor secreto

O valor secreto criptografado é protegido pela chave de dados. Vários atributos permanecem visíveis, incluindo o nome e a descrição do segredo, a configuração de rotação, as tags e o ARN da chave KMS. Evite inserir uma senha, um fragmento de token, um identificador de cliente ou o nome de um projeto confidencial nesses campos. A criptografia em repouso não oculta os metadados usados para descoberta e administração.

Tenha o mesmo cuidado com ARNs e nomes de segredos em políticas, logs, implantações e solicitações de suporte. Mantenha as descrições úteis para identificar a propriedade sem incluir detalhes confidenciais. Revise as tags, pois o público que pode vê-las talvez seja mais amplo do que o público que pode ver o valor do segredo.

### A autorização do KMS tem sua própria camada de políticas

Cada chave KMS tem uma política de chave. A política de chave é central para controlar o uso dessa chave. As políticas do IAM também podem conceder permissões, mas seu efeito depende da política de chave e do contexto mais amplo de avaliação de políticas. As concessões podem delegar operações criptográficas selecionadas. Para um segredo criptografado com uma chave gerenciada pelo cliente, verifique tanto o acesso do chamador ao Secrets Manager quanto sua autorização no KMS. Não responda a uma negação de acesso adicionando `kms:*` ou acesso amplo a segredos antes de determinar qual camada de política rejeitou a solicitação.

Uma política de chave deve preservar a administração segura da chave e, ao mesmo tempo, limitar o uso criptográfico. Separe os administradores de chaves dos principais de aplicação quando o modelo operacional permitir. Em geral, uma aplicação precisa usar uma chave pelo caminho de serviço integrado, não administrar a política de chave, agendar a exclusão ou alterar aliases. Aplique condições que restrinjam o uso ao serviço esperado e ao contexto de criptografia somente quando houver suporte na integração e isso tiver sido verificado na documentação atual. Condições incorretas podem negar chamadas legítimas do serviço.

O AWS CloudTrail pode registrar atividades da API do KMS, incluindo solicitações feitas pelo Secrets Manager em nome de um chamador. Esses registros ajudam a correlacionar uma leitura de segredo com o uso da chave. Monitore tanto o acesso a segredos no nível do serviço quanto os eventos relevantes do KMS. Correlacione-os com o chamador, o ARN do segredo, o horário e o contexto da solicitação sem registrar o valor.

### As alterações de chave exigem um plano de transição

Alterar a chave KMS de um segredo não é apenas editar um rótulo. O Secrets Manager criptografa novamente as versões atual, pendente e anterior com a nova chave quando consegue descriptografar o material existente. Ele também mantém as versões existentes sob a chave anterior. Se a operação não puder descriptografar usando a chave antiga, talvez as versões não sejam criptografadas novamente. Mantenha a chave antiga utilizável até que a migração seja verificada e todas as versões retidas ou opções de recuperação tenham sido consideradas.

Se o objetivo for permitir que a versão atual do segredo seja descriptografada somente com a nova chave, a AWS documenta a criação de uma nova versão do segredo com a nova chave. Isso tem uma consequência para o ciclo de vida: os consumidores precisam recuperar com sucesso a versão atual pretendida, e a reversão precisa de um plano explícito. Antes de alterar as chaves, verifique as permissões para ambas, inspecione o estado das chaves, prepare a política e teste a recuperação usando a identidade real da carga de trabalho. Não agende a exclusão da chave antiga como uma etapa rotineira de limpeza até que os requisitos de retenção, replicação e recuperação tenham sido revisados.

### Compare as opções de chave

| Opção | Controle e uso operacional | Principal consideração |
|---|---|---|
| Chave `aws/secretsmanager` gerenciada pela AWS | A AWS gerencia a política de chave e o ciclo de vida para a integração com o serviço | Controle limitado do cliente sobre a política de chave |
| Chave KMS gerenciada pelo cliente | O cliente controla a política de chave e pode definir padrões específicos de administração e auditoria da chave | Uma configuração incorreta ou o estado da chave pode impedir a descriptografia do segredo |
| Inserir diretamente um blob criptografado na configuração da aplicação | A aplicação é responsável pelo tratamento do texto cifrado e pela integração com a chave | Duplica o trabalho de ciclo de vida e controle de acesso já oferecido por serviços gerenciados |

## Como funciona na prática

A equipe de análise primeiro faz o inventário dos segredos que precisam de uma chave gerenciada pelo cliente e dos motivos. Ela designa um grupo de administradores de chaves e identifica as funções de aplicação que precisam de valores secretos específicos. Para cada função de aplicação, a equipe valida a permissão de leitura do Secrets Manager e o caminho de uso da chave KMS. Ela mantém a administração de chaves separada da recuperação rotineira. Um segredo de teste exercita o fluxo completo antes da migração para produção.

A interação do serviço pode ser representada da seguinte forma:

```text
Função da aplicação
  -> Secrets Manager GetSecretValue para um segredo
  -> Secrets Manager solicita ao KMS a descriptografia da chave de dados criptografada
  -> Secrets Manager descriptografa o valor do segredo e o retorna
  -> Aplicação usa o valor sem registrá-lo em log nem retorná-lo
```

Durante a migração, a equipe concede ao serviço e à carga de trabalho pretendida o acesso necessário à nova chave KMS gerenciada pelo cliente. Ela altera a chave de criptografia do segredo pelo fluxo de trabalho compatível do Secrets Manager e, em seguida, recupera o segredo como a função da aplicação. Verifica o comportamento das versões atual e anterior relevante para seu plano de reversão. Os operadores inspecionam o CloudTrail em busca dos eventos esperados do KMS e do Secrets Manager, mas não copiam texto simples para o tíquete de alteração. Se a recuperação falhar, verificam a chave associada ao segredo, o estado da chave, a política de chave, a política de identidade e qualquer negação no nível da organização antes de alterar permissões.

Para acesso entre contas, o proprietário coordena uma política de recurso no segredo e uma política de chave gerenciada pelo cliente que permite o principal externo pretendido e o uso pelo serviço. A conta destinatária também precisa das permissões de identidade apropriadas. A equipe testa com a função específica na outra conta. Não presume que compartilhar somente o ARN do segredo conceda acesso e não usa a chave gerenciada pela AWS quando a política de chave entre contas necessária não pode ser configurada para esse caso de uso.

O registro da alteração documenta os identificadores das chaves, a revisão da política, a transição de versões, os resultados dos testes e o responsável pela reversão, mas não inclui valores secretos. Mantenha a chave anterior disponível conforme as necessidades de retenção e recuperação. A exclusão ou desativação pode tornar os dados criptografados indisponíveis.

:::predict A equipe de saúde precisa migrar segredos selecionados para uma chave KMS gerenciada pelo cliente sem interromper a disponibilidade do serviço. O que deve ser validado antes da mudança?
Confirme a política da chave de destino e o acesso da função do Secrets Manager. Em seguida, teste a recuperação e a rotação de segredos representativos antes de alterar as referências de produção.
:::

```oca-lab
{
  "id": "awsscs-034-secret-key-branch",
  "type": "branch",
  "title": "Migre os segredos para uma chave gerenciada",
  "start": "access",
  "nodes": {
    "access": {
      "prompt": "Valores selecionados do Secrets Manager precisam ser migrados para uma chave KMS gerenciada pelo cliente. O que a equipe deve verificar antes de alterar as referências de produção?",
      "choices": [
        {
          "label": "Teste a política da chave de destino e a recuperação do segredo pela função da carga de trabalho.",
          "verdict": "best",
          "outcome": "O aplicativo tem um caminho de recuperação autorizado e verificado.",
          "explain": "O acesso ao segredo depende tanto das permissões do serviço quanto da autorização da chave.",
          "next": "cutover"
        },
        {
          "label": "Altere a configuração da chave e presuma que o acesso da função existente será mantido.",
          "verdict": "avoid",
          "outcome": "A recuperação em produção pode falhar após a alteração.",
          "explain": "A nova chave tem seus próprios requisitos de autorização."
        }
      ]
    },
    "cutover": {
      "prompt": "O piloto recupera o segredo com êxito. Qual é a próxima validação segura antes da implantação ampla?",
      "choices": [
        {
          "label": "Teste o fluxo de rotação e confirme que o aplicativo lê o valor rotacionado.",
          "verdict": "best",
          "outcome": "A equipe valida tanto a recuperação quanto o ciclo de vida da credencial.",
          "explain": "Uma leitura inicial bem-sucedida não comprova o comportamento da rotação."
        },
        {
          "label": "Desative imediatamente a chave antiga para todos os segredos.",
          "verdict": "avoid",
          "outcome": "Dependências ainda não migradas podem perder o acesso.",
          "explain": "Mantenha o caminho de reversão documentado até que as evidências da migração estejam completas."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Dizer que o KMS criptografa diretamente todo o valor do Secrets Manager.** O KMS protege a chave de dados; o Secrets Manager usa essa chave de dados para a criptografia de envelope.
- **Presumir que o valor criptografado oculta todos os detalhes.** Nomes, descrições, tags, configurações de rotação e identificadores de chave podem permanecer visíveis.
- **Verificar somente a política de identidade do IAM.** A política de chave do KMS e os controles da organização também podem impedir a operação.
- **Remover a chave antiga imediatamente após reassociá-la.** Versões existentes, reversão e material retido ainda podem depender dela.
- **Conceder direitos de administração de chaves a uma aplicação.** Separe o uso criptográfico rotineiro da administração de políticas e do ciclo de vida.
- **Tratar um evento do CloudTrail como prova de tratamento seguro.** Audite o acesso e, em seguida, impeça de forma independente que texto simples apareça em logs ou saídas da aplicação.
:::

:::exam-lens Foco no exame
- Explique como a criptografia de envelope usa o KMS e uma chave de dados para um valor no Secrets Manager.
- Diferencie os valores secretos criptografados dos metadados visíveis do segredo.
- Rastreie a autorização entre as permissões do Secrets Manager e os controles da política de chave do KMS.
- Escolha uma chave gerenciada pelo cliente quando forem necessários controle da política ou acesso entre contas compatível.
- Planeje a alteração de chave considerando versões, testes de acesso, reversão e o ciclo de vida da chave antiga.
:::

## Resumo

- O Secrets Manager usa o KMS para proteger uma chave de dados e criptografa o valor secreto com criptografia de envelope.
- Os nomes dos segredos e outros metadados não são criptografados como valores secretos.
- As chaves gerenciadas pelo cliente oferecem controle da política e exigem administração cuidadosa.
- A recuperação de segredos pode falhar mesmo quando o chamador pode invocar o Secrets Manager, caso não tenha acesso ao KMS.
- Mantenha as chaves antigas disponíveis até que as necessidades de acesso às versões, reversão e retenção sejam resolvidas.
