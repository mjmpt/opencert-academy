---
id: awsscs-l-031
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.2
lang: pt-br
title: Aplicar criptografia em repouso nos serviços de armazenamento da AWS
summary: Selecione controles de criptografia de armazenamento para dados novos, dados existentes, snapshots e caminhos de recuperação.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/bucket-encryption.html
  title: Setting default server-side encryption behavior for Amazon S3 buckets
  checked: '2026-12-13'
  expect:
  - Amazon S3 encrypts an object before saving it to disk
  - Amazon S3 will enable encryption by default
- url: https://docs.aws.amazon.com/ebs/latest/userguide/encryption-by-default.html
  title: Enable Amazon EBS encryption by default
  checked: '2026-12-13'
  expect:
  - Encryption by default has no effect on existing EBS volumes or snapshots
  - Region-specific setting
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Overview.Encryption.html
  title: Encrypting Amazon RDS resources
  checked: '2026-12-13'
  expect:
  - Data that is encrypted at rest includes the underlying storage
  - Amazon RDS uses an AWS Key Management Service key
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
Uma equipe de análise de dados de saúde está encerrando uma constatação de auditoria sobre uploads de objetos sem criptografia, snapshots de banco de dados e volumes de blocos. O auditor também pergunta se habilitar um padrão altera os dados existentes. O responsável pela plataforma precisa de uma implantação serviço por serviço que proteja novas gravações e inclua um plano de migração para recursos antigos.
:::

## O que você precisa saber

### A criptografia é uma propriedade do recurso e um caminho de acesso

A criptografia em repouso protege os dados armazenados e a mídia que os sustenta. Os serviços de armazenamento da AWS se integram ao AWS Key Management Service (AWS KMS) para criação de chaves e operações criptográficas. A criptografia não determina quem pode ler um objeto ou consultar um banco de dados. Permissões de identidade, políticas de recursos, controles de rede e autorização da aplicação continuam sendo necessários.

Comece pelo tipo exato de recurso e seu ciclo de vida. Um bucket tem uma configuração padrão para futuras gravações de objetos. Uma configuração de conta do EBS se aplica a novos volumes e cópias de snapshots em uma Região. A criptografia do RDS é selecionada ao criar uma instância de banco de dados criptografada. Esses controles têm efeitos diferentes nos recursos existentes. Um plano de auditoria deve listar o recurso, o estado atual da criptografia, a chave pretendida, o responsável e a ação de conversão ou substituição.

### Objetos do Amazon S3

O Amazon S3 aplica criptografia no lado do servidor aos novos objetos por padrão com SSE-S3. A criptografia padrão do bucket pode selecionar SSE-S3 ou opções baseadas no AWS KMS. Use SSE-KMS quando a organização precisar controlar a política da chave do KMS, as concessões ou a rotação da chave. SSE-KMS cria uma dependência de permissão para usar a chave, além da permissão para acessar o objeto. Um solicitante que pode ler um objeto, mas não pode usar sua chave do KMS, talvez não consiga recuperar o texto simples.

Um padrão de bucket se aplica a novos uploads de objetos. Ele não reescreve retroativamente objetos já armazenados. Se uma auditoria exigir que todos os objetos históricos usem uma chave escolhida, faça o inventário e migre esses objetos por meio de uma operação explícita. Valide se as funções de replicação, análise, backup e restauração podem usar a chave de destino. As S3 Bucket Keys podem reduzir o tráfego de solicitações do S3 para o KMS em cargas de trabalho SSE-KMS, mas não substituem a necessidade de definir políticas de acesso corretas.

### Volumes e snapshots do Amazon EBS

A criptografia padrão do EBS é configurada por conta e Região. Depois de habilitada para uma Região, novos volumes e cópias de snapshots são criptografados, inclusive volumes criados ao iniciar uma instância e cópias feitas de snapshots sem criptografia. A configuração não altera volumes ou snapshots já existentes. Também não é possível desativá-la para volumes ou snapshots individuais nessa Região enquanto o padrão no nível da conta estiver habilitado.

