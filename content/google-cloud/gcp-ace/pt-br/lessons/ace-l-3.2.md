---
id: ace-l-3.2
exam: gcp-ace
lang: pt-br
title: "Gerenciando o Cloud Storage: versionamento, ciclo de vida, retenção e transferências"
summary: "Proteja e gerencie objetos com versionamento, exclusão suave, regras de ciclo de vida, políticas de retenção e o Storage Transfer Service."
---

## Cenário

Um estagiário excluiu uma pasta de faturas de um bucket, e a equipe financeira descobriu que não existe lixeira. Ao mesmo tempo, a auditoria exige que os contratos assinados sejam mantidos por sete anos e que ninguém consiga excluí-los, e o custo de armazenamento dos logs antigos não para de subir. Você protege os dados contra acidentes, aplica a retenção e reduz o custo com automação.

## O que você precisa saber

### Camadas de proteção

| Recurso | O que faz | Melhor para |
|---|---|---|
| **Exclusão suave (soft delete)** | Mantém os objetos excluídos por um período de retenção (padrão de 7 dias), para que possam ser restaurados | Exclusão acidental |
| **Versionamento de objetos** | Mantém as gerações anteriores de um objeto quando ele é sobrescrito ou excluído | Sobrescritas e edições |
| **Política de retenção** | Impede a exclusão ou a sobrescrita até que um objeto atinja uma idade mínima | Registros de conformidade |
| **Bucket Lock** | Torna uma política de retenção permanente | Imutabilidade regulatória (WORM) |
| **Retenções de objeto (object holds)** | Retenção baseada em evento ou temporária em objetos específicos | Retenções legais |

A **exclusão suave** vem ativada por padrão nos novos buckets, com duração de sete dias, e pode ser definida entre 7 e 90 dias ou desativada. Os dados excluídos suavemente continuam custando armazenamento até o fim da duração. O **versionamento** mantém as versões não atuais, e cada versão custa o mesmo que um objeto ativo, então associe-o a uma regra de ciclo de vida que remova as versões antigas.

Uma **política de retenção** define um período, como sete anos. Os objetos não podem ser excluídos nem substituídos até que a idade deles ultrapasse esse período. **Bloquear** a política é irreversível: ela não pode ser removida nem encurtada, e o bucket não pode ser excluído enquanto todos os objetos não ultrapassarem a retenção. Bloqueie apenas quando tiver certeza.

### Gerenciamento de ciclo de vida

As **regras de ciclo de vida** aplicam uma ação quando as condições são atendidas. As ações incluem `Delete`, `SetStorageClass` (mover para uma classe mais fria) e `AbortIncompleteMultipartUpload`. As condições incluem `age`, `createdBefore`, `matchesStorageClass`, `numNewerVersions`, `isLive` e prefixos. As regras rodam de forma assíncrona, então as mudanças podem levar um dia para valer. Uma política comum move os logs para Nearline após 30 dias, para Coldline após 90 e os exclui após 365. Lembre-se das durações mínimas de armazenamento da lição 2.2 ao mover objetos.

### Movendo e sincronizando dados

O **Storage Transfer Service** copia dados entre buckets, a partir de outras nuvens (AWS S3, Azure Blob) e de sistemas de arquivos locais com um agente, em agendamentos e com verificação de somas de controle (checksums). O `gcloud storage cp` e o `rsync` servem para cópias menores ou pontuais. O **Transfer Appliance** envia dispositivos de armazenamento para conjuntos de dados muito grandes. As opções de **replicação entre buckets** são cobertas pelas localizações de dupla região e multirregionais, e pela replicação turbo para um ponto de recuperação mais rápido em duplas regiões.

### Acesso e logs

O log de auditoria no nível do bucket registra a atividade administrativa por padrão, e os logs de auditoria **Data Access** para leituras e gravações de objetos são opcionais e custam mais. O **Requester Pays** transfere o custo de download para quem solicita. O **acesso uniforme no nível do bucket** mantém o IAM como o único caminho de acesso.

## Como funciona na prática

Restaure os objetos excluídos pelo estagiário usando a exclusão suave. Liste os objetos excluídos suavemente e depois restaure-os:

```bash
gcloud storage ls --soft-deleted gs://retail-invoices-prod/2026/10/
gcloud storage restore --all-versions gs://retail-invoices-prod/2026/10/*
```

Ative o versionamento e defina uma política de ciclo de vida que mantenha apenas as três versões não atuais mais novas, mova os logs antigos para classes mais frias e os exclua depois de um ano:

