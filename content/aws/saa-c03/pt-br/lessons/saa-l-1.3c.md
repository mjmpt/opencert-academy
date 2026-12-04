---
id: saa-l-1.3c
exam: saa-c03
lang: pt-br
title: "Proteção de dados, governança e recuperação: controles do S3, Object Lock, Backup e conformidade"
summary: "Aplique controles de acesso, retenção, classificação, backup e replicação de dados para atender aos requisitos de conformidade e recuperação."
---

## Cenário

Um banco regional precisa manter os registros de empréstimos inalterados por sete anos, provar que ninguém, nem mesmo os administradores, os alterou, restaurar um banco de dados para qualquer ponto dos últimos 35 dias após uma atualização equivocada e manter uma cópia dos dados críticos em uma segunda Região. Ele também precisa dos relatórios de conformidade que a AWS publica sobre os próprios controles, para os auditores do banco. O projeto deve conectar regras de retenção, controle de acesso e recuperação.

## O que você precisa saber

### Classificação de dados e governança

A governança começa sabendo quais dados você tem. Classifique os dados por sensibilidade (público, interno, confidencial, regulamentado) e rotule-os com tags, para que as políticas possam seguir as tags. O Amazon Macie encontra dados sensíveis no S3. O controle de acesso baseado em tags (ABAC) permite que as políticas do IAM comparem uma tag do principal com uma tag do recurso. O AWS Lake Formation acrescenta permissões por coluna e por linha para data lakes. As políticas de tags do AWS Organizations mantêm as tags consistentes. O AWS Config e o Security Hub verificam se buckets e volumes estão criptografados e não são públicos.

### Controle de acesso aos dados do S3

O S3 oferece várias camadas que são avaliadas em conjunto:

- **Block Public Access** no nível da conta e do bucket substitui ACLs e políticas públicas. Ative-o para todas as contas, a menos que um bucket precise ser público.
- **Políticas de bucket** para acesso entre contas e condicional (`aws:SourceVpce`, `aws:PrincipalOrgID`, `aws:SecureTransport`).
- **Propriedade de objetos** definida como "bucket owner enforced" desabilita as ACLs, de modo que as políticas sejam o único controle de acesso.
- **Pontos de acesso** dão a cada aplicação um nome e uma política próprios para um bucket compartilhado.
- **URLs pré-assinadas** dão acesso com prazo limitado a um único objeto.
- **MFA Delete** (com versionamento) exige MFA para excluir versões ou alterar o versionamento.

### Retenção e imutabilidade

O **versionamento do S3** mantém todas as versões de um objeto, então uma sobrescrita ou exclusão pode ser desfeita. Uma exclusão acrescenta um marcador de exclusão em vez de remover os dados. O **Object Lock do S3** oferece proteção WORM (gravação única, leitura múltipla) e funciona em buckets com versionamento. Ele tem dois modos de retenção:

| Modo | Quem pode remover a proteção antes do fim | Uso típico |
|---|---|---|
| Governança | Usuários com uma permissão especial (`s3:BypassGovernanceRetention`) | Regras internas de retenção com uma saída prevista |
| Conformidade | Ninguém, nem o usuário root. O período de retenção não pode ser reduzido. | Regulamentações que exigem imutabilidade |

Uma **retenção legal** (legal hold) é separada dos períodos de retenção. Ela impede a exclusão até ser removida e não tem data de expiração. O **S3 Glacier Vault Lock** oferece um bloqueio semelhante para cofres do S3 Glacier. As **regras de ciclo de vida** do S3 movem e expiram objetos, para que os dados sejam excluídos quando o período de retenção terminar.

### Backup e replicação

O **AWS Backup** é um serviço central para políticas de backup em muitos serviços: EC2 e EBS, RDS e Aurora, DynamoDB, EFS, FSx, S3, DocumentDB, Neptune, Storage Gateway e outros. Um **plano de backup** define a programação, a janela, o ciclo de vida (transição para armazenamento frio e expiração) e as regras de cópia. Os backups vão para um **cofre de backup** (backup vault), que pode ser bloqueado com o **Vault Lock** (WORM) e copiado entre Regiões e entre contas. O Backup oferece políticas em nível de organização e frameworks de auditoria pelo **Backup Audit Manager**.

As opções nativas de cada serviço também importam:

- **Backups automatizados do RDS** oferecem recuperação de ponto no tempo dentro do período de retenção (de 1 a 35 dias), e os **snapshots manuais** permanecem até serem excluídos.
- **Snapshots do EBS** são incrementais e armazenados no S3 por trás dos bastidores. O Amazon Data Lifecycle Manager os automatiza.
- O **DynamoDB** tem backups sob demanda e recuperação de ponto no tempo para os últimos 35 dias.
- **Replicação do S3**: a Replicação entre Regiões (CRR) e a Replicação na mesma Região (SRR) copiam objetos novos de forma assíncrona e exigem versionamento nos dois buckets. Objetos existentes são copiados com a Batch Replication. O Replication Time Control adiciona uma meta de 15 minutos para a replicação da maioria dos objetos.

### Atendendo aos requisitos de conformidade

A AWS divide a responsabilidade: a AWS certifica a infraestrutura, e você precisa configurar a sua carga de trabalho. O **AWS Artifact** é o portal dos relatórios de conformidade da AWS (SOC, PCI, ISO) e dos acordos. O **AWS Audit Manager** coleta evidências dos seus próprios controles. Os **pacotes de conformidade do Config** e os padrões do Security Hub verificam a configuração. A escolha da Região e as políticas de controle de serviço que limitam Regiões ajudam a atender aos requisitos de residência de dados.

## Como funciona na prática

Projeto para o banco:

1. Crie um bucket com versionamento e Object Lock ativados na criação. Defina uma retenção padrão de sete anos no modo Conformidade.
2. Ative o Block Public Access, a propriedade "bucket owner enforced" e o SSE-KMS com uma chave gerenciada pelo cliente.
3. Configure o CRR para um bucket em uma segunda Região, com uma chave de réplica nessa Região.
4. Adicione uma regra de ciclo de vida que mova os objetos para o S3 Glacier Flexible Retrieval após 90 dias e expire as versões atuais quando o período de retenção terminar.
5. Crie um plano do AWS Backup para o banco RDS: backup diário com retenção de 35 dias, uma cópia para um cofre em outra Região e um cofre bloqueado.
6. Baixe os relatórios SOC e PCI da AWS pelo AWS Artifact para os auditores, e mapeie os controles do próprio banco no Audit Manager.

A retenção padrão pode ser definida pela CLI:

```bash
aws s3api put-object-lock-configuration --bucket loan-records-prod \
  --object-lock-configuration '{"ObjectLockEnabled":"Enabled","Rule":{"DefaultRetention":{"Mode":"COMPLIANCE","Years":7}}}'
```

Restauração de ponto no tempo da atualização equivocada:

```bash
aws rds restore-db-instance-to-point-in-time --source-db-instance-identifier loans-db \
  --target-db-instance-identifier loans-db-restore --restore-time 2026-11-20T09:15:00Z
```

## Armadilhas comuns

- **Escolher o modo Governança quando o regulador exige imutabilidade.** O modo Conformidade é o que ninguém consegue contornar.
- **Ativar o Object Lock depois que o bucket já existe, sem planejamento.** Ele exige versionamento, e você deve planejá-lo antes de carregar dados.
- **Esperar que a replicação copie exclusões ou objetos existentes automaticamente.** Objetos existentes precisam da Batch Replication, e marcadores de exclusão não são replicados por padrão.
- **Manter os backups apenas na mesma conta e Região.** Um comprometimento da conta ou um evento regional também atinge os backups. Copie entre contas e entre Regiões.
- **Confundir o Artifact com o Audit Manager.** O Artifact fornece os relatórios da AWS. O Audit Manager reúne as suas evidências.
- **Depender de ACLs.** Desabilite-as com "bucket owner enforced" e use políticas.

## Foco do exame

- Escolha os modos do Object Lock, as retenções legais e o Vault Lock para requisitos de retenção.
- Combine versionamento, MFA Delete e replicação para proteção contra exclusão.
- Escolha o AWS Backup para backup central baseado em políticas, e os recursos nativos para recuperação de ponto no tempo.
- Use o Artifact para documentos de conformidade da AWS, e o Macie, o Config e o Lake Formation para governança.
- Projete cópias entre Regiões e entre contas para recuperação.

## Resumo

- Classifique e marque os dados, depois imponha o acesso com políticas, Block Public Access e tags.
- O versionamento protege contra sobrescrita e exclusão. O Object Lock oferece retenção WORM nos modos governança ou conformidade.
- O AWS Backup centraliza planos de backup, cofres, cópias entre Regiões e o Vault Lock.
- A replicação do S3 exige versionamento e cobre objetos novos por padrão.
- O RDS e o DynamoDB oferecem recuperação de ponto no tempo, de até 35 dias.
- O Artifact fornece os relatórios de conformidade da AWS, e o Audit Manager reúne evidências dos seus controles.