Para dados antigos, planeje uma conversão. Um padrão comum é criar uma cópia criptografada do snapshot e, em seguida, criar um volume de substituição a partir dessa cópia e anexá-lo por meio de uma mudança controlada. Verifique o comportamento de anexação à instância, a consistência da aplicação, os requisitos de retenção e as etapas de reversão. Uma cópia de snapshot criptografada com uma chave do KMS diferente é uma cópia completa, não incremental, portanto planeje tempo e armazenamento adicionais. Confirme se os operadores e as cargas de trabalho mantêm as permissões necessárias para a chave durante toda a migração.

### Bancos de dados Amazon RDS

Uma instância de banco de dados RDS criptografada protege o armazenamento subjacente, os logs, os backups automatizados, as réplicas de leitura e os snapshots. Você seleciona uma chave do KMS ao criar a instância criptografada. Se não especificar uma chave gerenciada pelo cliente, o RDS usa a chave gerenciada pela AWS para o serviço. Não é possível simplesmente ativar a criptografia em uma instância de banco de dados sem criptografia. Uma migração geralmente usa uma cópia de snapshot criptografada ou uma nova instância criptografada e, em seguida, transfere a aplicação durante uma janela planejada.

A chave faz parte do projeto de disponibilidade do banco de dados. Se o RDS perder acesso à chave, a instância poderá entrar em um estado de credenciais de criptografia inacessíveis e as operações poderão falhar. Não agende a exclusão da chave enquanto instâncias dependentes ou snapshots retidos ainda precisarem dela. Mantenha um responsável e um contato de recuperação documentados para as chaves que protegem bancos de dados de produção.

### Compare os controles

| Serviço | O controle padrão afeta | Dados existentes | Dependência importante |
|---|---|---|---|
| S3 | Novos uploads de objetos no bucket | Objetos existentes precisam de uma atualização ou cópia separada | Permissão para o objeto e permissão para a chave do KMS em SSE-KMS |
| EBS | Novos volumes e cópias de snapshots em uma Região | Volumes e snapshots existentes permanecem inalterados | Configuração específica da Região e acesso ao KMS durante o uso |
| RDS | Instância criptografada e artefatos de armazenamento relacionados | Migrar ou restaurar para um recurso criptografado | A instância precisa manter acesso à sua chave do KMS |

## Como funciona na prática

Um engenheiro de segurança recebe um inventário com um bucket do S3, um host de análise com EBS e um banco de dados RDS. Primeiro, o engenheiro separa prevenção de correção. Os padrões do bucket e a criptografia padrão do EBS impedem a criação de alguns recursos novos sem criptografia. Eles não comprovam que os objetos, volumes ou snapshots existentes no inventário foram convertidos. O RDS exige a migração para um recurso criptografado quando a instância existente não tem criptografia.

Para o S3, o engenheiro analisa a configuração padrão de criptografia do bucket e escolhe SSE-KMS com a chave gerenciada pelo cliente aprovada, pois os auditores exigem controle da política da chave. A solicitação de mudança identifica a função da aplicação, a função de replicação e a função de restauração. Cada uma é testada com as ações mínimas necessárias para objetos e KMS em um bucket que não seja de produção. Primeiro, um pequeno conjunto de objetos existentes é copiado ou atualizado. A equipe verifica os metadados de criptografia e confirma que os principais pretendidos podem ler os resultados antes de agendar a mudança em massa.

Para o EBS, a equipe habilita a criptografia padrão na Região de destino e escolhe a chave padrão esperada. Verifica cada volume anexado e desanexado separadamente, pois a configuração deixa os recursos antigos inalterados. Para um volume de dados antigo sem criptografia, a equipe cria um snapshot, copia-o com criptografia usando a chave aprovada e cria um volume de substituição. Testa a aplicação com o volume de substituição antes de alterar a anexação em produção. O plano de reversão mantém o volume original até o fim da validação.

