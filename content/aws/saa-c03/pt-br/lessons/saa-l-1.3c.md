---
id: saa-l-1.3c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: pt-br
title: "Proteção, governança e recuperação de dados: controles do S3, Object Lock, Backup e conformidade"
summary: "Aplique controles de acesso, retenção, classificação, backup e replicação de dados para atender requisitos de conformidade e recuperação."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
    title: "Locking objects with Object Lock"
    checked: 2026-12-23
    expect: ["object lock", "compliance mode"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/Versioning.html
    title: "Retaining multiple versions of objects with S3 Versioning"
    checked: 2026-12-23
    expect: ["versioning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
    title: "Replicating objects within and across Regions"
    checked: 2026-12-23
    expect: ["replication"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup?"
    checked: 2026-12-23
    expect: ["backup plan", "vault"]
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact?"
    checked: 2026-12-23
    expect: ["compliance"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-object-lock-configuration.html
    title: "Get the Object Lock configuration with AWS CLI"
    checked: 2026-12-23
    expect: ["get-object-lock-configuration", "defaultretention"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock-configure.html
    title: "Configuring S3 Object Lock"
    checked: 2026-12-23
    expect: ["existing s3 bucket", "object lock"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/point-in-time-recovery.html
    title: "Continuous backups and point-in-time recovery"
    checked: 2026-12-23
    expect: ["snapshot backups", "point-in-time recovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Cenário

Um banco regional precisa manter registros de empréstimos inalterados por sete anos, provar que ninguém, inclusive administradores, os alterou, restaurar um banco de dados para qualquer ponto nos últimos 35 dias após uma atualização errada e manter uma cópia dos dados críticos em uma segunda Região. Também precisa dos relatórios de conformidade que a AWS publica sobre seus próprios controles para os auditores do banco. O projeto precisa conectar regras de retenção, controle de acesso e recuperação.

## O que você precisa saber

### Classificação e governança de dados

A governança começa sabendo quais dados você mantém. Classifique dados por sensibilidade (públicos, internos, confidenciais, regulados) e rotule-os com tags para que políticas acompanhem as tags. O Amazon Macie encontra dados sensíveis no S3. O controle de acesso baseado em tags (ABAC) permite que políticas do IAM comparem uma tag de principal com uma tag de recurso. O AWS Lake Formation adiciona permissões em nível de coluna e linha para data lakes. Políticas de tags do AWS Organizations mantêm tags consistentes. AWS Config e Security Hub verificam se buckets e volumes estão criptografados e não são públicos.

### Controlar acesso aos dados do S3

O S3 oferece várias camadas avaliadas em conjunto:

- **Block Public Access** em nível de conta e bucket substitui ACLs e políticas públicas. Habilite em todas as contas, salvo quando um bucket precisar ser público.
- **Políticas de bucket** para acesso entre contas e condicional (`aws:SourceVpce`, `aws:PrincipalOrgID`, `aws:SecureTransport`).
- **Object Ownership** definido como "bucket owner enforced" desativa ACLs para que políticas sejam o único controle de acesso.
- **Access points** dão a cada aplicação seu próprio nome e política para um bucket compartilhado.
- **URLs pré-assinadas** concedem acesso por tempo limitado a um objeto.
- **MFA Delete** (com versionamento) exige MFA para excluir versões ou alterar o versionamento.

### Retenção e imutabilidade

O **S3 Versioning** mantém cada versão de um objeto, permitindo desfazer uma sobrescrita ou exclusão. Uma exclusão adiciona um marcador de exclusão em vez de remover dados. O **S3 Object Lock** oferece proteção WORM (write once, read many) em buckets com versionamento e possui dois modos:

| Modo | Quem pode remover a proteção antes do fim | Uso típico |
|---|---|---|
| Governance | Usuários com permissão especial (`s3:BypassGovernanceRetention`) | Regras internas de retenção com uma saída |
| Compliance | Ninguém, inclusive o usuário raiz. O período não pode ser reduzido. | Regulamentos que exigem imutabilidade |

Uma **retenção legal** (legal hold) é separada dos períodos de retenção. Ela impede a exclusão até ser removida e não tem validade. O **S3 Glacier Vault Lock** oferece bloqueio semelhante para cofres do S3 Glacier. As **regras de ciclo de vida** do S3 podem mover objetos e expirar versões elegíveis. Expirar uma versão atual pode criar um marcador de exclusão. Versões protegidas permanecem recuperáveis por ID de versão até que retenção e qualquer retenção legal permitam exclusão.

### Backup e replicação

O **AWS Backup** é um serviço central de políticas de backup para vários serviços: EC2 e EBS, RDS e Aurora, DynamoDB, EFS, FSx, S3, DocumentDB, Neptune, Storage Gateway e outros. Um **plano de backup** define agenda, janela, ciclo de vida (transição para armazenamento frio e expiração) e regras de cópia. Os backups vão para um **cofre de backup** (backup vault), que pode ser bloqueado com **Vault Lock** (WORM) e copiado entre Regiões e contas. O Backup oferece suporte a políticas organizacionais e estruturas de auditoria por meio do **Backup Audit Manager**.

Opções nativas dos serviços também importam:

- **Backups automatizados do RDS** oferecem recuperação pontual dentro da retenção (1 a 35 dias) e **snapshots manuais** permanecem até exclusão.
- **Snapshots do EBS** são incrementais e armazenados no S3 internamente. O Amazon Data Lifecycle Manager os automatiza.
- **DynamoDB** oferece backups sob demanda e recuperação pontual em janela configurável de 1 a 35 dias.
- **Replicação do S3**: Cross-Region Replication (CRR) e Same-Region Replication (SRR) copiam novos objetos de forma assíncrona e exigem versionamento nos dois buckets. Objetos existentes são copiados com Batch Replication. Replication Time Control adiciona meta de 15 minutos para a maioria dos objetos.

### Atender requisitos de conformidade

A AWS compartilha a responsabilidade: a AWS certifica a infraestrutura e você configura sua carga de trabalho. O **AWS Artifact** é o portal de relatórios de conformidade da AWS (SOC, PCI, ISO) e acordos. O **AWS Audit Manager** coleta evidências para seus próprios controles. **Pacotes de conformidade do Config** e padrões do Security Hub verificam a configuração. A escolha da Região e as SCPs que limitam Regiões ajudam nos requisitos de residência de dados.

## Como funciona na prática

Projeto para o banco:

1. Habilite versionamento e Object Lock em um novo bucket de uso geral, ou avalie o procedimento documentado para um bucket existente. Defina retenção padrão de sete anos no modo Compliance.
2. Ative Block Public Access, propriedade bucket-owner-enforced e SSE-KMS com chave gerenciada pelo cliente.
3. Configure CRR para um bucket em uma segunda Região, com chave réplica nessa Região.
4. Configure transições de ciclo de vida após 90 dias e defina separadamente a expiração de versões não atuais. Verifique se versões retidas e retenções legais sobrevivem à política de ciclo de vida.
5. Use backup contínuo com retenção de 35 dias para o banco de origem compatível. Adicione uma regra diária de backup por snapshot e copie para um cofre bloqueado na Região de recuperação. Trate a cópia como ponto de recuperação discreto.
6. Baixe os relatórios SOC e PCI da AWS no AWS Artifact para os auditores e mapeie os controles do próprio banco no Audit Manager.

Adaptado do exemplo `get-object-lock-configuration` da AWS CLI. Use um bucket de treinamento de uso geral com versionamento que já tenha Object Lock habilitado. Informe seu ID de conta real. O comando exibe o padrão do bucket sem alterar a retenção nem acessar objetos individuais.

```bash
aws s3api get-object-lock-configuration \
  --bucket amzn-s3-demo-bucket \
  --expected-bucket-owner 111122223333 \
  --query 'ObjectLockConfiguration.{Enabled:ObjectLockEnabled,Mode:Rule.DefaultRetention.Mode,Years:Rule.DefaultRetention.Years}' \
  --output json
```

Para a configuração do banco, espere `Enabled`, `COMPLIANCE` e `7`. Um campo padrão ausente indica que quem revisa deve investigar a regra do bucket. Verifique uma versão individual de objeto separadamente porque ajustes explícitos em nível de versão podem prevalecer. Aprove uma mudança de aplicação apenas após verificar a regulamentação, testar com dados de curta duração e confirmar quem controla a chave de criptografia da réplica durante todo o período de retenção.

Em um ensaio de recuperação, registre o carimbo de data e hora selecionado, a hora real de conclusão e a primeira transação válida conhecida. Se o snapshot copiado for das 01:00 e a atualização errada ocorreu às 14:00, use o backup contínuo de origem para restaurar para um horário válido antes das 14:00 quando a origem estiver disponível. Se a Região de origem estiver indisponível, a cópia das 01:00 tem outro ponto de recuperação. Teste os dois caminhos e registre os dois resultados medidos.

## Armadilhas comuns

- **Escolher modo Governance quando o regulador exige imutabilidade.** O modo Compliance é o único que ninguém pode ignorar.
- **Habilitar Object Lock após criar o bucket sem planejar.** Ele exige versionamento e deve ser planejado antes de carregar dados.
- **Esperar que a replicação copie exclusões ou objetos existentes automaticamente.** Objetos existentes exigem Batch Replication e marcadores de exclusão não são replicados por padrão.
- **Manter backups apenas na mesma conta e Região.** Um comprometimento de conta ou evento regional atinge os backups também. Copie entre contas e Regiões.
- **Confundir Artifact e Audit Manager.** Artifact fornece relatórios da AWS. Audit Manager coleta suas evidências.
- **Depender de ACLs.** Desative-as com bucket owner enforced e use políticas.

## Foco do exame

- Escolha modos de Object Lock, retenções legais e Vault Lock para requisitos de retenção.
- Combine versionamento, MFA Delete e replicação contra exclusão.
- Escolha AWS Backup para backup central baseado em políticas e recursos nativos para recuperação pontual.
- Use Artifact para documentos de conformidade da AWS e Macie, Config e Lake Formation para governança.
- Projete cópias entre Regiões e entre contas para recuperação.

## Resumo

- Classifique e rotule dados e aplique acesso com políticas, Block Public Access e tags.
- O versionamento protege contra sobrescrita e exclusão. Object Lock oferece retenção WORM em modo governance ou compliance.
- AWS Backup centraliza planos de backup, cofres, cópias entre Regiões e Vault Lock.
- A replicação do S3 exige versionamento e cobre novos objetos por padrão.
- RDS e DynamoDB oferecem recuperação pontual de até 35 dias.
- Artifact fornece relatórios de conformidade da AWS e Audit Manager coleta evidências dos seus controles.
