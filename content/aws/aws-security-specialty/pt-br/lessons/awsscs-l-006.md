---
id: awsscs-l-006
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.2
lang: pt-br
title: Preserve as evidências dos logs e comprove a integridade da entrega
summary: Crie um arquivo de logs defensável separando os controles de entrega, acesso, validação de integridade, criptografia e retenção.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-log-file-validation-intro.html
  title: Validating CloudTrail log file integrity (AWS)
  checked: '2026-12-13'
  expect:
  - This file is called a digest file.
  - validate the integrity of CloudTrail log files
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
  title: Locking objects with S3 Object Lock (AWS)
  checked: '2026-12-13'
  expect:
  - write-once-read-many (WORM) model
  - retention period
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/encrypting-cloudtrail-log-files-with-aws-kms.html
  title: Encrypting CloudTrail log files with AWS KMS keys (SSE-KMS) (AWS)
  checked: '2026-12-13'
  expect:
  - SSE-KMS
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
Uma equipe de pagamentos regulamentada recebe uma constatação de auditoria: seu bucket central do CloudTrail contém anos de eventos, mas administradores com permissões amplas do S3 podem excluir objetos, e ninguém consegue demonstrar se os arquivos entregues foram alterados após a chegada. A equipe tem uma conta de segurança separada, uma trilha da organização e uma política de retenção aprovada pelo departamento jurídico. A correção deve preservar as evidências sem fazer com que cada consulta de resposta a incidentes dependa de um especialista, e deve evitar interromper a entrega da trilha quando os controles de acesso forem reforçados.

O líder de segurança divide o problema em perguntas distintas. Os eventos estão sendo gerados e entregues? Um revisor consegue detectar alterações? Um operador ou administrador comprometido pode remover evidências retidas? Quem pode ler o arquivo e quem pode descriptografá-lo? Esses controles se sobrepõem, mas nenhum deles comprova todos os outros. Uma gravação bem-sucedida comprova a entrega naquele momento. A criptografia protege a confidencialidade. A retenção de objetos restringe a exclusão. A validação de arquivos de log do CloudTrail fornece evidências de integridade para os arquivos de log e de resumo entregues pelo CloudTrail. Um projeto defensável especifica qual controle responde a cada pergunta e testa as interações antes da implantação.
:::

## O que você precisa saber

### Entrega e integridade são diferentes

O CloudTrail pode validar a integridade dos arquivos de log entregues ao S3. Quando a validação está habilitada para uma trilha, o CloudTrail entrega arquivos de resumo que fazem referência aos arquivos de log e contêm hashes usados para detectar alterações ou exclusões. A cadeia de resumos permite que um investigador valide arquivos ao longo de um período, inclusive se a sequência de resumos está íntegra. Isso constitui evidência sobre os arquivos entregues, não prova de que todos os serviços da AWS emitiram todos os eventos esperados pela empresa. Seletores de eventos, comportamento dos serviços, permissões, configuração da trilha e integridade da entrega continuam sendo relevantes.

Um resumo deve ser protegido junto com os arquivos de log que ele descreve. Se um invasor puder remover tanto o objeto de log quanto o material de resumo relevante, o arquivo não poderá fornecer as mesmas evidências. Restrinja alterações na configuração da trilha, na política do bucket, nas regras de ciclo de vida, nas chaves de criptografia e nas configurações de validação. Mantenha um registro da trilha esperada e do destino. Gere alertas sobre alterações na entrega ou na configuração para que um investigador possa distinguir um sistema sem atividade de um pipeline interrompido.

### A retenção deve corresponder aos requisitos de evidência

O Amazon S3 Object Lock oferece um modelo WORM para objetos. No modo de governança, usuários com permissões específicas podem ignorar a retenção; no modo de conformidade, um objeto protegido não pode ser sobrescrito nem excluído durante o período de retenção, inclusive pelo usuário raiz da conta. Esses modos têm consequências operacionais diferentes. O modo de conformidade deve ser adotado após uma análise jurídica e operacional deliberada, pois um período de retenção definido incorretamente pode impedir a exclusão dos dados mesmo que a política seja alterada.