```bash
gcloud storage buckets update gs://retail-invoices-prod --versioning
cat > lifecycle.json <<'EOF'
{
  "rule": [
    { "action": {"type": "Delete"},
      "condition": {"numNewerVersions": 3, "isLive": false} },
    { "action": {"type": "SetStorageClass", "storageClass": "NEARLINE"},
      "condition": {"age": 30, "matchesPrefix": ["logs/"]} },
    { "action": {"type": "SetStorageClass", "storageClass": "COLDLINE"},
      "condition": {"age": 90, "matchesPrefix": ["logs/"]} },
    { "action": {"type": "Delete"},
      "condition": {"age": 365, "matchesPrefix": ["logs/"]} }
  ]
}
EOF
gcloud storage buckets update gs://retail-invoices-prod --lifecycle-file=lifecycle.json
```

Defina uma política de retenção de sete anos no bucket de contratos e depois bloqueie-a após a revisão jurídica:

```bash
gcloud storage buckets update gs://retail-contracts-prod --retention-period=7y
gcloud storage buckets update gs://retail-contracts-prod --lock-retention-period
```

Aumente ou diminua a exclusão suave de um bucket:

```bash
gcloud storage buckets update gs://retail-invoices-prod --soft-delete-duration=30d
```

Copie um bucket do S3 com o Storage Transfer Service, agendado para toda noite:

```bash
gcloud transfer jobs create s3://legacy-s3-bucket gs://retail-archive-prod \
  --source-creds-file=aws-creds.json --schedule-repeats-every=1d --overwrite-when=different
```

O arquivo de credenciais contém segredos, então mantenha-o fora do controle de código-fonte e exclua-o depois do uso. O Terraform oferece as mesmas configurações pelos blocos `versioning`, `lifecycle_rule` e `retention_policy` em `google_storage_bucket`.

### Escolhendo a combinação de proteção

| Requisito | Configurações |
|---|---|
| Desfazer uma exclusão acidental | Exclusão suave, 30 dias |
| Desfazer uma sobrescrita | Versionamento com limite de versões |
| Não pode ser excluído por sete anos | Política de retenção, bloqueada |
| Dados antigos mais baratos | Transições de classe pelo ciclo de vida |
| Recuperação mais rápida entre regiões | Dupla região com replicação turbo |

### Desenhando a retenção para os três tipos de dados

Para as faturas, as finanças precisam desfazer ações de até um mês, então a exclusão suave de 30 dias somada ao versionamento com limite de três versões cobre exclusões e sobrescritas. Para os contratos, a política de retenção é o controle: sete anos, bloqueada, com o Bucket Lock apenas depois que o jurídico concordar, porque o bucket não pode ser esvaziado antes do prazo, nem mesmo por um dono do projeto. Para os logs, a política de ciclo de vida acima mantém o custo baixo e termina com a exclusão ao fim de um ano. Quando a auditoria pergunta quem excluiu algo, o log de auditoria Data Access do bucket informa o responsável e o horário, e você precisa tê-lo ativado antes do evento, porque os logs não são criados retroativamente.

Tenha cuidado ao combinar recursos. As retenções de objeto e as políticas de retenção interagem: uma retenção impede a exclusão mesmo depois que a política de retenção termina. O versionamento com uma política de retenção mantém cada versão não atual sob retenção. Uma regra de exclusão do ciclo de vida que tenta remover um objeto ainda sob retenção fica bloqueada até que a idade seja atingida, então não quebra a conformidade, mas pode gerar um custo que você não planejou. Teste combinações em um bucket de rascunho com períodos curtos, e depois aplique os valores reais.

## Armadilhas comuns

- **Bloquear uma política de retenção por engano.** Não pode ser desfeito. Teste com uma política que ainda não esteja bloqueada.
- **Versionamento sem regras de limpeza.** O custo cresce sem limite.
- **Presumir que a exclusão suave é um backup.** Ela expira e não protege contra a exclusão do bucket por um administrador que remove tudo e depois espera.
- **Regras de ciclo de vida que desrespeitam as durações mínimas.** Cobranças de exclusão antecipada se aplicam.
- **Esperar que o ciclo de vida aja imediatamente.** Ele roda periodicamente.
- **Conceder direitos amplos de exclusão.** Use os papéis `objectUser` ou `objectCreator` e evite `storage.admin` para usuários comuns.

## Foco do exame

- Escolha entre exclusão suave, versionamento, política de retenção e Bucket Lock.
- Escreva regras de ciclo de vida para transições de classe e exclusão.
- Saiba que bloquear uma política de retenção é permanente.
- Escolha o Storage Transfer Service ou o Transfer Appliance conforme a origem e o tamanho.
- Restaure objetos excluídos ou sobrescritos.

## Resumo

- A exclusão suave e o versionamento protegem contra erros; a retenção e o Bucket Lock garantem a conformidade.
- As regras de ciclo de vida automatizam as mudanças de classe e a exclusão, levando em conta atrasos e durações mínimas.
- O Storage Transfer Service cuida de cópias agendadas e verificadas em grande escala.
- O bloqueio é irreversível, então planeje e teste antes.
- Associe cada proteção a um controle de custo.
- Use IAM e logs de auditoria para controlar e registrar as exclusões.