Para o RDS, o responsável cria uma cópia de snapshot criptografada ou um novo banco de dados criptografado usando a chave selecionada, restaura-o em um ambiente de teste e valida o comportamento da aplicação e a recuperação de backups. O registro da mudança considera replicação, endpoints, segredos de conexão e um caminho de retorno. Após a transferência, a equipe verifica o estado de criptografia da instância e dos snapshots. Também confirma que a chave permanece habilitada e autorizada para o caminho de serviço do RDS.

O pacote de evidências inclui a configuração antes e depois, identificadores dos recursos, identificadores das chaves, logs de migração e o resultado de uma restauração de amostra. Uma declaração de política, por si só, não comprova que todos os dados armazenados foram convertidos. Da mesma forma, um padrão de serviço não comprova que um recurso legado foi recriado. Mantenha as constatações restritas aos recursos efetivamente inspecionados.

### Sequência de decisão

Use esta sequência durante uma análise de projeto:

1. Identifique o serviço e se os dados são novos ou já estão armazenados.
2. Selecione o modelo de propriedade da chave com base nas necessidades de auditoria, entre contas e operacionais.
3. Defina o controle de gravações futuras do serviço, quando disponível.
4. Identifique os recursos existentes que exigem cópia, restauração ou substituição.
5. Teste as funções de leitura, gravação, backup e recuperação com a chave.
6. Registre as evidências e mantenha o material de reversão até a aprovação da migração.

:::predict O inventário de auditoria mostra volumes EBS antigos sem criptografia, enquanto a criptografia por padrão está habilitada somente na região de destino. Qual constatação continua em aberto?
Os volumes e snapshots existentes permanecem inalterados. Agende cópias criptografadas e volumes substitutos e, em seguida, verifique o caminho de recuperação protegido.
:::

:::warning Armadilhas comuns
- **Tratar um padrão como retroativo.** Os padrões do S3 e do EBS regem ações futuras. Faça o inventário e converta os dados legados separadamente.
- **Verificar apenas o recurso principal.** Backups, snapshots e réplicas do RDS têm implicações de criptografia e devem ser incluídos no planejamento de recuperação.
- **Usar uma chave gerenciada pelo cliente sem testar as funções de serviço.** Os dados podem ficar indisponíveis se os principais necessários não puderem usar a chave.
- **Presumir que o padrão da conta abrange todas as Regiões.** A criptografia padrão do EBS é configurada de forma independente em cada Região.
- **Ignorar os custos da migração e o tempo de inatividade.** Cópias de snapshots, volumes de substituição e restaurações de bancos de dados exigem tempo, capacidade e uma transferência testada.
:::

:::exam-lens Foco no exame
- Associe o controle de criptografia ao S3, EBS ou RDS e diferencie recursos novos de dados existentes.
- Reconheça quando SSE-KMS oferece controle da política da chave e cria uma dependência de permissão para a chave.
- Explique quais artefatos do RDS são protegidos pela criptografia da instância.
- Escolha um caminho de conversão ou migração quando um recurso existente não tiver criptografia.
:::

## Resumo

- A criptografia de armazenamento protege os dados persistidos, mas não substitui os controles de autorização.
- A criptografia padrão do S3 e a criptografia padrão do EBS afetam principalmente novas gravações ou novos recursos.
- Os padrões do EBS são específicos de cada Região e não alteram volumes ou snapshots existentes.
- A criptografia do RDS abrange armazenamento, logs, backups, réplicas e snapshots associados a uma instância criptografada.
- Dados existentes sem criptografia exigem um plano deliberado de cópia, restauração ou substituição.
- Mantenha o acesso ao KMS disponível durante todo o ciclo de vida dos dados e artefatos de recuperação.