O Object Lock não substitui controles de acesso, criptografia ou validação de integridade. Ele não demonstra que um objeto foi criado pela trilha esperada, e a retenção, por si só, não comprova que o conteúdo corresponde ao original. Por outro lado, a validação pode detectar alterações, mas não impede que alguém com permissões suficientes exclua um objeto. Use defesa em profundidade: gravações com escopo restrito, administração separada do arquivo, objetos retidos e validação de resumos.

### A criptografia e o controle de acesso têm dependências

O CloudTrail pode criptografar arquivos de log entregues com SSE-KMS usando uma chave do KMS gerenciada pelo cliente. Essa opção acrescenta requisitos de política da chave e concessões ao caminho de entrega e aos leitores. Se o CloudTrail não puder usar a chave, a entrega poderá falhar. Se os investigadores não tiverem permissão para descriptografar, poderão ver o objeto, mas não seu conteúdo. Trate alterações na política da chave como parte das mudanças no pipeline de logs e teste a entrega e a recuperação com as funções reais.

A política do bucket do S3 deve permitir que o serviço CloudTrail grave somente nos caminhos esperados de conta e trilha, e deve negar gravações sem criptografia quando isso for adequado ao projeto. Evite um principal amplo que possa sobrescrever ou excluir objetos do arquivo. Mantenha a função de administração da trilha separada da função de leitura do arquivo. A documentação do CloudTrail descreve as permissões necessárias para o bucket e exemplos de políticas; adapte-os à conta e ao prefixo da organização em vez de copiar um exemplo amplo sem revisão.

### Escolha os controles de acordo com a falha que eles tratam

| Controle | Pergunta principal respondida | Limitação importante |
|---|---|---|
| Status de entrega e alertas do CloudTrail | Os arquivos de log estão chegando? | A chegada não comprova que todas as atividades esperadas estão incluídas |
| Validação de arquivos de log | Os arquivos entregues e os resumos passam nas verificações de integridade? | Detecta problemas de integridade; não impede a exclusão |
| S3 Object Lock | Um objeto retido pode ser removido ou sobrescrito durante a retenção? | Não comprova a origem nem a correção do conteúdo |
| SSE-KMS | Quem pode descriptografar os dados de log arquivados? | O acesso à chave pode bloquear tanto a entrega quanto a investigação |
| Políticas do bucket e da chave | Quais principais podem gravar, ler, alterar ou descriptografar? | Um erro na política pode interromper a entrega ou conceder acesso não intencional |

## Como funciona na prática

A equipe de segurança primeiro registra o ARN da trilha, a Região de origem, o status da organização, o bucket do S3, o prefixo, a configuração de validação, a chave de criptografia e a cobertura esperada de contas. Ela verifica se a trilha da organização está configurada para incluir as Regiões necessárias e se a integração de contas-membro não deixa nenhuma lacuna silenciosamente. Em seguida, habilita a validação de arquivos de log e confirma que os arquivos de resumo aparecem no destino esperado. A equipe documenta quem pode alterar a trilha e quem pode modificar as políticas do bucket, do ciclo de vida, do Object Lock e da chave.

Para uma verificação de integridade, um analista autorizado usa o comando de validação do CloudTrail da AWS CLI para um intervalo de tempo delimitado. A sintaxe aceita um ARN de trilha e horários opcionais de início e término. O analista seleciona a trilha e o período corretos no registro do incidente e, em seguida, analisa o resultado do comando em vez de considerar a própria execução do comando como sucesso:

```sh
aws cloudtrail validate-logs \
  --trail-arn arn:aws:cloudtrail:us-east-1:111122223333:trail/org-security \
  --start-time 2026-12-01T00:00:00Z \
  --end-time 2026-12-02T00:00:00Z
```

O ARN e os carimbos de data e hora reais devem corresponder ao ambiente e à investigação. A validação depende da disponibilidade dos arquivos de resumo. A falta de um resumo ou um erro de validação é um sinal para investigação, não um motivo para descartar as evidências. Registre o comando, o intervalo selecionado, o resultado, o operador e todos os arquivos ausentes no registro do caso. Para garantir a repetibilidade, automatize a validação de intervalos delimitados e gere alertas em caso de falha, mantendo uma via de revisão humana para períodos ambíguos.

