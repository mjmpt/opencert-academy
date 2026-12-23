---
id: saa-l-1.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: pt-br
title: "Criptografia de dados em repouso: AWS KMS, políticas de chave e criptografia de armazenamento"
summary: "Escolha uma configuração de criptografia gerenciada pela AWS, verifique permissões de aplicação e chave e ensaie a recuperação de dados."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
    title: "Key policies in AWS KMS"
    checked: 2026-12-23
    expect: ["key policy", "iam policies", "grants"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["key material", "logical resource"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring S3 default encryption"
    checked: 2026-12-23
    expect: ["existing objects", "sse-kms"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingKMSEncryption.html
    title: "Using server-side encryption with AWS KMS keys in Amazon S3"
    checked: 2026-12-23
    expect: ["kms:generatedatakey", "kms:decrypt", "same region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html
    title: "AWS CLI reference: get-bucket-encryption"
    checked: 2026-12-23
    expect: ["bucketkeyenabled", "kmsmasterkeyid"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-encryption.html
    title: "Amazon EBS encryption"
    checked: 2026-12-23
    expect: ["snapshot", "aws kms"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Overview.Encryption.html
    title: "Encrypting Amazon RDS resources"
    checked: 2026-12-23
    expect: ["snapshot", "kms key"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A equipe vê o bucket, mas não consegue abrir um relatório de treinamento
Uma equipe financeira altera a criptografia padrão dos novos relatórios para uma chave KMS gerenciada pelo cliente aprovada. Sua tarefa de conciliação somente leitura ainda consegue listar nomes de objetos, mas recebe erro de acesso ao abrir os novos relatórios. Os objetos da semana anterior continuam abrindo. O ticket exige evidência da criptografia usada por objetos novos e antigos, permissões da tarefa e capacidade de restaurar uma cópia na conta de recuperação.
:::

## Defina o que a equipe precisa controlar

Com criptografia do lado do servidor, o serviço de armazenamento da AWS criptografa e descriptografa dados como parte de suas operações normais. O Amazon S3 criptografa novos uploads por padrão usando criptografia do lado do servidor com chaves gerenciadas pelo S3, salvo se outra configuração compatível se aplicar. Se o requisito pedir controle sobre quem pode usar uma chave KMS específica e qual uso é registrado, considere SSE-KMS com uma chave gerenciada pelo cliente. Se a aplicação precisar criptografar antes do envio, trata-se de um projeto diferente do lado do cliente e a aplicação assume o gerenciamento e a recuperação das chaves. Escolha a configuração compatível conforme a política e o fluxo operacional.

Uma política de chave KMS é um controle principal sobre quem pode administrar e usar uma chave KMS. Políticas do IAM podem fornecer acesso quando a política de chave habilita seu uso. Serviços da AWS podem usar grants do KMS para operações compatíveis. Defina responsabilidades distintas para administradores de chaves, administradores de armazenamento e a identidade da aplicação. Um leitor precisa apenas dos recursos e ações exigidos pelo seu fluxo, sem controle amplo sobre o ciclo de vida da chave. Registre o ARN de chave aprovado, a Região e qual conta ou função de recuperação deve conseguir usá-la.

| Operação de armazenamento | Configuração a verificar | Evidência |
|---|---|---|
| Receber novos relatórios no S3 com SSE-KMS | Padrão do bucket e eventuais ajustes de criptografia da solicitação | Metadados reais de criptografia de um novo upload sintético |
| Ler um objeto SSE-KMS | Acesso ao objeto no S3 e permissão de descriptografia KMS para a chave usada | Um cliente autorizado abre o objeto com sucesso |
| Criar snapshot EBS criptografado e recuperar volume | Ajustes de chave de volume e snapshot, permissões previstas de recuperação | Um volume de teste restaurado e montado no ambiente aprovado |
| Recuperar backup RDS criptografado | Criptografia do snapshot e fluxo compatível de conta e Região de destino | Um banco de dados restaurado e validado com registro sintético |

## Investigue separadamente a permissão de armazenamento e a de chave

Listar e recuperar objetos do S3 são ações distintas. Uma identidade pode listar nomes e ainda assim falhar ao ler o objeto. Para um objeto SSE-KMS, verifique o ARN exato do objeto e o ARN de sua chave. Um download precisa de permissão para recuperar o objeto e usar `kms:Decrypt` em sua chave. Uploads com SSE-KMS exigem `kms:GenerateDataKey`. Um upload multiparte SSE-KMS exige tanto os requisitos documentados de chave de dados quanto de descriptografia. Inspecione qual principal emite a solicitação e verifique suas políticas e a política de chave KMS. Comece com as permissões restritas exigidas pelo fluxo real.

O Amazon S3 usa a chave KMS na Região do bucket. Uma configuração que define uma chave padrão não altera a chave já usada para criptografar objetos antigos. Se a equipe copiou ou recriptografou apenas um subconjunto, dois documentos no mesmo bucket podem ter metadados de chave ou criptografia diferentes. Compare um objeto conhecido anterior à mudança com um novo upload sintético. Se a equipe de recuperação também precisar de objetos antigos, inclua suas configurações de criptografia e chaves na revisão de acesso.

## Inspecione as configurações de criptografia com o exemplo do fornecedor

O [exemplo get-bucket-encryption da AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html#examples) lê a configuração de criptografia do lado do servidor de um bucket. Esta adaptação restringe a saída às configurações de criptografia e ao sinalizador de chave do bucket. Substitua o bucket e a Região ilustrativos pelos valores do seu ambiente isolado. O chamador de teste precisa de permissão para ler a configuração de criptografia.

```bash
aws s3api get-bucket-encryption --region eu-west-1 \
  --bucket finance-reports-training \
  --query 'ServerSideEncryptionConfiguration.Rules[].{Algorithm:ApplyServerSideEncryptionByDefault.SSEAlgorithm,Key:ApplyServerSideEncryptionByDefault.KMSMasterKeyID,BucketKey:BucketKeyEnabled}' \
  --output json
```

A saída simulada abaixo projeta um padrão de bucket SSE-KMS. O ARN identifica uma chave KMS ilustrativa, sem material secreto de chave. Os metadados de objeto do S3 são uma verificação distinta. Para um objeto de teste, use a operação autorizada de metadados de objeto do S3 ou a visualização Propriedades para verificar a criptografia e a chave usadas por aquele objeto armazenado.

```json
[
  {
    "Algorithm": "aws:kms",
    "Key": "arn:aws:kms:eu-west-1:111122223333:key/11111111-2222-4333-8444-555555555555",
    "BucketKey": true
  }
]
```

Quando um processo de transferência precisar recriptografar dados existentes, use um fluxo compatível de cópia ou recriptografia e avalie versões do objeto, tamanho, metadados e retenção antes da mudança. Verifique a nova versão e preserve qualquer versão exigida pela política de recuperação ou retenção. Repita o teste com objetos sintéticos e a função leitora pretendida. Separe a validação de quem pode ler os dados de teste da validação da configuração de criptografia.

## Comprove os caminhos de recuperação e rotação

A rotação de chaves altera o material de chave de uma chave KMS compatível mantendo a chave lógica. O AWS KMS mantém o material necessário para descriptografar dados criptografados com versões anteriores dessa chave. Alterar um alias para outra chave é uma operação diferente. Objetos antigos já associados à chave anterior continuam precisando dela. Registre quais IDs de chave ainda são exigidos por objetos ou snapshots retidos antes de qualquer remoção ou mudança de política. Se uma chave antiga deixar de poder ser usada, um backup pode existir sem que a função de recuperação aprovada consiga lê-lo.

Para restauração entre contas, verifique se o serviço de armazenamento exige que o snapshot ou objeto de origem seja compartilhado, copiado ou recriptografado com uma chave de destino e o que o receptor precisa em ambas as chaves. Siga o procedimento do fornecedor para o serviço e tipo de chave específicos. A equipe de recuperação deve provar o acesso restaurando uma amostra sintética isolada com sua própria sessão curta prevista. Confirme que ela consegue montar um volume de teste ou consultar a linha esperada enquanto outra função permanece fora da concessão. Registre tempo limite da aplicação e carimbos de data e hora da recuperação junto com o resultado.

:::exam-lens Acompanhe os dados exigidos pelas políticas de armazenamento e de chave
Verifique qual chave se aplica a cada objeto armazenado, quem pode usá-la e qual procedimento de recuperação compatível se aplica. Padrões do bucket regem novas operações conforme as regras documentadas. A rotação e a troca da chave selecionada têm efeitos distintos sobre texto cifrado existente.
:::

## Verifique a criptografia na cópia de destino

No ensaio de recuperação, escolha um objeto de treinamento criptografado sob a chave principal e acompanhe-o até o bucket de destino. Registre a função de recuperação aprovada, o ARN de chave esperado e a versão do objeto. Um ajuste no nível do bucket prova como novos uploads aceitos serão criptografados por padrão. Inspecione os metadados do objeto selecionado separadamente para determinar como aquela versão foi criptografada. Depois leia-o com a função destinada à recuperação.

Teste uma segunda função que não tenha acesso aos dados. Uma leitura bem-sucedida por um administrador de implantação não prova que a função de recuperação possui todas as permissões necessárias. Uma leitura negada a uma função não relacionada apoia a separação de funções. Salve esses resultados com o ambiente e o horário do teste para comparar a próxima mudança de política de chave ou bucket com a mesma evidência de recuperação.
