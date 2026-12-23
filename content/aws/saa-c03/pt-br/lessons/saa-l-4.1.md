---
id: saa-l-4.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.1]
lang: pt-br
title: "Armazenamento com custo otimizado: classes do S3, políticas de ciclo de vida e EBS dimensionado"
summary: "Estime a economia de armazenamento usando o padrão de acesso, os requisitos de retenção e o tempo para restaurar uma amostra."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes"
    checked: 2026-12-23
    expect: ["intelligent-tiering", "glacier", "minimum storage duration"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-transition-general-considerations.html
    title: "Transitioning objects using Amazon S3 Lifecycle"
    checked: 2026-12-23
    expect: ["128 kb", "transition request"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html
    title: "Examples of S3 Lifecycle configurations"
    checked: 2026-12-23
    expect: ["abortincompletemultipartupload", "noncurrent"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "AWS CLI reference: get-bucket-lifecycle-configuration"
    checked: 2026-12-23
    expect: ["lifecycle configuration", "rules"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["gp3", "io2"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-modify-volume.html
    title: "Modify a volume with Elastic Volumes"
    checked: 2026-12-23
    expect: ["can't decrease", "volume size"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/snapshot-archive.html
    title: "Archive Amazon EBS snapshots"
    checked: 2026-12-23
    expect: ["full snapshot", "archive tier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Imagens antigas custam caro, mas os editores ainda precisam delas
Uma empresa de mídia mantém imagens recentes para edição e originais de longo prazo em um único bucket S3. Os custos de armazenamento aumentam, embora a maioria dos objetos com mais de seis meses quase não seja acessada. Os editores precisam das imagens dos últimos dois meses imediatamente. Projetos mais antigos podem aguardar uma restauração do archive, desde que o atraso seja documentado. A mesma conta tem volumes EBS provisionados para cargas de banco de dados que mudaram. A equipe precisa comparar o custo total e testar uma restauração antes de mover o arquivo.
:::

## Agrupe os objetos pela leitura esperada e pelo prazo de restauração

| Padrão de acesso | Classe S3 a avaliar | Consideração de custo ou tempo |
|---|---|---|
| Edições frequentes e trabalho imprevisível em projetos novos | S3 Standard | Acesso imediato sem cobrança de recuperação por GB |
| Padrões de acesso mudam depois da publicação | S3 Intelligent-Tiering | Objetos elegíveis têm cobranças de monitoramento e automação; tiers de archive opcionais têm atraso de restauração |
| Projetos antigos precisam de acesso imediato em leituras ocasionais | S3 Standard-IA | Cobrança por GB recuperado e por duração mínima ou tamanho mínimo do objeto |
| Um conjunto de dados reconstruível quase não é usado | S3 One Zone-IA | Armazenamento mais barato com limite de armazenamento em uma AZ |
| Um objeto de archive precisa de recuperação imediata ocasional | S3 Glacier Instant Retrieval | Duração mínima, tamanho mínimo faturável do objeto e cobranças de recuperação |
| Os originais podem esperar a restauração | S3 Glacier Flexible Retrieval ou S3 Glacier Deep Archive | Considere o tempo de restauração, as opções de recuperação e a duração mínima de armazenamento |

Pergunte ao responsável jurídico ou de registros quais objetos precisam ser retidos e por quanto tempo. Pergunte aos editores qual prazo de restauração importa para as imagens mais antigas. Essas respostas definem o que pode ser movido, expirado ou restaurado. Calcule o custo por grupo de objetos, em vez de usar um único preço de armazenamento para todo o bucket. Separe bytes armazenados, quantidade de objetos, solicitações de ingestão e transição, volume de recuperação, duração mínima e versões anteriores retidas. Um baixo preço por GB ainda pode resultar em maior custo total quando cada objeto é pequeno, acessado com frequência ou excluído antes da duração mínima.

Por exemplo, duas políticas podem reduzir de forma semelhante a fatura mensal de armazenamento de imagens antigas. Se uma delas as armazena em S3 Glacier Flexible Retrieval, é preciso restaurar os dados antes que o editor leia o original. Se o editor precisa abrir um arquivo antigo imediatamente várias vezes por semana, um tier de acesso instantâneo pode oferecer um resultado operacional melhor. Use os acessos registrados no período anterior e inclua um mês de restaurações excepcionalmente intenso na comparação. Em um ensaio isolado, meça o tempo para ingerir, localizar, restaurar e abrir as imagens.

## Adapte uma regra de Lifecycle a um prefixo elegível

A AWS fornece [exemplos de configuração do Lifecycle](https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html) para transicionar objetos e abortar uploads multipart incompletos. Este JSON ilustrativo adapta os exemplos a um prefixo de treinamento e apresenta duas ações separadas. Use-o como artefato para revisão. As idades são escolhas de treinamento, e a configuração completa de um bucket existente deve ser revisada antes de qualquer mudança.

```json
{
  "Rules": [
    {
      "ID": "training-footage-transition",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "Transitions": [
        {"Days": 60, "StorageClass": "STANDARD_IA"},
        {"Days": 180, "StorageClass": "GLACIER"}
      ]
    },
    {
      "ID": "training-abort-incomplete-upload",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}
    }
  ]
}
```

As idades das transições são contadas a partir da criação do objeto. No dia 180, um objeto elegível que entrou em Standard-IA no dia 60 terá passado cerca de 120 dias nesse tier. Verifique as transições permitidas e cobranças por exclusão antecipada das classes escolhidas, inclusive regras que possam excluir o objeto atual antes da retenção desejada. A ação de abortar remove partes de uploads incompletos após a idade especificada e mantém no lugar as imagens cujo upload terminou. Confira a duração de uploads ativos antes de escolher sete dias. A documentação da AWS também especifica que a ação de abortar não pode usar um filtro baseado em tags.

O S3 aplica um tamanho mínimo padrão de objeto para configurações novas ou modificadas de transição Lifecycle. Por padrão, objetos menores que 128 KB não são transicionados. Algumas configurações mais antigas podem ter um padrão diferente, e um filtro explícito de tamanho pode alterar o comportamento conforme as regras documentadas. Conte objetos pequenos separadamente na estimativa. Um milhão de pequenos arquivos auxiliares pode gerar muito menos economia que a mesma quantidade de arquivos de imagem grandes. Se o versioning estiver ativado, inspecione separadamente os dados atuais e os não atuais. Defina a retenção de versões não atuais de acordo com a política do negócio e verifique se resta uma versão recuperável depois da mudança.

A referência da [AWS CLI get-bucket-lifecycle-configuration](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html) descreve a operação de leitura para inspecionar as configurações instaladas. Use um profile de sandbox configurado e um bucket de treinamento existente.

```bash
aws s3api get-bucket-lifecycle-configuration --bucket studio-archive-training \
  --query 'Rules[].{ID:ID,Status:Status,Prefix:Filter.Prefix,Transitions:Transitions,Abort:AbortIncompleteMultipartUpload}' \
  --output json
```

Confirme que o prefixo alvo exclui imagens ativas e que os dados que a equipe quer manter estão cobertos pelas regras de retenção. Inspecione uma amostra de objeto do bucket de treinamento depois que a transição se tornar elegível. Uma configuração válida prova que a regra existe. Ela não mostra que um objeto esperado já foi processado. Registre no chamado as datas limite esperadas e as mudanças observadas antes de comparar uma fatura posterior.

## Dimensione armazenamento de blocos e arquivos com base no uso medido

Para um volume EBS candidato, colete IOPS e throughput típicos e de pico, latência e limites da instância conectada. Revise se gp3 atende aos requisitos medidos antes de reduzir o desempenho provisionado de io2. Uma mudança no tipo de volume pode afetar a latência, então confirme a carga em um teste. Elastic Volumes podem modificar o tipo, a capacidade ou o desempenho de volumes elegíveis sem substituir uma instância nas condições compatíveis. Não é possível reduzir um volume EBS no próprio local. Para espaço provisionado sem uso, planeje uma migração para um volume menor ou avalie um tipo adaptável compatível usando as especificações atuais.

Conte backups separadamente do armazenamento ativo. Snapshots EBS padrão são incrementais. Um snapshot arquivado é convertido em snapshot completo no archive tier e precisa ser restaurado ao tier padrão antes do uso normal. Compare um snapshot de longa duração raramente restaurado com os snapshots incrementais que seriam mantidos, considerando o período mínimo de archive aplicável. Faça um teste de restauração representativo para medir a espera e criar um volume descartável a partir do snapshot restaurado. Não encerre a política de recuperação até que um operador consiga localizar o snapshot correto e verificar os dados.

:::exam-lens Escolha o menor custo que atende ao requisito de acesso
Inclua cobranças por solicitações e recuperação, duração mínima e prazos de recuperação. Associe uma regra Lifecycle a um conjunto de dados elegível e verifique transições e versões retidas. Dimensione o desempenho do EBS ativo e teste separadamente o caminho de recuperação do backup.
:::

## Meça a economia realizada conforme o padrão de acesso

No primeiro mês de revisão, escolha uma coorte representativa e registre a quantidade e o tamanho original dos objetos, os objetos transicionados, as solicitações de recuperação e os bytes recuperados. Mantenha os períodos original e novo comparáveis, normalizando pelos bytes retidos e pelas solicitações atendidas. Confira a fatura para encontrar cobranças de transição e recuperação antes de tratar a taxa de armazenamento menor como resultado final.

Quando os registros são versionados, amostre versões antigas e atuais separadamente. Um filtro que corresponde a uma chave atual pode deixar versões anteriores não atuais acumulando quando não se aplica nenhuma ação a elas. Registre as datas em que as versões se tornaram não atuais para que os revisores possam prever quando serão elegíveis. Combine com o responsável pelos dados uma vida útil permitida antes de alterar a expiração. Se os testes de recuperação não cumprirem o prazo, mantenha a coorte sensível ao tempo em um tier adequado e recalcule o modelo para os objetos restantes.