Antes de habilitar o Object Lock no arquivo de produção, a equipe testa a configuração do bucket e a retenção pretendida em um bucket que não seja de produção. Escolhe o modo de governança ou de conformidade com base nos requisitos jurídicos e documenta a função que pode ignorar a retenção de governança. Confirma o período de retenção com base na política e testa se a entrega de logs pretendida consegue criar objetos. Também verifica se as configurações de ciclo de vida e o comportamento da replicação correspondem ao projeto do arquivo. O projeto de retenção deve ser testado antes que as evidências sejam submetidas a um período longo e irreversível.

A política da chave é testada dos dois lados. Uma entrega representativa da trilha é verificada após a configuração do SSE-KMS. Em seguida, uma função de investigador lista e recupera uma amostra autorizada e a descriptografa, enquanto uma função não autorizada tem o acesso negado. Um administrador da chave pode administrá-la sem receber automaticamente direitos amplos de leitura do arquivo, e um leitor do arquivo não obtém permissão para modificar a trilha. A equipe registra como tratará a desativação da chave, a rotação, as edições da política e o acesso durante incidentes, para que uma alteração rotineira não torne inesperadamente as evidências históricas ilegíveis.

Para o monitoramento operacional, os alarmes abrangem erros de entrega e alterações na trilha, na política do bucket do S3, na política da chave do KMS e na configuração de retenção. Um exercício periódico seleciona um intervalo de amostra, valida seus arquivos do CloudTrail, recupera uma amostra como investigador, verifica se o controle de retenção se aplica e confirma que os resultados são registrados no registro de auditoria. Isso comprova o fluxo de trabalho entre suas dependências, em vez de testar apenas se existe um bucket.

:::predict O bucket de segurança recebe arquivos do CloudTrail, mas administradores amplos de S3 podem excluí-los e as pessoas que revisam não conseguem demonstrar a integridade dos arquivos. Que controles distintos a equipe deve validar?
Confirme que a validação de arquivos de log do CloudTrail está habilitada e que os arquivos de resumo podem ser verificados; use um controle de retenção aprovado que restrinja a exclusão e revise o acesso de privilégio mínimo ao S3 e ao KMS. Teste se a entrega da trilha continua funcionando após mudanças na política, pois integridade, retenção, confidencialidade e entrega tratam de riscos diferentes.
:::

:::warning Erros comuns
- **Tratar a validação como prevenção.** A validação pode revelar alterações ou material ausente. Ela não impede que um principal autorizado exclua um objeto sem proteção de retenção. Adicione retenção e permissões restritivas.
- **Tratar a retenção como autenticidade.** O Object Lock preserva um objeto de acordo com o modo e o período configurados. Valide os arquivos do CloudTrail e proteja o processo que configura a trilha e o arquivo.
- **Reforçar a política do bucket sem testar a entrega.** Uma condição ou caminho de recurso que exclua a trilha pode interromper a chegada de novos logs. Teste com a trilha real e monitore o status da entrega após as alterações.
- **Criptografar sem testar o caminho do KMS.** Uma política de chave pode bloquear as gravações do CloudTrail ou a leitura pelos responsáveis pela resposta. Verifique as duas operações usando as identidades pretendidas antes da implantação.
- **Supor que uma validação bem-sucedida comprova a telemetria completa.** A validação verifica a integridade dos logs entregues. Teste separadamente a cobertura de eventos, os seletores, a inclusão de contas e Regiões e a integridade da entrega.
:::

:::exam-lens Foco do exame
- Diferencie a validação de integridade, a retenção imutável, a criptografia e o controle de acesso pelos riscos que cada um trata.
- Selecione controles de arquivamento de logs que preservem evidências entre contas e mantenham a entrega funcional.
- Identifique como as permissões da chave do KMS afetam tanto a entrega do CloudTrail quanto a investigação.
- Explique por que os arquivos de resumo e a configuração protegida do arquivo são importantes para uma análise posterior de integridade.
:::

## Resumo

- A validação de arquivos de log do CloudTrail usa arquivos de resumo para verificar a integridade dos arquivos de log entregues.
- A validação de integridade detecta alterações, mas não impede a exclusão.
- O S3 Object Lock aplica um modelo de retenção WORM com modos de governança e conformidade.
- O SSE-KMS protege a confidencialidade, mas introduz dependências de política da chave para gravadores e leitores.
- Teste em conjunto a entrega, a validação, a retenção, a recuperação e os alertas antes de confiar no arquivo.
